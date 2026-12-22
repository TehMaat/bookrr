package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/tehmaat/bookrr/internal/auth"
	"github.com/tehmaat/bookrr/internal/config"
	"github.com/tehmaat/bookrr/internal/store"
)

func init() { auth.Iterations = 1000 }

// client is a browser: it keeps the session cookie.
type client struct {
	t      *testing.T
	h      http.Handler
	cookie string
	ip     string
}

func (c *client) do(method, path string, body any, header ...string) *httptest.ResponseRecorder {
	c.t.Helper()
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	if c.cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: c.cookie})
	}
	if c.ip != "" {
		req.RemoteAddr = c.ip + ":5000"
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == sessionCookie {
			c.cookie = ck.Value
		}
	}
	return rec
}

func (c *client) info() authInfo {
	c.t.Helper()
	var info authInfo
	rec := c.do("GET", "/api/auth", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		c.t.Fatalf("auth: %v %s", err, rec.Body)
	}
	return info
}

func basic(user, password string) []string {
	r := httptest.NewRequest("GET", "/", nil)
	r.SetBasicAuth(user, password)
	return []string{"Authorization", r.Header.Get("Authorization")}
}

func TestLoginFromTheInterface(t *testing.T) {
	st, h := newServer(t)
	me := &client{t: t, h: h}

	// No login: open, as before.
	if code := me.do("GET", "/api/disks", nil).Code; code != 200 {
		t.Fatalf("open: %d", code)
	}
	if i := me.info(); i.Enabled || !i.LoggedIn {
		t.Fatalf("open info %+v", i)
	}
	if code := me.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "x"}).Code; code != 400 {
		t.Fatalf("login with no user: %d", code)
	}

	// Set: this browser stays in.
	if code := me.do("PUT", "/api/auth/user", map[string]string{"username": "admin", "password": "short"}).Code; code != 400 {
		t.Fatalf("short password: %d", code)
	}
	if code := me.do("PUT", "/api/auth/user", map[string]string{"username": "admin", "password": "first-password"}).Code; code != 200 || me.cookie == "" {
		t.Fatalf("set: %d %q", code, me.cookie)
	}
	if u, _ := st.GetUser(t.Context()); u == nil || u.Username != "admin" || strings.Contains(u.PasswordHash, "first-password") || !auth.Verify("first-password", u.PasswordHash) {
		t.Fatalf("stored %+v", u)
	}
	if code := me.do("GET", "/api/disks", nil).Code; code != 200 {
		t.Fatalf("with the session: %d", code)
	}
	if i := me.info(); !i.Enabled || !i.LoggedIn || i.Username != "admin" || i.Source != "app" || !i.Session {
		t.Fatalf("info %+v", i)
	}

	// Another browser: only the public paths, until it logs in.
	other := &client{t: t, h: h, ip: "192.0.2.50"}
	if code := other.do("GET", "/api/disks", nil).Code; code != 401 {
		t.Fatalf("no session: %d", code)
	}
	if rec := other.do("GET", "/api/disks", nil); rec.Header().Get("WWW-Authenticate") != "" {
		t.Fatal("the browser would ask for the password itself")
	}
	for _, p := range []string{"/api/health", "/"} {
		if code := other.do("GET", p, nil).Code; code == 401 {
			t.Fatalf("%s: 401", p)
		}
	}
	if i := other.info(); !i.Enabled || i.LoggedIn || i.Username != "" {
		t.Fatalf("other info %+v", i)
	}
	if code := other.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "wrong-password"}).Code; code != 401 {
		t.Fatalf("wrong login: %d", code)
	}
	if code := other.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "first-password"}).Code; code != 200 {
		t.Fatalf("login: %d", code)
	}
	if code := other.do("GET", "/api/disks", nil).Code; code != 200 {
		t.Fatalf("after login: %d", code)
	}

	// Scripts: HTTP Basic.
	script := &client{t: t, h: h, ip: "192.0.2.60"}
	if code := script.do("GET", "/api/disks", nil, basic("admin", "first-password")...).Code; code != 200 {
		t.Fatalf("basic: %d", code)
	}
	if code := script.do("GET", "/api/disks", nil, basic("admin", "nope-nope")...).Code; code != 401 {
		t.Fatalf("wrong basic: %d", code)
	}

	// A new password needs the current one, and closes the other sessions.
	change := map[string]string{"username": "admin", "password": "second-password"}
	if code := me.do("PUT", "/api/auth/user", change).Code; code != 403 {
		t.Fatalf("change without the current password: %d", code)
	}
	change["currentPassword"] = "first-password"
	if code := me.do("PUT", "/api/auth/user", change).Code; code != 200 {
		t.Fatalf("change: %d", code)
	}
	if code := me.do("GET", "/api/disks", nil).Code; code != 200 {
		t.Fatalf("this browser after the change: %d", code)
	}
	if code := other.do("GET", "/api/disks", nil).Code; code != 401 {
		t.Fatalf("other browser after the change: %d", code)
	}

	// Changed outside the interface (bookrr user set): the sessions stop.
	hash, _ := auth.Hash("third-password")
	st.SetUser(t.Context(), "admin", hash)
	if code := me.do("GET", "/api/disks", nil).Code; code != 401 {
		t.Fatalf("after bookrr user set: %d", code)
	}
	me.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "third-password"})

	// Log out.
	if code := me.do("POST", "/api/auth/logout", nil).Code; code != 204 {
		t.Fatalf("logout: %d", code)
	}
	if code := me.do("GET", "/api/disks", nil).Code; code != 401 {
		t.Fatalf("after logout: %d", code)
	}

	// Removed: open again.
	me.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "third-password"})
	if code := me.do("DELETE", "/api/auth/user", map[string]string{"currentPassword": "wrong-password"}).Code; code != 403 {
		t.Fatalf("remove with a wrong password: %d", code)
	}
	if code := me.do("DELETE", "/api/auth/user", map[string]string{"currentPassword": "third-password"}).Code; code != 204 {
		t.Fatalf("remove: %d", code)
	}
	if code := other.do("GET", "/api/disks", nil).Code; code != 200 {
		t.Fatalf("open again: %d", code)
	}
}

