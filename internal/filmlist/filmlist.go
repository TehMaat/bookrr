// Package filmlist keeps in a list of another program (Scrob) the films that
// have an archived copy in bookrr (issue #122). Nothing is sent before the
// user has seen the preview and confirmed; from then on the list follows the
// archives. bookrr removes only the films it added, and never marks a film
// as watched.
package filmlist

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/tehmaat/bookrr/internal/store"
)

// List is a list of films of a program.
type List struct {
	ID   string
	Name string
}

// Item is a film in a list.
type Item struct {
	ID     string
	TmdbID int64
	Title  string
}

// Program is where the list is.
type Program interface {
	Lists(ctx context.Context) ([]List, error)
	Create(ctx context.Context, name string) (List, error)
	Items(ctx context.Context, list string) ([]Item, error)
	// Add returns ErrPresent when the film is already in the list and a
	// RefusedError when only this film can't be added.
	Add(ctx context.Context, list string, tmdbID int64) error
	Remove(ctx context.Context, list string, i Item) error
}

// ErrPresent is a film added to a list that already has it.
var ErrPresent = errors.New("already in the list")

// RefusedError is a film the program does not take.
type RefusedError struct{ err error }

func (e *RefusedError) Error() string { return e.err.Error() }
func (e *RefusedError) Unwrap() error { return e.err }

var errListGone = errors.New("the list is no longer there: open the preview and confirm again")

const (
	// The archives are looked at this often: the program is contacted only
	// if the films changed, or to check its list again.
	lookEvery  = time.Minute
	checkEvery = time.Hour
	retryAfter = 5 * time.Minute
	// Films refused in a row before giving up: the program has a problem
	// of its own (e.g. no TMDB key).
	maxRefused = 10
)

// Options are what a list is made with.
type Options struct {
	Service string // "scrob"
	Label   string // "Scrob"
	Address string
	Name    string // of the list
}

// Keeper keeps the list of a program.
type Keeper struct {
	store   *store.Store
	program Program
	opts    Options

	wake chan struct{}
	mu   sync.Mutex // one round, or confirmation, at a time

	stateMu sync.RWMutex
	state   State
	stop    context.CancelFunc // of the round going on
}

// State is what the last rounds did.
type State struct {
	Running bool `json:"running"`
	// Changes of this round: made, and in all.
	Done       int       `json:"done"`
	Total      int       `json:"total"`
	LastRunAt  *string   `json:"lastRunAt"`
	LastResult string    `json:"lastResult"`
	LastError  string    `json:"lastError"`
	Refused    []Refused `json:"refused"`
}

// Refused is a film the program did not take in the last round.
type Refused struct {
	TmdbID int64  `json:"tmdbId"`
	Name   string `json:"name"`
	Error  string `json:"error"`
}

func New(s *store.Store, p Program, o Options) *Keeper {
	return &Keeper{store: s, program: p, opts: o, wake: make(chan struct{}, 1), state: State{Refused: []Refused{}}}
}

// Service is the name of the program in the API.
func (k *Keeper) Service() string { return k.opts.Service }

// Status is the list as the interface shows it.
type Status struct {
	Service string `json:"service"`
	Label   string `json:"label"`
	List    string `json:"list"`
	// Confirmed by the user: the list follows the archives.
	Active bool  `json:"active"`
	Films  int   `json:"films"` // put in the list by bookrr
	State  State `json:"state"`
}

func (k *Keeper) Status(ctx context.Context) (Status, error) {
	out := Status{Service: k.opts.Service, Label: k.opts.Label, List: k.opts.Name}
	l, err := k.confirmed(ctx)
	if err != nil {
		return out, err
	}
	if out.Active = l != nil; out.Active {
		own, err := k.store.FilmListItems(ctx, k.opts.Service)
		if err != nil {
			return out, err
		}
		out.Films = len(own)
	}
	k.stateMu.RLock()
	defer k.stateMu.RUnlock()
	out.State = k.state
	return out, nil
}

// confirmed returns the list confirmed with these options, nil if there is
// none: never confirmed, stopped, or the address or the name changed.
func (k *Keeper) confirmed(ctx context.Context) (*store.FilmList, error) {
	l, err := k.store.GetFilmList(ctx, k.opts.Service)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !l.Active || !k.same(l) {
		return nil, nil
	}
	return &l, nil
}

func (k *Keeper) same(l store.FilmList) bool {
	return l.Address == k.opts.Address && l.Name == k.opts.Name
}

// find returns the list to use: the one used before with these options, also
// if renamed in the program, or else the one with this name; nil if none.
func (k *Keeper) find(ctx context.Context) (*List, error) {
	lists, err := k.program.Lists(ctx)
	if err != nil {
		return nil, err
	}
	before, err := k.store.GetFilmList(ctx, k.opts.Service)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	if err == nil && k.same(before) {
		for _, l := range lists {
			if l.ID == before.ListID {
				return &l, nil
			}
		}
	}
	for _, l := range lists {
		if strings.EqualFold(strings.TrimSpace(l.Name), k.opts.Name) {
			return &l, nil
		}
	}
	return nil, nil
}

