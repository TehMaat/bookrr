package filmlist

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

// Scrob talks to Scrob (https://github.com/ellite/scrob). Its API is under
// /api/proxy of the address used in the browser. The API key opens the
// lists, not the collection: that one wants the session of a user.
type Scrob struct{ client }

func NewScrob(base, key string) *Scrob {
	return &Scrob{newClient("Scrob", "BOOKRR_SCROB_API_KEY", base, "/api/proxy", key)}
}

func (c *Scrob) Lists(ctx context.Context) ([]List, error) {
	var res struct {
		Lists []struct {
			ID        int64  `json:"id"`
			Name      string `json:"name"`
			Watchlist bool   `json:"is_watchlist"`
		} `json:"lists"`
	}
	if err := c.do(ctx, http.MethodGet, "/lists?summary=true", nil, &res); err != nil {
		if code, _ := status(err); code == http.StatusNotFound {
			return nil, fmt.Errorf("%s not found at this address", c.name)
		}
		return nil, err
	}
	out := []List{}
	for _, l := range res.Lists {
		// The watchlist goes out to the other services: never touched.
		if !l.Watchlist {
			out = append(out, List{ID: strconv.FormatInt(l.ID, 10), Name: l.Name})
		}
	}
	return out, nil
}

func (c *Scrob) Create(ctx context.Context, name string) (List, error) {
	var res struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := c.do(ctx, http.MethodPost, "/lists", map[string]any{"name": name}, &res); err != nil {
		return List{}, err
	}
	return List{ID: strconv.FormatInt(res.ID, 10), Name: res.Name}, nil
}

func (c *Scrob) Items(ctx context.Context, list string) ([]Item, error) {
	var res struct {
		Items []struct {
			ID    int64 `json:"id"`
			Media struct {
				TmdbID *int64 `json:"tmdb_id"`
				Type   string `json:"type"`
				Title  string `json:"title"`
			} `json:"media"`
		} `json:"items"`
	}
	if err := c.do(ctx, http.MethodGet, "/lists/"+list, nil, &res); err != nil {
		return nil, err
	}
	out := []Item{}
	for _, i := range res.Items {
		// Films and series have ids of their own: the same number is another title.
		if i.Media.Type == "movie" && i.Media.TmdbID != nil {
			out = append(out, Item{ID: strconv.FormatInt(i.ID, 10), TmdbID: *i.Media.TmdbID, Title: i.Media.Title})
		}
	}
	return out, nil
}

func (c *Scrob) Add(ctx context.Context, list string, tmdbID int64) error {
	err := c.do(ctx, http.MethodPost, "/lists/"+list+"/items", map[string]any{"tmdb_id": tmdbID, "media_type": "movie"}, nil)
	switch code, _ := status(err); {
	case code == http.StatusConflict:
		return ErrPresent
	case refused(code):
		return &RefusedError{err}
	}
	return err
}

func (c *Scrob) Remove(ctx context.Context, list string, i Item) error {
	err := c.do(ctx, http.MethodDelete, "/lists/"+list+"/items/"+i.ID, nil, nil)
	if code, _ := status(err); code == http.StatusNotFound {
		return nil // already gone
	}
	return err
}
