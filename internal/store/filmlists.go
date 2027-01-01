package store

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"slices"
	"strings"
)

// NoSeason is the season of a film.
const NoSeason = -1

// Title is a film, or a season of a series. Films and series are numbered
// apart on TMDB: the same id is another title.
type Title struct {
	TmdbID int64 `json:"tmdbId"`
	Season int   `json:"season"` // NoSeason for a film
}

// Film is the title of a film.
func Film(tmdbID int64) Title { return Title{tmdbID, NoSeason} }

func (t Title) IsFilm() bool { return t.Season == NoSeason }

// ArchivedTitle is a title with at least one archived copy, once however
// many torrents of it are archived.
type ArchivedTitle struct {
	Title
	Names []string `json:"names"` // of its archived torrents
}

// ExcludedTorrent is an archived torrent that is not in the lists.
type ExcludedTorrent struct {
	Hash     string `json:"hash"`
	Name     string `json:"name"`
	Category string `json:"category"` // of the upload
	// The user can put it right by typing the TMDB id.
	Fixable bool   `json:"fixable"`
	Reason  string `json:"reason"`
}

// The names trackers give to the category of the films: "Movie", "Movies",
// "Film", "Anime Movie"…
var filmCategory = regexp.MustCompile(`(?i)(^|[^\pL])(movies?|films?)([^\pL]|$)`)

// The same for the series: "TV", "Serie TV", "TV Shows", "Anime Series"…
var seriesCategory = regexp.MustCompile(`(?i)(^|[^\pL])(tv|series?|serie|shows?)([^\pL]|$)`)

// IsFilmCategory reports whether a category of the tracker is of films.
func IsFilmCategory(category string) bool { return filmCategory.MatchString(category) }

// IsSeriesCategory reports whether a category of the tracker is of series.
func IsSeriesCategory(category string) bool {
	return !IsFilmCategory(category) && seriesCategory.MatchString(category)
}

// SeasonsFunc reads from a name the whole seasons a torrent has, and whether
// it is of one or a few episodes instead.
type SeasonsFunc func(name string) (seasons []int, episode bool)

