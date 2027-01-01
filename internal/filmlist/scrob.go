package filmlist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Scrob talks to Scrob (https://github.com/ellite/scrob). Its API is under
// /api/proxy of the address used in the browser. The API key opens the
// lists, not the collection: that one wants the session of a user.
type Scrob struct {
	base string
	key  string
	http *http.Client
}

const scrobAPI = "/api/proxy"

func NewScrob(base, key string) *Scrob {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	return &Scrob{base: strings.TrimSuffix(base, scrobAPI) + scrobAPI, key: strings.TrimSpace(key),
		http: &http.Client{
			Timeout: time.Minute,
			// The key goes only to the address typed: a redirect is not followed.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}}
}

func (c *Scrob) do(ctx context.Context, method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", c.key)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "bookrr")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("Scrob: %w", err)
	}
	defer resp.Body.Close()
	switch code := resp.StatusCode; {
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return errors.New("Scrob rejected the key: check BOOKRR_SCROB_API_KEY")
	case code >= 300 && code <= 399:
		return fmt.Errorf("Scrob answered with a redirect (HTTP %d): check the address", code)
	case code < 200 || code > 299:
		return &statusError{code: code, detail: scrobDetail(resp.Body)}
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(out); err != nil {
		return fmt.Errorf("invalid Scrob response: %w", err)
	}
	return nil
}

// statusError is an answer of Scrob that is not a success.
type statusError struct {
	code   int
	detail string
}

func (e *statusError) Error() string {
	return fmt.Errorf("Scrob answered HTTP %d: %s", e.code, e.detail).Error() // translated by the interface
}

func status(err error) int {
	var e *statusError
	if errors.As(err, &e) {
		return e.code
	}
	return 0
}

// scrobDetail reads the message of an error: {"detail": "…"}.
func scrobDetail(r io.Reader) string {
	b, _ := io.ReadAll(io.LimitReader(r, 4<<10))
	var res struct {
		Detail string `json:"detail"`
	}
	if json.Unmarshal(b, &res) == nil && res.Detail != "" {
		return res.Detail
	}
	s := []rune(strings.TrimSpace(string(b)))
	return string(s[:min(len(s), 200)])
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
		if status(err) == http.StatusNotFound {
			return nil, errors.New("Scrob not found at this address")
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
	switch code := status(err); {
	case code == http.StatusConflict:
		return ErrPresent
	case code >= 400 && code <= http.StatusInternalServerError && code != http.StatusTooManyRequests && code != http.StatusRequestTimeout:
		// E.g. a TMDB id that does not exist: the other films can go on.
		return &RefusedError{err}
	}
	return err
}

func (c *Scrob) Remove(ctx context.Context, list string, i Item) error {
	err := c.do(ctx, http.MethodDelete, "/lists/"+list+"/items/"+i.ID, nil, nil)
	if status(err) == http.StatusNotFound {
		return nil // already gone
	}
	return err
}
