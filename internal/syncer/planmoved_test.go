package syncer

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/tehmaat/bookrr/internal/store"
)

// Once the plan moved to Wayfinderr a sync leaves it as it is: a film whose
// torrent is complete is not made downloaded (issue #109). Switched back on,
// the next sync moves it on.
func TestSyncPlanMoved(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	e, err := st.AddPlanEntry(ctx, store.PlanEntry{TmdbID: 900001, Title: "Le Vele di Corallo"})
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.CreateClient(ctx, store.Client{Name: "seedbox", URL: "http://192.0.2.10", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetPlanTorrent(ctx, e.ID, 0, store.PlanTorrentInput{Hash: "aaa", Name: "Video", Data: []byte("v")}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ApplySnapshot(ctx, c, []store.SnapshotTorrent{{Hash: "aaa", Name: "Video", Progress: 1, State: "uploading"}}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetPlanMoved(ctx, true); err != nil {
		t.Fatal(err)
	}
	s := New(st, "", 0)
	if downloaded, _, _, _, err := s.syncPlan(ctx); err != nil || downloaded != 0 {
		t.Fatalf("moved: %d %v", downloaded, err)
	}
	if got, _ := st.PlanEntry(ctx, e.ID); got.Status == store.PlanDownloaded {
		t.Fatalf("moved, yet downloaded: %+v", got)
	}

	if err := st.SetPlanMoved(ctx, false); err != nil {
		t.Fatal(err)
	}
	if downloaded, _, _, _, err := s.syncPlan(ctx); err != nil || downloaded != 1 {
		t.Fatalf("back on: %d %v", downloaded, err)
	}
}
