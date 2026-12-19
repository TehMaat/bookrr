package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/tehmaat/bookrr/internal/store"
)

func TestReleasesWithoutTracker(t *testing.T) {
	_, h := newServer(t)
	var out struct {
		Enabled  bool  `json:"enabled"`
		Releases []any `json:"releases"`
	}
	if code := call(t, h, "GET", "/api/releases", nil, &out); code != http.StatusOK || out.Enabled || out.Releases == nil {
		t.Fatalf("code %d: %+v", code, out)
	}
	if code := call(t, h, "POST", "/api/releases/sync", nil, nil); code != http.StatusBadRequest {
		t.Fatalf("sync without tracker: %d", code)
	}
	if code := call(t, h, "POST", "/api/releases/add", map[string]any{"ids": []int{7}}, nil); code != http.StatusNotFound {
		t.Fatalf("add unknown release: %d", code)
	}
}

func TestSameSite(t *testing.T) {
	site := "https://tracker.example"
	for announce, want := range map[string]bool{
		"":                                    true,
		"https://tracker.example/announce/x":  true,
		"https://announce.tracker.example/xx": true,
		"udp://other.org:6969/announce":       false,
	} {
		if got := sameSite(announce, site); got != want {
			t.Errorf("%q: got %v", announce, got)
		}
	}
}

// GET /api/releases is read by Wayfinderr (issue #109): these fields are a
// contract, documented in docs/<lang>/api.md. Dropping or renaming one is a
// breaking change for Wayfinderr: it goes in "Upgrade notes".
func TestReleasesContract(t *testing.T) {
	st, h := newServer(t)
	if _, err := st.SaveTrackerReleases(context.Background(), []store.TrackerUpload{{
		ID: 41, Name: "Le Vele di Corallo 1994 2160p UHD BluRay REMUX-GRUPPO", Category: "Movie", Type: "Full Disc",
		Resolution: "2160p", TmdbID: 900001, ImdbID: 9000010, PersonalRelease: true, CreatedAt: "2026-01-02T03:04:05Z",
		DetailsLink: "https://tracker.example.org/torrents/41",
	}}); err != nil {
		t.Fatal(err)
	}
	var out map[string]json.RawMessage
	if code := call(t, h, "GET", "/api/releases", nil, &out); code != http.StatusOK {
		t.Fatalf("code %d", code)
	}
	for _, k := range []string{"enabled", "syncedAt", "releases"} {
		if _, ok := out[k]; !ok {
			t.Errorf("no %q in the answer", k)
		}
	}
	var releases []map[string]any
	if err := json.Unmarshal(out["releases"], &releases); err != nil || len(releases) != 1 {
		t.Fatalf("releases %s: %v", out["releases"], err)
	}
	for _, k := range []string{"id", "name", "category", "type", "resolution", "tmdbId", "imdbId", "tvdbId",
		"personalRelease", "createdAt", "detailsLink", "removedAt"} {
		if _, ok := releases[0][k]; !ok {
			t.Errorf("no %q in a release", k)
		}
	}
	if releases[0]["tmdbId"] != float64(900001) || releases[0]["removedAt"] != nil || releases[0]["personalRelease"] != true {
		t.Errorf("release %v", releases[0])
	}
}
