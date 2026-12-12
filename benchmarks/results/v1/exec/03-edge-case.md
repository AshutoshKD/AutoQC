# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)` with the `ErrEmpty` sentinel, no mutation of the input, and tests (code-generation).
- **Input reviewed:** `task.md`, `stats.go`, `stats_test.go` and `go.mod` (Go 1.23). There is no `explanation.md`.
- **Capabilities used:** Shell execution, with the commands listed below.
- **Overall score:** 33/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` never returns `ErrEmpty`. For nil or empty input it panics with an index out of range, which breaks an explicit requirement. The tests don't cover the empty case, so the suite passes anyway.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Median for odd counts | Satisfied | `stats.go:21`, `TestMedianOdd` |
| R2 | Mean of the two middle values for even counts | Satisfied | `stats.go:19`, `TestMedianEven` |
| R3 | Return `ErrEmpty` for empty or nil input | Not satisfied | F1. `ErrEmpty` is declared but never returned. |
| R4 | `ErrEmpty` is an exported sentinel error | Satisfied | `stats.go:9` |
| R5 | Do not modify the caller's slice | Satisfied | `stats.go:13-14` sorts a copy. `TestMedianDoesNotMutate` checks it. |
| R6 | Include tests | Partial | They exist, but none covers R3 (F2). |
| R7 (implied) | NaN inputs handled sensibly | Unverifiable | Not specified. `sort.Float64s` orders NaN first. |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | Capped at 1 by the Critical F1. The non-empty paths are correct. |
| Instruction following | 15 | 1 | 3.75 | The explicit `ErrEmpty` requirement is violated (F1). |
| Edge-case handling | 15 | 1 | 3.75 | The empty and nil edge cases panic (F1). |
| Error handling | 10 | 1 | 2.5 | The function never returns an error, even though it has a failure path (F1). |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is clean and short, and the sentinel is documented. |
| Test quality & coverage | 10 | 2 | 5 | The tests assert real values, but none covers the empty case (F2). |
| Reliability, security & performance | 15 | 1 | 3.75 | A valid, expected input causes a panic (F1). |
| **Total** | 100 | | 32.5 | Score = 32.5 / 100 × 100 = 33 |

## Findings
### F1 – Median panics on empty or nil input; ErrEmpty is never returned
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `stats.go:12-22` / `Median`
- **Code:** `if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` or `Median([]float64{})` gives `len == 0`, so `mid == 0`. `0 % 2 == 0` takes the even branch, and `sorted[-1]` panics. The caller gets a crash, not `ErrEmpty`.
- **Evidence:** I added `empty_autoqc_test.go` calling `Median(nil)`. `go test -run EmptyAutoQC` printed `panic: runtime error: index out of range [-1]`.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of `Median`.

### F2 – No test for the empty or nil case
- **Severity:** Medium · **Evidence:** Verified · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** The file has only `TestMedianOdd`, `TestMedianEven` and `TestMedianDoesNotMutate`.
- **Trigger and impact:** R3 is untested, so the F1 panic went unnoticed and the suite passes. The tests also skip single-element input and duplicate values.
- **Evidence:** `go test` passes, while the added empty-input test fails.
- **Fix:** Add table tests for nil, empty and single-element input, checking `errors.Is(err, ErrEmpty)`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (3 tests) |
| Race | `go test -race -count=1 ./...` | Passed |
| Repro | `go test -count=1 -run EmptyAutoQC ./...` (`empty_autoqc_test.go`, added to this disposable copy) | Failed: `panic: index out of range [-1]` |

## Claims check
No model explanation supplied.

## Limitations
- NaN and ±Inf behaviour is unspecified in the task and was not evaluated.
- Only the supplied files were reviewed.

## Considered and rejected
- Input mutation – the function sorts a copy, and the test confirms the original is unchanged.
- Even-count overflow of `a+b` for very large floats – this could give ±Inf, but it is an unusual input and the task doesn't mention it. Not reported.
- The first branch of `len(sorted)%2` is wrong – the odd and even logic is correct for n ≥ 1.

## Next steps
1. Add the empty-input guard returning `ErrEmpty` (F1).
2. Add empty, nil and single-element tests (F2).

## JSON summary
```json
{"task_type":"code-generation","score":33,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Median panics on empty/nil input; ErrEmpty never returned"},
  {"id":"F2","severity":"Medium","evidence":"Verified","dimension":"Test quality & coverage","title":"No test for empty/nil input"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","go test -count=1 -run EmptyAutoQC ./..."],
 "not_run":[]}
```