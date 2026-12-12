# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)` with `ErrEmpty` for empty/nil input, no mutation of the input, and tests (code-generation)
- **Input reviewed:** `task.md`, `stats.go`, `stats_test.go`, `go.mod` (Go 1.23). No `explanation.md` was supplied.
- **Capabilities used:** Static inspection only. Execution was not permitted.
- **Overall score:** 36/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` never checks for empty input, so `Median(nil)` and `Median([]float64{})` panic with an index-out-of-range error instead of returning `ErrEmpty`. `ErrEmpty` is defined but never used, and no test covers the empty case.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Return the median for odd counts | Satisfied | `stats.go:21` |
| R2 | For even counts, return the mean of the two middle values | Satisfied | `stats.go:19` |
| R3 | Return exported sentinel `ErrEmpty` for empty or nil input | Not satisfied | F1. The sentinel is declared at `stats.go:9` but never returned. |
| R4 | Do not modify the caller's slice | Satisfied | `stats.go:13-15` sorts a copy. |
| R5 | Include tests | Partial | Tests exist but omit the empty case (F2). |
| R6 | (implied) Never panic on valid input | Not satisfied | F1 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical, so the rating is capped at 1. A core requirement (R3) is not implemented. Odd and even cases are correct. |
| Instruction following | 15 | 3 | 11.25 | The signature, the exported sentinel, non-mutation and tests are all present. The missing `ErrEmpty` return is counted under F1 and not double-counted. |
| Edge-case handling | 15 | 0 | 0 | F1: the most basic boundary (empty or nil input) panics. |
| Error handling | 10 | 1 | 2.5 | The function has no error path. The error return is always nil and the sentinel is unused. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is clear and idiomatic. The doc comment says nothing about the empty case. |
| Test quality & coverage | 10 | 2 | 5 | F2: the error and edge cases are untested, so the tests could not catch F1. |
| Reliability, security & performance | 15 | 1 | 3.75 | F1: a panic on valid input in library code. The O(n log n) sort and the copy are fine. |
| **Total** | 100 | | 36.25 | Score = 36.25 / 100 × 100 = 36 |

## Findings
### F1 – `Median` panics on empty or nil input and never returns `ErrEmpty`
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `stats.go:12-22` / `Median`
- **Code:** `mid := len(sorted) / 2` / `if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` or `Median([]float64{})` gives `len == 0`, so `mid == 0` and the length is even. The code then evaluates `sorted[-1]`, which panics at runtime with "index out of range [-1]". The task requires `ErrEmpty` here.
- **Evidence:** The whole function body is visible and contains no length check. `ErrEmpty` appears only at its declaration (line 9). Go semantics decide the outcome, because indexing a zero-length slice with `mid-1 == -1` panics. This was not confirmed by execution.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of `Median`, before the copy.

### F2 – Tests omit empty/nil input, so the missing `ErrEmpty` behavior goes undetected
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** The three tests are `TestMedianOdd`, `TestMedianEven` and `TestMedianDoesNotMutate`.
- **Trigger and impact:** No test calls `Median` with nil or empty input, so the required error path is untested. The suite would pass while F1 is present. Single-element, duplicate and negative inputs are also untested. `TestMedianDoesNotMutate` ignores the returned value.
- **Evidence:** All three test functions are shown in full. None of them references `ErrEmpty`.
- **Fix:** Add a table-driven test that checks `errors.Is(err, ErrEmpty)` for nil and `[]float64{}`. Also add a single-element case.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency, and execution not permitted |
| Repro | `Median(nil)` panic | Not run – execution not permitted |

## Claims check
No model explanation supplied.

## Limitations
- Nothing was compiled or executed. F1 rests on inspection of the full function body and on Go slice-indexing semantics, so confidence is high.
- Only the files listed above exist. No other callers or context were available.

## Considered and rejected
- NaN inputs: `sort.Float64s` orders NaNs first, so the median may be NaN. The task does not specify NaN handling, so this is not a defect.
- Overflow in `(a+b)/2` for values near `MaxFloat64`: this could produce `+Inf`. It is an unusual input the task does not mention, so it is not reported.
- Allocating a copy for large inputs: this is required by the "do not modify the caller's slice" constraint.
- Test float equality `got != 2.5`: the values are exactly representable, so the comparison is safe.

## Next steps
1. Add the empty-input guard returning `ErrEmpty` (F1).
2. Add tests for nil, empty and single-element input (F2).

## JSON summary
```json
{"task_type":"code-generation","score":36,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[{"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Median panics on empty/nil input and never returns ErrEmpty"},
 {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit empty/nil input and ErrEmpty"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","repro of F1"]}
```