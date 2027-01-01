package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// yamtrackFake keeps the films and the lists of a Yamtrack in memory (issue #122).
type yamtrackFake struct {
	mu      sync.Mutex
	tracked []string // TMDB ids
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
	films := func(ids []string) {
		all := []any{}
		for _, id := range ids {
			all = append(all, map[string]any{"item": map[string]any{"media_id": id, "source": "tmdb", "media_type": "movie", "title": "TMDB " + id}})
		}
		page(all)
	}
	var in struct {
		Name    string `json:"name"`
		MediaID string `json:"media_id"`
	}
	json.NewDecoder(r.Body).Decode(&in)
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1"), "/"), "/")
	// The list of "lists/1/items" and of "media/movie/tmdb/9061/lists/1".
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
			films(f.items[l])
		}
	case len(parts) == 2 && r.Method == http.MethodGet:
		films(f.tracked)
	case len(parts) == 2:
		f.tracked = append(f.tracked, in.MediaID)
		answer(201, map[string]any{})
	case len(parts) == 6:
		l := list(5)
		switch {
		case l < 0:
		case r.Method == http.MethodDelete:
			f.items[l] = slices.DeleteFunc(f.items[l], func(id string) bool { return id == parts[3] })
			w.WriteHeader(204)
		case !slices.Contains(f.tracked, parts[3]):
			answer(404, map[string]any{"detail": "Media not found."})
		default:
			f.items[l] = append(f.items[l], parts[3])
			answer(200, []any{})
		}
	default:
		answer(404, map[string]any{"detail": "Not Found"})
	}
}
