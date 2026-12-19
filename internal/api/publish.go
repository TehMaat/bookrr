package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// errPlanMoved is the answer to a change of the plan or of the missing films
// once they moved to Wayfinderr (issue #109).
const errPlanMoved = "the plan and the missing films moved to Wayfinderr: switch off \"Plan moved\" in the settings to change them here"

// planPath says whether a request is about the plan or the missing films.
func planPath(p string) bool {
	return p == "/api/plan" || strings.HasPrefix(p, "/api/plan/") || strings.HasPrefix(p, "/api/missing/")
}

// planMovedGuard refuses the changes to the plan and to the missing films
// once they moved to Wayfinderr: the pages stay readable, nothing changes.
func (s *Server) planMovedGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && planPath(r.URL.Path) {
			moved, err := s.store.PlanMoved(r.Context())
			if err != nil {
				s.fail(w, err)
				return
			}
			if moved {
				writeError(w, http.StatusConflict, errPlanMoved)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// exportPublish downloads the plan and the missing films as JSON, for
// Wayfinderr to import (issue #109).
func (s *Server) exportPublish(w http.ResponseWriter, r *http.Request) {
	out, err := s.store.ExportPublish(r.Context(), s.version)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Disposition",
		fmt.Sprintf(`attachment; filename="bookrr-plan-%s.json"`, time.Now().UTC().Format("20060102")))
	writeJSON(w, 200, out)
}

// setPlanMoved switches the plan and the missing films off (moved to
// Wayfinderr) or back on: {"moved": true}.
func (s *Server) setPlanMoved(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Moved *bool `json:"moved"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Moved == nil {
		writeError(w, http.StatusBadRequest, "send {\"moved\": true} or {\"moved\": false}")
		return
	}
	if err := s.store.SetPlanMoved(r.Context(), *in.Moved); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"moved": *in.Moved})
}
