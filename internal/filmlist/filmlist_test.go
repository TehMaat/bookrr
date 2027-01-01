package filmlist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tehmaat/bookrr/internal/store"
)

const key = "changeme"

type fakeItem struct {
	id     int64
	tmdb   int64
	kind   string
	season *int
}

// fakeScrob answers as the code of Scrob 2.43 does.
type fakeScrob struct {
	*httptest.Server
	mu     sync.Mutex
	next   int64
	lists  map[int64]string
	items  map[int64][]fakeItem
	writes []string
	// Films TMDB does not know, and status to answer to every request (0: none).
	unknown map[int64]bool
	down    int
	// Called on every film added, before answering.
	onAdd func()
}

func newScrob(t *testing.T) *fakeScrob {
	f := &fakeScrob{next: 1, lists: map[int64]string{1: "Watchlist"}, items: map[int64][]fakeItem{}, unknown: map[int64]bool{}}
	f.Server = httptest.NewServer(f)
	t.Cleanup(f.Close)
	return f
}

func (f *fakeScrob) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	answer := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	no := func(code int, detail string) { answer(code, map[string]string{"detail": detail}) }
	if r.Header.Get("X-Api-Key") != key {
		no(401, "Could not validate credentials")
		return
	}
	if f.down != 0 {
		no(f.down, "down")
		return
	}
	path, ok := strings.CutPrefix(r.URL.Path, "/api/proxy/lists")
	if !ok {
		no(404, "Not Found")
		return
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	id, _ := strconv.ParseInt(parts[0], 10, 64)
	if r.Method != http.MethodGet {
		f.writes = append(f.writes, r.Method+" "+path)
	}
	var body struct {
		Name      string `json:"name"`
		TmdbID    int64  `json:"tmdb_id"`
		MediaType string `json:"media_type"`
		Season    *int   `json:"season_number"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	if parts[0] != "" && f.lists[id] == "" {
		no(404, "List not found")
		return
	}
	switch {
	case path == "" && r.Method == http.MethodGet:
		out := []map[string]any{}
		for _, id := range slices.Sorted(maps.Keys(f.lists)) {
			out = append(out, map[string]any{"id": id, "name": f.lists[id], "is_watchlist": id == 1})
		}
		answer(200, map[string]any{"lists": out})
	case path == "" && r.Method == http.MethodPost:
		f.next++
		f.lists[f.next] = body.Name
		answer(201, map[string]any{"id": f.next, "name": body.Name})
	case len(parts) == 1 && r.Method == http.MethodGet:
		out := []map[string]any{}
		for _, i := range f.items[id] {
			out = append(out, map[string]any{"id": i.id, "media": map[string]any{"tmdb_id": i.tmdb, "type": i.kind, "title": fmt.Sprint("Film ", i.tmdb), "season_number": i.season}})
		}
		answer(200, map[string]any{"id": id, "name": f.lists[id], "items": out})
	case len(parts) == 2 && r.Method == http.MethodPost:
		if f.onAdd != nil {
			f.onAdd()
		}
		if f.unknown[body.TmdbID] {
			no(404, "Media not found: 404")
			return
		}
		if slices.ContainsFunc(f.items[id], func(i fakeItem) bool {
			return i.tmdb == body.TmdbID && i.kind == body.MediaType && (i.season == nil) == (body.Season == nil) && (i.season == nil || *i.season == *body.Season)
		}) {
			no(409, "Item already in list")
			return
		}
		f.put(id, body.TmdbID, body.MediaType)
		f.items[id][len(f.items[id])-1].season = body.Season
		answer(201, map[string]any{"id": f.next})
	case len(parts) == 3 && r.Method == http.MethodDelete:
		item, _ := strconv.ParseInt(parts[2], 10, 64)
		n := len(f.items[id])
		f.items[id] = slices.DeleteFunc(f.items[id], func(i fakeItem) bool { return i.id == item })
		if len(f.items[id]) == n {
			no(404, "Item not found")
			return
		}
		answer(200, map[string]string{"message": "Item removed"})
	default:
		no(405, "Method Not Allowed")
	}
}

func (f *fakeScrob) put(list, tmdb int64, kind string) {
	f.next++
	f.items[list] = append(f.items[list], fakeItem{id: f.next, tmdb: tmdb, kind: kind})
}

// films returns the films in a list, sorted, and forgets the writes.
func (f *fakeScrob) films(list int64) []int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writes = nil
	out := []int64{}
	for _, i := range f.items[list] {
		if i.kind == "movie" {
			out = append(out, i.tmdb)
		}
	}
	slices.Sort(out)
	return out
}

// seasons returns the seasons in a list as "id/season", sorted.
func (f *fakeScrob) seasons(list int64) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []string{}
	for _, i := range f.items[list] {
		if i.season != nil {
			out = append(out, fmt.Sprint(i.tmdb, "/", *i.season))
		}
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

func (f *fakeScrob) set(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

func newStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// archive adds an archived torrent with the film typed.
func archive(t *testing.T, s *store.Store, hash string, tmdb int64) {
	t.Helper()
	archiveNamed(t, s, hash, "Film."+hash, tmdb)
}

func archiveNamed(t *testing.T, s *store.Store, hash, name string, tmdb int64) {
	t.Helper()
	if _, err := s.CreateManualTorrent(t.Context(), store.ManualInput{
		TorrentInput: store.TorrentInput{Hash: hash, Name: name}, Archive: &store.ArchiveInput{Path: "/shelf"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateTorrent(t.Context(), hash, store.TorrentPatch{TmdbID: &tmdb}); err != nil {
		t.Fatal(err)
	}
}

func unarchive(t *testing.T, s *store.Store, hash string) {
	t.Helper()
	if err := s.DeleteTorrent(t.Context(), hash); err != nil {
		t.Fatal(err)
	}
}

func keeper(s *store.Store, f *fakeScrob, name string) *Keeper {
	return New(s, NewScrob(f.URL, key), Options{Service: "scrob", Label: "Scrob", Address: f.URL, Name: name})
}

func round(t *testing.T, k *Keeper) {
	t.Helper()
	if err := k.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func same(t *testing.T, what string, got []int64, want ...int64) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s: %v, want %v", what, got, want)
	}
}

func TestKeeper(t *testing.T) {
	ctx := t.Context()
	s, f := newStore(t), newScrob(t)
	archive(t, s, "a1", 900001)
	archive(t, s, "a2", 900001)
	archive(t, s, "b", 900002)
	k := keeper(s, f, "Archiviati")

	// The preview, and a round before the confirmation, write nothing.
	p, err := k.Preview(ctx)
	if err != nil || p.Exists || len(p.Add) != 2 || len(p.Present)+len(p.Remove)+len(p.Excluded)+p.Others != 0 {
		t.Fatalf("preview %+v %v", p, err)
	}
	round(t, k)
	if len(f.writes) != 0 {
		t.Fatalf("written before the confirmation: %v", f.writes)
	}
	if st, err := k.Status(ctx); err != nil || st.Active || st.State.Running || st.State.LastRunAt != nil {
		t.Fatalf("status %+v %v", st, err)
	}

	// Confirmed: the films already archived enter, each once.
	if err := k.Confirm(ctx, false); err != nil {
		t.Fatal(err)
	}
	round(t, k)
	const list = 2
	same(t, "first round", f.films(list), 900001, 900002)
	if st, err := k.Status(ctx); err != nil || !st.Active || st.Titles != 2 || st.State.Running || st.State.LastResult != "in the list: 2, 2 added" {
		t.Fatalf("status %+v %v", st, err)
	}
	round(t, k)
	if len(f.writes) != 0 {
		t.Fatalf("nothing changed, written %v", f.writes)
	}

	// Two films and a series put there by hand; one of the films is then archived.
	f.set(func() {
		f.put(list, 900010, "movie")
		f.put(list, 900011, "movie")
		f.put(list, 900002, "series")
	})
	archive(t, s, "m", 900011)
	archive(t, s, "c", 900003)
	unarchive(t, s, "a1")
	round(t, k)
	same(t, "still a copy", f.films(list), 900001, 900002, 900003, 900010, 900011)

	// The last copies go: only the films bookrr added leave.
	unarchive(t, s, "a2")
	unarchive(t, s, "b")
	unarchive(t, s, "m")
	if p, err = k.Preview(ctx); err != nil || !p.Exists || len(p.Add) != 0 || len(p.Present) != 1 || len(p.Remove) != 2 || p.Others != 2 {
		t.Fatalf("preview %+v %v", p, err)
	}
	round(t, k)
	same(t, "by hand stay", f.films(list), 900003, 900010, 900011)
	f.set(func() {
		if n := len(f.items[list]); n != 4 {
			t.Fatalf("the series is gone: %+v", f.items[list])
		}
		if len(f.items[1]) != 0 {
			t.Fatal("the watchlist was touched")
		}
	})

	// Stopped: nothing is sent, nothing is taken away.
	if err := k.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	archive(t, s, "d", 900004)
	unarchive(t, s, "c")
	round(t, k)
	same(t, "stopped", f.films(list), 900003, 900010, 900011)
	// Confirmed again: bookrr still knows what it added.
	if err := k.Confirm(ctx, false); err != nil {
		t.Fatal(err)
	}
	round(t, k)
	same(t, "again", f.films(list), 900004, 900010, 900011)

	// Another name: to be confirmed again, in another list.
	k = keeper(s, f, "Shelf")
	if st, err := k.Status(ctx); err != nil || st.Active {
		t.Fatalf("status %+v %v", st, err)
	}
	round(t, k)
	if p, err = k.Preview(ctx); err != nil || p.Exists || len(p.Add) != 1 || len(p.Remove) != 0 {
		t.Fatalf("preview %+v %v", p, err)
	}
	same(t, "old list", f.films(list), 900004, 900010, 900011)
}

// The seasons enter one by one, next to the films; a list confirmed when it
// was of films alone gets them only once confirmed again.
func TestKeeperSeasons(t *testing.T) {
	ctx := t.Context()
	s, f := newStore(t), newScrob(t)
	archive(t, s, "film", 900001)
	archiveNamed(t, s, "pack", "Harbor.Lights.S01-S02.1080p", 900001) // the number of the film too
	archiveNamed(t, s, "one", "Harbor.Lights.S02.2160p", 900001)
	archiveNamed(t, s, "episode", "Harbor.Lights.S03E01", 900001)
	k := keeper(s, f, "Archiviati")
	// As 1.5 left it: confirmed, without the seasons.
	f.next = 2
	f.lists[2] = "Archiviati"
	if err := s.ConfirmFilmList(ctx, store.FilmList{Service: "scrob", Address: f.URL, Name: "Archiviati", ListID: "2"}); err != nil {
		t.Fatal(err)
	}
	season := 1
	f.set(func() {
		f.put(2, 900009, "series") // a whole series, by hand
		f.put(2, 900008, "series") // a season, by hand
		f.items[2][1].season = &season
	})
	check := func(what, seasons string, waiting int) {
		t.Helper()
		if got := f.seasons(2); got != seasons {
			t.Fatalf("%s: %q, want %q", what, got, seasons)
		}
		if st, err := k.Status(ctx); err != nil || !st.Active || st.NewSeasons != waiting {
			t.Fatalf("%s: %+v %v", what, st, err)
		}
	}
	round(t, k)
	same(t, "the film", f.films(2), 900001)
	check("not confirmed", "900008/1", 2)
	p, err := k.Preview(ctx)
	if err != nil || len(p.Add) != 2 || len(p.Present) != 1 || p.Others != 1 || len(p.Remove) != 0 || len(p.Excluded) != 1 {
		t.Fatalf("preview %+v %v", p, err)
	}
	// "Update now" is not the confirmation.
	if err := k.Confirm(ctx, false); err != nil {
		t.Fatal(err)
	}
	round(t, k)
	check("updated", "900008/1", 2)

	if err := k.Confirm(ctx, true); err != nil {
		t.Fatal(err)
	}
	round(t, k)
	check("confirmed", "900001/1 900001/2 900008/1", 0)
	same(t, "still the film", f.films(2), 900001)

	// The pack goes: the second season has another copy.
	unarchive(t, s, "pack")
	unarchive(t, s, "film")
	round(t, k)
	check("one copy left", "900001/2 900008/1", 0)
	same(t, "the film left", f.films(2))
	unarchive(t, s, "one")
	round(t, k)
	check("none left", "900008/1", 0)
	if n := len(f.items[2]); n != 2 {
		t.Fatalf("those by hand: %+v", f.items[2])
	}

	// A series with many seasons refused is one problem, not many.
	archiveNamed(t, s, "wrong", "Wrong.Series.S01-S20", 900050)
	archiveNamed(t, s, "z", "Zebra.Road.S01", 900051)
	f.set(func() { f.unknown[900050] = true })
	round(t, k)
	check("after the refused", "900008/1 900051/1", 0)
	if st, _ := k.Status(ctx); len(st.State.Refused) != 20 {
		t.Fatalf("status %+v", st)
	}
}

// A list with the same name made by the user is used, and its films stay.
func TestKeeperAdoptsList(t *testing.T) {
	s, f := newStore(t), newScrob(t)
	f.next = 5
	f.lists[5] = "archiviati"
	f.put(5, 900001, "movie")
	archive(t, s, "a", 900001)
	archive(t, s, "b", 900002)
	k := keeper(s, f, "Archiviati")
	if err := k.Confirm(t.Context(), false); err != nil {
		t.Fatal(err)
	}
	round(t, k)
	same(t, "both", f.films(5), 900001, 900002)
	unarchive(t, s, "a")
	unarchive(t, s, "b")
	round(t, k)
	same(t, "the user's stays", f.films(5), 900001)

	// Renamed in Scrob it is still that list; deleted, it is not made again.
	f.set(func() { f.lists[5] = "Renamed" })
	archive(t, s, "c", 900003)
	round(t, k)
	same(t, "renamed", f.films(5), 900001, 900003)
	f.set(func() { delete(f.lists, 5) })
	if err := k.Sync(t.Context()); !errors.Is(err, errListGone) {
		t.Fatalf("list deleted: %v", err)
	}
	if st, _ := k.Status(t.Context()); st.Active || st.State.LastError == "" || len(f.lists) != 1 {
		t.Fatalf("status %+v, lists %v", st, f.lists)
	}
}

func TestKeeperErrors(t *testing.T) {
	s, f := newStore(t), newScrob(t)
	archive(t, s, "a", 900001)
	archive(t, s, "b", 900002)
	archive(t, s, "c", 900003)
	k := keeper(s, f, "Archiviati")
	if err := k.Confirm(t.Context(), false); err != nil {
		t.Fatal(err)
	}
	// A film Scrob does not take: the others go on.
	f.set(func() { f.unknown[900002] = true })
	round(t, k)
	same(t, "the others", f.films(2), 900001, 900003)
	if st, _ := k.Status(t.Context()); len(st.State.Refused) != 1 || st.State.Refused[0].TmdbID != 900002 || st.Titles != 2 || st.State.LastError != "" {
		t.Fatalf("status %+v", st)
	}
	// Down: an error, and the next round makes up for it.
	f.set(func() { f.unknown[900002], f.down = false, 503 })
	if err := k.Sync(t.Context()); err == nil {
		t.Fatal("no error")
	}
	if st, _ := k.Status(t.Context()); !st.Active || st.State.LastError != "Scrob answered HTTP 503: down" {
		t.Fatalf("status %+v", st)
	}
	f.set(func() { f.down = 0 })
	round(t, k)
	same(t, "back", f.films(2), 900001, 900002, 900003)

	// Every film refused: given up, not tried one by one to the end.
	for i := range int64(2 * maxRefused) {
		archive(t, s, fmt.Sprint("x", i), 910000+i)
		f.set(func() { f.unknown[910000+i] = true })
	}
	f.films(2)
	if err := k.Sync(t.Context()); err == nil || len(f.writes) != maxRefused {
		t.Fatalf("%v, %d writes", err, len(f.writes))
	}
}

// Run sends what was confirmed, and Stop ends a round halfway.
func TestRunAndStop(t *testing.T) {
	s, f := newStore(t), newScrob(t)
	for i := range int64(5) {
		archive(t, s, fmt.Sprint("h", i), 900000+i)
	}
	k := keeper(s, f, "Archiviati")
	halfway, goOn := make(chan struct{}), make(chan struct{})
	n := 0
	f.onAdd = func() {
		if n++; n == 2 {
			close(halfway)
			<-goOn
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { k.Run(ctx); close(done) }()
	if err := k.Confirm(t.Context(), false); err != nil {
		t.Fatal(err)
	}
	<-halfway
	if st, _ := k.Status(t.Context()); !st.State.Running || st.State.Done != 1 || st.State.Total != 5 {
		t.Fatalf("status %+v", st)
	}
	if err := k.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}
	close(goOn)
	for range 500 {
		if st, _ := k.Status(t.Context()); !st.State.Running {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := f.films(2); len(got) != 2 {
		t.Fatalf("sent after the stop: %v", got)
	}
	if st, _ := k.Status(t.Context()); st.State.Running || st.Active || st.State.LastError != "" {
		t.Fatalf("status %+v", st)
	}
	cancel()
	<-done
	// What was being sent when it stopped is bookrr's too.
	if own, err := s.FilmListItems(t.Context(), "scrob"); err != nil || len(own) != 2 {
		t.Fatalf("own %v %v", own, err)
	}
}

func TestScrobErrors(t *testing.T) {
	f := newScrob(t)
	if _, err := NewScrob(f.URL+"/", "wrong").Lists(t.Context()); err == nil || !strings.Contains(err.Error(), "BOOKRR_SCROB_API_KEY") {
		t.Errorf("wrong key: %v", err)
	}
	// The address of the API works as the one of the interface.
	for _, u := range []string{f.URL, f.URL + "/", f.URL + "/api/proxy", f.URL + "/api/proxy/"} {
		if l, err := NewScrob(u, key).Lists(t.Context()); err != nil || len(l) != 0 {
			t.Errorf("%s: %v %v", u, l, err)
		}
	}
	// The key does not follow a redirect to another address.
	var leaked bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked = true }))
	defer other.Close()
	moved := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusFound))
	defer moved.Close()
	if _, err := NewScrob(moved.URL, key).Lists(t.Context()); err == nil || leaked {
		t.Errorf("redirect: %v, followed %v", err, leaked)
	}
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>")) }))
	defer page.Close()
	if _, err := NewScrob(page.URL, key).Lists(t.Context()); err == nil {
		t.Error("a page taken for an answer")
	}
}
