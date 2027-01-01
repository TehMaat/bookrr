package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/tehmaat/bookrr/internal/config"
	"github.com/tehmaat/bookrr/internal/store"
)

func TestApply(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "bookrr.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	tracker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	defer tracker.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := New(ctx, st)

	cfg := config.Config{ReleaseTag: "PR", SyncInterval: time.Hour, S3ScanInterval: time.Hour, Unit3DReleasesInterval: time.Hour}
	a := r.Apply(cfg)
	if a.Syncer == nil || a.Buckets == nil || a.History != nil {
		t.Fatalf("first %+v", a)
	}

	// Only the reading of the clients changes.
	cfg.SyncInterval = 2 * time.Hour
	b := r.Apply(cfg)
	if b.Syncer == a.Syncer || b.Buckets != a.Buckets {
		t.Fatal("sync interval")
	}

	// A tracker: every part that reads it starts.
	cfg.Unit3DURL, cfg.Unit3DAPIKey = tracker.URL, "k"
	c := r.Apply(cfg)
	if c.Syncer != b.Syncer || c.Hashes == nil || c.History == nil {
		t.Fatalf("tracker %+v", c)
	}

	// Only how often the uploads are read: the history starts again.
	cfg.Unit3DReleasesInterval = 2 * time.Hour
	d := r.Apply(cfg)
	if d.History == c.History || d.Syncer != c.Syncer {
		t.Fatalf("releases interval %+v", d)
	}

	// No tracker: nothing reads it.
	cfg.Unit3DURL, cfg.Unit3DAPIKey = "", ""
	e := r.Apply(cfg)
	if e.Hashes != nil || e.History != nil || e.Syncer != d.Syncer {
		t.Fatalf("no tracker %+v", e)
	}
	if len(r.stops) != 2 {
		t.Fatalf("running %v", r.stops)
	}

	// Scrob: its list only, started again with a new name.
	cfg.ScrobURL, cfg.ScrobAPIKey, cfg.ArchivedList = tracker.URL, "k", "Archiviati"
	f := r.Apply(cfg)
	if len(f.FilmLists) != 1 || f.Syncer != e.Syncer {
		t.Fatalf("scrob %+v", f)
	}
	cfg.ArchivedList = "Shelf"
	if g := r.Apply(cfg); len(g.FilmLists) != 1 || g.FilmLists[0] == f.FilmLists[0] {
		t.Fatalf("list name %+v", g)
	}
	// Yamtrack next to it: Scrob's list goes on, whatever changes in Yamtrack.
	g := r.Apply(cfg)
	cfg.YamtrackURL, cfg.YamtrackAPIKey = tracker.URL, "k"
	h := r.Apply(cfg)
	if len(h.FilmLists) != 2 || h.FilmLists[0] != g.FilmLists[0] || h.FilmLists[1].Service() != "yamtrack" {
		t.Fatalf("yamtrack %+v", h)
	}
	cfg.YamtrackPlanning = true
	if i := r.Apply(cfg); len(i.FilmLists) != 2 || i.FilmLists[0] != h.FilmLists[0] || i.FilmLists[1] == h.FilmLists[1] {
		t.Fatalf("planning %+v", i)
	}
	cfg.YamtrackURL, cfg.YamtrackAPIKey = "", ""
	if i := r.Apply(cfg); len(i.FilmLists) != 1 || i.FilmLists[0] != h.FilmLists[0] {
		t.Fatalf("no yamtrack %+v", i)
	}
	cfg.ScrobURL, cfg.ScrobAPIKey = "", ""
	if g := r.Apply(cfg); len(g.FilmLists) != 0 || len(r.stops) != 2 {
		t.Fatalf("no scrob %+v, running %v", g, r.stops)
	}
}