// ArchivedTitles returns the films and the seasons with an archived copy, by
// name, and the archived torrents left out. The title of a torrent is the
// one of the TMDB id typed by the user, or else of the upload with the same
// hash, also when it is no longer on the tracker; its seasons are those in
// its name, or else in the name of the upload.
func (s *Store) ArchivedTitles(ctx context.Context, seasonsOf SeasonsFunc) ([]ArchivedTitle, []ExcludedTorrent, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT t.hash, t.name, t.tmdb_id, r.id IS NOT NULL, COALESCE(r.name, ''), COALESCE(r.category, ''), COALESCE(r.tmdb_id, 0)
FROM torrents t LEFT JOIN tracker_releases r ON r.hash != '' AND r.hash = t.hash
WHERE EXISTS (SELECT 1 FROM archives a WHERE a.hash = t.hash)
ORDER BY t.name COLLATE NOCASE, t.hash, r.removed_at IS NOT NULL, r.id DESC`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	type upload struct {
		name, category string
		tmdb           int64
	}
	type torrent struct {
		hash, name string
		typed      int64
		uploads    []upload
	}
	var list []*torrent
	for rows.Next() {
		t, u, uploaded := &torrent{}, upload{}, false
		if err := rows.Scan(&t.hash, &t.name, &t.typed, &uploaded, &u.name, &u.category, &u.tmdb); err != nil {
			return nil, nil, err
		}
		// The uploads of the same torrent come one after the other.
		if len(list) == 0 || list[len(list)-1].hash != t.hash {
			list = append(list, t)
		}
		if uploaded {
			t = list[len(list)-1]
			t.uploads = append(t.uploads, u)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	titles, excluded := []ArchivedTitle{}, []ExcludedTorrent{}
	at := map[Title]int{}
	for _, t := range list {
		// The first upload of films or, if none, the first of series decides.
		x := ExcludedTorrent{Hash: t.hash, Name: t.name}
		if len(t.uploads) > 0 {
			x.Category = t.uploads[0].category
		}
		for _, is := range []func(string) bool{IsSeriesCategory, IsFilmCategory} {
			if i := slices.IndexFunc(t.uploads, func(u upload) bool { return is(u.category) }); i >= 0 {
				x.Category = t.uploads[i].category
			}
		}
		film := IsFilmCategory(x.Category)

		var seasons []int
		var episode bool
		if !film {
			names := []string{t.name}
			for _, u := range t.uploads {
				names = append(names, u.name)
			}
			for _, n := range names {
				if seasons, episode = seasonsOf(n); episode || len(seasons) > 0 {
					break
				}
			}
			// Without a season in its name, a torrent whose id was typed is a film.
			film = t.typed > 0 && len(seasons) == 0 && !episode && !IsSeriesCategory(x.Category)
		}
		id := t.typed
		for _, u := range t.uploads {
			// An upload of another kind has the id of another title.
			if id == 0 && IsFilmCategory(u.category) == film {
				id = u.tmdb
			}
		}

		switch {
		case episode:
			x.Reason = "single episodes: only whole seasons enter"
		case !film && len(seasons) == 0 && IsSeriesCategory(x.Category):
			x.Reason = "the season is not in the name"
		case !film && len(seasons) == 0 && len(t.uploads) > 0:
			x.Reason = "neither a film nor a series"
		case id == 0 && len(t.uploads) == 0:
			x.Fixable, x.Reason = true, "not linked to one of your uploads"
		case id == 0:
			x.Fixable, x.Reason = true, "the upload has no TMDB id"
		}
		if x.Reason != "" {
			excluded = append(excluded, x)
			continue
		}
		if film {
			seasons = []int{NoSeason}
		}
		for _, n := range seasons {
			title := Title{id, n}
			i, ok := at[title]
			if !ok {
				i = len(titles)
				at[title] = i
				titles = append(titles, ArchivedTitle{Title: title})
			}
			titles[i].Names = append(titles[i].Names, t.name)
		}
	}
	return titles, excluded, nil
}

// FilmList is the list of a program the archived titles are kept in.
type FilmList struct {
	Service string
	Address string
	Name    string
	ListID  string
	Active  bool
	// Confirmed with the seasons of the series too, not the films alone.
	Seasons     bool
	ConfirmedAt string
}

// GetFilmList returns the list confirmed for a program, ErrNotFound if none.
func (s *Store) GetFilmList(ctx context.Context, service string) (FilmList, error) {
	l := FilmList{Service: service}
	err := s.db.QueryRowContext(ctx, `SELECT address, name, list_id, active, seasons, confirmed_at FROM film_lists WHERE service = ?`, service).
		Scan(&l.Address, &l.Name, &l.ListID, &l.Active, &l.Seasons, &l.ConfirmedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return l, ErrNotFound
	}
	return l, err
}

// ConfirmFilmList records the list the user confirmed. The titles bookrr put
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
INSERT INTO film_lists (service, address, name, list_id, active, seasons, confirmed_at) VALUES (?, ?, ?, ?, 1, ?, ?)
ON CONFLICT (service) DO UPDATE SET address = excluded.address, name = excluded.name, list_id = excluded.list_id,
	active = 1, seasons = excluded.seasons, confirmed_at = excluded.confirmed_at`, l.Service, l.Address, strings.TrimSpace(l.Name), l.ListID, l.Seasons, now()); err != nil {
		return err
	}
	return tx.Commit()
}

// StopFilmList stops sending to a program; what was sent stays there.
func (s *Store) StopFilmList(ctx context.Context, service string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE film_lists SET active = 0 WHERE service = ?`, service)
	return err
}

// FilmListItems returns the titles bookrr put in the list of a program.
func (s *Store) FilmListItems(ctx context.Context, service string) (map[Title]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT tmdb_id, season FROM film_list_items WHERE service = ?`, service)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[Title]bool{}
	for rows.Next() {
		var t Title
		if err := rows.Scan(&t.TmdbID, &t.Season); err != nil {
			return nil, err
		}
		out[t] = true
	}
	return out, rows.Err()
}

func (s *Store) AddFilmListItem(ctx context.Context, service string, t Title) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO film_list_items (service, tmdb_id, season, added_at) VALUES (?, ?, ?, ?)`,
		service, t.TmdbID, t.Season, now())
	return err
}

func (s *Store) DeleteFilmListItem(ctx context.Context, service string, t Title) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM film_list_items WHERE service = ? AND tmdb_id = ? AND season = ?`, service, t.TmdbID, t.Season)
	return err
}
