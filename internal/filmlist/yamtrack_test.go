package filmlist

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/tehmaat/bookrr/internal/store"
)

type fakeMedia struct {
	source, kind, id string
	season           int // -1 for what is not a season
}

func film(id int64) fakeMedia { return fakeMedia{"tmdb", "movie", strconv.FormatInt(id, 10), -1} }

func season(id int64, n int) fakeMedia {
	return fakeMedia{"tmdb", "season", strconv.FormatInt(id, 10), n}
}

type fakeYamList struct {
	name, owner string
	items       []fakeMedia
}

// fakeYamtrack answers as the code of Yamtrack 0.27 does.
type fakeYamtrack struct {
	*httptest.Server
	mu    sync.Mutex
	lists []*fakeYamList // the id is the place, from 1
	// Media it knows, and the state of those the user tracks.
	known   map[fakeMedia]bool
	tracked map[fakeMedia]int
	// Films its provider does not have.
	missing map[int64]bool
	writes  []string
	off     bool
}

func newYamtrack(t *testing.T) *fakeYamtrack {
	f := &fakeYamtrack{known: map[fakeMedia]bool{}, tracked: map[fakeMedia]int{}, missing: map[int64]bool{}}
	f.Server = httptest.NewServer(f)
	t.Cleanup(f.Close)
	return f
}

