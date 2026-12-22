package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/tehmaat/bookrr/internal/store"
)

// other is a server that must never be called: it counts the requests.
func other(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

type testResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

// A saved API key goes only to its address: another address needs it typed again.
func TestConfigKeyOnlyToItsAddress(t *testing.T) {
	srv, calls := other(t)
	st, h := newServer(t)
	if err := st.SaveConfigValues(t.Context(), map[string]string{
		"BOOKRR_UNIT3D_URL": "https://tracker.example.org", "BOOKRR_UNIT3D_API_KEY": "saved",
		"BOOKRR_RADARR_URL": "http://radarr.example.org:7878", "BOOKRR_RADARR_API_KEY": "saved",
	}); err != nil {
		t.Fatal(err)
	}
	for _, service := range []string{"unit3d", "radarr"} {
		key := map[string]string{"unit3d": "BOOKRR_UNIT3D", "radarr": "BOOKRR_RADARR"}[service]
		var res testResult
		body := map[string]any{"service": service, "values": map[string]any{key + "_URL": srv.URL}}
		if code := call(t, h, "POST", "/api/config/test", body, &res); code != 200 || res.OK || res.Error != errRetypeKey.Error() {
			t.Fatalf("%s: %d %+v", service, code, res)
		}
		// Saving is refused too, and nothing changes.
		if code := call(t, h, "PUT", "/api/config", map[string]any{"values": map[string]any{key + "_URL": srv.URL, key + "_API_KEY": nil}}, nil); code != http.StatusBadRequest {
			t.Fatalf("%s save: %d", service, code)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("the other server was called %d times", calls.Load())
	}
	if stored, _ := st.ConfigValues(t.Context()); stored["BOOKRR_UNIT3D_URL"] != "https://tracker.example.org" {
		t.Fatalf("stored %v", stored)
	}

	// With the key typed again the address can change.
	var res testResult
	body := map[string]any{"service": "radarr", "values": map[string]any{"BOOKRR_RADARR_URL": srv.URL, "BOOKRR_RADARR_API_KEY": "typed"}}
	if call(t, h, "POST", "/api/config/test", body, &res); res.Error == errRetypeKey.Error() || calls.Load() != 1 {
		t.Fatalf("typed key: %+v, %d calls", res, calls.Load())
	}
	if code := call(t, h, "PUT", "/api/config", map[string]any{"values": map[string]any{"BOOKRR_RADARR_URL": srv.URL, "BOOKRR_RADARR_API_KEY": "typed"}}, nil); code != 200 {
		t.Fatalf("save with the key: %d", code)
	}
}

// A key in the environment does not follow an address changed from the interface.
func TestConfigKeyInEnvironment(t *testing.T) {
	srv, calls := other(t)
	t.Setenv("BOOKRR_SONARR_API_KEY", "env")
	st, h := newServer(t)
	if err := st.SaveConfigValues(t.Context(), map[string]string{"BOOKRR_SONARR_URL": "http://sonarr.example.org:8989"}); err != nil {
		t.Fatal(err)
	}
	var res testResult
	body := map[string]any{"service": "sonarr", "values": map[string]any{"BOOKRR_SONARR_URL": srv.URL}}
	if call(t, h, "POST", "/api/config/test", body, &res); res.OK || res.Error != errKeyInEnv.Error() || calls.Load() != 0 {
		t.Fatalf("%+v, %d calls", res, calls.Load())
	}
}

// A client's saved password goes only to its address.
func TestClientPasswordOnlyToItsAddress(t *testing.T) {
	srv, calls := other(t)
	var passwords []string
	var mu sync.Mutex
	own := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/auth/login" {
			r.ParseForm()
			mu.Lock()
			passwords = append(passwords, r.Form.Get("password"))
			mu.Unlock()
		}
		fmt.Fprint(w, "Ok.")
	}))
	defer own.Close()
	st, h := newServer(t)
	c, err := st.CreateClient(t.Context(), store.Client{Name: "seedbox", URL: own.URL, Username: "admin", Password: "saved", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}

	var res testResult
	in := map[string]any{"id": c.ID, "name": "seedbox", "url": srv.URL, "username": "admin"}
	if call(t, h, "POST", "/api/clients/test", in, &res); res.OK || res.Error != errRetypePassword.Error() {
		t.Fatalf("test: %+v", res)
	}
	delete(in, "id")
	if code := call(t, h, "PUT", fmt.Sprintf("/api/clients/%d", c.ID), in, nil); code != http.StatusBadRequest {
		t.Fatalf("update: %d", code)
	}
	if calls.Load() != 0 {
		t.Fatalf("the other server was called %d times", calls.Load())
	}
	if got, _ := st.GetClient(t.Context(), c.ID); got.URL != own.URL {
		t.Fatalf("updated: %+v", got)
	}
	// Same address (slash at the end): the saved password is used.
	call(t, h, "POST", "/api/clients/test", map[string]any{"id": c.ID, "name": "seedbox", "url": own.URL + "/", "username": "admin"}, nil)
	// Another address with the password typed again.
	call(t, h, "POST", "/api/clients/test", map[string]any{"id": c.ID, "name": "seedbox", "url": srv.URL, "username": "admin", "password": "typed"}, nil)
	mu.Lock()
	defer mu.Unlock()
	if len(passwords) != 1 || passwords[0] != "saved" || calls.Load() != 1 {
		t.Fatalf("own server got %v, other %d calls", passwords, calls.Load())
	}
}

// A bucket's saved secret key goes only to its endpoint.
func TestBucketSecretOnlyToItsEndpoint(t *testing.T) {
	srv, calls := other(t)
	_, h := newServer(t)
	var d struct {
		ID int64 `json:"id"`
	}
	call(t, h, "POST", "/api/disks", map[string]any{"label": "Bucket", "s3": map[string]any{
		"endpoint": "https://s3.example.org", "bucket": "archivio", "accessKey": "AK", "secretKey": "SK",
	}}, &d)

	var res testResult
	if call(t, h, "POST", "/api/disks/test-s3", map[string]any{"id": d.ID, "endpoint": srv.URL, "bucket": "archivio", "accessKey": "AK"}, &res); res.OK || res.Error != errRetypeSecret.Error() {
		t.Fatalf("test: %+v", res)
	}
	var bad map[string]string
	upd := map[string]any{"label": "Bucket", "s3": map[string]any{"endpoint": srv.URL, "bucket": "archivio", "accessKey": "AK"}}
	if code := call(t, h, "PUT", fmt.Sprintf("/api/disks/%d", d.ID), upd, &bad); code != http.StatusBadRequest || bad["error"] != errRetypeSecret.Error() {
		t.Fatalf("update: %d %v", code, bad)
	}
	if calls.Load() != 0 {
		t.Fatalf("the other server was called %d times", calls.Load())
	}
	// Same endpoint, another bucket: the key is kept.
	upd["s3"] = map[string]any{"endpoint": "https://S3.example.org/", "bucket": "altro", "accessKey": "AK"}
	if code := call(t, h, "PUT", fmt.Sprintf("/api/disks/%d", d.ID), upd, nil); code != 200 {
		t.Fatalf("same endpoint: %d", code)
	}
}
