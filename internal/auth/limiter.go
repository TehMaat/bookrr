package auth

import (
	"sync"
	"time"
)

// The guesses of a password: after FreeFails failures from the same address
// the address waits before trying again, twice as long at each failure, up
// to MaxWait. ForgetAfter without failures, the count starts again.
const (
	FreeFails   = 5
	FirstWait   = 30 * time.Second
	MaxWait     = 15 * time.Minute
	ForgetAfter = 15 * time.Minute
)

type Limiter struct {
	mu  sync.Mutex
	m   map[string]*tries
	now func() time.Time
}

type tries struct {
	fails int
	last  time.Time // last failure
	until time.Time // no try before
}

func NewLimiter() *Limiter { return &Limiter{m: map[string]*tries{}, now: time.Now} }

// Wait returns how long key must still wait before trying, 0 if it can try.
func (l *Limiter) Wait(key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.m[key]
	if t == nil {
		return 0
	}
	return max(t.until.Sub(l.now()), 0)
}

// Fail counts a failure of key and returns how long it must now wait.
func (l *Limiter) Fail(key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.m) > 10_000 {
		l.prune(now)
	}
	t := l.m[key]
	if t == nil || now.Sub(t.last) > ForgetAfter && !now.Before(t.until) {
		t = &tries{}
		l.m[key] = t
	}
	t.fails++
	t.last = now
	if t.fails > FreeFails {
		wait := FirstWait << min(t.fails-FreeFails-1, 10)
		t.until = now.Add(min(wait, MaxWait))
	}
	return max(t.until.Sub(now), 0)
}

// Reset forgets the failures of key, after a right password.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, key)
}

func (l *Limiter) prune(now time.Time) {
	for k, t := range l.m {
		if now.Sub(t.last) > ForgetAfter && !now.Before(t.until) {
			delete(l.m, k)
		}
	}
}
