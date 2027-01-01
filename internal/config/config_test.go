package config

import (
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tehmaat/bookrr/internal/auth"
)

func TestResolve(t *testing.T) {
	t.Setenv("BOOKRR_SYNC_INTERVAL", "2m")
	stored := map[string]string{
		"BOOKRR_SYNC_INTERVAL":    "10m", // the environment wins
		"BOOKRR_UNIT3D_URL":       "https://tracker.example/",
		"BOOKRR_UNIT3D_API_KEY":   "key",
		"BOOKRR_PROWLARR_RECHECK": "bad",   // removed (issue #110): ignored
		"BOOKRR_AUTH_USER":        "admin", // not an option: ignored
	}
	c, err := Resolve(stored)
	if err != nil {
		t.Fatal(err)
	}
	if c.SyncInterval != 2*time.Minute || c.Unit3DURL != "https://tracker.example" || c.Unit3DAPIKey != "key" ||
		c.AuthUser != "" || c.ReleaseTag != "Personal Release" {
		t.Fatalf("got %+v", c)
	}
	if !Locked("BOOKRR_SYNC_INTERVAL") || Locked("BOOKRR_UNIT3D_URL") {
		t.Fatal("locked")
	}
	// The same checks as for the environment.
	if _, err := Resolve(map[string]string{"BOOKRR_UNIT3D_URL": "https://tracker.example"}); err == nil {
		t.Fatal("URL without key accepted")
	}
	if IsOption("BOOKRR_TMDB_API_KEY") || IsOption("BOOKRR_MISSING_CHECK_AT") {
		t.Fatal("a removed variable is still an option")
	}
}

func TestResolveScrob(t *testing.T) {
	c, err := Resolve(map[string]string{"BOOKRR_SCROB_URL": "http://scrob.example.org:7330/", "BOOKRR_SCROB_API_KEY": "changeme"})
	if err != nil || c.ScrobURL != "http://scrob.example.org:7330" || c.ScrobAPIKey != "changeme" || c.ArchivedList != "Archiviati" {
		t.Fatalf("got %+v %v", c, err)
	}
	for _, v := range []map[string]string{
		{"BOOKRR_SCROB_URL": "http://scrob.example.org"},
		{"BOOKRR_SCROB_URL": "scrob.example.org", "BOOKRR_SCROB_API_KEY": "changeme"},
		{"BOOKRR_ARCHIVED_LIST": strings.Repeat("a", 101)},
		{"BOOKRR_ARCHIVED_LIST": " "},
	} {
		if _, err := Resolve(v); err == nil {
			t.Errorf("%v accepted", v)
		}
	}
}

func TestResolveYamtrack(t *testing.T) {
	values := map[string]string{"BOOKRR_YAMTRACK_URL": "http://yamtrack.example.org:8000/", "BOOKRR_YAMTRACK_API_KEY": "changeme"}
	c, err := Resolve(values)
	if err != nil || c.YamtrackURL != "http://yamtrack.example.org:8000" || c.YamtrackAPIKey != "changeme" || c.YamtrackPlanning {
		t.Fatalf("got %+v %v", c, err)
	}
	values["BOOKRR_YAMTRACK_PLANNING"] = "True"
	if c, err = Resolve(values); err != nil || !c.YamtrackPlanning {
		t.Fatalf("got %+v %v", c, err)
	}
	for _, v := range []map[string]string{
		{"BOOKRR_YAMTRACK_API_KEY": "changeme"},
		{"BOOKRR_YAMTRACK_PLANNING": "maybe"},
	} {
		if _, err := Resolve(v); err == nil {
			t.Errorf("%v accepted", v)
		}
	}
}

func TestRemovedInEnv(t *testing.T) {
	t.Setenv("BOOKRR_PROWLARR_URL", "http://192.0.2.10:9696")
	t.Setenv("BOOKRR_MISSING_CHECK_AT", "25:00")
	if _, err := Resolve(nil); err != nil {
		t.Fatalf("a removed variable stops bookrr: %v", err)
	}
	got := RemovedInEnv()
	if len(got) != 2 || got[0] != "BOOKRR_MISSING_CHECK_AT" || got[1] != "BOOKRR_PROWLARR_URL" {
		t.Fatalf("got %v", got)
	}
}

func TestResolveLogs(t *testing.T) {
	c, err := Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.LogRetentionDays != 30 || c.LogMaxSize != 50<<20 || c.LogLevel != slog.LevelInfo || c.LogDir() != filepath.Join("/data", "logs") {
		t.Fatalf("defaults %+v", c)
	}
	c, err = Resolve(map[string]string{"BOOKRR_LOG_RETENTION": "0", "BOOKRR_LOG_MAX_SIZE": "1.5 GB", "BOOKRR_LOG_LEVEL": "DEBUG"})
	if err != nil {
		t.Fatal(err)
	}
	if c.LogRetentionDays != 0 || c.LogMaxSize != 3<<29 || c.LogLevel != slog.LevelDebug {
		t.Fatalf("got %+v", c)
	}
	// At least a day, at least 1MB.
	c, err = Resolve(map[string]string{"BOOKRR_LOG_RETENTION": "36h", "BOOKRR_LOG_MAX_SIZE": "10k"})
	if err != nil || c.LogRetentionDays != 2 || c.LogMaxSize != 1<<20 {
		t.Fatalf("got %+v %v", c, err)
	}
	if c, err = Resolve(map[string]string{"BOOKRR_LOG_MAX_SIZE": "0"}); err != nil || c.LogMaxSize != 0 {
		t.Fatalf("no limit: %+v %v", c, err)
	}
	for k, v := range map[string]string{"BOOKRR_LOG_RETENTION": "-1d", "BOOKRR_LOG_MAX_SIZE": "tanti", "BOOKRR_LOG_LEVEL": "loud"} {
		if _, err := Resolve(map[string]string{k: v}); err == nil {
			t.Errorf("%s=%s accepted", k, v)
		}
	}
}

func TestAuthFromEnvironment(t *testing.T) {
	auth.Iterations = 1000
	hash, _ := auth.Hash("hashed-password")
	for _, c := range []struct {
		user, password, hash string
		ok                   bool
	}{
		{"", "", "", true},
		{"admin", "plain-password", "", true},
		{"admin", "", hash, true},
		{"admin", "", "", false},
		{"", "plain-password", "", false},
		{"", "", hash, false},
		{"admin", "plain-password", hash, false},
		{"admin", "", "not-a-hash", false},
		{"ad:min", "plain-password", "", false},
	} {
		t.Setenv("BOOKRR_AUTH_USER", c.user)
		t.Setenv("BOOKRR_AUTH_PASSWORD", c.password)
		t.Setenv("BOOKRR_AUTH_PASSWORD_HASH", c.hash)
		cfg, err := Load()
		if (err == nil) != c.ok {
			t.Errorf("%+v: %v", c, err)
		}
		if err == nil && cfg.AuthPasswordHash != c.hash {
			t.Errorf("%+v: hash %q", c, cfg.AuthPasswordHash)
		}
	}
}