// Film is a film of the preview.
type Film struct {
	TmdbID int64    `json:"tmdbId"`
	Names  []string `json:"names"`
}

// Preview is what a round would do now.
type Preview struct {
	List string `json:"list"`
	// The list is already in the program; otherwise confirming creates it.
	Exists bool   `json:"exists"`
	Add    []Film `json:"add"`
	// Archived films already in the list.
	Present []Film `json:"present"`
	// Films bookrr put in the list, no longer archived.
	Remove []Film `json:"remove"`
	// Archived torrents left out, and why.
	Excluded []store.ExcludedTorrent `json:"excluded"`
	// Films of the list bookrr doesn't know and leaves there.
	Others int `json:"others"`
}

// plan is the difference between the archives and the list.
type plan struct {
	add, present []store.ArchivedFilm
	remove       []Item
	gone         []int64 // put in the list by bookrr, no longer in either
	others       int
}

func compare(films []store.ArchivedFilm, items []Item, own map[int64]bool) plan {
	var p plan
	in := map[int64]bool{}
	for _, i := range items {
		in[i.TmdbID] = true
	}
	archived := map[int64]bool{}
	for _, f := range films {
		archived[f.TmdbID] = true
		if in[f.TmdbID] {
			p.present = append(p.present, f)
		} else {
			p.add = append(p.add, f)
		}
	}
	for _, i := range items {
		switch {
		case archived[i.TmdbID]:
		case own[i.TmdbID]:
			p.remove = append(p.remove, i)
		default:
			p.others++
		}
	}
	for id := range own {
		if !archived[id] && !in[id] {
			p.gone = append(p.gone, id)
		}
	}
	return p
}

// Preview compares the archives with the list, changing nothing in either.
func (k *Keeper) Preview(ctx context.Context) (Preview, error) {
	out := Preview{List: k.opts.Name, Add: []Film{}, Present: []Film{}, Remove: []Film{}}
	films, excluded, err := k.store.ArchivedFilms(ctx)
	if err != nil {
		return out, err
	}
	out.Excluded = excluded
	l, err := k.find(ctx)
	if err != nil {
		return out, err
	}
	var items []Item
	own := map[int64]bool{}
	if l != nil {
		out.List, out.Exists = l.Name, true
		if items, err = k.program.Items(ctx, l.ID); err != nil {
			return out, err
		}
		// What bookrr put in another list is not in this one.
		before, err := k.store.GetFilmList(ctx, k.opts.Service)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return out, err
		}
		if err == nil && before.Address == k.opts.Address && before.ListID == l.ID {
			if own, err = k.store.FilmListItems(ctx, k.opts.Service); err != nil {
				return out, err
			}
		}
	}
	p := compare(films, items, own)
	for _, f := range p.add {
		out.Add = append(out.Add, Film(f))
	}
	for _, f := range p.present {
		out.Present = append(out.Present, Film(f))
	}
	for _, i := range p.remove {
		out.Remove = append(out.Remove, Film{TmdbID: i.TmdbID, Names: []string{i.Title}})
	}
	out.Others = p.others
	return out, nil
}

// Confirm finds or creates the list and starts keeping it. Already confirmed,
// it starts a round now.
func (k *Keeper) Confirm(ctx context.Context) error {
	if l, err := k.confirmed(ctx); err != nil {
		return err
	} else if l == nil {
		if err := k.confirm(ctx); err != nil {
			return err
		}
	}
	// Shown as running at once, not at the next look.
	k.update(func(s *State) { s.Running, s.Done, s.Total, s.LastError = true, 0, 0, "" })
	select {
	case k.wake <- struct{}{}:
	default:
	}
	return nil
}

func (k *Keeper) confirm(ctx context.Context) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	l, err := k.find(ctx)
	if err != nil {
		return err
	}
	if l == nil {
		created, err := k.program.Create(ctx, k.opts.Name)
		if err != nil {
			return err
		}
		l = &created
	}
	return k.store.ConfirmFilmList(ctx, store.FilmList{Service: k.opts.Service, Address: k.opts.Address, Name: k.opts.Name, ListID: l.ID})
}

// Stop ends the round going on and sends nothing more until Confirm.
func (k *Keeper) Stop(ctx context.Context) error {
	if err := k.store.StopFilmList(ctx, k.opts.Service); err != nil {
		return err
	}
	k.stateMu.RLock()
	defer k.stateMu.RUnlock()
	if k.stop != nil {
		k.stop()
	}
	return nil
}

func (k *Keeper) update(f func(*State)) {
	k.stateMu.Lock()
	defer k.stateMu.Unlock()
	f(&k.state)
}

// Run keeps the list until ctx is done: at start, when confirmed, soon after
// the archived films change, and every hour.
func (k *Keeper) Run(ctx context.Context) {
	t := time.NewTicker(lookEvery)
	defer t.Stop()
	var last []int64
	var next time.Time
	woken := false
	for {
		ids, err := k.archivedIDs(ctx)
		switch {
		case err != nil:
			if ctx.Err() == nil {
				slog.Error("archived films", "err", err)
			}
		case woken || !time.Now().Before(next) || !slices.Equal(ids, last):
			last = ids
			if err := k.Sync(ctx); err != nil {
				next = time.Now().Add(retryAfter)
			} else {
				next = time.Now().Add(checkEvery)
			}
		}
		woken = false
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-k.wake:
			woken = true
		}
	}
}

