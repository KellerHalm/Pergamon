package store

import "database/sql"

// Пакетная загрузка списков: вместо GetTitle/GetCharacter/... на каждую
// запись выполняется фиксированное число запросов на чанк ID. Это убирает
// N+1, из-за которого каталог на большой библиотеке открывался очень долго.

const idChunkSize = 400

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	buf := make([]byte, 0, n*2-1)
	for i := 0; i < n; i++ {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, '?')
	}
	return string(buf)
}

func int64Args(ids []int64) []interface{} {
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

func forEachChunk(ids []int64, fn func(chunk []int64) error) error {
	for start := 0; start < len(ids); start += idChunkSize {
		end := start + idChunkSize
		if end > len(ids) {
			end = len(ids)
		}
		if err := fn(ids[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) queryIDs(q string, args ...interface{}) ([]int64, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) eachRow(q string, args []interface{}, fn func(*sql.Rows) error) error {
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func newTitle() *Title {
	return &Title{
		Names:            []Name{},
		Creators:         []Creator{},
		Genres:           []string{},
		Tags:             []string{},
		Images:           []string{},
		Relations:        []TitleRelation{},
		ReverseRelations: []TitleRelation{},
		Characters:       []CharacterRef{},
		Studios:          []StudioRef{},
		People:           []PersonRef{},
	}
}

// loadTitles загружает тайтлы в порядке ids.
func (s *Store) loadTitles(ids []int64) ([]Title, error) {
	if len(ids) == 0 {
		return []Title{}, nil
	}
	byID := make(map[int64]*Title, len(ids))
	for _, id := range ids {
		byID[id] = newTitle()
		byID[id].ID = id
	}

	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleRows(chunk, byID)
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleNames(chunk, byID)
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleCreators(chunk, byID)
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleStrings(chunk, byID, "title_genres", "genre", func(t *Title, v string) {
			t.Genres = append(t.Genres, v)
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleStrings(chunk, byID, "title_tags", "tag", func(t *Title, v string) {
			t.Tags = append(t.Tags, v)
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleImages(chunk, byID)
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleRelations(chunk, byID)
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleReverseRelations(chunk, byID)
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleCharacters(chunk, byID)
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitlePeople(chunk, byID)
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		return s.loadTitleStudios(chunk, byID)
	}); err != nil {
		return nil, err
	}

	out := make([]Title, 0, len(ids))
	for _, id := range ids {
		if t, ok := byID[id]; ok {
			out = append(out, *t)
		}
	}
	return out, nil
}

func (s *Store) loadTitleRows(chunk []int64, byID map[int64]*Title) error {
	q := `SELECT id,type,category,cover,synopsis,score,status,release_status,custom_list,
			progress_volumes,progress_chapters,progress_pages,progress_seasons,progress_episodes,progress_minutes,
			progress_total_chapters,progress_total_episodes,
			notes,spine_color,created_at,updated_at
		FROM titles WHERE id IN (` + placeholders(len(chunk)) + `)`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var id int64
		var t Title
		if err := rows.Scan(&id, &t.Type, &t.Category, &t.Cover, &t.Synopsis, &t.Score, &t.Status,
			&t.ReleaseStatus, &t.CustomList,
			&t.Progress.Volumes, &t.Progress.Chapters, &t.Progress.Pages,
			&t.Progress.Seasons, &t.Progress.Episodes, &t.Progress.Minutes,
			&t.Progress.TotalChapters, &t.Progress.TotalEpisodes,
			&t.Notes, &t.SpineColor, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return err
		}
		dst := byID[id]
		if dst == nil {
			return nil
		}
		dst.Type = t.Type
		dst.Category = t.Category
		dst.Cover = t.Cover
		dst.Synopsis = t.Synopsis
		dst.Score = t.Score
		dst.Status = t.Status
		dst.ReleaseStatus = t.ReleaseStatus
		dst.CustomList = t.CustomList
		dst.Progress = t.Progress
		dst.Notes = t.Notes
		dst.SpineColor = t.SpineColor
		dst.CreatedAt = t.CreatedAt
		dst.UpdatedAt = t.UpdatedAt
		return nil
	})
}

func (s *Store) loadTitleNames(chunk []int64, byID map[int64]*Title) error {
	q := `SELECT title_id,kind,value FROM title_names WHERE title_id IN (` + placeholders(len(chunk)) + `) ORDER BY title_id,id`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var tid int64
		var n Name
		if err := rows.Scan(&tid, &n.Kind, &n.Value); err != nil {
			return err
		}
		if t := byID[tid]; t != nil {
			t.Names = append(t.Names, n)
		}
		return nil
	})
}

func (s *Store) loadTitleCreators(chunk []int64, byID map[int64]*Title) error {
	q := `SELECT title_id,role,name FROM title_creators WHERE title_id IN (` + placeholders(len(chunk)) + `) ORDER BY title_id,id`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var tid int64
		var c Creator
		if err := rows.Scan(&tid, &c.Role, &c.Name); err != nil {
			return err
		}
		if t := byID[tid]; t != nil {
			t.Creators = append(t.Creators, c)
		}
		return nil
	})
}

func (s *Store) loadTitleStrings(chunk []int64, byID map[int64]*Title, table, column string, add func(*Title, string)) error {
	q := `SELECT title_id,` + column + ` FROM ` + table + ` WHERE title_id IN (` + placeholders(len(chunk)) + `)`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var tid int64
		var v string
		if err := rows.Scan(&tid, &v); err != nil {
			return err
		}
		if t := byID[tid]; t != nil {
			add(t, v)
		}
		return nil
	})
}

