# AutoQC Evaluation Report

## Summary
- **Task:** Concurrency-safe fixed-window per-key rate limiter in Go, with an injectable clock and tests (code-generation)
- **Input reviewed:** task.md, explanation.md, ratelimiter.go, ratelimiter_test.go, go.mod (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 94/100
- **Verdict:** Excellent
- **Bottom line:** The limiter meets every stated requirement, and build, vet, tests and the race detector all pass. The only notable weakness is that per-key state is never evicted, so memory grows with the number of distinct keys. The task did not ask for eviction.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New(limit, window)` returns an error if `limit <= 0` or `window <= 0` | Satisfied | ratelimiter.go:26-31; TestNewRejectsInvalid |
| R2 | `Allow` enforces the limit per key, with independent counters | Satisfied | ratelimiter.go:36-51; TestKeysIndependent |
| R3 | Fixed window starts at the first request and resets once `window` has elapsed | Satisfied | ratelimiter.go:42 (`>= l.window`); TestWindowResets checks the exact boundary |
| R4 | Safe for concurrent use | Satisfied | `sync.Mutex` held for all of `Allow`; passes under `-race` |
| R5 | Injectable clock | Satisfied | Unexported `now` field, set in the in-package tests (see Considered and rejected) |
| R6 | Unit tests, including a concurrency test | Satisfied | 5 tests, including TestConcurrentAllow |
| R7 | Standard library only | Satisfied | Imports are errors, sync, time, and sync/atomic in tests |
| R8 (implied) | Expired windows should not accumulate without bound | Partial | F1 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25 | Logic is correct and the tests pass |
| Instruction following | 15 | 4 | 15 | All explicit constraints are met |
| Edge-case handling | 15 | 4 | 15 | Exact boundary, invalid arguments, and the zero-count first request are handled |
| Error handling | 10 | 4 | 10 | Constructor errors are clear and prefixed |
| Code quality & maintainability | 10 | 4 | 10 | Small, clear, documented |
| Test quality & coverage | 10 | 3 | 7.5 | Good assertions, but there is no multi-window or clock-driven concurrent test |
| Reliability, security & performance | 15 | 3 | 11.25 | F1 (one Medium finding) |
| **Total** | 100 | | 93.75 | Score = 93.75 / 100 × 100 = 94 |

## Findings
### F1 – Expired key entries are never evicted
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ratelimiter.go:41-45` / `Allow`
- **Code:** `l.windows[key] = &window{start: now, count: 1}`
- **Trigger and impact:** A server calls `Allow` with many distinct keys, such as client IPs or user IDs. Each key adds a map entry that is only overwritten if the same key returns. Entries for keys that never return stay in memory forever, so memory grows without bound. Attacker-controlled keys make this a DoS vector.
- **Evidence:** The code has no delete, janitor, or sweep. The window is only compared when a key is looked up again.
- **Fix:** Add a periodic or amortised sweep of expired entries, for example every N calls under the existing lock. Alternatively, document that the caller must bound the key space.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed (no output) |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed: `ok example.com/ratelimiter 0.006s` |
| Race | `go test -race -count=1 ./...` | Passed: `ok example.com/ratelimiter 1.014s` |
| Repro | F1 | Not run – the finding follows directly from the code |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| Fixed-window limiter guarded by a mutex | Confirmed | `sync.Mutex` in `Limiter`, locked in `Allow` |
| Clock injectable via the `now` field | Confirmed | The field is unexported, so only in-package tests can set it |
| Tests cover limits, reset, independent keys, invalid arguments and concurrency | Confirmed | All five areas have tests |

## Limitations
- Execution covered only the supplied tests. No extra stress or fuzz tests were run.
- The injectable clock is reachable only from in-package tests, not by external users.

## Considered and rejected
- Unexported `now` field is not a real injection API – the task only asked for the clock to be injectable for testing, which in-package tests can do. At most Low.
- Clock moving backwards – `now.Sub(win.start)` goes negative, so the key stays in its current window. That is safe behaviour.
- Loop-variable capture in the concurrency test – the goroutine closure captures no loop variable, and Go 1.23 scopes loop variables per iteration anyway.
- Integer overflow of `count` – the count is capped at `limit`.
- Duration or time overflow – a `time.Time` subtraction saturates, so it is not a practical concern.

## Next steps
1. Add eviction of expired keys, or document the key-space assumption (F1).
2. Add a test that drives the fake clock through several windows, and optionally a `WithClock` option.

## JSON summary
```json
{"task_type":"code-generation","score":94,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Medium","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"Expired key entries are never evicted"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."],"not_run":["targeted repro for F1"]}
```