func (k *Keeper) archivedIDs(ctx context.Context) ([]int64, error) {
	films, _, err := k.store.ArchivedFilms(ctx)
	ids := make([]int64, len(films))
	for i, f := range films {
		ids[i] = f.TmdbID
	}
	slices.Sort(ids)
	return ids, err
}

// Sync runs one round, if the list is confirmed.
func (k *Keeper) Sync(ctx context.Context) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	k.stateMu.Lock()
	k.stop = cancel
	k.stateMu.Unlock()
	// Looked at after stop is set, so that a Stop is never missed.
	l, err := k.confirmed(ctx)
	if err != nil || l == nil {
		k.update(func(s *State) { k.stop = nil; s.Running = false })
		return err
	}
	k.update(func(s *State) { s.Running, s.Done, s.Total = true, 0, 0 })
	res, refused, err := k.sync(ctx, l.ListID)
	stopped := ctx.Err() != nil
	ts := time.Now().UTC().Format(time.RFC3339)
	k.update(func(s *State) {
		k.stop = nil
		s.Running = false
		if stopped {
			return
		}
		s.LastRunAt, s.LastResult, s.LastError, s.Refused = &ts, res, "", refused
		if err != nil {
			s.LastError = err.Error()
		}
	})
	switch {
	case stopped:
		return nil
	case err != nil:
		slog.Warn("list of the archived films", "service", k.opts.Label, "result", res, "err", err)
	default:
		slog.Info("list of the archived films", "service", k.opts.Label, "result", res)
	}
	return err
}

func (k *Keeper) sync(ctx context.Context, list string) (string, []Refused, error) {
	refused := []Refused{}
	films, _, err := k.store.ArchivedFilms(ctx)
	if err != nil {
		return "", refused, err
	}
	lists, err := k.program.Lists(ctx)
	if err != nil {
		return "", refused, err
	}
	if !slices.ContainsFunc(lists, func(l List) bool { return l.ID == list }) {
		// Deleted in the program: not created again behind the user's back.
		if err := k.store.StopFilmList(ctx, k.opts.Service); err != nil {
			return "", refused, err
		}
		return "", refused, errListGone
	}
	items, err := k.program.Items(ctx, list)
	if err != nil {
		return "", refused, err
	}
	own, err := k.store.FilmListItems(ctx, k.opts.Service)
	if err != nil {
		return "", refused, err
	}
	p := compare(films, items, own)
	k.update(func(s *State) { s.Total = len(p.add) + len(p.remove) })
	done := func() { k.update(func(s *State) { s.Done++ }) }

	added, removed := 0, 0
	summary := func() string {
		parts := []string{fmt.Sprintf("%d films in the list", len(p.present)+added)}
		if added > 0 {
			parts = append(parts, fmt.Sprintf("%d added", added))
		}
		if removed > 0 {
			parts = append(parts, fmt.Sprintf("%d removed", removed))
		}
		if len(refused) > 0 {
			parts = append(parts, fmt.Sprintf("%d refused", len(refused)))
		}
		return strings.Join(parts, ", ")
	}
	for _, id := range p.gone {
		if err := k.store.DeleteFilmListItem(ctx, k.opts.Service, id); err != nil {
			return summary(), refused, err
		}
	}
	for _, i := range p.remove {
		if err := k.program.Remove(ctx, list, i); err != nil {
			return summary(), refused, err
		}
		if err := k.store.DeleteFilmListItem(ctx, k.opts.Service, i.TmdbID); err != nil {
			return summary(), refused, err
		}
		removed++
		done()
	}
	inARow := 0
	for _, f := range p.add {
		// Written down first: if the answer is lost the film may be in the
		// list all the same, and it is bookrr's.
		if err := k.store.AddFilmListItem(ctx, k.opts.Service, f.TmdbID); err != nil {
			return summary(), refused, err
		}
		err := k.program.Add(ctx, list, f.TmdbID)
		var no *RefusedError
		switch {
		case err == nil:
			added++
			inARow = 0
		case errors.Is(err, ErrPresent):
			// Put there by someone else since the list was read.
			if err := k.store.DeleteFilmListItem(ctx, k.opts.Service, f.TmdbID); err != nil {
				return summary(), refused, err
			}
			inARow = 0
		case errors.As(err, &no):
			if err := k.store.DeleteFilmListItem(ctx, k.opts.Service, f.TmdbID); err != nil {
				return summary(), refused, err
			}
			refused = append(refused, Refused{TmdbID: f.TmdbID, Name: f.Names[0], Error: no.Error()})
			if inARow++; inARow >= maxRefused {
				return summary(), refused, err
			}
		default:
			return summary(), refused, err
		}
		done()
	}
	return summary(), refused, nil
}
