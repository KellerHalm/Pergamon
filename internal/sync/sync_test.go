package sync

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pergamon/internal/store"
)

func newTestManager(t *testing.T) (*Manager, *store.Store, string) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "pergamon.db")
	s, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return NewManager(dbPath, s), s, dbPath
}

// Экспорт SQLite должен содержать данные, даже если они ещё лежат в WAL.
func TestExportSQLiteIsReadable(t *testing.T) {
	m, s, _ := newTestManager(t)
	id, err := s.SaveTitle(store.Title{
		Type: "read", Category: "book",
		Names: []store.Name{{Kind: "original", Value: "Exported"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "copy.db")
	if err := m.ExportSQLite(dest); err != nil {
		t.Fatal(err)
	}
	copyStore, err := store.Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer copyStore.Close()
	got, err := copyStore.GetTitle(id)
	if err != nil {
		t.Fatalf("exported db is missing title: %v", err)
	}
	if got.Names[0].Value != "Exported" {
		t.Fatalf("unexpected exported title: %+v", got)
	}
}

// Импорт не должен подменять рабочую базу не-SQLite файлом.
func TestImportSQLiteRejectsInvalidFile(t *testing.T) {
	m, s, _ := newTestManager(t)
	if _, err := s.SaveTitle(store.Title{
		Type: "read", Category: "book",
		Names: []store.Name{{Kind: "original", Value: "Keep me"}},
	}); err != nil {
		t.Fatal(err)
	}

	bad := filepath.Join(t.TempDir(), "bad.db")
	if err := os.WriteFile(bad, []byte("not a database"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := m.ImportSQLite(bad); err == nil {
		t.Fatal("expected error for non-sqlite file")
	}
	// Исходный файл не должен удаляться, а база — оставаться рабочей.
	if _, err := os.Stat(bad); err != nil {
		t.Fatalf("source file was removed: %v", err)
	}
	titles, err := s.ListTitles(store.ListFilter{})
	if err != nil {
		t.Fatalf("store is broken after rejected import: %v", err)
	}
	if len(titles) != 1 || titles[0].Names[0].Value != "Keep me" {
		t.Fatalf("data lost after rejected import: %+v", titles)
	}
}

// Импорт валидной базы заменяет содержимое и оставляет Store рабочим.
func TestImportSQLiteReplacesData(t *testing.T) {
	_, srcStore, srcDB := newTestManager(t)
	if _, err := srcStore.SaveTitle(store.Title{
		Type: "read", Category: "book",
		Names: []store.Name{{Kind: "original", Value: "From backup"}},
	}); err != nil {
		t.Fatal(err)
	}
	srcPath := filepath.Join(t.TempDir(), "src.db")
	if err := srcStore.Checkpoint(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(srcDB)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(srcPath, data, 0644); err != nil {
		t.Fatal(err)
	}

	dst, dstStore, _ := newTestManager(t)
	if _, err := dstStore.SaveTitle(store.Title{
		Type: "read", Category: "book",
		Names: []store.Name{{Kind: "original", Value: "Old data"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := dst.ImportSQLite(srcPath); err != nil {
		t.Fatal(err)
	}
	titles, err := dstStore.ListTitles(store.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(titles) != 1 || titles[0].Names[0].Value != "From backup" {
		t.Fatalf("import did not replace data: %+v", titles)
	}
}

// Пароль не должен возвращаться во фронтенд, а пустое поле при сохранении
// должно оставлять прежний пароль.
func TestWebDAVConfigHidesPassword(t *testing.T) {
	m, _, _ := newTestManager(t)
	if err := m.SaveConfig(WebDAVConfig{
		URL: "https://example.com", Username: "user", Password: "secret", RemoteDir: "/Pergamon",
	}); err != nil {
		t.Fatal(err)
	}
	cfg, err := m.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Password != "" {
		t.Fatalf("password leaked to caller: %q", cfg.Password)
	}
	if !cfg.HasPassword {
		t.Fatal("hasPassword not set")
	}

	cfg.URL = "https://example.org"
	cfg.Password = ""
	if err := m.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	stored, err := m.loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if stored.Password != "secret" {
		t.Fatalf("empty password overwrote stored one: %q", stored.Password)
	}
	if stored.URL != "https://example.org" {
		t.Fatalf("url not updated: %q", stored.URL)
	}
}

// Старый бэкап с titles[].notes должен превратиться в обычную заметку.
func TestImportJSONMigratesLegacyNotes(t *testing.T) {
	m, s, _ := newTestManager(t)
	backup := map[string]any{
		"version": 2,
		"titles": []map[string]any{{
			"id":       1,
			"type":     "read",
			"category": "book",
			"names":    []map[string]string{{"kind": "original", "value": "Old book"}},
			"notes":    "legacy text",
		}},
	}
	raw, err := json.Marshal(backup)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.ImportJSON(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	titles, err := s.ListTitles(store.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(titles) != 1 {
		t.Fatalf("want 1 title, got %d", len(titles))
	}
	notes, err := s.ListNotes(titles[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Content != "legacy text" {
		t.Fatalf("legacy note not imported: %+v", notes)
	}
}

// Проверка сигнатуры не должна считать произвольный текст базой.
func TestIsSQLiteFile(t *testing.T) {
	if !isSQLiteFile([]byte("SQLite format 3\x00rest")) {
		t.Fatal("valid header rejected")
	}
	if isSQLiteFile([]byte("SQLite format 2\x00")) || isSQLiteFile(nil) {
		t.Fatal("invalid header accepted")
	}
	if strings.HasPrefix("SQLite format 3\x00", "SQLite") == false {
		t.Fatal("sanity")
	}
}
