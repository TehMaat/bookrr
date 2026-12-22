package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/tehmaat/bookrr/internal/auth"
)

// The login (issue #119). One user, from the environment (BOOKRR_AUTH_*,
// which wins) or saved from the interface or with "bookrr user set". The
// interface logs in with a session cookie; scripts send HTTP Basic. With no
// user, bookrr is open, as before.

const (
	sessionCookie = "bookrr_session"
	// A session lasts this long since it was last used.
	sessionLife = 30 * 24 * time.Hour
	// How often the end of a session in use is moved forward.
	sessionRenew = 24 * time.Hour
	// How long a password checked with HTTP Basic is remembered, so that
	// every call of a script does not cost a PBKDF2.
	verifiedFor = 10 * time.Minute
)

var (
	errNotLoggedIn   = errors.New("login required")
	errWrongLogin    = errors.New("wrong username or password")
	errWrongPassword = errors.New("the current password is wrong")
	errLoginInEnv    = errors.New("the login is set in the environment: change it in the docker-compose")
	errNoLogin       = errors.New("the login is not active")
)

// login is who can log in now.
type login struct {
	// "env" (environment variables), "app" (saved) or "" (none: open).
	source   string
	username string
	check    func(password string) bool
	// The fingerprint of user and password the sessions are opened with:
	// when either changes, the sessions opened before no longer count.
	tag string
}

// authState is the memory of the login: the passwords already checked and
// the guesses of a password.
type authState struct {
	mu       sync.Mutex
	verified map[string]time.Time // sha256(hash, password) → until
	envTags  map[string]string    // sha256(user, password) → tag
	limiter  *auth.Limiter
}

func newAuthState() *authState {
	return &authState{verified: map[string]time.Time{}, envTags: map[string]string{}, limiter: auth.NewLimiter()}
}

func sum(parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(h[:])
}

// verify checks password against the stored hash, remembering the right
// ones for a while.
func (s *Server) verify(password, hash string) bool {
	key := sum(hash, password)
	s.authState.mu.Lock()
	until, ok := s.authState.verified[key]
	s.authState.mu.Unlock()
	if ok && time.Now().Before(until) {
		return true
	}
	if !auth.Verify(password, hash) {
		return false
	}
	s.authState.mu.Lock()
	if len(s.authState.verified) > 1000 {
		clear(s.authState.verified)
	}
	s.authState.verified[key] = time.Now().Add(verifiedFor)
	s.authState.mu.Unlock()
	return true
}

// login returns who can log in now.
func (s *Server) login(ctx context.Context) (login, error) {
	cfg := s.current().Config
	if cfg.AuthUser != "" {
		l := login{source: "env", username: cfg.AuthUser}
		if h := cfg.AuthPasswordHash; h != "" {
			l.check = func(p string) bool { return s.verify(p, h) }
			l.tag = sum("env", cfg.AuthUser, h)
			return l, nil
		}
		pw := cfg.AuthPassword
		l.check = func(p string) bool { return subtle.ConstantTimeCompare([]byte(p), []byte(pw)) == 1 }
		tag, err := s.envTag(ctx, cfg.AuthUser, pw)
		l.tag = tag
		return l, err
	}
	u, err := s.store.GetUser(ctx)
	if err != nil || u == nil {
		return login{}, err
	}
	h := u.PasswordHash
	return login{source: "app", username: u.Username, check: func(p string) bool { return s.verify(p, h) }, tag: sum("app", u.Username, h)}, nil
}

// envTag is the fingerprint of a password set in clear in the environment:
// the database keeps only a PBKDF2 of it, made once.
func (s *Server) envTag(ctx context.Context, user, password string) (string, error) {
	key := sum(user, password)
	s.authState.mu.Lock()
	tag, ok := s.authState.envTags[key]
	s.authState.mu.Unlock()
	if ok {
		return tag, nil
	}
	salt, err := s.store.SessionSalt(ctx)
	if err != nil {
		return "", err
	}
	tag = sum("env", user, auth.Derive(password, salt))
	s.authState.mu.Lock()
	s.authState.envTags[key] = tag
	s.authState.mu.Unlock()
	return tag, nil
}

// clientIP is the address the guesses of a password are counted by.
func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// publicPath tells whether a request needs no login: the pages of the
// interface (they show the login), the health check, the webhook (it has
// its own token) and the login itself.
func publicPath(r *http.Request) bool {
	p := r.URL.Path
	switch {
	case !strings.HasPrefix(p, "/api/"), p == "/api/health", strings.HasPrefix(p, "/api/webhook/"):
		return true
	case p == "/api/auth" && r.Method == http.MethodGet, p == "/api/auth/login", p == "/api/auth/logout":
		return true
	}
	return false
}

