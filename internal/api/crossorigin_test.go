package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The browser requests from another site that change something are
// refused; the same site, scripts and the webhook pass.
func TestCrossOrigin(t *testing.T) {
	_, h := newServer(t)
	do := func(method, path string, header map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "http://192.0.2.10:8080"+path, strings.NewReader(`{"hash":"x"}`))
		for k, v := range header {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	cross := map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://attacker.example.org"}
	for _, c := range []struct {
		name, method, path string
		header             map[string]string
		refused            bool
	}{
		{"cross-site POST", "POST", "/api/adopters", cross, true},
		{"cross-site DELETE", "DELETE", "/api/clients/1", cross, true},
		{"other Origin, old browser", "POST", "/api/adopters", map[string]string{"Origin": "https://attacker.example.org"}, true},
		{"same site", "POST", "/api/adopters", map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "http://192.0.2.10:8080"}, false},
		{"same Origin, old browser", "POST", "/api/adopters", map[string]string{"Origin": "http://192.0.2.10:8080"}, false},
		{"script (curl)", "POST", "/api/adopters", nil, false},
		{"cross-site GET", "GET", "/api/health", cross, false},
		{"cross-site webhook", "POST", "/api/webhook/qbit", cross, false},
	} {
		rec := do(c.method, c.path, c.header)
		if (rec.Code == http.StatusForbidden) != c.refused {
			t.Errorf("%s: status %d %s", c.name, rec.Code, rec.Body)
		}
	}
	rec := do("GET", "/api/health", nil)
	for k, v := range map[string]string{"X-Frame-Options": "DENY", "Content-Security-Policy": "frame-ancestors 'none'", "X-Content-Type-Options": "nosniff"} {
		if got := rec.Header().Get(k); got != v {
			t.Errorf("%s: %q", k, got)
		}
	}
}
