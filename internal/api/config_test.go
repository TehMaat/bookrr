package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/tehmaat/bookrr/internal/config"
	"github.com/tehmaat/bookrr/internal/store"
)

func TestConfig(t *testing.T) {
	t.Setenv("BOOKRR_RELEASE_TAG", "Mine")
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := New(config.Config{}, st, nil, nil, nil, nil, fstest.MapFS{}, "test")
	var applied []config.Config
	srv.Reconfigure = func(cfg config.Config) Services {
		applied = append(applied, cfg)
		return Services{Config: cfg}
	}
	h := srv.Handler()
	type option struct {
		Key    string `json:"key"`
		Value  string `json:"value"`
		Set    bool   `json:"set"`
		Locked bool   `json:"locked"`
	}
	var out struct{ Options []option }
	get := func(key string) option {
		for _, o := range out.Options {
			if o.Key == key {
				return o
			}
		}
		t.Fatalf("no %s in %+v", key, out.Options)
		return option{}
	}

	save := map[string]any{"values": map[string]any{
		"BOOKRR_UNIT3D_URL": "https://tracker.example", "BOOKRR_UNIT3D_API_KEY": "secret", "BOOKRR_RELEASE_TAG": "Other",
	}}
	if code := call(t, h, "PUT", "/api/config", save, &out); code != 200 {
		t.Fatalf("status %d", code)
	}
	if o := get("BOOKRR_UNIT3D_API_KEY"); o.Value != "" || !o.Set {
		t.Fatalf("secret sent back: %+v", o)
	}
	if o := get("BOOKRR_RELEASE_TAG"); o.Value != "Mine" || !o.Locked {
		t.Fatalf("environment: %+v", o)
	}
	if len(applied) != 1 || applied[0].Unit3DAPIKey != "secret" || applied[0].ReleaseTag != "Mine" {
		t.Fatalf("applied %+v", applied)
	}
	if srv.current().Config.Unit3DURL != "https://tracker.example" {
		t.Fatal("services not replaced")
	}

	// A secret left out is kept; "" goes back to the default.
	if code := call(t, h, "PUT", "/api/config", map[string]any{"values": map[string]any{"BOOKRR_UNIT3D_API_KEY": nil, "BOOKRR_SYNC_INTERVAL": "10m"}}, &out); code != 200 {
		t.Fatalf("status %d", code)
	}
	if applied[1].Unit3DAPIKey != "secret" || get("BOOKRR_SYNC_INTERVAL").Value != "10m" {
		t.Fatalf("applied %+v", applied[1])
	}

	// Refused: invalid, and not an option of the UI. Nothing changes.
	for _, values := range []map[string]any{{"BOOKRR_UNIT3D_API_KEY": ""}, {"BOOKRR_AUTH_PASSWORD": "x"}} {
		if code := call(t, h, "PUT", "/api/config", map[string]any{"values": values}, nil); code != 400 {
			t.Fatalf("%v: status %d", values, code)
		}
	}
	if len(applied) != 2 {
		t.Fatalf("applied after refusals: %d", len(applied))
	}
	if stored, _ := st.ConfigValues(t.Context()); stored["BOOKRR_UNIT3D_API_KEY"] != "secret" {
		t.Fatalf("stored %v", stored)
	}
}

