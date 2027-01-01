package api

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/tehmaat/bookrr/internal/config"
)

// A secret saved with an address (an API key, a password, the secret key of
// a bucket) goes only to that address: when a form sends another address
// and not the secret again, the secret is not used and the form asks for it.
// Otherwise whoever can call the API could have the saved secrets sent to a
// server of theirs, with the test buttons or by saving.

var (
	errRetypeKey      = errors.New("the address changed: type the API key again")
	errRetypePassword = errors.New("the address changed: type the password again")
	errRetypeSecret   = errors.New("the endpoint changed: type the secret key again")
	errKeyInEnv       = errors.New("the API key is set in the environment: set the address there too")
)

// sameAddress reports whether a and b are the same address, as typed.
func sameAddress(a, b string) bool {
	norm := func(s string) string { return strings.ToLower(strings.TrimRight(strings.TrimSpace(s), "/")) }
	return norm(a) == norm(b)
}

// secretOptions are the options with an address and the secret sent to it.
var secretOptions = []struct{ url, key string }{
	{"BOOKRR_UNIT3D_URL", "BOOKRR_UNIT3D_API_KEY"},
	{"BOOKRR_RADARR_URL", "BOOKRR_RADARR_API_KEY"},
	{"BOOKRR_SONARR_URL", "BOOKRR_SONARR_API_KEY"},
	{"BOOKRR_SCROB_URL", "BOOKRR_SCROB_API_KEY"},
	{"BOOKRR_YAMTRACK_URL", "BOOKRR_YAMTRACK_API_KEY"},
}

// retype reports whether err asks the form for a secret again.
func retype(err error) bool {
	return errors.Is(err, errRetypeKey) || errors.Is(err, errRetypePassword) ||
		errors.Is(err, errRetypeSecret) || errors.Is(err, errKeyInEnv)
}

// movedSecret returns why the options sent cannot be used, nil if they can:
// an address changes and its secret, saved or in the environment, is not
// sent again (see retype); or the error of the store.
func (s *Server) movedSecret(ctx context.Context, in configValues) error {
	stored, err := s.store.ConfigValues(ctx)
	if err != nil {
		return err
	}
	saved := func(key string) string {
		if config.Locked(key) {
			return os.Getenv(key)
		}
		return stored[key]
	}
	for _, o := range secretOptions {
		u := in[o.url]
		if u == nil || config.Locked(o.url) || strings.TrimSpace(*u) == "" || sameAddress(*u, saved(o.url)) {
			continue
		}
		if k := in[o.key]; k != nil && !config.Locked(o.key) {
			continue // typed again, or removed
		}
		if saved(o.key) == "" {
			continue
		}
		if config.Locked(o.key) {
			return errKeyInEnv
		}
		return errRetypeKey
	}
	return nil
}
