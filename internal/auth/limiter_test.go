package auth

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	clock := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	l := NewLimiter()
	l.now = func() time.Time { return clock }
	const ip = "192.0.2.7"
	for i := 0; i < FreeFails; i++ {
		if w := l.Fail(ip); w != 0 {
			t.Fatalf("failure %d waits %v", i+1, w)
		}
	}
	if w := l.Fail(ip); w != FirstWait {
		t.Fatalf("first wait %v", w)
	}
	if l.Wait(ip) != FirstWait || l.Wait("198.51.100.1") != 0 {
		t.Fatal("wait")
	}
	clock = clock.Add(FirstWait)
	if l.Wait(ip) != 0 {
		t.Fatal("still waiting")
	}
	if w := l.Fail(ip); w != 2*FirstWait {
		t.Fatalf("second wait %v", w)
	}
	for i := 0; i < 20; i++ {
		l.Fail(ip)
	}
	if w := l.Wait(ip); w != MaxWait {
		t.Fatalf("max wait %v", w)
	}
	// Forgotten after a quiet while; a right password forgets at once.
	clock = clock.Add(MaxWait + ForgetAfter + time.Second)
	if w := l.Fail(ip); w != 0 {
		t.Fatalf("after a while: %v", w)
	}
	l.Reset(ip)
	if l.Wait(ip) != 0 || len(l.m) != 0 {
		t.Fatal("reset")
	}
}
