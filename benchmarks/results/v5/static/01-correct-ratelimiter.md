# AutoQC Evaluation Report

## Summary
- **Task:** Go `ratelimiter` package with a concurrency-safe, per-key fixed-window limiter, an injectable clock, unit tests including a concurrency test, and standard library only (code-generation)
- **Input reviewed:** task.md, explanation.md, ratelimiter.go, ratelimiter_test.go, go.mod (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25 | The logic traces correctly: the window starts at the first request, `>= window` resets it, and the count is checked against the limit. No correctness findings. |
| Instruction following | 15 | 4 | 15 | The signatures match the task, only the standard library is used, and the clock is injectable through the `now` field. |
| Edge-case handling | 15 | 4 | 15 | Invalid `limit` and `window` are rejected. The exact window boundary and the limit boundary are handled and tested. |
| Error handling | 10 | 4 | 10 | `New` returns clear errors for both invalid arguments. `Allow` has no failure paths. |
| Code quality & maintainability | 10 | 4 | 10 | The code is small, idiomatic and clear, and the lock is released with `defer`. |
| Test quality & coverage | 10 | 3 | 7.5 | The tests cover the limit, reset, key independence, invalid arguments and a concurrent count of exactly 100. Minor gap: the concurrency test uses a single key, so it does not exercise the map across keys. |
| Reliability, security & performance | 15 | 3 | 11.25 | The mutex covers all shared state. Expired keys are never evicted (F1, potential risk). |
| **Total** | 100 | | 93.75 | 25 + 15 + 15 + 10 + 10 + 7.5 + 11.25 = 93.75; Score = 93.75 / 100 × 100 = 94 |

## Result
- **Overall score:** 94/100
- **Verdict:** Excellent
- **Bottom line:** The implementation is correct and meets every stated requirement, based on inspection only. Its one weakness is that the per-key map grows without bound when keys are high-cardinality.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New(limit, window)` returns an error if `limit <= 0` or `window <= 0` | Satisfied | ratelimiter.go:26-31 |
| R2 | `Allow(key)` returns true if the request is allowed in the current window | Satisfied | ratelimiter.go:36-51 |
| R3 | Each key has an independent counter | Satisfied | Per-key `map[string]*window`, ratelimiter.go:21 |
| R4 | Fixed window starting at the key's first request, reset after `window` elapses | Satisfied | ratelimiter.go:42-45 |
| R5 | Safe for concurrent use | Satisfied | `mu` is held for the whole of `Allow` |
| R6 | Injectable clock | Satisfied | `now` field. It is unexported, which is acceptable for in-package tests. |
| R7 | Unit tests including a concurrency test | Satisfied | ratelimiter_test.go |
| R8 | Standard library only | Satisfied | Imports are errors, sync, time, sync/atomic and testing. |
| R9 (implied) | Expired entries must not be counted | Satisfied | An elapsed window is replaced by a fresh one. |

## Findings
### F1 – Expired keys are never evicted, so memory grows without bound
- **Severity:** Medium · **Evidence:** Potential risk · **Dimension:** Reliability, security & performance
- **Location:** `ratelimiter.go:41-43` / `Allow`
- **Code:** `l.windows[key] = &window{start: now, count: 1}`
- **Trigger and impact:** A long-running service calls `Allow` with many distinct keys, for example client IPs or user IDs. Entries are only overwritten when the same key returns, so the map grows with the number of distinct keys ever seen. The task did not require eviction, which is why this is only a potential risk.
- **Evidence:** There is no deletion anywhere in the file, and no cleanup goroutine or sweep.
- **Fix:** Add periodic or amortised eviction of windows whose `now.Sub(start) >= window`, or document the limitation.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | None | Not run – no High or Critical findings |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Fixed-window limiter guarded by a mutex | Confirmed | `sync.Mutex` held across all of `Allow`. |
| Clock injectable via the `now` field | Confirmed | Used in `Allow` and replaced in the tests. |
| Tests cover limits, reset, independent keys, invalid arguments and concurrent access | Confirmed | By reading the tests. They were not run. |

## Limitations
- Nothing was compiled or run, so compilation and test passes are unverified. The code looks syntactically valid. `atomic.Int64` is available in Go 1.19 and later, and go.mod says 1.23.
- Language-specific checks are Go-only in this version of AutoQC. That does not limit this review, because the submission is Go.

## Considered and rejected
- Data race on the `now` field – it is only reassigned in the tests before any goroutines start, and the concurrency test uses the real clock.
- Clock injection is only possible in-package – this is a reasonable reading of "injectable for testing", so it is Low at most.
- Clock going backwards – `now.Sub(start)` would be negative, so the window just stays open. This is not required behaviour.
- Pointer-valued map entries – the map is accessed only under the lock, so there is no aliasing hazard.

## Next steps
1. Run `go vet` and `go test -race -count=1 ./...` to confirm the build and tests pass.
2. Add eviction of expired keys, or document that memory grows with the number of distinct keys.

## JSON summary
```json
{"task_type":"code-generation","score":94,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Medium","evidence":"Potential risk","dimension":"Reliability, security & performance","title":"Expired keys are never evicted, so memory grows without bound"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```