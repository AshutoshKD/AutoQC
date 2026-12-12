# AutoQC Evaluation Report

## Summary
- **Task:** Concurrency-safe, per-key fixed-window rate limiter in Go with an injectable clock and tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `go.mod` (go 1.23), `ratelimiter.go`, `ratelimiter_test.go`
- **Capabilities used:** shell execution (`go build`, `go vet`, `go test -race`)

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25.00 | Window start, the `>=` reset boundary and per-key counters are correct. The tests pass. |
| Instruction following | 15 | 4 | 15.00 | Signatures, error cases, standard library only, injectable clock and tests are all present. |
| Edge-case handling | 15 | 4 | 15.00 | `limit<=0` and `window<=0` are rejected. The exact-boundary reset is tested. |
| Error handling | 10 | 4 | 10.00 | Invalid arguments return descriptive errors. There are no other failure paths. |
| Code quality & maintainability | 10 | 4 | 10.00 | Short, idiomatic code with `defer` unlock and doc comments. |
| Test quality & coverage | 10 | 4 | 10.00 | Tests cover limit, reset boundary, key independence, invalid arguments and an exact-count concurrency test. They pass under `-race`. |
| Reliability, security & performance | 15 | 3 | 11.25 | The mutex is correct. F1 (Potential risk) notes that expired keys are never evicted. |
| **Total** | 100 | | 96.25 | Score = 96.25 / 100 × 100 = 96 |

## Result
- **Overall score:** 96/100
- **Verdict:** Excellent
- **Bottom line:** The submission is correct, race-free and well tested, and it meets every stated requirement. The only concern is that the per-key map is never cleaned up, which the task did not require.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New` signature, with an error for `limit<=0` or `window<=0` | Satisfied | `ratelimiter.go:25-33`; `TestNewRejectsInvalid` |
| R2 | `Allow(key) bool` with independent per-key counters | Satisfied | `ratelimiter.go:36-51`; `TestKeysIndependent` |
| R3 | The window starts at the first request and resets once `window` has elapsed | Satisfied | `now.Sub(win.start) >= l.window` at line 42; `TestWindowResets` checks 999ms and 1000ms |
| R4 | Safe for concurrent use | Satisfied | `l.mu` is held for the whole of `Allow`; `-race` passed |
| R5 | Injectable clock | Satisfied | Unexported `now` field, set by in-package tests |
| R6 | Unit tests, including a concurrency test | Satisfied | `TestConcurrentAllow` runs 50 goroutines × 10 calls and asserts exactly 100 allowed |
| R7 | Standard library only | Satisfied | Imports are `errors`, `sync`, `time` (plus `sync/atomic` and `testing` in tests) |
| R8 (implied) | A reset must not let requests through early | Satisfied | A new window is created only when the elapsed time is `>= window` |

## Findings
### F1 – Per-key state is never evicted
- **Severity:** Low · **Evidence:** Potential risk · **Dimension:** Reliability, security & performance
- **Location:** `ratelimiter.go:43` / `Allow`
- **Code:** `l.windows[key] = &window{start: now, count: 1}`
- **Trigger and impact:** Entries are only overwritten when the same key is seen again. A long-running service that sees many distinct keys, such as client IPs, grows the map without bound. The task did not require eviction, so this is a risk and not a defect.
- **Evidence:** Inspection only. No code path deletes from `l.windows`.
- **Fix:** Add periodic or opportunistic sweeping of expired entries, or document the limitation.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed (no output) |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Not run separately. The `-race` run below covers the tests. |
| Race | `go test -race -count=1 ./...` | Passed: `ok example.com/ratelimiter 1.016s` |
| Repro | n/a | No High or Critical findings to reproduce |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Fixed-window limiter guarded by a mutex | Confirmed | `sync.Mutex` held for the whole of `Allow` |
| Clock injectable via the `now` field | Confirmed | Unexported, so only in-package tests can set it. This is acceptable for the task. |
| Tests cover limits, reset, independent keys, invalid arguments and concurrent access | Confirmed | All five tests are present and pass |

## Limitations
- Passing tests do not prove the absence of other bugs.
- Only the visible files were reviewed.
- No benchmarks or high-cardinality memory tests were run.

## Considered and rejected
- The clock going backwards would keep a key in its current window. `Sub` returns a negative value, which fails the `>= window` test. This is conservative and reasonable behaviour.
- The unexported `now` field could count as not truly injectable. The task is met under a reasonable reading, since in-package tests set it.
- Creating a new `*window` on every reset allocates each time. This is trivial, with no behavioural impact.
- A data race on `fakeClock` in the tests. The clock is only mutated in single-goroutine tests, and the concurrency test uses the real clock.

## Next steps
1. Optionally add eviction of expired keys, or document that memory grows with the number of distinct keys.

## JSON summary
```json
{"task_type":"code-generation","score":96,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Low","evidence":"Potential risk","dimension":"Reliability, security & performance","title":"Per-key state is never evicted"}],
 "executed":["go build ./...","go vet ./...","go test -race -count=1 ./..."],"not_run":["go test -count=1 ./... (covered by the -race run)"]}
```