# AutoQC Evaluation Report

## Summary
- **Task:** Go `ratelimiter` package with a concurrency-safe, per-key fixed-window limiter, an injectable clock and unit tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ratelimiter.go`, `ratelimiter_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only (execution not permitted)
- **Overall score:** 94/100
- **Verdict:** Excellent
- **Bottom line:** The implementation matches the spec and is correctly mutex-guarded, and the tests are sound. One Medium concern remains: the per-key map is never pruned, so memory grows with the number of distinct keys. Nothing was compiled or run.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New(limit int, window time.Duration) (*Limiter, error)` signature | Satisfied | `ratelimiter.go:25` |
| R2 | Error if `limit <= 0` or `window <= 0` | Satisfied | `ratelimiter.go:26-31`, `TestNewRejectsInvalid` |
| R3 | `Allow(key string) bool` with an independent counter per key | Satisfied | `ratelimiter.go:36-51`, `TestKeysIndependent` |
| R4 | Window starts at the key's first request and resets once `window` has elapsed | Satisfied | `now.Sub(win.start) >= l.window` creates a new window starting at `now`, `ratelimiter.go:42-43`. The boundary is tested in `TestWindowResets`. |
| R5 | Safe for concurrent use | Satisfied | `mu` is held for the whole of `Allow` via `defer`, and the map and counters are only touched under it. |
| R6 | Injectable clock | Satisfied | The unexported `now` field is settable from in-package tests, and the tests use it. A public option was not required. |
| R7 | Unit tests, including a concurrency test | Satisfied | Five tests, including `TestConcurrentAllow` (50 goroutines × 10 calls, exactly 100 allowed). |
| R8 | Standard library only | Satisfied | Imports are `errors`, `sync`, `time` (plus `sync/atomic` and `testing` in the tests). |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25.00 | The logic traces correctly for first request, within limit, at limit, and window expiry. No correctness findings. |
| Instruction following | 15 | 4 | 15.00 | All signatures and constraints are met. |
| Edge-case handling | 15 | 4 | 15.00 | Invalid limit and window are rejected. The exact window boundary uses `>=` and is tested. |
| Error handling | 10 | 4 | 10.00 | Both invalid-argument paths return descriptive errors. There are no other failure paths. |
| Code quality & maintainability | 10 | 4 | 10.00 | Small, idiomatic and documented. |
| Test quality & coverage | 10 | 3 | 7.50 | Tests assert real behaviour, but two cases are untested: the window is anchored to the first request rather than sliding, and keys expire independently (F2). |
| Reliability, security & performance | 15 | 3 | 11.25 | There is no race and the critical section is O(1). The map is never pruned (F1, Medium), which on its own does not cap the rating. |
| **Total** | 100 | | 93.75 | Score = 93.75 / 100 × 100 = 94 |

## Findings
### F1 – Per-key state is never evicted
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ratelimiter.go:41-43` / `Allow`
- **Code:** `l.windows[key] = &window{start: now, count: 1}`
- **Trigger and impact:** If keys are unbounded (for example client IPs or user IDs), a long-lived limiter keeps an entry for every key ever seen. Memory grows without limit. The task did not require eviction, so this is not a spec violation.
- **Evidence:** The only writes to `l.windows` replace or insert an entry, and `delete` is never called.
- **Fix:** Add periodic or lazy cleanup of expired entries, for example a sweep inside `Allow` every N calls, or an exported `Cleanup`/background janitor.

### F2 – Tests omit a case for the fixed-window anchoring behaviour
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ratelimiter_test.go`
- **Code:** `TestWindowResets` covers a single reset with limit 1.
- **Trigger and impact:** A regression to sliding-window or global-window semantics might not be caught. Nothing tests that a new window starts at the first request after expiry rather than on a fixed grid, or that keys with different start times expire independently.
- **Evidence:** No test advances the clock to a mid-window offset and then checks the next window's expiry time.
- **Fix:** Add a test with two keys started at different times, and a multi-window sequence with limit > 1.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | n/a | Not run – no High or Critical findings |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Fixed-window limiter guarded by a mutex | Confirmed | `sync.Mutex` with `defer Unlock` in `Allow`. |
| Clock injectable via the `now` field | Confirmed | Used by the tests. |
| Tests cover limits, reset, independent keys, invalid args and concurrent access | Confirmed | By inspection of the test file. Passing was not verified by execution. |

## Limitations
- Nothing was compiled or run, so compile and test success is unverified. By inspection the code is syntactically and type correct, and `atomic.Int64` is available in Go 1.23.
- Race-detector behaviour was not exercised. By inspection, `fakeClock` is only used from a single goroutine, and `TestConcurrentAllow` uses the real clock.
- Language-specific checks are Go-only in this version, and this is Go code.

## Considered and rejected
- `time.Now` monotonic clock and wall-clock jumps – `Sub` uses the monotonic reading, so this is not a defect.
- Window anchored at the first request rather than a global grid – this is exactly what the task specifies.
- The unexported `now` field is not a public clock option – the "injectable" requirement is met for in-package tests, so a preferred alternative design is not a violation.
- Counter or limit overflow – the count is capped at `limit` and never exceeds it.
- The concurrency test depends on `time.Hour` not elapsing – the real window is an hour, so there is no realistic flake.

## Next steps
1. Add eviction of expired keys, or document that keys must be bounded (F1).
2. Add tests for multi-window sequences and per-key window offsets (F2).
3. Run `go test -race -count=1 ./...` to confirm.

## JSON summary
```json
{"task_type":"code-generation","score":94,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Medium","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"Per-key state is never evicted"},
 {"id":"F2","severity":"Low","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit a case for the fixed-window anchoring behaviour"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```