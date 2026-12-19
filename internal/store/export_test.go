package store

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// Every row of every table of the plan and of the missing films comes out,
// the .torrent files in base64, with their options and the clients by name:
// no API key, no password (issue #109). Made-up data only.
func TestExportPublish(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	now := "2026-01-02T03:04:05Z"
	torrent := []byte("d4:infod4:name9:Film.mkvee")
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO clients (name, url, username, password, created_at, wayfinderr_url, wayfinderr_api_key) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			[]any{"Seedbox", "http://192.0.2.10:8080", "utente", "segreta", now, "http://192.0.2.20:3001", "chiave-wayfinderr"}},
		{`INSERT INTO release_plan (tmdb_id, title, status, version, created_at) VALUES (?, ?, ?, ?, ?)`,
			[]any{900001, "Le Vele di Corallo", "doing", "Extended", now}},
		{`INSERT INTO plan_torrents (plan_id, position, hash, name, created_at, data) VALUES (1, 1, ?, ?, ?, ?)`,
			[]any{"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "Le.Vele.di.Corallo.1994.2160p", now, torrent}},
		{`INSERT INTO plan_merges (plan_id, hashes, client_id, remote_id, status, updated_at) VALUES (1, ?, 1, ?, ?, ?)`,
			[]any{"aaaa,bbbb", "piano-1", "WAITING", now}},
		{`INSERT INTO gap_groups (kind, key, title, missing, data, checked_at) VALUES (?, ?, ?, ?, ?, ?)`,
			[]any{"saga", "collection:900", "Le Vele - La saga", 1, `{"rows":[]}`, now}},
		{`INSERT INTO gap_marks (kind, group_key, action, unit, created_at) VALUES (?, ?, ?, ?, ?)`,
			[]any{"saga", "collection:900", "ignore", 900002, now}},
		{`INSERT INTO gap_lists (source, path, title, created_at) VALUES (?, ?, ?, ?)`,
			[]any{"mdblist", "utente/vele", "Le Vele", now}},
		{`INSERT INTO best_resolutions (film, resolution, name, indexer, checked_at) VALUES (?, ?, ?, ?, ?)`,
			[]any{"tmdb:900001", "2160p", "Le.Vele.di.Corallo.1994.2160p", "Indexer di prova", now}},
		{`INSERT INTO settings (key, value) VALUES (?, ?), (?, ?), (?, ?), (?, ?)`,
			[]any{"gaps_saga_threshold", `{"resolution":"1080p"}`, "gaps_banned_groups", `["GRUPPO"]`, "plan_client_id", "1", "env:BOOKRR_TMDB_API_KEY", "chiave-tmdb"}},
	} {
		if _, err := s.db.ExecContext(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("%s: %v", q.sql, err)
		}
	}

	out, err := s.ExportPublish(ctx, "1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if out.Format != PublishExportFormat || out.Version != "1.2.3" || out.ExportedAt == "" {
		t.Fatalf("header %+v", out)
	}
	for _, table := range PublishTables {
		if len(out.Tables[table]) != 1 {
			t.Errorf("%s: %d rows, want 1", table, len(out.Tables[table]))
		}
	}
	if got := out.Tables["release_plan"][0]["version"]; got != "Extended" {
		t.Errorf("plan version %v", got)
	}
	if len(out.Settings) != 3 || out.Settings["gaps_banned_groups"] != `["GRUPPO"]` || out.Settings["plan_client_id"] != "1" {
		t.Errorf("settings %v", out.Settings)
	}
	if len(out.Clients) != 1 || out.Clients[0] != (ExportClient{ID: 1, Name: "Seedbox"}) {
		t.Errorf("clients %+v", out.Clients)
	}

	data, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"segreta", "chiave-wayfinderr", "chiave-tmdb", "192.0.2.10"} {
		if strings.Contains(string(data), secret) {
			t.Errorf("the export holds %q", secret)
		}
	}
	var back struct {
		Tables struct {
			PlanTorrents []struct {
				Data []byte `json:"data"`
			} `json:"plan_torrents"`
		} `json:"tables"`
	}
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if string(back.Tables.PlanTorrents[0].Data) != string(torrent) {
		t.Errorf("the .torrent file came back as %q", back.Tables.PlanTorrents[0].Data)
	}
}

// A new table of the plan or of the missing films must be exported too.
func TestExportPublishCoversTheTables(t *testing.T) {
	s := newStore(t)
	rows, err := s.db.Query(`SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	listed := map[string]bool{}
	for _, n := range PublishTables {
		listed[n] = true
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		if (strings.HasPrefix(name, "gap_") || strings.HasPrefix(name, "plan_") || strings.HasPrefix(name, "release_plan") ||
			strings.HasPrefix(name, "best_")) && !listed[name] {
			t.Errorf("table %s is not in PublishTables", name)
		}
	}
}

func TestPlanMoved(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	if moved, err := s.PlanMoved(ctx); err != nil || moved {
		t.Fatalf("new store: %v %v", moved, err)
	}
	if err := s.SetPlanMoved(ctx, true); err != nil {
		t.Fatal(err)
	}
	st, err := s.GetSettings(ctx)
	if moved, _ := s.PlanMoved(ctx); err != nil || !moved || !st.PlanMoved {
		t.Fatalf("after set: %v %+v %v", moved, st, err)
	}
	// Saving the other settings leaves it as it is.
	if _, err := s.SaveSettings(ctx, Settings{ArchiveMinSeeders: 1, ArchiveMinCompleted: 1}); err != nil {
		t.Fatal(err)
	}
	if moved, _ := s.PlanMoved(ctx); !moved {
		t.Fatal("SaveSettings switched it off")
	}
	if err := s.SetPlanMoved(ctx, false); err != nil {
		t.Fatal(err)
	}
	if moved, _ := s.PlanMoved(ctx); moved {
		t.Fatal("still moved")
	}
}
