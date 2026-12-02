package store

import (
	"path/filepath"
	"reflect"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// Поиск не должен отменять фильтры по типу/категории/статусу/тегам.
func TestListTitlesSearchRespectsFilters(t *testing.T) {
	s := openTestStore(t)

	readID, err := s.SaveTitle(Title{
		Type: "read", Category: "book", Status: "done",
		Names: []Name{{Kind: "original", Value: "Alpha"}},
		Tags:  []string{"classic"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveTitle(Title{
		Type: "watch", Category: "movie", Status: "planned",
		Names: []Name{{Kind: "original", Value: "Alpha"}},
		Tags:  []string{"classic"},
	}); err != nil {
		t.Fatal(err)
	}

	got, err := s.ListTitles(ListFilter{Search: "Alpha", Type: "read"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != readID {
		t.Fatalf("type filter ignored during search: %+v", got)
	}

	got, err = s.ListTitles(ListFilter{Search: "Alpha", Status: "planned"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Type != "watch" {
		t.Fatalf("status filter ignored during search: %+v", got)
	}

	got, err = s.ListTitles(ListFilter{Search: "Alpha", Category: "book", Tags: []string{"classic"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != readID {
		t.Fatalf("category/tag filters ignored during search: %+v", got)
	}
}

// Пакетная загрузка должна возвращать ровно те же данные, что GetTitle.
func TestLoadTitlesMatchesGetTitle(t *testing.T) {
	s := openTestStore(t)

	first, err := s.SaveTitle(Title{
		Type: "read", Category: "book", Status: "progress", Score: 4.5,
		Names:    []Name{{Kind: "original", Value: "First"}, {Kind: "russian", Value: "Первый"}},
		Synopsis: "Описание",
		Genres:   []string{"fantasy", "adventure"},
		Tags:     []string{"tag1", "tag2"},
		Images:   []string{"img1.png", "img2.png"},
		Progress: Progress{Volumes: 2, Chapters: 10, TotalChapters: 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.SaveTitle(Title{
		Type: "watch", Category: "anime", Status: "done", Score: 5,
		Names:     []Name{{Kind: "original", Value: "Second"}},
		Relations: []TitleRelation{{RelatedID: first, Label: "сиквел", ReverseLabel: "приквел"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	charID, err := s.SaveCharacter(Character{
		Names: []Name{{Kind: "original", Value: "Hero"}}, TitleIDs: []int64{first},
	})
	if err != nil {
		t.Fatal(err)
	}
	studioID, err := s.SaveStudio(Studio{
		Names: []Name{{Kind: "original", Value: "Studio"}}, TitleIDs: []int64{first},
	})
	if err != nil {
		t.Fatal(err)
	}
	personID, err := s.SavePerson(Person{
		Names: []Name{{Kind: "original", Value: "Author"}}, Role: "author", TitleIDs: []int64{first},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveTitle(Title{
		ID: first,
		// Сохраняем связи через ссылки на сущности.
		Type: "read", Category: "book", Status: "progress", Score: 4.5,
		Names:      []Name{{Kind: "original", Value: "First"}, {Kind: "russian", Value: "Первый"}},
		Synopsis:   "Описание",
		Genres:     []string{"fantasy", "adventure"},
		Tags:       []string{"tag1", "tag2"},
		Images:     []string{"img1.png", "img2.png"},
		Progress:   Progress{Volumes: 2, Chapters: 10, TotalChapters: 20},
		Characters: []CharacterRef{{ID: charID}},
		Studios:    []StudioRef{{ID: studioID}},
		People:     []PersonRef{{ID: personID, Role: "author"}},
	}); err != nil {
		t.Fatal(err)
	}

	list, err := s.ListTitles(ListFilter{Sort: "created"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("want 2 titles, got %d", len(list))
	}
	for _, got := range list {
		want, err := s.GetTitle(got.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, *want) {
			t.Fatalf("batch and single load differ for title %d:\nbatch=%+v\nsingle=%+v", got.ID, got, *want)
		}
	}
	_ = second
}
