package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

// User is the one who can log in to bookrr (issue #119).
type User struct {
	Username     string
	PasswordHash string
	UpdatedAt    time.Time
}

// GetUser returns the user saved, nil when the login is not set.
func (s *Store) GetUser(ctx context.Context) (*User, error) {
	var u User
	var updated string
	err := s.db.QueryRowContext(ctx, `SELECT username, password_hash, updated_at FROM users WHERE id = 1`).
		Scan(&u.Username, &u.PasswordHash, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return &u, nil
}

// SetUser saves the user, in place of the one before, and closes every session.
func (s *Store) SetUser(ctx context.Context, username, passwordHash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO users (id, username, password_hash, updated_at) VALUES (1, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET username = excluded.username, password_hash = excluded.password_hash, updated_at = excluded.updated_at`,
		username, passwordHash, s.clock().UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions`); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteUser removes the user and every session: bookrr is open again.
func (s *Store) DeleteUser(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM users`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions`); err != nil {
		return err
	}
	return tx.Commit()
}

// Session is a login of a browser.
type Session struct {
	UserTag   string
	ExpiresAt time.Time
}

// CreateSession saves a session, and forgets the expired ones.
func (s *Store) CreateSession(ctx context.Context, tokenHash, userTag string, expires time.Time) error {
	now := s.clock().UTC()
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < ?`, now.Format(time.RFC3339)); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions (token_hash, user_tag, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		tokenHash, userTag, now.Format(time.RFC3339), expires.UTC().Format(time.RFC3339))
	return err
}

// GetSession returns the session of tokenHash, nil when there is none or it expired.
func (s *Store) GetSession(ctx context.Context, tokenHash string) (*Session, error) {
	var sess Session
	var expires string
	err := s.db.QueryRowContext(ctx, `SELECT user_tag, expires_at FROM sessions WHERE token_hash = ?`, tokenHash).Scan(&sess.UserTag, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if sess.ExpiresAt, err = time.Parse(time.RFC3339, expires); err != nil || !sess.ExpiresAt.After(s.clock()) {
		return nil, nil
	}
	return &sess, nil
}

// ExtendSession moves the end of a session to expires.
func (s *Store) ExtendSession(ctx context.Context, tokenHash string, expires time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sessions SET expires_at = ? WHERE token_hash = ?`, expires.UTC().Format(time.RFC3339), tokenHash)
	return err
}

// DeleteSession closes a session.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

// DeleteSessions closes every session.
func (s *Store) DeleteSessions(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions`)
	return err
}

// SessionSalt returns the random salt of this bookrr for the fingerprints
// of the sessions (see Server.loginTag), made the first time.
func (s *Store) SessionSalt(ctx context.Context) ([]byte, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	if _, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO settings (key, value) VALUES ('session_salt', ?)`, hex.EncodeToString(salt)); err != nil {
		return nil, err
	}
	var v string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'session_salt'`).Scan(&v); err != nil {
		return nil, err
	}
	return hex.DecodeString(v)
}
