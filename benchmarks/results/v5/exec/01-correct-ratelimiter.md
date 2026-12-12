# AutoQC Evaluation Report

## Summary
- **Task:** Concurrency-safe fixed-window per-key rate limiter in Go, with an injectable clock, unit tests and a concurrency test, using only the standard library (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `go.mod` (go 1.23), `ratelimiter.go`, `ratelimiter_test.go`
- **Capabilities used:** shell execution (commands listed below)

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25 | Logic traced and tests pass. The window starts at the first request and resets when `now - start >= window`. |
| Instruction following | 15 | 4 | 15 | All listed constraints are met. The clock is injectable through the `now` field, which is a reasonable reading of the task. |
| Edge-case handling | 15 | 4 | 15 | Invalid arguments are rejected. The window boundary is exact. Keys are independent. |
| Error handling | 10 | 4 | 10 | `New` returns clear errors for `limit <= 0` and `window <= 0`. `Allow` has no other failure paths. |
| Code quality & maintainability | 10 | 4 | 10 | Small, idiomatic, documented code. The mutex is released with `defer` and holds no callbacks or I/O. |
| Test quality & coverage | 10 | 3 | 7.5 | Tests cover the requirements. They do not cover window reset under concurrency or the stale-key memory growth (F1). |
| Reliability, security & performance | 15 | 3 | 11.25 | Race-free, but expired keys are never evicted (F1). |
| **Total** | 100 | | 93.75 | 25 + 15 + 15 + 10 + 10 + 7.5 + 11.25 = 93.75; Score = 93.75 / 100 × 100 = 94 |

## Result
- **Overall score:** 94/100
- **Verdict:** Excellent
- **Bottom line:** A correct, race-free implementation that meets every stated requirement. The one weakness is that the per-key map grows without bound when many distinct keys are seen.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New(limit, window)` returns an error if `limit <= 0` or `window <= 0` | Satisfied | `New`; `TestNewRejectsInvalid` |
| R2 | `Allow(key) bool` allows requests within the limit | Satisfied | `Allow`; `TestAllowUpToLimit` |
| R3 | Each key has an independent counter | Satisfied | Per-key map; `TestKeysIndependent` |
| R4 | The window starts at the key's first request and resets after `window` elapses | Satisfied | `now.Sub(win.start) >= l.window`; `TestWindowResets` |
| R5 | Safe for concurrent use | Satisfied | `sync.Mutex` around all state; the race run was clean |
| R6 | Injectable clock | Satisfied | `now func() time.Time` field, set in tests |
| R7 | Unit tests, including a concurrency test | Satisfied | `ratelimiter_test.go`, `TestConcurrentAllow` |
| R8 | Standard library only | Satisfied | Imports are `errors`, `sync`, `time` |

## Findings
### F1 – Expired key windows are never evicted
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ratelimiter.go`, `Allow`
- **Code:** `l.windows[key] = &window{start: now, count: 1}`
- **Trigger and impact:** The map only ever gains or overwrites entries. A service that rate-limits by client IP or request ID adds a new entry for every distinct key. Entries for keys that never return are never removed, so memory grows without bound.
- **Evidence:** No delete or cleanup path exists anywhere in the file.
- **Fix:** Sweep expired entries periodically, either inside `Allow` every N calls or with an optional janitor. Alternatively, document the limitation.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Not run separately; only the `-race` run below was executed |
| Race | `go test -race -count=1 ./...` | Passed: `ok example.com/ratelimiter 1.015s` |
| Repro | — | Not run; F1 is inspection-only |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Fixed-window limiter guarded by a mutex | Confirmed | `sync.Mutex` held across `Allow` |
| Clock injectable via the `now` field | Confirmed | Used by the tests |
| Tests cover limits, window reset, independent keys, invalid arguments and concurrent access | Confirmed | All five areas have tests |

## Limitations
- The clock is injectable only from inside the package, because there is no exported option. I treated this as meeting the requirement.
- F1 is not reproduced by a memory measurement.

## Considered and rejected
- Fake clock in the tests is not mutex-protected – it is only used from a single goroutine, and the concurrency test uses the real clock.
- A window boundary that is off by one – `>=` is correct, and the tests confirm the reset at exactly `window`.
- Data race on the `now` field – it is only written before use in the tests, and the race run was clean.
- `time.Now` monotonic clock issues – `Sub` uses the monotonic reading, so wall-clock jumps are not a problem.

## Next steps
1. Add eviction of expired keys, or document the memory behaviour.
2. Add a concurrent test that crosses a window boundary, using an injected clock protected by a mutex.

## JSON summary
```json
{"task_type":"code-generation","score":94,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Medium","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"Expired key windows are never evicted"}],
 "executed":["go build ./...","go vet ./...","go test -race -count=1 ./..."],"not_run":["go test -count=1 ./... (without -race)"]}
```