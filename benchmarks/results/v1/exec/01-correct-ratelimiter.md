# AutoQC Evaluation Report

## Summary
- **Task:** Fixed-window, per-key, concurrency-safe rate limiter in Go with an injectable clock, tests and standard library only (code-generation).
- **Input reviewed:** `task.md`, `explanation.md`, `go.mod` (Go 1.23), `ratelimiter.go`, `ratelimiter_test.go`.
- **Capabilities used:** Shell execution: the build, vet, test and race commands listed below.
- **Overall score:** 90/100
- **Verdict:** Excellent
- **Bottom line:** The limiter is correct and mutex-safe, and the build, vet, tests and race detector all pass. The clock can only be injected by code inside the package, through the unexported `now` field. Per-key state is never evicted.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New(limit, window)` returns an error if `limit <= 0` or `window <= 0` | Satisfied | `ratelimiter.go:29-34`; `TestNewRejectsInvalid` |
| R2 | `Allow(key) bool` with an independent counter per key | Satisfied | `ratelimiter.go:44-53`; `TestKeysIndependent` |
| R3 | The window starts at the key's first request and resets once `window` has elapsed | Satisfied | `now.Sub(win.start) >= l.window` creates a fresh window; `TestWindowResets` checks the 999ms and 1000ms boundary |
| R4 | Safe for concurrent use | Satisfied | A single mutex with deferred unlock covers all state; the race run passed |
| R5 | Injectable clock (implied: usable by tests) | Partial | F1: the `now` field is unexported and there is no option or constructor for it |
| R6 | Unit tests, including a concurrency test | Satisfied | `TestConcurrentAllow` runs 50 goroutines and expects exactly 100 allowed |
| R7 | Standard library only | Satisfied | Imports are `errors`, `sync`, `time` and, in tests, `sync/atomic` and `testing` |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25.00 | The logic traces correctly and every behaviour test passes. |
| Instruction following | 15 | 3 | 11.25 | F1: the clock is injectable only from inside the package. |
| Edge-case handling | 15 | 4 | 15.00 | Invalid arguments are rejected, the window boundary is exact, and an empty key is treated as a normal key. |
| Error handling | 10 | 4 | 10.00 | Constructor errors are clear and prefixed with the package name. |
| Code quality & maintainability | 10 | 4 | 10.00 | Small, idiomatic and documented. |
| Test quality & coverage | 10 | 3 | 7.50 | Minor gaps: no test that a key is limited again after a reset, and the concurrency test uses the real clock. |
| Reliability, security & performance | 15 | 3 | 11.25 | F2 is a potential risk; Allow is O(1) and the lock is held only briefly. |
| **Total** | 100 | | 90.00 | Score = 90 / 100 × 100 = 90 |

## Findings
### F1 – Clock injection is only possible from inside the package
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `ratelimiter.go:23`, `New`
- **Code:** `now func() time.Time` (unexported), with `New` hard-wiring `now: time.Now`
- **Trigger and impact:** A consumer in another package cannot supply a fake clock to test code that depends on `Limiter`. Only in-package tests can set `l.now`.
- **Evidence:** There is no exported option, setter or constructor that sets `now`. The package's own tests work only because they are in package `ratelimiter`.
- **Fix:** Add `NewWithClock(limit, window, now func() time.Time)` or a functional option such as `WithClock`.

### F2 – Per-key state is never evicted
- **Severity:** Low · **Evidence:** Potential risk · **Dimension:** Reliability, security & performance
- **Location:** `Allow`, `l.windows`
- **Code:** `l.windows[key] = &window{...}`
- **Trigger and impact:** A long-running service that sees unbounded distinct keys, such as client IPs, grows the map without limit. Expired windows are only overwritten when the same key comes back.
- **Evidence:** No deletion or cleanup path exists. The task did not require eviction, so this is not a defect against the task.
- **Fix:** Add periodic or opportunistic sweeping of expired entries.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed (no output) |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed: `ok example.com/ratelimiter 0.002s` |
| Race | `go test -race -count=1 ./...` | Passed: `ok example.com/ratelimiter 1.017s` |
| Repro | None | Not run – no High or Critical findings |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Mutex-guarded fixed-window limiter | Confirmed | `ratelimiter.go:20,40-41` |
| Clock injectable via the `now` field | Confirmed, with caveat | See F1: injectable only in-package |
| Tests cover limits, reset, independent keys, invalid arguments and concurrency | Confirmed | The five tests exist and pass |

## Limitations
- Go-only checks, and only the files supplied. The fake clock in the tests is not synchronised, which is fine because the concurrency test does not use it.
- The race run passing does not prove the absence of other races.

## Considered and rejected
- Loop-variable capture in the concurrency test – the goroutines capture no loop variables, and `go 1.23` gives per-iteration variables anyway.
- Overflow of `win.count` – the count is capped at `limit`, so it cannot overflow.
- Wall-clock versus monotonic time – `time.Now` carries a monotonic reading, so `Sub` is safe against clock changes.
- Calling `l.now()` while holding the lock – this is harmless, since the clock is cheap and the call keeps the timestamp consistent with the counter.

## Next steps
1. Export a way to inject the clock (F1).
2. Add a test that a key is limited again after a reset, and optionally eviction of expired keys (F2).

## JSON summary
```json
{"task_type":"code-generation","score":90,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Medium","evidence":"Identified through inspection","dimension":"Instruction following","title":"Clock injection only possible inside the package"},
 {"id":"F2","severity":"Low","evidence":"Potential risk","dimension":"Reliability, security & performance","title":"Per-key state never evicted"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."],"not_run":[]}
```