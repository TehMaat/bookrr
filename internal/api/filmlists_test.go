package api

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/tehmaat/bookrr/internal/config"
	"github.com/tehmaat/bookrr/internal/filmlist"
	"github.com/tehmaat/bookrr/internal/store"
)

// noProgram is a program with no lists that takes everything.
type noProgram struct {
	created int
	added   []store.Title
}

func (p *noProgram) Lists(context.Context) ([]filmlist.List, error) {
	if p.created == 0 {
		return nil, nil
	}
	return []filmlist.List{{ID: "1", Name: "Archiviati"}}, nil
}
func (p *noProgram) Create(_ context.Context, name string) (filmlist.List, error) {
	p.created++
	return filmlist.List{ID: "1", Name: name}, nil
}
func (p *noProgram) Items(context.Context, string) ([]filmlist.Item, error) { return nil, nil }
func (p *noProgram) Add(_ context.Context, _ string, t store.Title) error {
	p.added = append(p.added, t)
	return nil
}
func (p *noProgram) Remove(context.Context, string, filmlist.Item) error { return nil }

func TestFilmLists(t *testing.T) {
	st, h := newServer(t)
	type status struct {
		Lists []filmlist.Status `json:"lists"`
	}
	var res status
	if code := call(t, h, "GET", "/api/film-lists", nil, &res); code != 200 || res.Lists == nil || len(res.Lists) != 0 {
		t.Fatalf("none configured: %d %+v", code, res)
	}
	if code := call(t, h, "GET", "/api/film-lists/scrob/preview", nil, nil); code != 404 {
		t.Fatalf("not configured: %d", code)
	}

	p := &noProgram{}
	srv := New(config.Config{}, st, nil, nil, nil, nil, fstest.MapFS{}, "test")
	srv.SetServices(Services{FilmLists: []*filmlist.Keeper{
		filmlist.New(st, p, filmlist.Options{Service: "scrob", Label: "Scrob", Address: "http://scrob.example.org", Name: "Archiviati"}),
	}})
	h = srv.Handler()
	if _, err := st.CreateManualTorrent(t.Context(), store.ManualInput{
		TorrentInput: store.TorrentInput{Hash: "h1", Name: "Copper.Skies"}, Archive: &store.ArchiveInput{Path: "/shelf"}}); err != nil {
		t.Fatal(err)
	}
	// The id typed on the torrent makes it a film of the list.
	var pre filmlist.Preview
	if code := call(t, h, "GET", "/api/film-lists/scrob/preview", nil, &pre); code != 200 || len(pre.Excluded) != 1 || len(pre.Add) != 0 {
		t.Fatalf("%d %+v", code, pre)
	}
	if code := call(t, h, "PATCH", "/api/torrents/h1", map[string]any{"tmdbId": -3}, nil); code != 400 {
		t.Fatalf("negative id: %d", code)
	}
	if code := call(t, h, "PATCH", "/api/torrents/h1", map[string]any{"tmdbId": 900001}, nil); code != 200 {
		t.Fatalf("id: %d", code)
	}
	if code := call(t, h, "GET", "/api/film-lists/scrob/preview", nil, &pre); code != 200 || len(pre.Excluded) != 0 || len(pre.Add) != 1 || pre.Exists {
		t.Fatalf("%d %+v", code, pre)
	}
	if p.created+len(p.added) != 0 {
		t.Fatalf("the preview wrote: %+v", p)
	}

	if code := call(t, h, "POST", "/api/film-lists/scrob/sync", nil, &res); code != 200 || !res.Lists[0].Active || p.created != 1 {
		t.Fatalf("%d %+v %+v", code, res, p)
	}
	// Started before the seasons: they wait until asked for.
	l, err := st.GetFilmList(t.Context(), "scrob")
	if err != nil || !l.Seasons {
		t.Fatalf("%+v %v", l, err)
	}
	l.Seasons = false
	if err := st.ConfirmFilmList(t.Context(), l); err != nil {
		t.Fatal(err)
	}
	if code := call(t, h, "POST", "/api/film-lists/scrob/sync", nil, nil); code != 200 {
		t.Fatalf("update: %d", code)
	}
	if l, _ := st.GetFilmList(t.Context(), "scrob"); l.Seasons {
		t.Fatal("the seasons entered without asking")
	}
	if code := call(t, h, "POST", "/api/film-lists/scrob/sync", map[string]any{"seasons": true}, nil); code != 200 {
		t.Fatalf("seasons: %d", code)
	}
	if l, _ := st.GetFilmList(t.Context(), "scrob"); !l.Seasons {
		t.Fatal("the seasons are still out")
	}
	if code := call(t, h, "DELETE", "/api/film-lists/scrob", nil, &res); code != 200 || res.Lists[0].Active {
		t.Fatalf("%d %+v", code, res)
	}
}
