# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)` that returns `ErrEmpty` on empty or nil input, doesn't mutate the input, and includes tests (code-generation)
- **Input reviewed:** `task.md`, `stats.go`, `stats_test.go`, `go.mod` (Go 1.23). No `explanation.md`.
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical. Empty or nil input panics instead of returning `ErrEmpty`. Odd and even non-empty inputs are correct. |
| Instruction following | 15 | 3 | 11.25 | The signature, the exported `ErrEmpty`, no mutation, and the tests are all present. The explicit empty-input requirement is not met (F1, scored under correctness). |
| Edge-case handling | 15 | 2 | 7.5 | Empty and nil are the edge cases the task names, and they crash (F1). Single-element input works. |
| Error handling | 10 | 1 | 2.5 | `ErrEmpty` is declared but never returned, and the function has no error path at all (F1). |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is clear and idiomatic. `ErrEmpty` is dead code, and the doc comment says nothing about the empty case. |
| Test quality & coverage | 10 | 2 | 5 | The tests cover only the happy path (F2). No empty or nil test, so the defect went undetected. |
| Reliability, security & performance | 15 | 2 | 7.5 | Library code panics with an index out of range on a valid, expected input (F1). Otherwise O(n log n) with a copy, which is fine. |
| **Total** | 100 | | 47.5 | Score = 47.5 / 100 × 100 = 48 |

## Result
- **Overall score:** 48/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` never checks for empty input. `Median(nil)` and `Median([]float64{})` panic with an index out of range instead of returning `ErrEmpty`. The submitted tests don't cover this case.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Median of the values, using the mean of the two middle values for an even count | Satisfied | `stats.go:17-21` |
| R2 | Return the exported sentinel `ErrEmpty` for empty or nil input | Not satisfied | F1. `ErrEmpty` is declared at `stats.go:9` but never returned. |
| R3 | Don't modify the caller's slice (implied) | Satisfied | `stats.go:13-14` copies before sorting. |
| R4 | Include tests | Partial | `stats_test.go` has three happy-path tests (F2). |

## Findings
### F1 – Empty or nil input panics; `ErrEmpty` is never returned
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `stats.go:12-22`, `Median`
- **Code:** `mid := len(sorted) / 2; if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` or `Median([]float64{})` gives `len(sorted)==0`, so `mid==0`. The even branch is taken and `sorted[-1]` is evaluated. In Go, `sorted[mid-1]` with `mid-1` equal to -1 on a non-constant index panics at run time with "index out of range [-1]". The task requires `(0, ErrEmpty)`.
- **Evidence:** The whole function body is visible and contains no length check and no `return ... ErrEmpty`. A repo-wide search for the identifier wasn't needed because the function is complete.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of `Median`.

### F2 – Tests omit the empty and nil error case
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** only `TestMedianOdd`, `TestMedianEven`, `TestMedianDoesNotMutate`
- **Trigger and impact:** The task's explicit error requirement has no test. A test of `Median(nil)` with `errors.Is(err, ErrEmpty)` would have exposed F1. Single-element, duplicate and negative-value cases are also untested.
- **Evidence:** All three tests are visible and use non-empty input.
- **Fix:** Add table tests for nil, empty, single-element and duplicate inputs. Assert `errors.Is(err, ErrEmpty)` for the empty and nil cases.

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
- Nothing was compiled or executed. F1 is determined by the visible code and Go's indexing semantics, not by a test run.
- There is no explanation file to check claims against.

## Considered and rejected
- NaN handling: `sort.Float64s` orders NaNs first, so the median may be odd for NaN input. The task doesn't specify NaN behaviour, so this isn't a defect.
- Overflow in `(a+b)/2` for values near `MaxFloat64`: possible, but the task doesn't require handling it. At most Low, so dropped.
- Allocating a copy of the input: this is required to satisfy the no-mutation constraint.
- Missing package doc or `ErrEmpty` wording: stylistic only.

## Next steps
1. Add the empty-length guard returning `0, ErrEmpty` (F1).
2. Add empty, nil, single-element and duplicate tests that assert `errors.Is(err, ErrEmpty)` (F2).

## JSON summary
```json
{"task_type":"code-generation","score":48,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[{"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Empty or nil input panics; ErrEmpty is never returned"},
 {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit the empty and nil error case"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro of Median(nil)"]}
```