# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)` that returns `ErrEmpty` for empty or nil input, doesn't mutate the input, and includes tests (code-generation)
- **Input reviewed:** `task.md`, `stats.go`, `stats_test.go`, `go.mod` (Go 1.23). No explanation.md was supplied.
- **Capabilities used:** shell execution (commands listed below)

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: the `ErrEmpty` requirement is not implemented, and empty input panics. Non-empty input is correct. |
| Instruction following | 15 | 3 | 11.25 | The signature, the exported sentinel, non-mutation and the included tests all follow the task. The empty-input behaviour is counted under F1. |
| Edge-case handling | 15 | 1 | 3.75 | F1: the empty and nil edge case named in the task panics. |
| Error handling | 10 | 1 | 2.5 | F1: `ErrEmpty` is declared but never returned, so the function has no error path. |
| Code quality & maintainability | 10 | 4 | 10 | The code is clear, idiomatic and documented. It copies the input before sorting. |
| Test quality & coverage | 10 | 2 | 5 | F2: the tests have no empty or nil case and no single-element, duplicate or NaN case. The suite passes while F1 exists. |
| Reliability, security & performance | 15 | 2 | 7.5 | F1: a library function panics on an input the caller is told to expect an error for. The sort is O(n log n) and acceptable. |
| **Total** | 100 | | 46.25 | 6.25 + 11.25 + 3.75 + 2.5 + 10 + 5 + 7.5 = 46.25; Score = 46.25 / 100 × 100 = 46 |

## Result
- **Overall score:** 46/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` never checks for empty input. `Median(nil)` and `Median([]float64{})` panic with an index-out-of-range error instead of returning `ErrEmpty`, and the tests don't catch it.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Return the median for odd counts | Satisfied | `stats.go:21`, `TestMedianOdd` passes |
| R2 | Return the mean of the two middle values for even counts | Satisfied | `stats.go:19`, `TestMedianEven` passes |
| R3 | Return exported `ErrEmpty` for empty or nil input | Not satisfied | F1 |
| R4 | Don't modify the caller's slice | Satisfied | Copy at `stats.go:13-14`, `TestMedianDoesNotMutate` passes |
| R5 | Include tests | Partial | F2 |

## Findings
### F1 – Empty or nil input panics; `ErrEmpty` is never returned
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `stats.go:12-22` / `Median`
- **Code:** `if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` gives `len == 0`, so `mid = 0`. `0 % 2 == 0` takes the even branch and evaluates `sorted[-1]`, which panics. The task requires `ErrEmpty` here. `ErrEmpty` is declared at line 9 but not used anywhere else in the code.
- **Evidence:** A temporary test calling `Median(nil)` gave `panic: runtime error: index out of range [-1]`.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of `Median`.

### F2 – Tests omit the empty and nil case and other boundaries
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** The file has only `TestMedianOdd`, `TestMedianEven` and `TestMedianDoesNotMutate`.
- **Trigger and impact:** The task requires `ErrEmpty`, but nothing exercises it, so F1 passes the whole suite. There are also no tests for a single element, duplicates, negative numbers or `errors.Is(err, ErrEmpty)`.
- **Evidence:** All three tests pass (see below), and none of them call `Median` with an empty or nil slice.
- **Fix:** Add table-driven tests that cover nil and empty input with `errors.Is(err, ErrEmpty)`, plus a single element and duplicates.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed, no output |
| Tests | `go test -count=1 ./...` | Passed. The run used `-race`, which includes this check. |
| Race | `go test -race -count=1 ./...` | `ok example.com/stats 1.012s` |
| Repro | Temporary `x_autoqc_test.go` calling `Median(nil)` | Failed as expected: `panic: runtime error: index out of range [-1]` |

## Claims check
No model explanation supplied.

## Limitations
- The temporary file `x_autoqc_test.go` could not be deleted because the shell denied the removal. It exists only in this disposable copy and should be ignored.
- Behaviour with NaN values was not assessed. The task doesn't specify it.
- The Go toolchain used was 1.24.7, while `go.mod` declares 1.23.

## Considered and rejected
- Sorting a copy might look like extra allocation. It is required by the no-mutation constraint, so it isn't a defect.
- `(a+b)/2` could overflow to Inf for values near `MaxFloat64`. The task doesn't ask for handling this, so it is at most a Low note and I dropped it.
- NaN ordering: `sort.Float64s` places NaN first, so the result is deterministic. The task is silent on NaN, so I dropped it.

## Next steps
1. Add the empty-input guard that returns `ErrEmpty` (F1).
2. Add tests for the empty and nil case and the other boundaries (F2).

## JSON summary
```json
{"task_type":"code-generation","score":46,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Empty or nil input panics; ErrEmpty never returned"},
  {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit the empty and nil case and other boundaries"}],
 "executed":["go build ./...","go vet ./...","go test -race -count=1 ./...","temporary Median(nil) repro test"],"not_run":[]}
```