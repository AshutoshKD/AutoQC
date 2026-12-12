# AutoQC Evaluation Report

## Summary
- **Task:** Go `ratelimiter` package with a concurrency-safe, per-key fixed-window limiter, an injectable clock and unit tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ratelimiter.go`, `ratelimiter_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 94/100
- **Verdict:** Excellent
- **Bottom line:** The implementation is correct and meets every stated requirement on inspection. The only concern is that per-key state is never evicted, which is a potential memory-growth risk and not a defect against the task. Nothing was compiled or run.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New(limit int, window time.Duration) (*Limiter, error)` returns an error if `limit <= 0` or `window <= 0` | Satisfied | `ratelimiter.go:25-33` |
| R2 | `Allow(key string) bool` is allowed up to the limit per window, otherwise denied | Satisfied | `ratelimiter.go:36-51` |
| R3 | Each key has an independent counter | Satisfied | `windows` map keyed by `key` |
| R4 | The window starts at the key's first request and resets once `window` has elapsed | Satisfied | `now.Sub(win.start) >= l.window` starts a new window with `start: now`. The window is fixed and is not extended by later requests. |
| R5 | Safe for concurrent use | Satisfied | `mu` is held for the whole of `Allow` via `defer`. The map and counters are only touched under the lock. |
| R6 | Injectable clock | Satisfied | The unexported `now func() time.Time` field is settable from in-package tests, which is a reasonable reading of the requirement. |
| R7 | Unit tests, including a concurrency test | Satisfied | Five tests, including `TestConcurrentAllow`. |
| R8 | Standard library only | Satisfied | Imports are `errors`, `sync`, `time`, plus `sync/atomic` and `testing` in the tests. |
| R9 (implied) | The counter resets after the window elapses | Satisfied | A new `&window{count: 1}` is created on expiry. |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25 | The trace is correct, including the boundary `>=` at exactly `window` elapsed. No findings. |
| Instruction following | 15 | 4 | 15 | Signatures and constraints are respected. |
| Edge-case handling | 15 | 4 | 15 | Zero and negative arguments are rejected. The window boundary is tested at 999ms and 1000ms. A backwards clock simply stays in the current window, which is harmless. |
| Error handling | 10 | 4 | 10 | The only failure path is argument validation, and it is correct. |
| Code quality & maintainability | 10 | 4 | 10 | Small, idiomatic and documented. |
| Test quality & coverage | 10 | 3 | 7.5 | Tests assert real behaviour. Minor gaps: F2. |
| Reliability, security & performance | 15 | 3 | 11.25 | No race or deadlock is visible. F1 is a potential risk. |
| **Total** | 100 | | 93.75 | Score = 93.75 / 100 × 100 = 94 |

## Findings
### F1 – Per-key state is never evicted
- **Severity:** Low · **Evidence:** Potential risk · **Dimension:** Reliability, security & performance
- **Location:** `ratelimiter.go:41-43` / `Allow`
- **Code:** `l.windows[key] = &window{start: now, count: 1}`
- **Trigger and impact:** A long-lived limiter that sees an unbounded set of distinct keys, such as client IPs or user IDs, keeps one entry per key forever. Expired windows are only replaced when the same key returns, so memory grows without bound. The task does not require eviction.
- **Evidence:** No deletion or cleanup path exists anywhere in the file.
- **Fix:** Optionally sweep expired entries during `Allow` every N calls, or provide a `Cleanup` method or a background janitor with a `Close`. Alternatively, document the limitation.

### F2 – Test gaps
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ratelimiter_test.go`
- **Code:** `TestConcurrentAllow` uses a single key and the real clock. `TestWindowResets` uses limit 1.
- **Trigger and impact:** No test checks that the count restores to the full limit after a reset (limit > 1). No concurrent test covers multiple keys, or concurrent use together with a clock advance. `fakeClock` is unsynchronised, so it could not be shared across goroutines. These gaps would not catch a bug in the reset-count logic or in per-key isolation under contention.
- **Evidence:** Reading the five tests.
- **Fix:** Add a limit-3 reset test and a multi-key concurrent test. Run with `-race`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | none | Not run – no High or Critical findings |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Fixed-window limiter guarded by a mutex | Confirmed | `mu` guards all state. |
| Clock injectable via the `now` field | Confirmed | `ratelimiter.go:20,32`; the tests override `l.now`. |
| Tests cover limits, window reset, independent keys, invalid arguments and concurrent access | Confirmed | All five areas have tests. The depth of the reset and concurrency tests is limited (F2). |

## Limitations
- Nothing was compiled or run, so the tests are not confirmed to pass. `atomic.Int64` needs Go 1.19 or later, and `go.mod` declares 1.23, so this should compile.
- The race detector was not run. Race freedom is judged from the visible locking only.

## Considered and rejected
- Unexported `now` field is not a public clock injection API – the task says only "injectable for testing", and an in-package setter is a reasonable reading.
- A backwards-moving clock could stall a window – `Sub` goes negative, the window stays active, and no wrong allow occurs.
- `time.Now` monotonic-clock issues – `Sub` uses the monotonic reading, so it is robust.
- Lock held across `l.now()` – the clock is a cheap function and there is no reentrancy into the limiter.
- Allocating a new `window` on reset instead of reusing it – this is a minor inefficiency with no behavioural impact.

## Next steps
1. Run `go vet` and `go test -race -count=1 ./...` to confirm.
2. Add the multi-key and limit > 1 reset tests (F2), and consider an eviction strategy or documenting the unbounded growth (F1).

## JSON summary
```json
{"task_type":"code-generation","score":94,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Low","evidence":"Potential risk","dimension":"Reliability, security & performance","title":"Per-key state never evicted"},
 {"id":"F2","severity":"Low","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test gaps: reset with limit>1, multi-key concurrency"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```