func (f *fakeYamtrack) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	answer := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	no := func(code int, detail string) { answer(code, map[string]string{"detail": detail}) }
	path, ok := strings.CutPrefix(r.URL.Path, "/api/v1/")
	if !ok || f.off {
		no(404, "The API is disabled.")
		return
	}
	if r.Header.Get("X-Api-Key") != key {
		no(401, "Invalid token")
		return
	}
	page := func(all []any) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		if limit = min(limit, 200); limit == 0 {
			limit = 20
		}
		part := all[min(offset, len(all)):min(offset+limit, len(all))]
		answer(200, map[string]any{"pagination": map[string]any{"total": len(all), "limit": limit, "offset": offset}, "results": part})
	}
	media := func(m fakeMedia) any {
		item := map[string]any{"media_id": m.id, "source": m.source, "media_type": m.kind, "title": "Title " + m.id, "season_number": nil}
		if m.season >= 0 {
			item["season_number"] = m.season
		}
		return map[string]any{"item": item}
	}
	list := func(id string) *fakeYamList {
		if n, _ := strconv.Atoi(id); n > 0 && n <= len(f.lists) && f.lists[n-1] != nil {
			return f.lists[n-1]
		}
		no(404, "List not found.")
		return nil
	}
	if r.Method != http.MethodGet {
		f.writes = append(f.writes, r.Method+" "+path)
	}
	var body struct {
		Name    string `json:"name"`
		Source  string `json:"source"`
		MediaID string `json:"media_id"`
		Status  *int   `json:"status"`
		Season  *int   `json:"season_number"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	parts := strings.Split(strings.Trim(path, "/"), "/")
	switch {
	case path == "me/":
		answer(200, map[string]any{"id": 1, "username": "demo"})
	case path == "lists/" && r.Method == http.MethodGet:
		all := []any{}
		for i, l := range f.lists {
			if l != nil {
				all = append(all, map[string]any{"id": i + 1, "name": l.name, "owner": map[string]any{"username": l.owner}})
			}
		}
		page(all)
	case path == "lists/" && r.Method == http.MethodPost:
		f.lists = append(f.lists, &fakeYamList{name: body.Name, owner: "demo"})
		answer(201, map[string]any{"id": len(f.lists), "name": body.Name})
	case len(parts) == 3 && parts[0] == "lists" && parts[2] == "items":
		if l := list(parts[1]); l != nil {
			all := []any{}
			for _, m := range l.items {
				all = append(all, media(m))
			}
			page(all)
		}
	case (path == "media/movie/" || path == "media/season/") && r.Method == http.MethodGet:
		all := []any{}
		for m := range f.tracked {
			if m.kind == parts[1] {
				all = append(all, media(m))
			}
		}
		page(all)
	case (path == "media/movie/" || path == "media/season/") && r.Method == http.MethodPost:
		m := fakeMedia{body.Source, parts[1], body.MediaID, -1}
		if body.Season != nil {
			m.season = *body.Season
		}
		id, _ := strconv.ParseInt(body.MediaID, 10, 64)
		if _, ok := f.tracked[m]; ok {
			no(409, "Conflict. Title is already tracked.")
		} else if f.missing[id] {
			no(404, "TMDB does not have it")
		} else {
			f.known[m], f.tracked[m] = true, *body.Status
			answer(201, media(m))
		}
	case parts[0] == "media" && len(parts) >= 6 && parts[len(parts)-2] == "lists":
		// media/movie/tmdb/1/lists/2, or media/tv/tmdb/1/3/lists/2 for a season
		m := fakeMedia{parts[2], parts[1], parts[3], -1}
		if len(parts) == 7 && parts[1] == "tv" {
			m.kind = "season"
			m.season, _ = strconv.Atoi(parts[4])
		}
		l := list(parts[len(parts)-1])
		switch {
		case l == nil:
		case r.Method == http.MethodPut && !f.known[m]:
			no(404, "Media not found.")
		case r.Method == http.MethodPut && slices.Contains(l.items, m):
			no(409, "Media already in the list.")
		case r.Method == http.MethodPut:
			l.items = append(l.items, m)
			answer(200, []any{})
		case !slices.Contains(l.items, m):
			no(404, "Media not found in the list.")
		default:
			l.items = slices.DeleteFunc(l.items, func(i fakeMedia) bool { return i == m })
			w.WriteHeader(204)
		}
	default:
		no(405, "Method not allowed.")
	}
}

// has checks the films of a list, and that nothing else is in it.
func (f *fakeYamtrack) has(t *testing.T, what string, list int, want ...fakeMedia) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writes = nil
	got := slices.Clone(f.lists[list-1].items)
	by := func(a, b fakeMedia) int {
		return strings.Compare(fmt.Sprint(a.id, a.kind, a.season), fmt.Sprint(b.id, b.kind, b.season))
	}
	slices.SortFunc(got, by)
	slices.SortFunc(want, by)
	if !slices.Equal(got, want) {
		t.Fatalf("%s: %v, want %v", what, got, want)
	}
}

func yamKeeper(s *store.Store, f *fakeYamtrack, planning bool) *Keeper {
	return New(s, NewYamtrack(f.URL, key, planning), Options{Service: "yamtrack", Label: "Yamtrack", Address: f.URL, Name: "Archiviati"})
}

const completed = 3

func TestYamtrack(t *testing.T) {
	ctx := t.Context()
	s, f := newStore(t), newYamtrack(t)
	// A list with the same name shared by someone else, a film watched and
	// one Yamtrack knows from another user.
	f.lists = []*fakeYamList{{name: "Archiviati", owner: "other"}}
	f.known[film(900001)], f.tracked[film(900001)] = true, completed
	f.known[film(900002)] = true
	archive(t, s, "a", 900001)
	archive(t, s, "b", 900002)
	archive(t, s, "c", 900003)
	k := yamKeeper(s, f, false)

	p, err := k.Preview(ctx)
	if err != nil || p.Exists || p.Tracks || len(p.Add) != 1 || p.Add[0].TmdbID != 900001 || len(p.Untracked) != 2 {
		t.Fatalf("preview %+v %v", p, err)
	}
	round(t, k)
	if len(f.writes) != 0 {
		t.Fatalf("written before the confirmation: %v", f.writes)
	}

	// The film it does not know is skipped, and nothing is tracked.
	if err := k.Confirm(ctx, false); err != nil {
		t.Fatal(err)
	}
	round(t, k)
	f.has(t, "first round", 2, film(900001), film(900002))
	f.has(t, "the list of someone else", 1)
	st, err := k.Status(ctx)
	if err != nil || st.Titles != 2 || len(st.State.Refused) != 0 || len(st.State.Unknown) != 1 || st.State.Unknown[0].TmdbID != 900003 ||
		st.State.LastResult != "in the list: 2, 2 added, 1 skipped" {
		t.Fatalf("status %+v %v", st, err)
	}
	if len(f.tracked) != 1 {
		t.Fatalf("tracked %v", f.tracked)
	}

	// Put there by hand: a film and a series with the same number.
	series := fakeMedia{"tmdb", "tv", "900001", -1}
	f.mu.Lock()
	f.lists[1].items = append(f.lists[1].items, film(900010), series)
	f.mu.Unlock()
	unarchive(t, s, "a")
	round(t, k)
	f.has(t, "no longer archived", 2, film(900002), film(900010), series)

	// With planning the unknown film is tracked first; the state of the others stays.
	archive(t, s, "a", 900001)
	archive(t, s, "d", 900004)
	f.missing[900004] = true
	k = yamKeeper(s, f, true)
	if p, err = k.Preview(ctx); err != nil || !p.Tracks || len(p.Untracked) != 2 {
		t.Fatalf("preview %+v %v", p, err)
	}
	round(t, k)
	f.has(t, "planning", 2, film(900001), film(900002), film(900003), film(900010), series)
	if st, _ = k.Status(ctx); len(st.State.Refused) != 1 || st.State.Refused[0].TmdbID != 900004 || len(st.State.Unknown) != 0 {
		t.Fatalf("status %+v", st)
	}
	if len(f.tracked) != 2 || f.tracked[film(900001)] != completed || f.tracked[film(900003)] != 0 {
		t.Fatalf("tracked %v", f.tracked)
	}

	// The API turned off is not every film refused: an error, tried again.
	f.off = true
	if err := k.Sync(ctx); err == nil || !strings.Contains(err.Error(), "API_ENABLED") {
		t.Fatalf("API off: %v", err)
	}
	if st, _ = k.Status(ctx); !st.Active {
		t.Fatal("stopped")
	}
	f.off = false

	// The list deleted while a film is added: not a film refused either.
	y := NewYamtrack(f.URL, key, true)
	for _, err := range []error{y.Add(ctx, "9", store.Film(900001)), y.Remove(ctx, "9", Item{Title: store.Film(900001)})} {
		if code, _ := status(err); code != 404 {
			t.Fatalf("no list: %v", err)
		}
	}
	if err := y.Remove(ctx, "2", Item{Title: store.Film(900099)}); err != nil {
		t.Fatalf("already gone: %v", err)
	}
}

func TestYamtrackSeasons(t *testing.T) {
	ctx := t.Context()
	s, f := newStore(t), newYamtrack(t)
	f.known[season(900001, 1)], f.tracked[season(900001, 1)] = true, completed
	archive(t, s, "film", 900001) // the number of the series too
	archiveNamed(t, s, "pack", "Harbor.Lights.S01-S02", 900001)
	k := yamKeeper(s, f, false)
	p, err := k.Preview(ctx)
	if err != nil || len(p.Add) != 1 || p.Add[0].Season != 1 || len(p.Untracked) != 2 {
		t.Fatalf("preview %+v %v", p, err)
	}
	if err := k.Confirm(ctx, true); err != nil {
		t.Fatal(err)
	}
	round(t, k)
	f.has(t, "only the one it knows", 1, season(900001, 1))

	k = yamKeeper(s, f, true)
	round(t, k)
	f.has(t, "planning", 1, film(900001), season(900001, 1), season(900001, 2))
	if f.tracked[season(900001, 1)] != completed || len(f.tracked) != 3 || f.tracked[season(900001, 2)] != 0 {
		t.Fatalf("tracked %v", f.tracked)
	}
	unarchive(t, s, "pack")
	round(t, k)
	f.has(t, "no longer archived", 1, film(900001))
}

// Yamtrack gives its lists and their films in pages.
func TestYamtrackPages(t *testing.T) {
	f := newYamtrack(t)
	l := &fakeYamList{name: "Archiviati", owner: "demo"}
	for i := range int64(450) {
		l.items = append(l.items, film(900000+i))
		f.lists = append(f.lists, &fakeYamList{name: fmt.Sprint("List ", i), owner: "demo"})
	}
	f.lists = append(f.lists, l)
	y := NewYamtrack(f.URL+"/", key, false)
	lists, err := y.Lists(t.Context())
	if err != nil || len(lists) != 451 || lists[450].ID != "451" {
		t.Fatalf("%d lists, %v", len(lists), err)
	}
	items, err := y.Items(t.Context(), "451")
	if err != nil || len(items) != 450 || items[449].TmdbID != 900449 {
		t.Fatalf("%d items, %v", len(items), err)
	}
	if _, err := NewYamtrack(f.URL, "wrong", false).Lists(t.Context()); err == nil || !strings.Contains(err.Error(), "BOOKRR_YAMTRACK_API_KEY") {
		t.Errorf("wrong key: %v", err)
	}
}
