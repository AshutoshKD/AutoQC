# AutoQC Evaluation Report

## Summary
- **Task:** Go `ratelimiter` package with a concurrent-safe, per-key fixed-window limiter, an injectable clock and unit tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ratelimiter.go`, `ratelimiter_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25.00 | Logic traced: the window starts at the first request. `now.Sub(start) >= window` resets exactly at the boundary. `count >= limit` denies. Keys are independent. No correctness findings. |
| Instruction following | 15 | 4 | 15.00 | Signatures match, the clock is injectable through the unexported `now` field, and only the standard library is used. Tests are included. |
| Edge-case handling | 15 | 4 | 15.00 | `limit <= 0` and `window <= 0` are rejected. The boundary at exactly `window` elapsed is handled and tested. The empty key works as a normal key. |
| Error handling | 10 | 4 | 10.00 | Constructor validation returns descriptive errors. `Allow` has no failure paths. |
| Code quality & maintainability | 10 | 4 | 10.00 | Small, idiomatic, commented code. The `defer` unlock is correct. |
| Test quality & coverage | 10 | 3 | 7.50 | Tests cover invalid arguments, the limit, the reset boundary, key independence and exact-count concurrency. Gaps are in F2. |
| Reliability, security & performance | 15 | 3 | 11.25 | The mutex covers all shared state, and the clock is called under the lock, which is fine. Map growth is unbounded (F1). |
| **Total** | 100 | | 97.75 | Score = 97.75 / 100 × 100 = 98 |

## Result
- **Overall score:** 98/100
- **Verdict:** Excellent
- **Bottom line:** The implementation is correct and meets every stated requirement. The only notable weakness is that per-key state is never evicted, so memory grows with the number of distinct keys. The task did not ask for eviction.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New` returns an error for `limit <= 0` or `window <= 0` | Satisfied | `ratelimiter.go:26-31` |
| R2 | `Allow(key) bool` with a per-key independent counter | Satisfied | `ratelimiter.go:36-51` |
| R3 | Fixed window starts at the first request and resets after `window` | Satisfied | `ratelimiter.go:42-45` |
| R4 | Safe for concurrent use | Satisfied | `sync.Mutex` held for the whole of `Allow` |
| R5 | Injectable clock | Satisfied | `now` field, set in tests (`ratelimiter_test.go:22`) |
| R6 | Unit tests including a concurrency test | Satisfied | `TestConcurrentAllow` |
| R7 | Standard library only | Satisfied | Imports are `errors`, `sync`, `time` and test-only `sync/atomic` and `testing` |

## Findings
### F1 – Expired key entries are never evicted
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ratelimiter.go:41-43` / `Allow`
- **Code:** `l.windows[key] = &window{start: now, count: 1}`
- **Trigger and impact:** A long-running service calls `Allow` with a steady stream of unique keys, such as client IPs or request IDs. Each key adds a map entry that is never removed after its window expires, so memory grows without bound.
- **Evidence:** The map is only written to, and nothing deletes or sweeps entries. The task did not require eviction, so this is a robustness concern and not a requirement failure.
- **Fix:** Add a periodic or amortised sweep that deletes entries whose `now.Sub(start) >= window`. Alternatively, document the limitation.

### F2 – Test gaps
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ratelimiter_test.go`
- **Code:** `TestConcurrentAllow` uses the real clock with a one-hour window.
- **Trigger and impact:** No test covers concurrent use of multiple keys, per-key window offsets (key B's window starting later than key A's), or a reset under concurrency. A regression there would go unnoticed. The tests are only meaningful as a race check if run with `-race`.
- **Evidence:** Inspection of the five tests.
- **Fix:** Add a multi-key concurrent test and a test where two keys have staggered window starts. Run the suite with `-race`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | None | Not run – no Critical or High findings to reproduce |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Fixed-window limiter guarded by a mutex | Confirmed | `ratelimiter.go:17,37-38` |
| Clock injectable via the `now` field | Confirmed | `ratelimiter.go:20,32` |
| Tests cover limits, window reset, independent keys, invalid arguments and concurrent access | Confirmed | Five tests present, by inspection only. They were not executed. |

## Limitations
- Nothing was compiled or run. Compilation is only inspected. `atomic.Int64` is valid with Go 1.23.
- Test pass/fail and race-detector results are unverified.
- Go-specific checks were applied by inspection only.

## Considered and rejected
- Unsynchronised `fakeClock` in the tests – the fake clock is only used from the test goroutine, and the concurrency test uses the real clock.
- Clock monotonicity or going backwards – `time.Now` carries a monotonic reading, so `Sub` is safe.
- `Allow` holding the lock while it calls `l.now()` – the clock is cheap, and the injected clock is controlled by the caller.
- The unexported `now` field not being a public option – an in-package setter is a reasonable reading of "injectable for testing".
- Integer overflow of `count` – it is capped at `limit`.

## Next steps
1. Add eviction of expired keys, or document that memory grows with the number of distinct keys (F1).
2. Add multi-key concurrency and staggered-window tests, and run `go test -race` (F2).

## JSON summary
```json
{"task_type":"code-generation","score":98,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Medium","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"Expired key entries are never evicted"},
 {"id":"F2","severity":"Low","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test gaps"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```