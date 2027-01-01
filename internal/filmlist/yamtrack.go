package filmlist

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

// Yamtrack talks to Yamtrack (https://github.com/FuzzyGrim/Yamtrack). Its
// API is off unless API_ENABLED is set, and its lists take only the films
// Yamtrack already knows: the others are added to the tracker first, as
// planned, when the user wants it.
type Yamtrack struct {
	client
	planning bool
}

// yamtrackPage is the most items Yamtrack gives in a page.
const yamtrackPage = 200

func NewYamtrack(base, key string, planning bool) *Yamtrack {
	return &Yamtrack{client: newClient("Yamtrack", "BOOKRR_YAMTRACK_API_KEY", base, "/api/v1", key), planning: planning}
}

// yamtrackPages reads every page of a collection.
func yamtrackPages[T any](ctx context.Context, c *Yamtrack, path string) ([]T, error) {
	var out []T
	for {
		var res struct {
			Pagination struct {
				Total int `json:"total"`
			} `json:"pagination"`
			Results []T `json:"results"`
		}
		if err := c.do(ctx, http.MethodGet, fmt.Sprintf("%s?limit=%d&offset=%d", path, yamtrackPage, len(out)), nil, &res); err != nil {
			return nil, err
		}
		out = append(out, res.Results...)
		if len(res.Results) == 0 || len(out) >= res.Pagination.Total {
			return out, nil
		}
	}
}

func (c *Yamtrack) Lists(ctx context.Context) ([]List, error) {
	var me struct {
		Username string `json:"username"`
	}
	if err := c.do(ctx, http.MethodGet, "/me/", nil, &me); err != nil {
		if code, _ := status(err); code == http.StatusNotFound {
			return nil, fmt.Errorf("%s not found at this address, or its API is off: set API_ENABLED=True in Yamtrack", c.name)
		}
		return nil, err
	}
	type list struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Owner struct {
			Username string `json:"username"`
		} `json:"owner"`
	}
	lists, err := yamtrackPages[list](ctx, c, "/lists/")
	if err != nil {
		return nil, err
	}
	out := []List{}
	for _, l := range lists {
		// Not the lists of others shared with the user.
		if l.Owner.Username == me.Username {
			out = append(out, List{ID: strconv.FormatInt(l.ID, 10), Name: l.Name})
		}
	}
	return out, nil
}

func (c *Yamtrack) Create(ctx context.Context, name string) (List, error) {
	var res struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := c.do(ctx, http.MethodPost, "/lists/", map[string]any{"name": name}, &res); err != nil {
		return List{}, err
	}
	return List{ID: strconv.FormatInt(res.ID, 10), Name: res.Name}, nil
}

// films reads the films with a TMDB id of a collection of media.
func (c *Yamtrack) films(ctx context.Context, path string) ([]Item, error) {
	type media struct {
		Item struct {
			MediaID string `json:"media_id"`
			Source  string `json:"source"`
			Type    string `json:"media_type"`
			Title   string `json:"title"`
		} `json:"item"`
	}
	all, err := yamtrackPages[media](ctx, c, path)
	if err != nil {
		return nil, err
	}
	out := []Item{}
	for _, m := range all {
		id, err := strconv.ParseInt(m.Item.MediaID, 10, 64)
		if err == nil && m.Item.Source == "tmdb" && m.Item.Type == "movie" {
			out = append(out, Item{ID: m.Item.MediaID, TmdbID: id, Title: m.Item.Title})
		}
	}
	return out, nil
}

func (c *Yamtrack) Items(ctx context.Context, list string) ([]Item, error) {
	return c.films(ctx, "/lists/"+list+"/items/")
}

func (c *Yamtrack) Tracked(ctx context.Context) (map[int64]bool, error) {
	films, err := c.films(ctx, "/media/movie/")
	if err != nil {
		return nil, err
	}
	out := map[int64]bool{}
	for _, f := range films {
		out[f.TmdbID] = true
	}
	return out, nil
}

func (c *Yamtrack) Tracks() bool { return c.planning }

// The 404 of Yamtrack for a film it does not know, or not in the list; any
// other 404 is about the list or the address.
const (
	yamtrackNoFilm   = "Media not found."
	yamtrackNotThere = "Media not found in the list."
)

func (c *Yamtrack) Add(ctx context.Context, list string, tmdbID int64) error {
	err := c.put(ctx, list, tmdbID)
	if err != ErrUnknown || !c.planning {
		return err
	}
	// 0 is "Planning". A film tracked in the meantime answers 409 and keeps
	// its state.
	err = c.do(ctx, http.MethodPost, "/media/movie/", map[string]any{"source": "tmdb", "media_id": strconv.FormatInt(tmdbID, 10), "status": 0}, nil)
	if code, _ := status(err); refused(code) && code != http.StatusConflict {
		return &RefusedError{err}
	} else if err != nil && code != http.StatusConflict {
		return err
	}
	return c.put(ctx, list, tmdbID)
}

func (c *Yamtrack) put(ctx context.Context, list string, tmdbID int64) error {
	err := c.do(ctx, http.MethodPut, c.member(list, tmdbID), nil, nil)
	switch code, detail := status(err); {
	case code == http.StatusConflict:
		return ErrPresent
	case code == http.StatusNotFound && detail == yamtrackNoFilm:
		return ErrUnknown
	case code == http.StatusNotFound:
		return err // the list, or the API turned off
	case refused(code):
		return &RefusedError{err}
	}
	return err
}

func (c *Yamtrack) Remove(ctx context.Context, list string, i Item) error {
	err := c.do(ctx, http.MethodDelete, c.member(list, i.TmdbID), nil, nil)
	if code, detail := status(err); code == http.StatusNotFound && detail == yamtrackNotThere {
		return nil // already gone
	}
	return err
}

func (c *Yamtrack) member(list string, tmdbID int64) string {
	return fmt.Sprintf("/media/movie/tmdb/%d/lists/%s/", tmdbID, list)
}
