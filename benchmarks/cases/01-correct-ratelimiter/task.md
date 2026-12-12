# Task given to the AI model
Write a Go package `ratelimiter` with a fixed-window rate limiter that is safe for concurrent use.

- `func New(limit int, window time.Duration) (*Limiter, error)` — return an error if `limit <= 0` or `window <= 0`.
- `func (l *Limiter) Allow(key string) bool` — returns true if the request for `key` is allowed in the current window, false otherwise. Each key has an independent counter.
- Windows are fixed: a key's window starts at its first request and resets once `window` has elapsed.
- Must be safe for concurrent use from many goroutines.
- Make the clock injectable for testing.
- Include unit tests, including a concurrency test.
- Standard library only.
