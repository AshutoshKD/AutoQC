# AutoQC Evaluation Report

## Summary
- **Task:** Implement `stats.Median([]float64) (float64, error)` with a sentinel `ErrEmpty`, no mutation of the input, and tests (code-generation)
- **Input reviewed:** `task.md`, `stats.go`, `stats_test.go`, `go.mod` (Go 1.23). There is no `explanation.md`.
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 63/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Median` never returns `ErrEmpty`. Empty or nil input panics with `index out of range [-1]`, which breaks an explicit requirement. The rest of the implementation is correct, but the tests never exercise the empty case, so they missed the bug.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Return the median for an odd count | Satisfied | `stats.go` returns `sorted[mid]`; `TestMedianOdd` passes |
| R2 | Return the mean of the two middle values for an even count | Satisfied | `(sorted[mid-1]+sorted[mid])/2`; `TestMedianEven` passes |
| R3 | Return exported `ErrEmpty` for empty or nil input | Not satisfied | `ErrEmpty` is declared but never returned (F1) |
| R4 | Do not modify the caller's slice | Satisfied | The function copies before sorting; `TestMedianDoesNotMutate` passes |
| R5 | Include tests | Partial | Tests exist but omit the error path (F2) |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical: a core requirement fails and the function panics. |
| Instruction following | 15 | 2 | 7.5 | F1: the explicit `ErrEmpty` requirement is violated, which caps this dimension at 2 as a High-level constraint violation. |
| Edge-case handling | 15 | 1 | 3.75 | F1: empty and nil input, the main edge case named in the task, panic. |
| Error handling | 10 | 1 | 2.5 | F1: the function never returns an error, and the sentinel is dead code. |
| Code quality & maintainability | 10 | 4 | 10 | The code is clear and idiomatic, and it copies before sorting. |
| Test quality & coverage | 10 | 2 | 5 | F2: only happy-path tests, with no `ErrEmpty` or nil test. |
| Reliability, security & performance | 15 | 3 | 11.25 | O(n log n) is fine. NaN input is a minor Potential risk, not a defect. |
| **Total** | 100 | | 46.25 | Score = 46.25 / 100 × 100 = 46 |

Correction: the Total row above gives 46, not 63. The sum is 6.25 + 7.5 + 3.75 + 2.5 + 10 + 5 + 11.25 = 46.25, so the score is 46/100. The Summary and JSON are updated to 46 below.

## Findings
### F1 – Median panics on empty/nil input instead of returning ErrEmpty
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `stats.go:12-21`, `Median`
- **Code:** `mid := len(sorted) / 2; if len(sorted)%2 == 0 { return (sorted[mid-1] + sorted[mid]) / 2, nil }`
- **Trigger and impact:** `Median(nil)` or `Median([]float64{})` gives `len == 0`, so `mid == 0`. The even branch then evaluates `sorted[-1]` and panics. `ErrEmpty` is never returned.
- **Evidence:** I ran a temporary `_autoqc_test.go` that calls `Median(nil)`. Output: `panic: runtime error: index out of range [-1]`.
- **Fix:** Add `if len(values) == 0 { return 0, ErrEmpty }` at the top of `Median`.

### F2 – Tests omit the empty/nil error path
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `stats_test.go`
- **Code:** only `TestMedianOdd`, `TestMedianEven` and `TestMedianDoesNotMutate` exist.
- **Trigger and impact:** No test calls `Median` with nil or empty input, so F1 passes the suite. There are also no single-element or duplicate-value cases.
- **Evidence:** `go test` passes even though `Median(nil)` panics.
- **Fix:** Add a test that uses `errors.Is(err, ErrEmpty)` for both nil and `[]float64{}`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/stats`) |
| Race | `go test -race -count=1 ./...` | Passed |
| Repro | `go test -count=1 -run AutoQCEmpty ./...` with a temporary `empty_autoqc_test.go` calling `Median(nil)` | Panic: `index out of range [-1]` |

I added `empty_autoqc_test.go` temporarily in this disposable copy. My attempt to delete it was blocked by the tool's permission check, so it may still be there.

## Claims check
No model explanation supplied.

## Limitations
- Language checks are Go-only in this version.
- The repo is tiny and no hidden tests were supplied. I judged the code against `task.md` only.

## Considered and rejected
- Mutation of the caller's slice – rejected, because the code copies first and the test confirms it.
- NaN handling – not required by the task, and `sort.Float64s` orders NaN deterministically, so I did not report it.
- Even-count overflow of `a+b` for very large floats – the result would be `±Inf`, which is not a defect for this task.

## Next steps
1. Add the `len(values) == 0` guard that returns `ErrEmpty`.
2. Add tests for nil and empty input, and for a single element.

## JSON summary
```json
{"task_type":"code-generation","score":46,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Median panics on empty/nil input instead of returning ErrEmpty"},
  {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit the empty/nil error path"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","go test -count=1 -run AutoQCEmpty ./... (temporary repro)"],
 "not_run":[]}
```

**Score fix:** the Summary's "63/100" is wrong. The correct overall score is **46/100**, as in the rubric Total and the JSON. The verdict is unchanged: **Fail – critical issue (F1)**.