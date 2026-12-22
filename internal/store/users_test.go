package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestUsersAndSessions(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := t.Context()
	clock := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	st.clock = func() time.Time { return clock }

	if u, err := st.GetUser(ctx); u != nil || err != nil {
		t.Fatalf("no user yet: %v %v", u, err)
	}
	if err := st.SetUser(ctx, "admin", "hash1"); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateSession(ctx, "tok", "tag", clock.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if s, _ := st.GetSession(ctx, "tok"); s == nil || s.UserTag != "tag" {
		t.Fatalf("session %+v", s)
	}
	if s, _ := st.GetSession(ctx, "other"); s != nil {
		t.Fatal("unknown token")
	}
	// Extended, then expired.
	st.ExtendSession(ctx, "tok", clock.Add(2*time.Hour))
	clock = clock.Add(90 * time.Minute)
	if s, _ := st.GetSession(ctx, "tok"); s == nil {
		t.Fatal("extended session expired")
	}
	clock = clock.Add(time.Hour)
	if s, _ := st.GetSession(ctx, "tok"); s != nil {
		t.Fatal("expired session")
	}

	// A new password closes the sessions; one user only.
	st.CreateSession(ctx, "tok2", "tag", clock.Add(time.Hour))
	if err := st.SetUser(ctx, "boss", "hash2"); err != nil {
		t.Fatal(err)
	}
	if u, _ := st.GetUser(ctx); u == nil || u.Username != "boss" || u.PasswordHash != "hash2" || !u.UpdatedAt.Equal(clock) {
		t.Fatalf("user %+v", u)
	}
	if s, _ := st.GetSession(ctx, "tok2"); s != nil {
		t.Fatal("session kept after a new password")
	}
	st.CreateSession(ctx, "tok3", "tag", clock.Add(time.Hour))
	if err := st.DeleteUser(ctx); err != nil {
		t.Fatal(err)
	}
	if u, _ := st.GetUser(ctx); u != nil {
		t.Fatal("user kept")
	}
	if s, _ := st.GetSession(ctx, "tok3"); s != nil {
		t.Fatal("session kept after the user was removed")
	}
}