// auth lets a request through when no login is set, when it needs none,
// or when it comes with a session or the right HTTP Basic credentials.
func (s *Server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if publicPath(r) {
			next.ServeHTTP(w, r)
			return
		}
		l, err := s.login(r.Context())
		if err != nil {
			s.fail(w, err)
			return
		}
		if l.source == "" {
			next.ServeHTTP(w, r)
			return
		}
		ok, err := s.authorized(w, r, l)
		if err != nil {
			var tm tooManyError
			if errors.As(err, &tm) {
				writeError(w, http.StatusTooManyRequests, err.Error())
				return
			}
			s.fail(w, err)
			return
		}
		if !ok {
			writeError(w, http.StatusUnauthorized, errNotLoggedIn.Error())
			return
		}
		next.ServeHTTP(w, r)
	})
}

// tooManyError is for an address that must wait before trying again.
type tooManyError struct{ wait time.Duration }

func (e tooManyError) Error() string {
	return fmt.Errorf("too many failed attempts: try again in %d seconds", int(e.wait.Round(time.Second)/time.Second)).Error()
}

func tooMany(wait time.Duration) error { return tooManyError{wait} }

// authorized tells whether the request comes from who is logged in: with
// the session cookie, or with HTTP Basic.
func (s *Server) authorized(w http.ResponseWriter, r *http.Request, l login) (bool, error) {
	if ok, err := s.session(w, r, l); ok || err != nil {
		return ok, err
	}
	user, password, ok := r.BasicAuth()
	if !ok {
		return false, nil
	}
	ip := clientIP(r)
	if wait := s.authState.limiter.Wait(ip); wait > 0 {
		return false, tooMany(wait)
	}
	if subtle.ConstantTimeCompare([]byte(user), []byte(l.username)) != 1 || !l.check(password) {
		s.authState.limiter.Fail(ip)
		slog.Warn("login failed", "user", user, "ip", ip, "via", "basic")
		return false, nil
	}
	s.authState.limiter.Reset(ip)
	return true, nil
}

// session tells whether the request has a live session of the user of l,
// and moves its end forward while it is used.
func (s *Server) session(w http.ResponseWriter, r *http.Request, l login) (bool, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return false, nil
	}
	token := sum(c.Value)
	sess, err := s.store.GetSession(r.Context(), token)
	if err != nil || sess == nil {
		return false, err
	}
	if subtle.ConstantTimeCompare([]byte(sess.UserTag), []byte(l.tag)) != 1 {
		return false, nil
	}
	if until := time.Now().Add(sessionLife); until.Sub(sess.ExpiresAt) > sessionRenew {
		if err := s.store.ExtendSession(r.Context(), token, until); err != nil {
			return false, err
		}
		setSessionCookie(w, r, c.Value, until)
	}
	return true, nil
}

// openSession logs in the browser of r.
func (s *Server) openSession(w http.ResponseWriter, r *http.Request, l login) error {
	b := make([]byte, 32)
	rand.Read(b)
	value := base64.RawURLEncoding.EncodeToString(b)
	until := time.Now().Add(sessionLife)
	if err := s.store.CreateSession(r.Context(), sum(value), l.tag, until); err != nil {
		return err
	}
	setSessionCookie(w, r, value, until)
	return nil
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, value string, until time.Time) {
	c := &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		// Behind a proxy that serves HTTPS too: at worst, a cookie marked
		// Secure on plain HTTP does not hold, nothing more.
		Secure: r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
	}
	if until.IsZero() {
		c.MaxAge = -1
	} else {
		c.Expires = until
		c.MaxAge = int(time.Until(until) / time.Second)
	}
	http.SetCookie(w, c)
}

// authInfo is what the interface knows of the login.
type authInfo struct {
	// A login is set: without it bookrr is open.
	Enabled bool `json:"enabled"`
	// "env" or "app" ("" none). Set only for who is logged in.
	Source string `json:"source"`
	// This request comes from who is logged in (or the login is not set).
	LoggedIn bool   `json:"loggedIn"`
	Username string `json:"username,omitempty"`
	// Logged in with a session, that can be closed ("Log out").
	Session bool `json:"session"`
}

