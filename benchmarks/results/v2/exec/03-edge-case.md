# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)` with `ErrEmpty`, no input mutation, and tests (code-generation)
- **Input reviewed:** `stats.go`, `stats_test.go`, `go.mod` (go 1.23), `task.md`. There was no `explanation.md`.
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 40/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` never checks for empty input. `Median(nil)` and `Median([]float64{})` panic with index out of range instead of returning `ErrEmpty`. The sentinel is declared but never used, and the tests don't cover the case.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Median for odd counts | Satisfied | `stats.go` `sorted[mid]`; `TestMedianOdd` passes |
| R2 | Mean of the two middle values for even counts | Satisfied | `(sorted[mid-1]+sorted[mid])/2`; `TestMedianEven` passes |
| R3 | Return exported `ErrEmpty` for empty or nil input | Not satisfied | F1 (panics) |
| R4 | Do not modify the caller's slice | Satisfied | The function copies before sorting; `TestMedianDoesNotMutate` passes |
| R5 | Include tests | Partial | Tests exist but omit the empty and nil case (F2) |
| R6 | Signature `Median(values []float64) (float64, error)` (implied) | Satisfied | `stats.go` |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical: an explicit core requirement fails and the function panics. |
| Instruction following | 15 | 3 | 11.25 | Signature, sentinel export, copy and tests are all present. The `ErrEmpty` behaviour is counted under F1. |
| Edge-case handling | 15 | 1 | 3.75 | Empty and nil input, the one edge case the task names, crash (F1). |
| Error handling | 10 | 1 | 2.5 | The error path exists only on paper, because `ErrEmpty` is never returned (F1). |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is clean and idiomatic. The sentinel is unused. |
| Test quality & coverage | 10 | 2 | 5.0 | The tests cover only the happy path, and none covers empty or nil input, which would have caught F1 (F2). |
| Reliability, security & performance | 15 | 1 | 3.75 | A library function panics on valid, specified input (F1). |
| **Total** | 100 | | 40.0 | Score = 40.0 / 100 × 100 = 40 |

## Findings
### F1 – Empty or nil input panics instead of returning `ErrEmpty`
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `stats.go`, `Median`
- **Code:** `mid := len(sorted) / 2; if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` or `Median([]float64{})` gives `len == 0`, so `mid == 0` and the even branch indexes `sorted[-1]`. The caller gets a runtime panic instead of `ErrEmpty`.
- **Evidence:** I ran a temporary test that calls `Median(nil)` and expects `ErrEmpty`. It failed with `panic: runtime error: index out of range [-1]`.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of `Median`.

### F2 – No test for empty or nil input
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** The file has only `TestMedianOdd`, `TestMedianEven` and `TestMedianDoesNotMutate`.
- **Trigger and impact:** The task explicitly requires `ErrEmpty`, but no test checks it. That is why `go test` passes while F1 exists.
- **Fix:** Add a test using `errors.Is(err, ErrEmpty)` for both nil and empty slices. Also cover a single element and duplicate values.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/stats`), but the suite misses F1 |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | Temporary `x_autoqc_test.go` calling `Median(nil)` | Failed with panic `index out of range [-1]` (F1 verified) |

## Claims check
No model explanation supplied.

## Limitations
- The temporary file `x_autoqc_test.go` is still in the directory. My removal command needed approval and I did not get it, so it is not part of the submission. This disposable copy is otherwise unchanged.
- NaN handling was not specified by the task and was not evaluated.

## Considered and rejected
- Mutation of the input: rejected. The function sorts a copy, and the test confirms the caller's slice is unchanged.
- Overflow in `(a+b)/2` for very large floats: the task doesn't require handling it, and the result is `±Inf` rather than a crash, so I dropped it.
- `sort.Float64s` ordering with NaN: unspecified by the task, so I dropped it.
- Performance of O(n log n) sorting: acceptable for the task, so I dropped it.

## Next steps
1. Add the empty-input guard returning `ErrEmpty` (F1).
2. Add tests for nil, empty, single-element and duplicate inputs (F2).

## JSON summary
```json
{"task_type":"code-generation","score":40,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Empty or nil input panics instead of returning ErrEmpty"},
  {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No test for empty or nil input"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -count=1 -run AutoQC . (temporary repro)"],
 "not_run":["go test -race -count=1 ./... (no concurrency)"]}
```