package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsFilmCategory(t *testing.T) {
	for _, c := range []string{"Movie", "Movies", "Film", "FILMS", "Anime Movie", "Movies/HD", "Film (ITA)"} {
		if !IsFilmCategory(c) {
			t.Errorf("%q is of films", c)
		}
	}
	for _, c := range []string{"", "TV", "Serie TV", "Filmography", "Music", "Games"} {
		if IsFilmCategory(c) {
			t.Errorf("%q is not of films", c)
		}
	}
}

func TestIsSeriesCategory(t *testing.T) {
	for _, c := range []string{"TV", "Serie TV", "Series", "TV Shows", "Anime Series"} {
		if !IsSeriesCategory(c) {
			t.Errorf("%q is of series", c)
		}
	}
	for _, c := range []string{"", "Movie", "TV Movie", "Music", "Anime", "HDTVs"} {
		if IsSeriesCategory(c) {
			t.Errorf("%q is not of series", c)
		}
	}
}

// fakeSeasons reads "S01" and "S01-S02", and an episode in "E01".
func fakeSeasons(name string) ([]int, bool) {
	var out []int
	for n := range 10 {
		if strings.Contains(name, fmt.Sprintf("S%02d", n)) {
			out = append(out, n)
		}
	}
	return out, strings.Contains(name, "E01")
}