func (s *Store) loadTitleImages(chunk []int64, byID map[int64]*Title) error {
	q := `SELECT title_id,file FROM title_images WHERE title_id IN (` + placeholders(len(chunk)) + `) ORDER BY title_id,position,id`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var tid int64
		var f string
		if err := rows.Scan(&tid, &f); err != nil {
			return err
		}
		if t := byID[tid]; t != nil {
			t.Images = append(t.Images, f)
		}
		return nil
	})
}

func (s *Store) loadTitleRelations(chunk []int64, byID map[int64]*Title) error {
	q := `SELECT r.title_id, r.related_id, r.label, r.reverse_label,
			COALESCE((SELECT status FROM titles WHERE id=r.related_id),''),
			COALESCE((SELECT value FROM title_names WHERE title_id=r.related_id
				ORDER BY CASE kind WHEN 'russian' THEN 0 WHEN 'english' THEN 1 ELSE 2 END, id LIMIT 1),''),
			COALESCE((SELECT cover FROM titles WHERE id=r.related_id),'')
		FROM title_relations r WHERE r.title_id IN (` + placeholders(len(chunk)) + `) ORDER BY r.title_id,r.id`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var tid int64
		var r TitleRelation
		if err := rows.Scan(&tid, &r.RelatedID, &r.Label, &r.ReverseLabel, &r.Status, &r.Name, &r.Cover); err != nil {
			return err
		}
		if t := byID[tid]; t != nil {
			t.Relations = append(t.Relations, r)
		}
		return nil
	})
}

func (s *Store) loadTitleReverseRelations(chunk []int64, byID map[int64]*Title) error {
	q := `SELECT r.related_id, r.title_id, r.label, r.reverse_label,
			COALESCE((SELECT status FROM titles WHERE id=r.title_id),''),
			COALESCE((SELECT value FROM title_names WHERE title_id=r.title_id
				ORDER BY CASE kind WHEN 'russian' THEN 0 WHEN 'english' THEN 1 ELSE 2 END, id LIMIT 1),''),
			COALESCE((SELECT cover FROM titles WHERE id=r.title_id),'')
		FROM title_relations r WHERE r.related_id IN (` + placeholders(len(chunk)) + `) ORDER BY r.related_id,r.id`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var targetID, sourceID int64
		var label, reverseLabel, status, name, cover string
		if err := rows.Scan(&targetID, &sourceID, &label, &reverseLabel, &status, &name, &cover); err != nil {
			return err
		}
		if t := byID[targetID]; t != nil {
			if reverseLabel == "" {
				reverseLabel = label
			}
			t.ReverseRelations = append(t.ReverseRelations, TitleRelation{
				RelatedID:    sourceID,
				Label:        reverseLabel,
				ReverseLabel: label,
				Status:       status,
				Name:         name,
				Cover:        cover,
			})
		}
		return nil
	})
}