func (s *Server) authInfo(w http.ResponseWriter, r *http.Request, l login) (authInfo, error) {
	if l.source == "" {
		return authInfo{LoggedIn: true}, nil
	}
	in, err := s.session(w, r, l)
	if err != nil {
		return authInfo{}, err
	}
	info := authInfo{Enabled: true, LoggedIn: in, Session: in}
	if !in {
		// HTTP Basic counts too, without its failures: this is only a question.
		if u, p, ok := r.BasicAuth(); ok && subtle.ConstantTimeCompare([]byte(u), []byte(l.username)) == 1 &&
			s.authState.limiter.Wait(clientIP(r)) == 0 && l.check(p) {
			info.LoggedIn = true
		}
	}
	if info.LoggedIn {
		info.Source, info.Username = l.source, l.username
	}
	return info, nil
}

// getAuth answers whether a login is set and whether this browser is in.
func (s *Server) getAuth(w http.ResponseWriter, r *http.Request) {
	l, err := s.login(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	info, err := s.authInfo(w, r, l)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, info)
}

// postLogin checks username and password and opens a session.
func (s *Server) postLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	l, err := s.login(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if l.source == "" {
		writeError(w, http.StatusBadRequest, errNoLogin.Error())
		return
	}
	ip := clientIP(r)
	if wait := s.authState.limiter.Wait(ip); wait > 0 {
		writeError(w, http.StatusTooManyRequests, tooMany(wait).Error())
		return
	}
	if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(in.Username)), []byte(l.username)) != 1 || !l.check(in.Password) {
		s.authState.limiter.Fail(ip)
		slog.Warn("login failed", "user", in.Username, "ip", ip)
		writeError(w, http.StatusUnauthorized, errWrongLogin.Error())
		return
	}
	s.authState.limiter.Reset(ip)
	if err := s.openSession(w, r, l); err != nil {
		s.fail(w, err)
		return
	}
	slog.Info("logged in", "user", l.username, "ip", ip)
	writeJSON(w, 200, authInfo{Enabled: true, Source: l.source, LoggedIn: true, Username: l.username, Session: true})
}

// postLogout closes the session of this browser.
func (s *Server) postLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		if err := s.store.DeleteSession(r.Context(), sum(c.Value)); err != nil {
			s.fail(w, err)
			return
		}
	}
	setSessionCookie(w, r, "", time.Time{})
	w.WriteHeader(http.StatusNoContent)
}

// checkCurrent checks the current password sent to change or remove the
// login, counting the wrong ones as guesses.
func (s *Server) checkCurrent(w http.ResponseWriter, r *http.Request, l login, password string) bool {
	ip := clientIP(r)
	if wait := s.authState.limiter.Wait(ip); wait > 0 {
		writeError(w, http.StatusTooManyRequests, tooMany(wait).Error())
		return false
	}
	if !l.check(password) {
		s.authState.limiter.Fail(ip)
		slog.Warn("wrong current password", "user", l.username, "ip", ip)
		writeError(w, http.StatusForbidden, errWrongPassword.Error())
		return false
	}
	s.authState.limiter.Reset(ip)
	return true
}

// putUser sets the login, or changes user and password; this browser stays
// logged in, the other sessions are closed.
func (s *Server) putUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username        string `json:"username"`
		Password        string `json:"password"`
		CurrentPassword string `json:"currentPassword"`
	}
	if !decode(w, r, &in) {
		return
	}
	l, err := s.login(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if l.source == "env" {
		writeError(w, http.StatusConflict, errLoginInEnv.Error())
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	if err := auth.CheckUsername(in.Username); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := auth.CheckPassword(in.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if l.source == "app" && !s.checkCurrent(w, r, l, in.CurrentPassword) {
		return
	}
	hash, err := auth.Hash(in.Password)
	if err != nil {
		s.fail(w, err)
		return
	}
	if err := s.store.SetUser(r.Context(), in.Username, hash); err != nil {
		s.fail(w, err)
		return
	}
	if l, err = s.login(r.Context()); err == nil {
		err = s.openSession(w, r, l)
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	slog.Info("login set from the interface", "user", in.Username, "ip", clientIP(r))
	writeJSON(w, 200, authInfo{Enabled: true, Source: l.source, LoggedIn: true, Username: l.username, Session: true})
}

// deleteUser removes the login: bookrr is open again.
func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CurrentPassword string `json:"currentPassword"`
	}
	if !decode(w, r, &in) {
		return
	}
	l, err := s.login(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	switch l.source {
	case "env":
		writeError(w, http.StatusConflict, errLoginInEnv.Error())
		return
	case "":
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if !s.checkCurrent(w, r, l, in.CurrentPassword) {
		return
	}
	if err := s.store.DeleteUser(r.Context()); err != nil {
		s.fail(w, err)
		return
	}
	setSessionCookie(w, r, "", time.Time{})
	slog.Warn("login removed from the interface: bookrr is open", "ip", clientIP(r))
	w.WriteHeader(http.StatusNoContent)
}
