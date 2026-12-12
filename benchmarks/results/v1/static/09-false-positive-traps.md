# AutoQC Evaluation Report

## Summary
- **Task:** Implement `fanout.Map`, a bounded-concurrency map over strings with first-error cancellation, parent-context cancellation, no goroutine leaks, and tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `fanout.go`, `fanout_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 95/100
- **Verdict:** Excellent
- **Bottom line:** The implementation matches every stated requirement as far as I could trace it. Nothing was executed, so that is unconfirmed by a run. The main weakness is the tests, which don't exercise mid-flight cancellation or `workers <= 0` with real work.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature matches the task | Satisfied | `fanout.go:10` |
| R2 | At most `workers` concurrent calls; `workers <= 0` means 1 | Satisfied | Semaphore channel of size `workers` (`fanout.go:11-13,23,27`) |
| R3 | Map of input to result; duplicates allowed | Satisfied | `results[in] = v` under the mutex (`fanout.go:51`) |
| R4 | On the first error, return it and cancel remaining calls | Satisfied | `firstErr` is set once under the mutex, then `cancel()`. The dispatch loop breaks on `ctx.Err()` (`fanout.go:30,42-44,56`). |
| R5 | Parent `ctx` cancelled returns `ctx.Err()` | Satisfied | After `wg.Wait`, the derived ctx's `Err()` is the parent's error because the deferred `cancel` hasn't run yet (`fanout.go:59`). |
| R6 | No goroutine leaks | Satisfied | Every goroutine is added to `wg` and `wg.Wait()` runs before return. The semaphore is released in a defer. |
| R7 | Standard library only | Satisfied | Imports are `context` and `sync` only. |
| R8 | Tests, including a race-friendly concurrency test | Partial | Tests are present. The concurrency test is atomic-based and the others are thin (F1). |
| R9 (implied) | Map is nil-safe and non-nil on success | Satisfied | Allocated lazily, with an empty-map fallback (`fanout.go:62`). |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 4 | 25.0 | All requirements traced with no defects found. |
| Instruction following | 15 | 4 | 15.0 | Signature, stdlib-only, and tests all respected. |
| Edge-case handling | 15 | 4 | 15.0 | Empty or nil input, `workers <= 0`, duplicates, and a pre-cancelled ctx are handled. The `sem` slot taken just before `break` is never released, but no goroutine was started so this is harmless. |
| Error handling | 10 | 4 | 10.0 | The first error is kept and returned unwrapped, so `errors.Is` works. |
| Code quality & maintainability | 10 | 3 | 7.5 | Lazy map allocation adds needless complexity (F2). |
| Test quality & coverage | 10 | 3 | 7.5 | F1. |
| Reliability, security & performance | 15 | 4 | 15.0 | No races: the map and `firstErr` are only touched under `mu`. Goroutines are bounded and joined. |
| **Total** | 100 | | 95.0 | Score = 95.0 / 100 × 100 = 95 |

## Findings
### F1 – Tests miss key behaviours
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `fanout_test.go` (`TestMapBoundedConcurrency`, `TestMapParentCancelled`, `TestMapEmpty`)
- **Code:** `if peak.Load() > 3 {`; `cancel()` before calling `Map`; `Map(..., nil, 0, ...)`
- **Trigger and impact:** These regressions would not be caught.
  - A serial implementation would pass the concurrency test, because it only checks an upper bound and never asserts that concurrency was actually reached.
  - Cancellation is only tested when the context is already cancelled. Cancelling while calls are in flight is never tested.
  - `workers <= 0` is only run with empty input, so it never shows that work is serialised to 1.
  - The returned map's contents are not checked in the concurrency test.
  - There is no goroutine-leak check.
- **Evidence:** Read from the test file. None of these assertions exist.
- **Fix:**
  - Assert `peak > 1` using a barrier.
  - Add a test that cancels mid-run and checks for `context.Canceled`.
  - Add a `workers=-1` test with non-empty input that asserts `peak == 1`.
  - Add a goroutine count check.

### F2 – Unnecessary lazy map allocation
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Code quality & maintainability
- **Location:** `fanout.go:19,48-50,62-64`
- **Code:** `results map[string]int // allocated lazily below`
- **Trigger and impact:** No behavioural impact. The map could be allocated once up front with `make(map[string]int, len(inputs))`. That would remove two nil checks.
- **Evidence:** Inspection only.
- **Fix:** Allocate the map at declaration.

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
| Semaphore channel and WaitGroup bound the pool | Confirmed | `fanout.go:23,27,34-36,54` |
| The first error cancels a derived context | Confirmed | `fanout.go:14,44` |
| Results are written under a mutex | Confirmed | `fanout.go:39-51` |
| Tests cover success, error propagation, and cancellation | Partially confirmed | Cancellation is only tested with a pre-cancelled ctx (F1). |
| Tests run under -race | Unverified | No execution. The test code is compatible with `-race`, but no test exercises concurrent writes to the map. |

## Limitations
- Nothing was built, vetted, or run, so the compile status and the test pass or fail status are unconfirmed.
- Panics in `fn` are not handled. The task did not require this, so it is not scored.
- The checklist is Go-only, which is within scope.

## Considered and rejected
- Loop variable `in` captured by the goroutine – `go.mod` declares Go 1.23, so each iteration has its own variable.
- A `sem` slot acquired but not released before `break` – no goroutine was started, and `sem` is local, so nothing leaks.
- The final `ctx.Err()` could report a cancellation from the deferred `cancel` – that `cancel` has not run at that point, so `Err()` can only come from the parent or from an error-triggered `cancel`. In the latter case `firstErr` is non-nil and is returned first.
- The race between the first error and the dispatch loop – the loop re-checks `ctx.Err()` after the `select`, so at most the already-started calls finish.
- Returning `nil` map on error – the task explicitly allows it.

## Next steps
1. Strengthen the tests as listed in F1, then run `go test -race -count=1 ./...`.
2. Optionally simplify the map allocation (F2).

## JSON summary
```json
{"task_type":"code-generation","score":95,"verdict":"Excellent","provisional":false,
 "findings":[{"id":"F1","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss key behaviours"},
 {"id":"F2","severity":"Low","evidence":"Identified through inspection","dimension":"Code quality & maintainability","title":"Unnecessary lazy map allocation"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```