package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tehmaat/bookrr/internal/auth"
	"github.com/tehmaat/bookrr/internal/config"
	"github.com/tehmaat/bookrr/internal/store"
)

func TestUserCommand(t *testing.T) {
	auth.Iterations = 1000
	dir := t.TempDir()
	t.Setenv("BOOKRR_DATA_DIR", dir)
	run := func(stdin string, args ...string) (int, string, string) {
		var out, errs bytes.Buffer
		code := runUser(args, strings.NewReader(stdin), &out, &errs)
		return code, out.String(), errs.String()
	}
	user := func() *store.User {
		st, err := store.Open(config.Config{DataDir: dir}.DBPath())
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		u, _ := st.GetUser(t.Context())
		return u
	}

	if code, out, _ := run(""); code != 0 || !strings.Contains(out, "No login saved") {
		t.Fatalf("show: %d %q", code, out)
	}
	if code, _, errs := run("", "set", "admin"); code != 1 || !strings.Contains(errs, "--password-stdin") {
		t.Fatalf("no terminal: %d %q", code, errs)
	}
	if code, _, errs := run("short\n", "set", "admin", "--password-stdin"); code != 1 || !strings.Contains(errs, "at least 8") {
		t.Fatalf("short: %d %q", code, errs)
	}
	if code, _, _ := run("long enough\n", "set", "--password-stdin", "admin"); code != 0 {
		t.Fatalf("set: %d", code)
	}
	if u := user(); u == nil || u.Username != "admin" || !auth.Verify("long enough", u.PasswordHash) {
		t.Fatalf("saved %+v", u)
	}
	if code, out, _ := run(""); code != 0 || !strings.Contains(out, "Login saved for admin") {
		t.Fatalf("show: %d %q", code, out)
	}
	if code, _, _ := run("", "reset"); code != 0 || user() != nil {
		t.Fatalf("reset: %d", code)
	}
	code, out, _ := run("for the env\n", "hash", "--password-stdin")
	if hash := strings.TrimSpace(out); code != 0 || !auth.Verify("for the env", hash) {
		t.Fatalf("hash: %d %q", code, out)
	}
	if code, _, _ := run("", "nonsense"); code != 2 {
		t.Fatalf("unknown command: %d", code)
	}
	// The login of the environment wins: said, not refused.
	t.Setenv("BOOKRR_AUTH_USER", "env")
	t.Setenv("BOOKRR_AUTH_PASSWORD", "env-password")
	if code, _, errs := run("long enough\n", "set", "admin", "--password-stdin"); code != 0 || !strings.Contains(errs, "set in the environment") {
		t.Fatalf("with the environment: %d %q", code, errs)
	}
}
