# AutoQC Evaluation Report

## Summary
- **Task:** Fixed-window, per-key, concurrency-safe rate limiter with an injectable clock and tests (code-generation)
- **Input reviewed:** task.md, explanation.md, ratelimiter.go, ratelimiter_test.go, go.mod (Go 1.23)
- **Capabilities used:** shell execution (the commands are listed under Tests and execution)
- **Overall score:** 94/100
- **Verdict:** Excellent
- **Bottom line:** The implementation is correct and race-free, and every stated requirement is met. The only notable issue is that expired per-key entries are never evicted, so memory grows with the number of distinct keys.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New` returns an error if `limit <= 0` or `window <= 0` | Satisfied | ratelimiter.go:26-31; TestNewRejectsInvalid |
| R2 | `Allow(key)` returns true only while the key is under the limit in the current window | Satisfied | ratelimiter.go:46-50 |
| R3 | Each key has an independent counter | Satisfied | The `windows` map is keyed by `key`; TestKeysIndependent |
| R4 | The window starts at the key's first request and resets once `window` has elapsed | Satisfied | ratelimiter.go:42-44 uses `>=`; TestWindowResets checks the boundary |
| R5 | Safe for concurrent use | Satisfied | `mu` is held for the whole of `Allow`; the race run passed |
| R6 | The clock is injectable | Satisfied | The unexported `now` field is settable from in-package tests, which is a reasonable reading of the requirement |
| R7 | Unit tests, including a concurrency test | Satisfied | TestConcurrentAllow asserts exactly 100 allowed |
| R8 | Standard library only | Satisfied | Imports are `errors`, `sync` and `time` |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25 | The logic is correct, including the window boundary and the reset that starts a new window with count 1. |
| Instruction following | 15 | 4 | 15 | All constraints are met. |
| Edge-case handling | 15 | 4 | 15 | Invalid arguments, the exact window boundary and limit 1 are handled. |
| Error handling | 10 | 4 | 10 | `New` returns descriptive errors, and `Allow` has no failure paths. |
| Code quality & maintainability | 10 | 4 | 10 | The code is small, clear and commented. |
| Test quality & coverage | 10 | 3 | 7.5 | Tests cover the main behaviours. The concurrency test uses only one key and the real clock, and no test covers many keys (see F1). |
| Reliability, security & performance | 15 | 3 | 11.25 | F1: entries are never evicted. |
| **Total** | 100 | | 93.75 | Score = 93.75 / 100 × 100 = 94 |

## Findings
### F1 – Expired key entries are never evicted
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ratelimiter.go:41-44` / `Allow`
- **Code:** `l.windows[key] = &window{start: now, count: 1}`
- **Trigger and impact:** A caller keys the limiter on a high-cardinality value such as client IP or user ID. Each new key adds a map entry that is only overwritten if the same key returns. Entries for keys that never return are kept forever, so memory grows without bound in a long-running service.
- **Evidence:** No code path calls `delete` on `l.windows`. The task did not ask for eviction, so this is a robustness gap and not a requirement failure.
- **Fix:** Add periodic or amortised cleanup of expired windows, for example a sweep every N calls, or document the limitation.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed: `ok example.com/ratelimiter 0.002s` |
| Race | `go test -race -count=1 ./...` | Passed: `ok example.com/ratelimiter 1.013s` |
| Repro | Not run | F1 is a design observation, so I did not write a reproduction test. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Mutex-guarded fixed-window limiter | Confirmed | `mu` is held for the whole of `Allow`. |
| Clock injectable via the `now` field | Confirmed | `now` is set in `New` and overridden in the tests. |
| Tests cover limits, reset, independent keys, invalid arguments and concurrency | Confirmed | All five scenarios have tests. |

## Limitations
- Checks were limited to the supplied files. Go-specific checks only.
- The concurrency test passing under `-race` does not prove the absence of every interleaving bug. The lock design is simple enough that I consider the risk low.

## Considered and rejected
- Injectable clock is unexported, so external packages cannot set it. The task only asks for testability, and in-package tests can set it, so I rejected this.
- The fake clock in the tests is not synchronised. It is used only from single-goroutine tests, so there is no race.
- Using `>=` for the reset could be an off-by-one. Expiry at exactly `window` elapsed matches "resets once `window` has elapsed", and TestWindowResets covers it.
- A monotonic-clock issue with `now.Sub`. `time.Now` carries a monotonic reading, so the subtraction is safe.

## Next steps
1. Add eviction of expired keys, with a test using many distinct keys.
2. Optionally add a test that runs several keys concurrently with the fake clock.

## JSON summary
```json
{"task_type":"code-generation","score":94,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Medium","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"Expired key entries are never evicted"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."],"not_run":["targeted reproduction for F1"]}
```