package ratelimiter

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTest(t *testing.T, limit int, w time.Duration) (*Limiter, *fakeClock) {
	t.Helper()
	l, err := New(limit, w)
	if err != nil {
		t.Fatal(err)
	}
	c := &fakeClock{t: time.Unix(1000, 0)}
	l.now = c.now
	return l, c
}

func TestNewRejectsInvalid(t *testing.T) {
	for _, tc := range []struct {
		limit int
		w     time.Duration
	}{{0, time.Second}, {-1, time.Second}, {1, 0}, {1, -time.Second}} {
		if _, err := New(tc.limit, tc.w); err == nil {
			t.Errorf("New(%d, %v) = nil error, want error", tc.limit, tc.w)
		}
	}
}

func TestAllowUpToLimit(t *testing.T) {
	l, _ := newTest(t, 3, time.Second)
	for i := 0; i < 3; i++ {
		if !l.Allow("a") {
			t.Fatalf("request %d denied, want allowed", i+1)
		}
	}
	if l.Allow("a") {
		t.Fatal("4th request allowed, want denied")
	}
}

func TestWindowResets(t *testing.T) {
	l, c := newTest(t, 1, time.Second)
	if !l.Allow("a") {
		t.Fatal("first denied")
	}
	c.advance(999 * time.Millisecond)
	if l.Allow("a") {
		t.Fatal("allowed before window elapsed")
	}
	c.advance(time.Millisecond)
	if !l.Allow("a") {
		t.Fatal("denied after window elapsed")
	}
}

func TestKeysIndependent(t *testing.T) {
	l, _ := newTest(t, 1, time.Second)
	if !l.Allow("a") || !l.Allow("b") {
		t.Fatal("independent keys should both be allowed")
	}
	if l.Allow("a") {
		t.Fatal("second request for a allowed")
	}
}

func TestConcurrentAllow(t *testing.T) {
	l, err := New(100, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var allowed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				if l.Allow("k") {
					allowed.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	if got := allowed.Load(); got != 100 {
		t.Fatalf("allowed %d requests, want exactly 100", got)
	}
}
