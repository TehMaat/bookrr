package api

import (
	"context"
	"net/http"
	"time"

	"github.com/tehmaat/bookrr/internal/filmlist"
)

// The lists of the archived films and seasons in other programs (issues #122 and #124).

func (s *Server) filmLists(w http.ResponseWriter, r *http.Request) {
	out := []filmlist.Status{}
	for _, k := range s.current().FilmLists {
		st, err := k.Status(r.Context())
		if err != nil {
			s.fail(w, err)
			return
		}
		out = append(out, st)
	}
	writeJSON(w, 200, map[string]any{"lists": out})
}

// filmList returns the list of the program of the request, or answers 404.
func (s *Server) filmList(w http.ResponseWriter, r *http.Request) *filmlist.Keeper {
	for _, k := range s.current().FilmLists {
		if k.Service() == r.PathValue("service") {
			return k
		}
	}
	writeError(w, http.StatusNotFound, "this program is not configured")
	return nil
}

// previewFilmList compares the archives with the list: nothing is changed.
func (s *Server) previewFilmList(w http.ResponseWriter, r *http.Request) {
	k := s.filmList(w, r)
	if k == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	p, err := k.Preview(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, 200, p)
}

// syncFilmList confirms the list, the first time, and starts a round. A list
// confirmed when it was of films alone gets the seasons too with
// {"seasons": true}.
func (s *Server) syncFilmList(w http.ResponseWriter, r *http.Request) {
	k := s.filmList(w, r)
	if k == nil {
		return
	}
	var in struct {
		Seasons bool `json:"seasons"`
	}
	if r.ContentLength != 0 && !decode(w, r, &in) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	if err := k.Confirm(ctx, in.Seasons); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	s.filmLists(w, r)
}

// stopFilmList sends nothing more: what was sent stays in the list.
func (s *Server) stopFilmList(w http.ResponseWriter, r *http.Request) {
	k := s.filmList(w, r)
	if k == nil {
		return
	}
	if err := k.Stop(r.Context()); err != nil {
		s.fail(w, err)
		return
	}
	s.filmLists(w, r)
}