func (s *Store) loadTitleCharacters(chunk []int64, byID map[int64]*Title) error {
	q := `SELECT tc.title_id, c.id,
			COALESCE((SELECT value FROM character_names WHERE character_id=c.id
				ORDER BY CASE kind WHEN 'russian' THEN 0 WHEN 'english' THEN 1 ELSE 2 END, id LIMIT 1),''),
			COALESCE(c.main_image,'')
		FROM title_characters tc JOIN characters c ON c.id=tc.character_id
		WHERE tc.title_id IN (` + placeholders(len(chunk)) + `) ORDER BY tc.title_id,tc.position,tc.rowid`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var tid int64
		var c CharacterRef
		if err := rows.Scan(&tid, &c.ID, &c.Name, &c.MainImage); err != nil {
			return err
		}
		if t := byID[tid]; t != nil {
			t.Characters = append(t.Characters, c)
		}
		return nil
	})
}

func (s *Store) loadTitlePeople(chunk []int64, byID map[int64]*Title) error {
	q := `SELECT tp.title_id, p.id, p.role,
			COALESCE((SELECT value FROM person_names WHERE person_id=p.id
				ORDER BY CASE kind WHEN 'russian' THEN 0 WHEN 'english' THEN 1 ELSE 2 END, id LIMIT 1),'')
		FROM title_people tp JOIN people p ON p.id=tp.person_id
		WHERE tp.title_id IN (` + placeholders(len(chunk)) + `) ORDER BY tp.title_id,tp.position,tp.rowid`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var tid int64
		var p PersonRef
		if err := rows.Scan(&tid, &p.ID, &p.Role, &p.Name); err != nil {
			return err
		}
		if t := byID[tid]; t != nil {
			t.People = append(t.People, p)
		}
		return nil
	})
}

func (s *Store) loadTitleStudios(chunk []int64, byID map[int64]*Title) error {
	q := `SELECT ts.title_id, st.id,
			COALESCE((SELECT value FROM studio_names WHERE studio_id=st.id
				ORDER BY CASE kind WHEN 'russian' THEN 0 WHEN 'english' THEN 1 ELSE 2 END, id LIMIT 1),'')
		FROM title_studios ts JOIN studios st ON st.id=ts.studio_id
		WHERE ts.title_id IN (` + placeholders(len(chunk)) + `) ORDER BY ts.title_id,ts.position,ts.rowid`
	return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
		var tid int64
		var st StudioRef
		if err := rows.Scan(&tid, &st.ID, &st.Name); err != nil {
			return err
		}
		if t := byID[tid]; t != nil {
			t.Studios = append(t.Studios, st)
		}
		return nil
	})
}

func newCharacter() *Character {
	return &Character{Names: []Name{}, Fields: []CharacterField{}, Images: []string{}, Titles: []TitleRef{}, TitleIDs: []int64{}}
}

