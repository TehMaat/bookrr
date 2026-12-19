package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Once the plan moved to Wayfinderr its changes are refused, its lists still
// read, and switching it back on lets them through again (issue #109).
func TestPlanMovedGuard(t *testing.T) {
	_, h := newServer(t)
	var moved map[string]bool
	if code := call(t, h, "PUT", "/api/settings/plan-moved", map[string]any{"moved": true}, &moved); code != 200 || !moved["moved"] {
		t.Fatalf("switch on: %d %v", code, moved)
	}
	for _, r := range []struct{ method, path string }{
		{"POST", "/api/plan"},
		{"PATCH", "/api/plan/1"},
		{"POST", "/api/plan/1/search"},
		{"POST", "/api/missing/check"},
		{"PUT", "/api/missing/banned-groups"},
	} {
		var e map[string]string
		if code := call(t, h, r.method, r.path, map[string]any{}, &e); code != http.StatusConflict || e["error"] != errPlanMoved {
			t.Errorf("%s %s: %d %v", r.method, r.path, code, e)
		}
	}
	if code := call(t, h, "GET", "/api/plan", nil, nil); code != 200 {
		t.Errorf("list of the plan: %d", code)
	}
	var st struct {
		PlanMoved bool `json:"planMoved"`
	}
	if code := call(t, h, "GET", "/api/settings", nil, &st); code != 200 || !st.PlanMoved {
		t.Errorf("settings: %d %+v", code, st)
	}
	// Other changes are not touched.
	if code := call(t, h, "PUT", "/api/settings", map[string]any{"archiveDays": 3}, nil); code != 200 {
		t.Errorf("settings saved: %d", code)
	}

	if code := call(t, h, "PUT", "/api/settings/plan-moved", map[string]any{"moved": false}, nil); code != 200 {
		t.Fatalf("switch off: %d", code)
	}
	if code := call(t, h, "PUT", "/api/missing/banned-groups", map[string]any{"groups": []string{}}, nil); code == http.StatusConflict {
		t.Errorf("still refused after switching it off")
	}
	if code := call(t, h, "PUT", "/api/settings/plan-moved", map[string]any{}, nil); code != http.StatusBadRequest {
		t.Errorf("without moved: %d", code)
	}
}

func TestExportPlan(t *testing.T) {
	_, h := newServer(t)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/export/plan", nil))
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Disposition"), "bookrr-plan-") ||
		!strings.Contains(rec.Body.String(), `"format":1`) {
		t.Fatalf("%d %s %s", rec.Code, rec.Header(), rec.Body.String())
	}
}
