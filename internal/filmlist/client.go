package filmlist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// client is what the programs have in common: a JSON API that wants the key
// in X-Api-Key and tells its errors as {"detail": "…"}.
type client struct {
	name string // "Scrob"
	env  string // the environment variable of the key, for the messages
	base string
	key  string
	http *http.Client
}

// newClient makes the client of the API at path api of the address used in
// the browser; the address may already end with it.
func newClient(name, env, base, api, key string) client {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	return client{name: name, env: env, base: strings.TrimSuffix(base, api) + api, key: strings.TrimSpace(key),
		http: &http.Client{
			Timeout: time.Minute,
			// The key goes only to the address typed: a redirect is not followed.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}}
}

func (c *client) do(ctx context.Context, method, path string, body, out any) error {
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
		return fmt.Errorf("%s: %w", c.name, err)
	}
	defer resp.Body.Close()
	switch code := resp.StatusCode; {
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return fmt.Errorf("%s rejected the key: check %s", c.name, c.env)
	case code >= 300 && code <= 399:
		return fmt.Errorf("%s answered with a redirect (HTTP %d): check the address", c.name, code)
	case code < 200 || code > 299:
		return &statusError{name: c.name, code: code, detail: errorDetail(resp.Body)}
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(out); err != nil {
		return fmt.Errorf("invalid %s response: %w", c.name, err)
	}
	return nil
}

// statusError is an answer that is not a success.
type statusError struct {
	name   string
	code   int
	detail string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("%s answered HTTP %d: %s", e.name, e.code, e.detail)
}

// status returns the HTTP status and the message of a statusError, 0 if err
// is not one.
func status(err error) (int, string) {
	var e *statusError
	if errors.As(err, &e) {
		return e.code, e.detail
	}
	return 0, ""
}

// refused reports whether a status is about the title sent, e.g. a TMDB id
// that does not exist: the other titles can go on.
func refused(code int) bool {
	return code >= 400 && code <= http.StatusInternalServerError && code != http.StatusTooManyRequests && code != http.StatusRequestTimeout
}

func errorDetail(r io.Reader) string {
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
