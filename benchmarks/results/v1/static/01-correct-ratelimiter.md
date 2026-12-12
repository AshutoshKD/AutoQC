# AutoQC Evaluation Report

## Summary
- **Task:** Go fixed-window per-key rate limiter, concurrency-safe, with an injectable clock and unit tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ratelimiter.go`, `ratelimiter_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 90/100
- **Verdict:** Excellent
- **Bottom line:** The implementation is correct and simple. A single mutex guards all state, and the window logic matches the spec, including the boundary where exactly `window` has elapsed. The weaknesses are minor. The clock can only be injected from in-package tests, and expired keys are never evicted from the map. Nothing was compiled or run.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New(limit, window)` returns an error if `limit <= 0` or `window <= 0` | Satisfied | `ratelimiter.go:26-31` |
| R2 | `Allow(key) bool` with an independent counter per key | Satisfied | `ratelimiter.go:36-51`, per-key `windows` map |
| R3 | The window starts at the key's first request and resets once `window` has elapsed | Satisfied | `ratelimiter.go:42` (`now.Sub(win.start) >= l.window` creates a new window starting at `now`) |
| R4 | Safe for concurrent use | Satisfied | `mu` is held with `defer` across all reads and writes (`:37-38`) |
| R5 | Clock injectable for testing | Partial | The `now` field is unexported and there is no option or setter (F1) |
| R6 | Unit tests, including a concurrency test | Satisfied | `ratelimiter_test.go`, `TestConcurrentAllow` |
| R7 | Standard library only | Satisfied | Imports are `errors`, `sync`, `time`, and `sync/atomic` in the tests |
| R8 (implied) | Denied requests don't extend or alter the window | Satisfied | The deny path at `:46-48` does not mutate state |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25.00 | The logic traces correctly, including the boundary and the reset. |
| Instruction following | 15 | 3 | 11.25 | The clock is injectable only in-package (F1). |
| Edge-case handling | 15 | 4 | 15.00 | Zero and negative arguments are rejected. The exact-boundary reset is correct and tested. The empty-string key works as an ordinary key. |
| Error handling | 10 | 4 | 10.00 | Invalid arguments return descriptive errors. There are no other failure paths. |
| Code quality & maintainability | 10 | 4 | 10.00 | Idiomatic, small and documented. |
| Test quality & coverage | 10 | 3 | 7.50 | Good coverage. Minor gaps are listed in F3. |
| Reliability, security & performance | 15 | 3 | 11.25 | No race or deadlock is visible. Memory grows without bound (F2, Potential risk). |
| **Total** | 100 | | 90.00 | Score = 90.00 / 100 × 100 = 90 |

## Findings
### F1 – Clock is injectable only from within the package
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `ratelimiter.go:20,32`
- **Code:** `now func() time.Time` (unexported), set to `time.Now` in `New`
- **Trigger and impact:** Tests in an external package (`ratelimiter_test`) or a consumer's own tests cannot substitute a clock. They have to use real sleeps. The in-package tests work, which is why this is Low.
- **Evidence:** There is no exported constructor option, setter, or `NewWithClock`. The tests assign `l.now` directly (`ratelimiter_test.go:22`).
- **Fix:** Add `NewWithClock(limit, window, now func() time.Time)`, or a functional option, and have `New` delegate to it.

### F2 – Per-key state is never evicted
- **Severity:** Low · **Evidence:** Potential risk · **Dimension:** Reliability, security & performance
- **Location:** `Limiter.windows`, `Allow`
- **Code:** `l.windows[key] = &window{...}`
- **Trigger and impact:** A long-running service that calls `Allow` with many distinct keys, such as per-IP keys, keeps one map entry per key forever. Expired windows are only overwritten if the same key returns. Memory grows without bound. The task doesn't ask for eviction, so this is a risk and not a defect.
- **Evidence:** The map has no delete path or sweep.
- **Fix:** Delete expired entries opportunistically, for example by sweeping a bounded number of entries every N calls. Alternatively, run a periodic cleanup goroutine with a `Close` method.

### F3 – Test gaps
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ratelimiter_test.go`
- **Trigger and impact:** The concurrency test uses a single key, the real clock and a 1-hour window. It never exercises concurrent calls across several keys or across a window reset. Nothing tests that a denied request leaves the window start unchanged. Nothing tests that a reset on one key leaves the other keys unaffected. The count assertion (exactly 100) is strong, but a bug in multi-key locking would not be caught.
- **Evidence:** There are five tests. None combine the fake clock with goroutines. `fakeClock` is unsynchronised, so it could not be used concurrently as written.
- **Fix:** Add a multi-key concurrent test. Add a mutex-protected fake clock if clock advancement is to be tested under concurrency.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | n/a | No High or Critical findings to reproduce |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Fixed-window limiter guarded by a mutex | Confirmed | `ratelimiter.go:17,37-38` |
| Clock is injectable via the `now` field | Confirmed, with a caveat | It works in-package only (F1) |
| Tests cover limits, window reset, independent keys, invalid arguments and concurrent access | Confirmed | All five areas are present in the test file |

## Limitations
- Nothing was compiled or run. Compilation and test passing are inferred from reading the code. The code looks syntactically valid, and `atomic.Int64` is available from Go 1.19.
- Race-detector results are unknown.
- Behaviour on a non-monotonic clock was not assessed. `time.Time` values from `time.Now` carry a monotonic reading, so `Sub` is safe in production.

## Considered and rejected
- Lock held while calling `l.now()` – the call is cheap and non-blocking. Holding the lock gives a consistent time and ordering, so this is not a defect.
- Boundary off-by-one at `>=` – a reset at exactly `window` elapsed matches "resets once window has elapsed", and `TestWindowResets` covers it.
- Overflow of `count` – it is capped at `limit`, so it cannot overflow.
- Data race on `l.now` assignment in tests – the assignment happens before any goroutine is started.
- Unsynchronised `fakeClock` – it is used only from a single goroutine in the tests that use it.

## Next steps
1. Export a way to inject the clock (F1).
2. Add eviction of expired keys, or document the memory behaviour (F2).
3. Add a multi-key concurrent test and run `go test -race` (F3).

## JSON summary
```json
{"task_type":"code-generation","score":90,"verdict":"Excellent","provisional":false,
 "findings":[
  {"id":"F1","severity":"Low","evidence":"Identified through inspection","dimension":"Instruction following","title":"Clock injectable only from within the package"},
  {"id":"F2","severity":"Low","evidence":"Potential risk","dimension":"Reliability, security & performance","title":"Per-key state is never evicted"},
  {"id":"F3","severity":"Low","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test gaps"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```