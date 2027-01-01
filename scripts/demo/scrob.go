package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// scrobFake keeps the lists of a Scrob in memory (issue #122).
type scrobFake struct {
	mu    sync.Mutex
	next  int64
	names map[int64]string
	items map[int64][]map[string]any
}

func newScrob() *scrobFake {
	return &scrobFake{next: 1, names: map[int64]string{1: "Watchlist"}, items: map[int64][]map[string]any{}}
}

func (f *scrobFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	answer := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	var in struct {
		Name   string `json:"name"`
		TmdbID int64  `json:"tmdb_id"`
		Type   string `json:"media_type"`
		Season *int   `json:"season_number"`
	}
	json.NewDecoder(r.Body).Decode(&in)
	// "", "7", "7/items", "7/items/12"
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/proxy/lists"), "/"), "/")
	list, _ := strconv.ParseInt(parts[0], 10, 64)
	switch {
	case parts[0] == "" && r.Method == http.MethodGet:
		lists := []any{}
		for id, name := range f.names {
			lists = append(lists, map[string]any{"id": id, "name": name, "is_watchlist": id == 1})
		}
		answer(200, map[string]any{"lists": lists})
	case parts[0] == "":
		f.next++
		f.names[f.next] = in.Name
		answer(201, map[string]any{"id": f.next, "name": in.Name})
	case f.names[list] == "":
		answer(404, map[string]any{"detail": "List not found"})
	case len(parts) == 1:
		items := f.items[list]
		if items == nil {
			items = []map[string]any{}
		}
		answer(200, map[string]any{"id": list, "name": f.names[list], "items": items})
	case len(parts) == 2:
		f.next++
		item := map[string]any{"id": f.next, "media": map[string]any{"tmdb_id": in.TmdbID, "type": in.Type, "season_number": in.Season, "title": "TMDB " + strconv.FormatInt(in.TmdbID, 10)}}
		f.items[list] = append(f.items[list], item)
		answer(201, item)
	default:
		id, _ := strconv.ParseInt(parts[2], 10, 64)
		kept := []map[string]any{}
		for _, i := range f.items[list] {
			if i["id"] != id {
				kept = append(kept, i)
			}
		}
		f.items[list] = kept
		answer(200, map[string]any{"message": "Item removed"})
	}
}
