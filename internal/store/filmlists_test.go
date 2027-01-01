package store

import (
	"context"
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

func TestArchivedFilms(t *testing.T) {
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

	check := func(films map[int64]int, excluded map[string]string) {
		t.Helper()
		got, out, err := s.ArchivedFilms(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(films) || len(out) != len(excluded) {
			t.Fatalf("films %+v, excluded %+v", got, out)
		}
		for _, f := range got {
			if films[f.TmdbID] != len(f.Names) {
				t.Errorf("film %+v, want %d copies", f, films[f.TmdbID])
			}
		}
		for _, x := range out {
			if excluded[x.Hash] != x.Reason || x.NotFilm != (x.Reason == "not a film") {
				t.Errorf("excluded %+v, want %q", x, excluded[x.Hash])
			}
		}
	}
	excluded := map[string]string{"d": "not a film", "e": "not linked to one of your uploads", "f": "the upload has no TMDB id"}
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
	l := FilmList{Service: "scrob", Address: "http://scrob.example.org", Name: "Archiviati", ListID: "7"}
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
		if err := s.AddFilmListItem(ctx, "scrob", 900001); err != nil {
			t.Fatal(err)
		}
	}
	items(1)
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
	if got, _ := s.GetFilmList(ctx, "scrob"); !got.Active || got.Name != "Shelf" {
		t.Fatalf("%+v", got)
	}
	// Another list: nothing in it is bookrr's.
	l.ListID = "8"
	confirm()
	items(0)
}