// Too many wrong passwords from one address make it wait.
func TestLoginGuesses(t *testing.T) {
	_, h := newServer(t)
	me := &client{t: t, h: h}
	me.do("PUT", "/api/auth/user", map[string]string{"username": "admin", "password": "right-password"})
	guesser := &client{t: t, h: h, ip: "203.0.113.9"}
	for i := 0; i < auth.FreeFails; i++ {
		if code := guesser.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "guess"}).Code; code != 401 {
			t.Fatalf("guess %d: %d", i+1, code)
		}
	}
	guesser.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "guess"})
	// Even the right password waits now, also with HTTP Basic.
	if rec := guesser.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "right-password"}); rec.Code != 429 || !strings.Contains(rec.Body.String(), "try again in") {
		t.Fatalf("after the guesses: %d %s", rec.Code, rec.Body)
	}
	if code := guesser.do("GET", "/api/disks", nil, basic("admin", "right-password")...).Code; code != 429 {
		t.Fatalf("basic after the guesses: %d", code)
	}
	// Another address is not affected.
	if code := (&client{t: t, h: h, ip: "198.51.100.3"}).do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "right-password"}).Code; code != 200 {
		t.Fatalf("another address: %d", code)
	}
}

// The login of the environment wins, and can't be changed from the interface.
func TestLoginFromTheEnvironment(t *testing.T) {
	hash, _ := auth.Hash("hashed-password")
	for name, cfg := range map[string]config.Config{
		"password": {AuthUser: "env", AuthPassword: "plain-password"},
		"hash":     {AuthUser: "env", AuthPasswordHash: hash},
	} {
		t.Run(name, func(t *testing.T) {
			st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { st.Close() })
			saved, _ := auth.Hash("saved-password")
			st.SetUser(t.Context(), "saved", saved)
			h := New(cfg, st, nil, nil, nil, nil, fstest.MapFS{}, "test").Handler()
			password := map[string]string{"password": "plain-password", "hash": "hashed-password"}[name]
			me := &client{t: t, h: h}
			if code := me.do("POST", "/api/auth/login", map[string]string{"username": "saved", "password": "saved-password"}).Code; code != 401 {
				t.Fatalf("the saved user: %d", code)
			}
			if code := me.do("POST", "/api/auth/login", map[string]string{"username": "env", "password": password}).Code; code != 200 {
				t.Fatalf("login: %d", code)
			}
			if i := me.info(); i.Source != "env" || i.Username != "env" {
				t.Fatalf("info %+v", i)
			}
			if code := me.do("GET", "/api/disks", nil).Code; code != 200 {
				t.Fatalf("session: %d", code)
			}
			if code := me.do("PUT", "/api/auth/user", map[string]string{"username": "x", "password": "another-password", "currentPassword": password}).Code; code != 409 {
				t.Fatalf("change: %d", code)
			}
			if code := me.do("DELETE", "/api/auth/user", map[string]string{"currentPassword": password}).Code; code != 409 {
				t.Fatalf("remove: %d", code)
			}
			if code := (&client{t: t, h: h}).do("GET", "/api/disks", nil, basic("env", password)...).Code; code != 200 {
				t.Fatalf("basic: %d", code)
			}
		})
	}
}