func (s *Store) loadCharacters(ids []int64) ([]Character, error) {
	if len(ids) == 0 {
		return []Character{}, nil
	}
	byID := make(map[int64]*Character, len(ids))
	for _, id := range ids {
		c := newCharacter()
		c.ID = id
		byID[id] = c
	}

	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT id,COALESCE(main_image,''),COALESCE(age,''),COALESCE(gender,''),COALESCE(race,''),
				COALESCE(description,''),created_at,updated_at
			FROM characters WHERE id IN (` + placeholders(len(chunk)) + `)`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var c Character
			if err := rows.Scan(&c.ID, &c.MainImage, &c.Age, &c.Gender, &c.Race, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
				return err
			}
			dst := byID[c.ID]
			if dst == nil {
				return nil
			}
			dst.MainImage = c.MainImage
			dst.Age = c.Age
			dst.Gender = c.Gender
			dst.Race = c.Race
			dst.Description = c.Description
			dst.CreatedAt = c.CreatedAt
			dst.UpdatedAt = c.UpdatedAt
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT character_id,kind,value FROM character_names WHERE character_id IN (` + placeholders(len(chunk)) + `) ORDER BY character_id,id`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var cid int64
			var n Name
			if err := rows.Scan(&cid, &n.Kind, &n.Value); err != nil {
				return err
			}
			if c := byID[cid]; c != nil {
				c.Names = append(c.Names, n)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT character_id,name,value FROM character_fields WHERE character_id IN (` + placeholders(len(chunk)) + `) ORDER BY character_id,id`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var cid int64
			var f CharacterField
			if err := rows.Scan(&cid, &f.Name, &f.Value); err != nil {
				return err
			}
			if c := byID[cid]; c != nil {
				c.Fields = append(c.Fields, f)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT character_id,file FROM character_images WHERE character_id IN (` + placeholders(len(chunk)) + `) ORDER BY character_id,position,id`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var cid int64
			var f string
			if err := rows.Scan(&cid, &f); err != nil {
				return err
			}
			if c := byID[cid]; c != nil {
				c.Images = append(c.Images, f)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT tc.character_id, tc.title_id,
				COALESCE((SELECT value FROM title_names WHERE title_id=tc.title_id
					ORDER BY CASE kind WHEN 'russian' THEN 0 WHEN 'english' THEN 1 ELSE 2 END, id LIMIT 1),''),
				COALESCE((SELECT cover FROM titles WHERE id=tc.title_id),''),
				COALESCE((SELECT status FROM titles WHERE id=tc.title_id),'')
			FROM title_characters tc WHERE tc.character_id IN (` + placeholders(len(chunk)) + `) ORDER BY tc.character_id,tc.position,tc.rowid`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var cid int64
			var tr TitleRef
			if err := rows.Scan(&cid, &tr.ID, &tr.Name, &tr.Cover, &tr.Status); err != nil {
				return err
			}
			if c := byID[cid]; c != nil {
				c.Titles = append(c.Titles, tr)
				c.TitleIDs = append(c.TitleIDs, tr.ID)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}

	out := make([]Character, 0, len(ids))
	for _, id := range ids {
		if c, ok := byID[id]; ok {
			out = append(out, *c)
		}
	}
	return out, nil
}

func newStudio() *Studio {
	return &Studio{Names: []Name{}, Founders: []string{}, Images: []string{}, Titles: []TitleRef{}, TitleIDs: []int64{}}
}

func (s *Store) loadStudios(ids []int64) ([]Studio, error) {
	if len(ids) == 0 {
		return []Studio{}, nil
	}
	byID := make(map[int64]*Studio, len(ids))
	for _, id := range ids {
		st := newStudio()
		st.ID = id
		byID[id] = st
	}

	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT id,COALESCE(main_image,''),COALESCE(founded,''),COALESCE(description,''),created_at,updated_at
			FROM studios WHERE id IN (` + placeholders(len(chunk)) + `)`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var st Studio
			if err := rows.Scan(&st.ID, &st.MainImage, &st.Founded, &st.Description, &st.CreatedAt, &st.UpdatedAt); err != nil {
				return err
			}
			dst := byID[st.ID]
			if dst == nil {
				return nil
			}
			dst.MainImage = st.MainImage
			dst.Founded = st.Founded
			dst.Description = st.Description
			dst.CreatedAt = st.CreatedAt
			dst.UpdatedAt = st.UpdatedAt
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT studio_id,kind,value FROM studio_names WHERE studio_id IN (` + placeholders(len(chunk)) + `) ORDER BY studio_id,id`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var sid int64
			var n Name
			if err := rows.Scan(&sid, &n.Kind, &n.Value); err != nil {
				return err
			}
			if st := byID[sid]; st != nil {
				st.Names = append(st.Names, n)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT studio_id,name FROM studio_founders WHERE studio_id IN (` + placeholders(len(chunk)) + `) ORDER BY studio_id,position,id`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var sid int64
			var f string
			if err := rows.Scan(&sid, &f); err != nil {
				return err
			}
			if st := byID[sid]; st != nil {
				st.Founders = append(st.Founders, f)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT studio_id,file FROM studio_images WHERE studio_id IN (` + placeholders(len(chunk)) + `) ORDER BY studio_id,position,id`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var sid int64
			var f string
			if err := rows.Scan(&sid, &f); err != nil {
				return err
			}
			if st := byID[sid]; st != nil {
				st.Images = append(st.Images, f)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT ts.studio_id, ts.title_id,
				COALESCE((SELECT value FROM title_names WHERE title_id=ts.title_id
					ORDER BY CASE kind WHEN 'russian' THEN 0 WHEN 'english' THEN 1 ELSE 2 END, id LIMIT 1),''),
				COALESCE((SELECT cover FROM titles WHERE id=ts.title_id),''),
				COALESCE((SELECT status FROM titles WHERE id=ts.title_id),'')
			FROM title_studios ts WHERE ts.studio_id IN (` + placeholders(len(chunk)) + `) ORDER BY ts.studio_id,ts.position,ts.rowid`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var sid int64
			var tr TitleRef
			if err := rows.Scan(&sid, &tr.ID, &tr.Name, &tr.Cover, &tr.Status); err != nil {
				return err
			}
			if st := byID[sid]; st != nil {
				st.Titles = append(st.Titles, tr)
				st.TitleIDs = append(st.TitleIDs, tr.ID)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}

	out := make([]Studio, 0, len(ids))
	for _, id := range ids {
		if st, ok := byID[id]; ok {
			out = append(out, *st)
		}
	}
	return out, nil
}

func newPerson() *Person {
	return &Person{Names: []Name{}, Images: []string{}, Titles: []TitleRef{}, TitleIDs: []int64{}}
}

func (s *Store) loadPeople(ids []int64) ([]Person, error) {
	if len(ids) == 0 {
		return []Person{}, nil
	}
	byID := make(map[int64]*Person, len(ids))
	for _, id := range ids {
		p := newPerson()
		p.ID = id
		byID[id] = p
	}

	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT id,COALESCE(main_image,''),COALESCE(age,''),COALESCE(birth_date,''),COALESCE(death_date,''),
				COALESCE(gender,''),COALESCE(role,'author'),COALESCE(description,''),created_at,updated_at
			FROM people WHERE id IN (` + placeholders(len(chunk)) + `)`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var p Person
			if err := rows.Scan(&p.ID, &p.MainImage, &p.Age, &p.BirthDate, &p.DeathDate, &p.Gender, &p.Role, &p.Description, &p.CreatedAt, &p.UpdatedAt); err != nil {
				return err
			}
			dst := byID[p.ID]
			if dst == nil {
				return nil
			}
			dst.MainImage = p.MainImage
			dst.Age = p.Age
			dst.BirthDate = p.BirthDate
			dst.DeathDate = p.DeathDate
			dst.Gender = p.Gender
			dst.Role = p.Role
			dst.Description = p.Description
			dst.CreatedAt = p.CreatedAt
			dst.UpdatedAt = p.UpdatedAt
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT person_id,kind,value FROM person_names WHERE person_id IN (` + placeholders(len(chunk)) + `) ORDER BY person_id,id`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var pid int64
			var n Name
			if err := rows.Scan(&pid, &n.Kind, &n.Value); err != nil {
				return err
			}
			if p := byID[pid]; p != nil {
				p.Names = append(p.Names, n)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT person_id,file FROM person_images WHERE person_id IN (` + placeholders(len(chunk)) + `) ORDER BY person_id,position,id`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var pid int64
			var f string
			if err := rows.Scan(&pid, &f); err != nil {
				return err
			}
			if p := byID[pid]; p != nil {
				p.Images = append(p.Images, f)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}
	if err := forEachChunk(ids, func(chunk []int64) error {
		q := `SELECT tp.person_id, tp.title_id,
				COALESCE((SELECT value FROM title_names WHERE title_id=tp.title_id
					ORDER BY CASE kind WHEN 'russian' THEN 0 WHEN 'english' THEN 1 ELSE 2 END, id LIMIT 1),''),
				COALESCE((SELECT cover FROM titles WHERE id=tp.title_id),''),
				COALESCE((SELECT status FROM titles WHERE id=tp.title_id),'')
			FROM title_people tp WHERE tp.person_id IN (` + placeholders(len(chunk)) + `) ORDER BY tp.person_id,tp.position,tp.rowid`
		return s.eachRow(q, int64Args(chunk), func(rows *sql.Rows) error {
			var pid int64
			var tr TitleRef
			if err := rows.Scan(&pid, &tr.ID, &tr.Name, &tr.Cover, &tr.Status); err != nil {
				return err
			}
			if p := byID[pid]; p != nil {
				p.Titles = append(p.Titles, tr)
				p.TitleIDs = append(p.TitleIDs, tr.ID)
			}
			return nil
		})
	}); err != nil {
		return nil, err
	}

	out := make([]Person, 0, len(ids))
	for _, id := range ids {
		if p, ok := byID[id]; ok {
			out = append(out, *p)
		}
	}
	return out, nil
}