func TestArchivedTitles(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	add := func(hash, name string, archived bool) {
		t.Helper()
		in := ManualInput{TorrentInput: TorrentInput{Hash: hash, Name: name}}
		if archived {
			in.Archive = &ArchiveInput{Path: "/shelf"}
		}
		if _, err := s.CreateManualTorrent(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	add("a1", "Copper.Skies.1080p", true)
	add("a2", "Copper.Skies.2160p", true)
	add("b", "Iron.Tide", true)
	add("c", "Not.Archived", false)
	add("d", "Paper.Harbor.S01", true)
	add("e", "No.Upload", true)
	add("f", "No.Id", true)
	add("g", "Typed.Film", true)
	add("h", "Twice.Uploaded", true)
	ups := []TrackerUpload{
		{ID: 1, Name: "1", Category: "Film", TmdbID: 900001},
		{ID: 2, Name: "2", Category: "Film", TmdbID: 900001},
		{ID: 3, Name: "3", Category: "Movies", TmdbID: 900002},
		{ID: 4, Name: "4", Category: "Movie", TmdbID: 900003},
		{ID: 5, Name: "5", Category: "Serie TV", TmdbID: 900001}, // the same number, another title
		{ID: 6, Name: "6", Category: "Movie"},
		{ID: 7, Name: "7", Category: "Movie", TmdbID: 900005},
		{ID: 8, Name: "8", Category: "Movie", TmdbID: 900005},
	}
	if _, err := s.SaveTrackerReleases(ctx, ups); err != nil {
		t.Fatal(err)
	}
	for i, h := range []string{"a1", "a2", "b", "c", "d", "f", "h", "h"} {
		if err := s.SetTrackerReleaseHash(ctx, int64(i+1), h, nil); err != nil {
			t.Fatal(err)
		}
	}
	id := int64(900004)
	if tr, err := s.UpdateTorrent(ctx, "g", TorrentPatch{TmdbID: &id}); err != nil || tr.TmdbID != id {
		t.Fatalf("%+v %v", tr, err)
	}
	// The film of an upload stays archived also once off the tracker.
	if _, err := s.SaveTrackerReleases(ctx, ups[:2]); err != nil {
		t.Fatal(err)
	}

	// The seasons: two copies of one, a pack, an id typed, and those left out.
	series := func(hash, name, category, upload string, tmdb int64) {
		t.Helper()
		add(hash, name, true)
		up := int64(100 + len(ups))
		ups = append(ups, TrackerUpload{ID: up, Name: upload, Category: category, TmdbID: tmdb})
		if _, err := s.SaveTrackerReleases(ctx, ups[len(ups)-1:]); err != nil {
			t.Fatal(err)
		}
		if err := s.SetTrackerReleaseHash(ctx, up, hash, nil); err != nil {
			t.Fatal(err)
		}
	}
	series("s1", "Harbor.Lights.S01-S02", "TV", "x", 900001) // the number of a film too
	series("s2", "Harbor.Lights.S02.2160p", "TV", "x", 900001)
	series("s3", "Velvet.Static", "Anime", "Velvet Static S03", 900020)
	series("s4", "Harbor.Lights.S03E01", "TV", "x", 900001)
	series("s5", "Harbor.Lights.Complete", "TV", "x", 900001)
	series("s6", "No.Id.S01", "TV", "x", 0)
	series("s7", "Some.Music", "Music", "x", 0)
	add("s8", "Typed.Series.S04", true)
	add("s9", "No.Upload.S01E01", true)
	typed := int64(900030)
	if _, err := s.UpdateTorrent(ctx, "s8", TorrentPatch{TmdbID: &typed}); err != nil {
		t.Fatal(err)
	}
	seasons := map[Title]int{{900001, 1}: 2, {900001, 2}: 2, {900020, 3}: 1, {900030, 4}: 1}

	check := func(films map[int64]int, excluded map[string]string) {
		t.Helper()
		got, out, err := s.ArchivedTitles(ctx, fakeSeasons)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(films)+len(seasons) || len(out) != len(excluded) {
			t.Fatalf("films %+v, excluded %+v", got, out)
		}
		for _, f := range got {
			want := seasons[f.Title]
			if f.IsFilm() {
				want = films[f.TmdbID]
			}
			if want != len(f.Names) {
				t.Errorf("%+v, want %d copies", f, want)
			}
		}
		for _, x := range out {
			if excluded[x.Hash] != x.Reason || x.Fixable != (strings.Contains(x.Reason, "upload")) {
				t.Errorf("excluded %+v, want %q", x, excluded[x.Hash])
			}
		}
	}
	excluded := map[string]string{"e": "not linked to one of your uploads", "f": "the upload has no TMDB id",
		"s4": "single episodes: only whole seasons enter", "s5": "the season is not in the name", "s6": "the upload has no TMDB id",
		"s7": "neither a film nor a series", "s9": "single episodes: only whole seasons enter"}
	check(map[int64]int{900001: 2, 900002: 1, 900004: 1, 900005: 1}, excluded)

	// One copy gone, the film is still archived; the other too, it is not.
	remove := func(hash string) {
		t.Helper()
		tr, err := s.GetTorrent(ctx, hash)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteArchive(ctx, tr.Archives[0].ID); err != nil {
			t.Fatal(err)
		}
	}
	remove("a1")
	check(map[int64]int{900001: 1, 900002: 1, 900004: 1, 900005: 1}, excluded)
	remove("a2")
	check(map[int64]int{900002: 1, 900004: 1, 900005: 1}, excluded)

	// The id typed wins over the one of the upload; 0 goes back to it.
	if _, err := s.UpdateTorrent(ctx, "b", TorrentPatch{TmdbID: &id}); err != nil {
		t.Fatal(err)
	}
	check(map[int64]int{900004: 2, 900005: 1}, excluded)
	zero, negative := int64(0), int64(-1)
	if _, err := s.UpdateTorrent(ctx, "b", TorrentPatch{TmdbID: &zero}); err != nil {
		t.Fatal(err)
	}
	check(map[int64]int{900002: 1, 900004: 1, 900005: 1}, excluded)
	if _, err := s.UpdateTorrent(ctx, "b", TorrentPatch{TmdbID: &negative}); err != ErrInvalidTmdbID {
		t.Fatalf("negative id: %v", err)
	}
}

// The id typed follows the torrent when its hash is found.
func TestReplaceHashKeepsTmdbID(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	id := int64(900001)
	for _, h := range []string{"manual-1", "manual-2", "known"} {
		if _, err := s.CreateManualTorrent(ctx, ManualInput{TorrentInput: TorrentInput{Hash: h, Name: h}}); err != nil {
			t.Fatal(err)
		}
		if h != "known" {
			if _, err := s.UpdateTorrent(ctx, h, TorrentPatch{TmdbID: &id}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for from, to := range map[string]string{"manual-1": "new", "manual-2": "known"} {
		if _, err := s.ReplaceHash(ctx, from, TrackerTorrent{Hash: to}); err != nil {
			t.Fatal(err)
		}
		if tr, err := s.GetTorrent(ctx, to); err != nil || tr.TmdbID != id {
			t.Errorf("%s → %s: %+v %v", from, to, tr, err)
		}
	}
}

func TestFilmList(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	if _, err := s.GetFilmList(ctx, "scrob"); err != ErrNotFound {
		t.Fatalf("no list: %v", err)
	}
	l := FilmList{Service: "scrob", Address: "http://scrob.example.org", Name: "Archiviati", ListID: "7", Seasons: true}
	items := func(want int) {
		t.Helper()
		if got, err := s.FilmListItems(ctx, "scrob"); err != nil || len(got) != want {
			t.Fatalf("items %v %v, want %d", got, err, want)
		}
	}
	confirm := func() {
		t.Helper()
		if err := s.ConfirmFilmList(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	confirm()
	for range 2 { // twice: no error
		if err := s.AddFilmListItem(ctx, "scrob", Film(900001)); err != nil {
			t.Fatal(err)
		}
	}
	items(1)
	// A season with the number of a film is something else.
	season := Title{900001, 1}
	if err := s.AddFilmListItem(ctx, "scrob", season); err != nil {
		t.Fatal(err)
	}
	items(2)
	if err := s.DeleteFilmListItem(ctx, "scrob", season); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.FilmListItems(ctx, "scrob"); len(got) != 1 || !got[Film(900001)] {
		t.Fatalf("items %v", got)
	}
	if err := s.StopFilmList(ctx, "scrob"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.GetFilmList(ctx, "scrob"); got.Active {
		t.Fatal("still active")
	}
	// The same list again: bookrr still knows what it put there.
	l.Name = "Shelf"
	confirm()
	items(1)
	if got, _ := s.GetFilmList(ctx, "scrob"); !got.Active || !got.Seasons || got.Name != "Shelf" {
		t.Fatalf("%+v", got)
	}
	// Another list: nothing in it is bookrr's.
	l.ListID = "8"
	confirm()
	items(0)
}

// A list confirmed when it was of films alone keeps its films, and does not
// get the seasons by itself.
func TestMigrateFilmListToSeasons(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	before := 0
	for !strings.Contains(migrations[before], "film_list_items_new") {
		if _, err := db.ExecContext(ctx, migrations[before]); err != nil {
			t.Fatal(err)
		}
		before++
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d;
INSERT INTO film_lists (service, address, name, list_id, confirmed_at) VALUES ('scrob', 'http://scrob.example.org', 'Archiviati', '7', '2027-01-01T00:00:00Z');
INSERT INTO film_list_items (service, tmdb_id, added_at) VALUES ('scrob', 900001, '2027-01-01T00:00:00Z'), ('scrob', 900002, '2027-01-01T00:00:00Z')`, before)); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if l, err := s.GetFilmList(ctx, "scrob"); err != nil || !l.Active || l.Seasons || l.ListID != "7" {
		t.Fatalf("%+v %v", l, err)
	}
	if own, err := s.FilmListItems(ctx, "scrob"); err != nil || len(own) != 2 || !own[Film(900001)] || !own[Film(900002)] {
		t.Fatalf("%v %v", own, err)
	}
}
