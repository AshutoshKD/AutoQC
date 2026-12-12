# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)` with an exported `ErrEmpty`, no mutation of the input, and tests (code-generation)
- **Input reviewed:** `task.md`, `stats.go`, `stats_test.go`, `go.mod` (Go 1.23). There is no `explanation.md`.
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 48/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` never checks for empty input. `Median(nil)` and `Median([]float64{})` hit the even-length branch and panic on `sorted[-1]`, where the task requires `ErrEmpty`. The tests don't cover this, so the defect goes unnoticed.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Return the median for odd counts | Satisfied | `stats.go:21` |
| R2 | Return the mean of the two middle values for even counts | Satisfied | `stats.go:19` |
| R3 | Return `ErrEmpty` for empty or nil input | Not satisfied | F1 |
| R4 | `ErrEmpty` is an exported sentinel error | Satisfied | `stats.go:9`, but it is never returned |
| R5 | Do not modify the caller's slice | Satisfied | `stats.go:13-15` sorts a copy |
| R6 | Include tests (implied: cover the stated behaviours) | Partial | F2 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical: the core `ErrEmpty` requirement is unimplemented and the function panics. Non-empty cases are correct. |
| Instruction following | 15 | 3 | 11.25 | The signature, sentinel, no-mutation rule and tests are all present. The `ErrEmpty` behaviour is counted under F1 only. |
| Edge-case handling | 15 | 1 | 3.75 | Empty and nil inputs panic (F1). Single-element input works. |
| Error handling | 10 | 1 | 2.5 | The function can never return an error. The declared error path is dead (F1). |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is small and idiomatic. The doc comment on `ErrEmpty` describes behaviour the code doesn't have. |
| Test quality & coverage | 10 | 2 | 5 | F2: the happy paths are covered, but empty/nil and `errors.Is(err, ErrEmpty)` are untested. |
| Reliability, security & performance | 15 | 3 | 11.25 | There is no shared state, and the sort is O(n log n). The panic is counted under F1. |
| **Total** | 100 | | 47.5 | Score = 47.5 / 100 × 100 = 48 (half-up) |

## Findings
### F1 – Empty/nil input panics instead of returning ErrEmpty
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `stats.go:12-22` / `Median`
- **Code:** `mid := len(sorted) / 2; if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` or `Median([]float64{})` gives `len == 0`, `mid == 0`, and `0%2 == 0`. The code then indexes `sorted[-1]`, which panics with "index out of range [-1]". The task requires `ErrEmpty`.
- **Evidence:** The whole function body is visible. It has no `len(values) == 0` guard, and `ErrEmpty` is not referenced anywhere outside its declaration.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of the function.

### F2 – Tests omit the empty/nil error path
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** only `TestMedianOdd`, `TestMedianEven`, `TestMedianDoesNotMutate`
- **Trigger and impact:** No test calls `Median` with nil or empty input, or checks `errors.Is(err, ErrEmpty)`. A test for this would have exposed F1. The suite would pass while the stated requirement is broken.
- **Evidence:** All three tests use non-empty slices.
- **Fix:** Add table tests for nil and empty input that assert `errors.Is(err, ErrEmpty)`. Also add single-element, duplicate and negative-value cases.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency involved, and execution not permitted |
| Repro | `Median(nil)` panic | Not run – execution not permitted |

## Claims check
No model explanation supplied.

## Limitations
- Nothing was compiled or executed. All findings come from reading the code.
- F1 is certain from the code alone. Go's slice-index semantics decide the outcome, and the full function body is visible.

## Considered and rejected
- NaN inputs: `sort.Float64s` orders NaNs first, so the result may be odd. The task doesn't specify NaN behaviour, so this is not a defect.
- Overflow in `(a+b)/2` for values near `MaxFloat64`: possible (it gives `+Inf`), but it is an unusual input, not required by the task, and Low at most.
- Copying the whole slice: needed to meet the no-mutation requirement, so it is not a performance issue.

## Next steps
1. Add the empty-input guard returning `ErrEmpty` (F1).
2. Add empty/nil and `errors.Is` tests, plus single-element and duplicate cases (F2).

## JSON summary
```json
{"task_type":"code-generation","score":48,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[{"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Empty/nil input panics instead of returning ErrEmpty"},
 {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit the empty/nil error path"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","repro of Median(nil) panic"]}
```