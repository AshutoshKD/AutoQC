# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)` that returns `ErrEmpty` for empty or nil input and doesn't mutate the input, and include tests (code-generation).
- **Input reviewed:** `task.md`, `stats.go`, `stats_test.go`, `go.mod` (Go 1.23). There is no `explanation.md`.
- **Capabilities used:** static inspection only. I had no permission to execute commands.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): the `ErrEmpty` requirement is not implemented, and empty input panics. |
| Instruction following | 15 | 2 | 7.5 | The explicit empty-input contract is violated (F1). The signature, the sentinel's existence and the no-mutation rule are all respected. |
| Edge-case handling | 15 | 1 | 3.75 | The empty and nil edge cases explicitly named by the task panic (F1). Odd and even counts are correct. |
| Error handling | 10 | 1 | 2.5 | `ErrEmpty` is declared but never returned, so the function has no error path at all (F1). |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is clean, idiomatic and documented. The doc comment doesn't mention the empty case. |
| Test quality & coverage | 10 | 2 | 5 | F2 (Medium): there is no test for empty or nil input or for `ErrEmpty`, so the tests can't catch F1. The odd, even and no-mutation tests are fine. |
| Reliability, security & performance | 15 | 2 | 7.5 | The function panics (index out of range) on a valid, expected input (F1). Sorting a copy in O(n log n) is acceptable. |
| **Total** | 100 | | 40 | 6.25 + 7.5 + 3.75 + 2.5 + 7.5 + 5 + 7.5 = 40; Score = 40 / 100 × 100 = 40 |

## Result
- **Overall score:** 40/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` has no empty-input check. `Median(nil)` and `Median([]float64{})` panic instead of returning `ErrEmpty`, which the task requires. The tests never exercise this case, so they pass anyway.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Return the median for odd counts | Satisfied | `stats.go:21` |
| R2 | Mean of the two middle values for even counts | Satisfied | `stats.go:19` |
| R3 | Return exported `ErrEmpty` for empty or nil input | Not satisfied | F1. The sentinel is declared at `stats.go:9` but never returned. |
| R4 | Don't modify the caller's slice | Satisfied | `stats.go:13-14` sorts a copy. |
| R5 | Include tests | Partial | Three tests exist, but none covers the empty case (F2). |

## Findings
### F1 – Missing empty-input check: `ErrEmpty` is never returned and empty input panics
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `stats.go:12-22` / `Median`
- **Code:** `mid := len(sorted) / 2; if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` or `Median([]float64{})` gives `len == 0`, so `mid == 0` and the even branch runs. It evaluates `sorted[-1]` and panics with an index-out-of-range error. The task requires `ErrEmpty` here.
- **Evidence:** The full function body is visible, and nothing in it references `ErrEmpty` or checks for zero length. A negative constant-free index on a slice always panics in Go.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of `Median`.

### F2 – No test for empty or nil input
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** The file has only `TestMedianOdd`, `TestMedianEven` and `TestMedianDoesNotMutate`.
- **Trigger and impact:** The task explicitly specifies the `ErrEmpty` behavior, but no test checks it. That is why F1 goes unnoticed. Single-element input and duplicate values are also untested.
- **Evidence:** Reading the test file shows no empty, nil or `errors.Is(err, ErrEmpty)` assertion.
- **Fix:** Add tests for `nil` and `[]float64{}` that assert `errors.Is(err, ErrEmpty)`, and add a single-element case.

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
- I executed nothing, so no finding is `Verified`. F1 is fully determined by the visible function body and Go slice semantics, so confidence is high.
- NaN handling was not specified by the task, so I did not assess it.

## Considered and rejected
- NaN inputs ordering oddly under `sort.Float64s` – the task doesn't specify NaN behavior, so this is out of scope.
- Overflow in `(a+b)/2` for huge values – the task specifies the mean of the two middle values, and `±Inf` is an extreme case that I treated as out of scope.
- Allocation when copying the slice – this is required to satisfy the no-mutation rule.

## Next steps
1. Add the empty-input guard returning `ErrEmpty` (F1).
2. Add tests for nil, empty and single-element input (F2).

## JSON summary
```json
{"task_type":"code-generation","score":40,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[{"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Missing empty-input check: ErrEmpty never returned and empty input panics"},
 {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No test for empty or nil input"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","repro of Median(nil) panic"]}
```