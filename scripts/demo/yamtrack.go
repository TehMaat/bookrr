package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// yamtrackFake keeps the films, the seasons and the lists of a Yamtrack in
// memory (issues #122 and #124).
type yamtrackFake struct {
	mu      sync.Mutex
	tracked []string // TMDB ids: "9031" a film, "8001/2" a season
	names   []string // of the lists: the id is the place, from 1
	items   [][]string
}

func newYamtrack(tracked ...string) *yamtrackFake { return &yamtrackFake{tracked: tracked} }

func (f *yamtrackFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	answer := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	page := func(all []any) {
		answer(200, map[string]any{"pagination": map[string]any{"total": len(all)}, "results": all})
	}
	titles := func(ids []string, kinds ...string) {
		all := []any{}
		for _, t := range ids {
			id, season, ok := strings.Cut(t, "/")
			item := map[string]any{"media_id": id, "source": "tmdb", "media_type": "movie", "title": "TMDB " + id}
			if ok {
				item["media_type"] = "season"
				item["season_number"], _ = strconv.Atoi(season)
			}
			if slices.Contains(kinds, item["media_type"].(string)) {
				all = append(all, map[string]any{"item": item})
			}
		}
		page(all)
	}
	var in struct {
		Name    string `json:"name"`
		MediaID string `json:"media_id"`
		Season  *int   `json:"season_number"`
	}
	json.NewDecoder(r.Body).Decode(&in)
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1"), "/"), "/")
	// The list of "lists/1/items", "media/movie/tmdb/9061/lists/1" and
	// "media/tv/tmdb/8001/2/lists/1".
	list := func(i int) int {
		n, _ := strconv.Atoi(parts[i])
		if n < 1 || n > len(f.names) {
			answer(404, map[string]any{"detail": "List not found."})
			return -1
		}
		return n - 1
	}
	switch {
	case parts[0] == "me":
		answer(200, map[string]any{"username": "demo"})
	case parts[0] == "lists" && len(parts) == 1 && r.Method == http.MethodGet:
		all := []any{}
		for i, n := range f.names {
			all = append(all, map[string]any{"id": i + 1, "name": n, "owner": map[string]any{"username": "demo"}})
		}
		page(all)
	case parts[0] == "lists" && len(parts) == 1:
		f.names, f.items = append(f.names, in.Name), append(f.items, nil)
		answer(201, map[string]any{"id": len(f.names), "name": in.Name})
	case parts[0] == "lists" && len(parts) == 3:
		if l := list(1); l >= 0 {
			titles(f.items[l], "movie", "season")
		}
	case len(parts) == 2 && r.Method == http.MethodGet:
		titles(f.tracked, parts[1])
	case len(parts) == 2:
		if in.Season != nil {
			in.MediaID += "/" + strconv.Itoa(*in.Season)
		}
		f.tracked = append(f.tracked, in.MediaID)
		answer(201, map[string]any{})
	case len(parts) == 6, len(parts) == 7:
		l := list(len(parts) - 1)
		title := strings.Join(parts[3:len(parts)-2], "/")
		switch {
		case l < 0:
		case r.Method == http.MethodDelete:
			f.items[l] = slices.DeleteFunc(f.items[l], func(id string) bool { return id == title })
			w.WriteHeader(204)
		case !slices.Contains(f.tracked, title):
			answer(404, map[string]any{"detail": "Media not found."})
		default:
			f.items[l] = append(f.items[l], title)
			answer(200, []any{})
		}
	default:
		answer(404, map[string]any{"detail": "Not Found"})
	}
}
