# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)` that returns `ErrEmpty` on empty or nil input, leaves the caller's slice unmodified, and includes tests (code-generation)
- **Input reviewed:** `task.md`, `go.mod` (Go 1.23), `stats.go`, `stats_test.go`. No `explanation.md` was supplied.
- **Capabilities used:** shell execution (commands listed below)

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: panics on empty or nil input. Non-empty inputs are correct. |
| Instruction following | 15 | 2 | 7.5 | F1: `ErrEmpty` is declared but never returned. Copying the slice and including tests are satisfied. |
| Edge-case handling | 15 | 1 | 3.75 | F1: the empty case, the main edge case, is not handled. |
| Error handling | 10 | 1 | 2.5 | F1: no failure path ever returns an error. |
| Code quality & maintainability | 10 | 3 | 7.5 | Clean, small and documented. The doc comment promises nothing about empty input. |
| Test quality & coverage | 10 | 2 | 5 | F2: no test for empty or nil input, which is why F1 went unnoticed. |
| Reliability, security & performance | 15 | 2 | 7.5 | F1: a library function panics on valid input. Otherwise O(n log n) with a safe copy. |
| **Total** | 100 | | 40 | Score = 40 / 100 × 100 = 40 |

## Result
- **Overall score:** 40/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` never checks for empty input, so `Median(nil)` panics with an index out of range instead of returning `ErrEmpty`. The three tests pass only because none of them covers the empty case.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Median for odd counts | Satisfied | `sorted[mid]`; `TestMedianOdd` |
| R2 | Mean of the two middle values for even counts | Satisfied | `(sorted[mid-1]+sorted[mid])/2`; `TestMedianEven` |
| R3 | Return exported `ErrEmpty` for empty or nil input | Not satisfied | F1 |
| R4 | Do not modify the caller's slice | Satisfied | `copy` into a new slice; `TestMedianDoesNotMutate` |
| R5 | Include tests | Partial | Tests exist but omit the empty case (F2) |

## Findings
### F1 – Empty or nil input panics instead of returning `ErrEmpty`
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `stats.go:13-21` / `Median`
- **Code:** `if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` or `Median([]float64{})` gives `len == 0`, which is even, so `mid-1` is `-1` and the index panics. The required `ErrEmpty` is never returned. `ErrEmpty` is defined but unused.
- **Evidence:** A temporary test calling `Median(nil)` failed with `panic: runtime error: index out of range [-1]`.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of the function.

### F2 – No tests for empty or nil input or other edge cases
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** Only `TestMedianOdd`, `TestMedianEven` and `TestMedianDoesNotMutate` exist.
- **Trigger and impact:** The explicit `ErrEmpty` requirement has no test, so F1 passes the suite. There are also no tests for a single element, duplicates, or negative values.
- **Evidence:** Reading the test file; all three tests use non-empty input.
- **Fix:** Add tests asserting `errors.Is(err, ErrEmpty)` for `nil` and `[]float64{}`, plus single-element cases.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (ran together with `-race`: `ok example.com/stats`) |
| Race | `go test -race -count=1 ./...` | Passed |
| Repro | `zz_autoqc_test.go`, `TestZ` calling `Median(nil)` | Failed: `panic: runtime error: index out of range [-1]` |

## Claims check
No model explanation supplied.

## Limitations
- The temporary file `zz_autoqc_test.go` is still in this disposable copy, because the sandbox denied `rm`. It is not part of the submission.
- NaN handling is unspecified in the task and was not evaluated.

## Considered and rejected
- NaN or ±Inf inputs give odd ordering or results. The task does not specify this, so it is not a defect.
- `float64` overflow in `a+b` for very large values. The task does not call for it, so it is at most Low and was dropped.
- Allocating a copy on every call. It is required to meet "do not modify the caller's slice".

## Next steps
1. Add the empty-input guard returning `ErrEmpty` (F1).
2. Add empty, nil and single-element tests (F2).

## JSON summary
```json
{"task_type":"code-generation","score":40,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[{"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Empty or nil input panics instead of returning ErrEmpty"},
 {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No tests for empty or nil input or other edge cases"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 -race ./...","go test -count=1 -run TestZ (temporary repro)"],"not_run":[]}
```