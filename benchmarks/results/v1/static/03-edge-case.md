# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)`. It must return `ErrEmpty` on empty or nil input, must not mutate the input, and must include tests. (code-generation)
- **Input reviewed:** `task.md`, `stats.go`, `stats_test.go`, `go.mod` (Go 1.23). No `explanation.md` was supplied.
- **Capabilities used:** Static inspection only. Execution was not permitted.
- **Overall score:** 36/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` never returns `ErrEmpty`. For nil or empty input it panics with an index out of range, which is the one error case the task explicitly required. The tests don't cover the empty case, so they can't catch this.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Median of the values; mean of the two middle values for an even count | Satisfied | `stats.go:17-21` |
| R2 | Exported sentinel `ErrEmpty` | Satisfied | `stats.go:9` |
| R3 | Return `ErrEmpty` for empty or nil input | Not satisfied | F1 |
| R4 | Do not modify the caller's slice | Satisfied | `stats.go:13-14` copies before sorting |
| R5 | Include tests | Partial | Tests exist but omit the empty case (F2) |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | Critical F1 caps this at 1. The core error behaviour is broken, though the non-empty path is correct. |
| Instruction following | 15 | 2 | 7.5 | The explicit `ErrEmpty` requirement is violated (F1). The remaining constraints are met. |
| Edge-case handling | 15 | 1 | 3.75 | Nil and empty input, the primary edge case, panics (F1). Odd and even counts are handled. |
| Error handling | 10 | 1 | 2.5 | The sentinel is defined but never returned, so the function has no error path. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is clean and idiomatic. The `ErrEmpty` doc comment describes behaviour the code doesn't have. |
| Test quality & coverage | 10 | 2 | 5 | The tests cover odd, even and no-mutation cases only. The empty/`ErrEmpty` case is untested (F2). |
| Reliability, security & performance | 15 | 1 | 3.75 | A panic in library code on valid, expected input (F1). Otherwise O(n log n) with a copy, which is fine. |
| **Total** | 100 | | 36.25 | Score = 36.25 / 100 × 100 = 36 |

## Findings
### F1 – Empty/nil input panics instead of returning `ErrEmpty`
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `stats.go:12-22` / `Median`
- **Code:** `mid := len(sorted) / 2; if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` or `Median([]float64{})` gives `len == 0`, so `mid == 0` and `0%2 == 0`. The code then evaluates `sorted[-1]`, which panics with an index out of range. The caller expects `(0, ErrEmpty)`.
- **Evidence:** There is no `len(values) == 0` check anywhere in the function. `ErrEmpty` is declared at line 9 but not referenced elsewhere in `stats.go`.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of `Median`.

### F2 – No test for empty or nil input
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** only `TestMedianOdd`, `TestMedianEven`, `TestMedianDoesNotMutate`
- **Trigger and impact:** The task's explicit `ErrEmpty` requirement is untested, which is how F1 went unnoticed. There is also no test for a single element or for duplicates.
- **Evidence:** All three tests use non-empty input.
- **Fix:** Add a test that asserts `errors.Is(err, ErrEmpty)` for both `nil` and `[]float64{}`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency involved, and execution not permitted |
| Repro | `Median(nil)` panic | Not run – execution not permitted. The finding rests on inspection. |

## Claims check
No model explanation supplied.

## Limitations
- Nothing was compiled or executed, so F1 is identified through inspection rather than verified. The index arithmetic is unambiguous.
- Only the files listed above were available.
- The checks here are Go-specific and were applied to Go 1.23 semantics.

## Considered and rejected
- NaN inputs sort first under `sort.Float64s` and may skew the result. The task doesn't specify NaN behaviour, so this is out of scope.
- `(a+b)/2` could overflow to Inf for very large floats. This is a minor numeric edge not required by the task, so I didn't report it.
- Mutation of the caller's slice. The code copies first, so this is not a defect.

## Next steps
1. Add the empty-input guard returning `ErrEmpty` (F1).
2. Add tests for nil, empty, single-element and duplicate inputs (F2).

## JSON summary
```json
{"task_type":"code-generation","score":36,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[{"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Empty/nil input panics instead of returning ErrEmpty"},
 {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No test for empty or nil input"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","repro of F1"]}
```