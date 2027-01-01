package store

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
)

// ArchivedFilm is a film with at least one archived copy, once however many
// torrents of it are archived.
type ArchivedFilm struct {
	TmdbID int64    `json:"tmdbId"`
	Names  []string `json:"names"` // of its archived torrents
}

// ExcludedTorrent is an archived torrent that is not in the lists of films.
type ExcludedTorrent struct {
	Hash     string `json:"hash"`
	Name     string `json:"name"`
	Category string `json:"category"` // of the upload
	// It is known not to be a film: nothing to put right.
	NotFilm bool   `json:"notFilm"`
	Reason  string `json:"reason"`
}

// The names trackers give to the category of the films: "Movie", "Movies",
// "Film", "Anime Movie"…
var filmCategory = regexp.MustCompile(`(?i)(^|[^\pL])(movies?|films?)([^\pL]|$)`)

// IsFilmCategory reports whether a category of the tracker is of films.
func IsFilmCategory(category string) bool { return filmCategory.MatchString(category) }

// ArchivedFilms returns the films with an archived copy, by name, and the
// archived torrents left out. The film of a torrent is the one typed by the
// user, or else the one of the upload with the same hash, also when it is no
// longer on the tracker.
func (s *Store) ArchivedFilms(ctx context.Context) ([]ArchivedFilm, []ExcludedTorrent, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT t.hash, t.name, t.tmdb_id, r.id IS NOT NULL, COALESCE(r.category, ''), COALESCE(r.tmdb_id, 0)
FROM torrents t LEFT JOIN tracker_releases r ON r.hash != '' AND r.hash = t.hash
WHERE EXISTS (SELECT 1 FROM archives a WHERE a.hash = t.hash)
ORDER BY t.name COLLATE NOCASE, t.hash, r.removed_at IS NOT NULL, r.id DESC`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	type torrent struct {
		hash, name string
		category   string
		uploaded   bool
		film       bool
		tmdb       int64
	}
	var list []*torrent
	for rows.Next() {
		var hash, name, category string
		var typed, tmdb int64
		var uploaded bool
		if err := rows.Scan(&hash, &name, &typed, &uploaded, &category, &tmdb); err != nil {
			return nil, nil, err
		}
		// The uploads of the same torrent come one after the other.
		if len(list) == 0 || list[len(list)-1].hash != hash {
			list = append(list, &torrent{hash: hash, name: name, category: category, uploaded: uploaded, film: typed > 0, tmdb: typed})
		}
		t := list[len(list)-1]
		if film := IsFilmCategory(category); film && typed == 0 {
			if !t.film {
				t.film, t.category = true, category
			}
			if t.tmdb == 0 {
				t.tmdb = tmdb
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	films, excluded := []ArchivedFilm{}, []ExcludedTorrent{}
	at := map[int64]int{}
	for _, t := range list {
		if t.film && t.tmdb > 0 {
			i, ok := at[t.tmdb]
			if !ok {
				i = len(films)
				at[t.tmdb] = i
				films = append(films, ArchivedFilm{TmdbID: t.tmdb})
			}
			films[i].Names = append(films[i].Names, t.name)
			continue
		}
		x := ExcludedTorrent{Hash: t.hash, Name: t.name, Category: t.category}
		switch {
		case !t.uploaded:
			x.Reason = "not linked to one of your uploads"
		case t.film:
			x.Reason = "the upload has no TMDB id"
		default:
			x.NotFilm = true
			x.Reason = "not a film"
		}
		excluded = append(excluded, x)
	}
	return films, excluded, nil
}

// FilmList is the list of a program the archived films are kept in.
type FilmList struct {
	Service     string
	Address     string
	Name        string
	ListID      string
	Active      bool
	ConfirmedAt string
}

// GetFilmList returns the list confirmed for a program, ErrNotFound if none.
func (s *Store) GetFilmList(ctx context.Context, service string) (FilmList, error) {
	l := FilmList{Service: service}
	err := s.db.QueryRowContext(ctx, `SELECT address, name, list_id, active, confirmed_at FROM film_lists WHERE service = ?`, service).
		Scan(&l.Address, &l.Name, &l.ListID, &l.Active, &l.ConfirmedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return l, ErrNotFound
	}
	return l, err
}

// ConfirmFilmList records the list the user confirmed. The films bookrr put
// in it before are kept in mind only if it is still the same list.
func (s *Store) ConfirmFilmList(ctx context.Context, l FilmList) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM film_list_items WHERE service = ?
	AND NOT EXISTS (SELECT 1 FROM film_lists WHERE service = ? AND address = ? AND list_id = ?)`,
		l.Service, l.Service, l.Address, l.ListID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO film_lists (service, address, name, list_id, active, confirmed_at) VALUES (?, ?, ?, ?, 1, ?)
ON CONFLICT (service) DO UPDATE SET address = excluded.address, name = excluded.name, list_id = excluded.list_id,
	active = 1, confirmed_at = excluded.confirmed_at`, l.Service, l.Address, strings.TrimSpace(l.Name), l.ListID, now()); err != nil {
		return err
	}
	return tx.Commit()
}

// StopFilmList stops sending to a program; what was sent stays there.
func (s *Store) StopFilmList(ctx context.Context, service string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE film_lists SET active = 0 WHERE service = ?`, service)
	return err
}

// FilmListItems returns the films bookrr put in the list of a program.
func (s *Store) FilmListItems(ctx context.Context, service string) (map[int64]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT tmdb_id FROM film_list_items WHERE service = ?`, service)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func (s *Store) AddFilmListItem(ctx context.Context, service string, tmdbID int64) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO film_list_items (service, tmdb_id, added_at) VALUES (?, ?, ?)`, service, tmdbID, now())
	return err
}

func (s *Store) DeleteFilmListItem(ctx context.Context, service string, tmdbID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM film_list_items WHERE service = ? AND tmdb_id = ?`, service, tmdbID)
	return err
}