func TestTestConfig(t *testing.T) {
	radarr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/system/status" || r.Header.Get("X-Api-Key") != "good" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"version": "5.14.0"}`))
	}))
	defer radarr.Close()
	st, h := newServer(t)
	if err := st.SaveConfigValues(t.Context(), map[string]string{"BOOKRR_RADARR_URL": radarr.URL, "BOOKRR_RADARR_API_KEY": "good"}); err != nil {
		t.Fatal(err)
	}
	var res struct {
		OK      bool   `json:"ok"`
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	// The saved key, with its address (typed again, with a slash at the end).
	body := map[string]any{"service": "radarr", "values": map[string]any{"BOOKRR_RADARR_URL": radarr.URL + "/", "BOOKRR_RADARR_API_KEY": nil}}
	if code := call(t, h, "POST", "/api/config/test", body, &res); code != 200 || !res.OK || res.Message != "Connected to Radarr 5.14.0" {
		t.Fatalf("%d %+v", code, res)
	}
	body["values"] = map[string]any{"BOOKRR_RADARR_URL": radarr.URL, "BOOKRR_RADARR_API_KEY": "bad"}
	if code := call(t, h, "POST", "/api/config/test", body, &res); code != 200 || res.OK || res.Error == "" {
		t.Fatalf("%d %+v", code, res)
	}
	// Moved to Wayfinderr (issue #110): no longer an option.
	body = map[string]any{"service": "radarr", "values": map[string]any{"BOOKRR_PROWLARR_URL": "http://192.0.2.10:9696"}}
	if code := call(t, h, "POST", "/api/config/test", body, nil); code != 400 {
		t.Fatalf("removed option: %d", code)
	}
	for _, service := range []string{"tmdb", "mdblist", "prowlarr"} {
		if code := call(t, h, "POST", "/api/config/test", map[string]any{"service": service}, nil); code != 400 {
			t.Fatalf("%s: %d", service, code)
		}
	}
}

func TestTestScrob(t *testing.T) {
	scrob := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/proxy/lists" || r.Header.Get("X-Api-Key") != "changeme" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"lists": []}`))
	}))
	defer scrob.Close()
	st, h := newServer(t)
	if err := st.SaveConfigValues(t.Context(), map[string]string{"BOOKRR_SCROB_URL": scrob.URL, "BOOKRR_SCROB_API_KEY": "changeme"}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		values map[string]any
		ok     bool
	}{
		{"saved", nil, true},
		{"wrong key", map[string]any{"BOOKRR_SCROB_API_KEY": "wrong"}, false},
		// The saved key is never sent to another address.
		{"another address", map[string]any{"BOOKRR_SCROB_URL": "http://192.0.2.10:7330"}, false},
	} {
		var res struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		}
		if code := call(t, h, "POST", "/api/config/test", map[string]any{"service": "scrob", "values": c.values}, &res); code != 200 || res.OK != c.ok {
			t.Errorf("%s: %d %+v", c.name, code, res)
		}
		if c.name == "another address" && res.Error != errRetypeKey.Error() {
			t.Errorf("%s: %q", c.name, res.Error)
		}
	}
}

func TestTestYamtrack(t *testing.T) {
	yamtrack := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Header.Get("X-Api-Key") != "changeme":
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Path == "/api/v1/me/":
			w.Write([]byte(`{"username": "demo"}`))
		case r.URL.Path == "/api/v1/lists/":
			w.Write([]byte(`{"pagination": {"total": 0}, "results": []}`))
		}
	}))
	defer yamtrack.Close()
	st, h := newServer(t)
	if err := st.SaveConfigValues(t.Context(), map[string]string{"BOOKRR_YAMTRACK_URL": yamtrack.URL, "BOOKRR_YAMTRACK_API_KEY": "changeme"}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		values map[string]any
		ok     bool
	}{
		{"saved", nil, true},
		{"wrong key", map[string]any{"BOOKRR_YAMTRACK_API_KEY": "wrong"}, false},
		{"another address", map[string]any{"BOOKRR_YAMTRACK_URL": "http://192.0.2.10:8000"}, false},
	} {
		var res struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		}
		if code := call(t, h, "POST", "/api/config/test", map[string]any{"service": "yamtrack", "values": c.values}, &res); code != 200 || res.OK != c.ok {
			t.Errorf("%s: %d %+v", c.name, code, res)
		}
		if c.name == "another address" && res.Error != errRetypeKey.Error() {
			t.Errorf("%s: %q", c.name, res.Error)
		}
	}
}
