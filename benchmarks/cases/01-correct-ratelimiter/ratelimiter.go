// Package ratelimiter provides a fixed-window, per-key rate limiter.
package ratelimiter

import (
	"errors"
	"sync"
	"time"
)

type window struct {
	start time.Time
	count int
}

// Limiter allows at most limit requests per key in each fixed window.
type Limiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	now     func() time.Time
	windows map[string]*window
}

// New returns a Limiter. limit and window must be positive.
func New(limit int, w time.Duration) (*Limiter, error) {
	if limit <= 0 {
		return nil, errors.New("ratelimiter: limit must be positive")
	}
	if w <= 0 {
		return nil, errors.New("ratelimiter: window must be positive")
	}
	return &Limiter{limit: limit, window: w, now: time.Now, windows: make(map[string]*window)}, nil
}

// Allow reports whether a request for key is allowed now.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	win, ok := l.windows[key]
	if !ok || now.Sub(win.start) >= l.window {
		l.windows[key] = &window{start: now, count: 1}
		return true
	}
	if win.count >= l.limit {
		return false
	}
	win.count++
	return true
}
