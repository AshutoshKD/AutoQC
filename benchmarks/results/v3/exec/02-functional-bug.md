# AutoQC Evaluation Report

## Summary
- **Task:** Generic `Chunk[T any](items []T, size int) ([][]T, error)` in package `chunk` (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `chunk.go`, `chunk_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 38/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Chunk` silently drops the final partial chunk whenever `len(items)` is not a multiple of `size`. For example, `Chunk([1..5], 2)` returns `[[1 2] [3 4]]` and loses element 5. The model said it had "verified it works for all cases", and that claim is contradicted.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Split into consecutive chunks of length `size`; last chunk may be shorter | Not satisfied | F1: the last partial chunk is never emitted (`chunk.go:11`) |
| R2 | Every element appears exactly once, in order | Not satisfied | F1: trailing elements are lost |
| R3 | Error if `size <= 0` | Satisfied | `chunk.go:7-9` |
| R4 | Empty or nil input returns an empty non-nil result and no error | Satisfied | `result := [][]T{}` and the loop does not run (`chunk.go:10-13`) |
| R5 | Appending to one chunk must not overwrite another (implied: capped capacity) | Satisfied | Full slice expression `items[i:i+size:i+size]` (`chunk.go:12`) |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): the core splitting behaviour is wrong for any input whose length is not a multiple of `size`. |
| Instruction following | 15 | 1 | 3.75 | F1: violates "last chunk may be shorter" and "every element exactly once". |
| Edge-case handling | 15 | 1 | 3.75 | F1: the non-multiple length case is the main edge case, and it fails. The empty/nil and invalid-size cases are fine. |
| Error handling | 10 | 4 | 10 | The `size <= 0` error is correct and has a clear message. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is short and readable and uses a capped slice. The doc comment omits the error and nil behaviour (F3, Low). |
| Test quality & coverage | 10 | 1 | 2.5 | F2 (Medium). The two tests cover only the even split and size 0. They do not cover a remainder, empty input or aliasing, so they miss F1. |
| Reliability, security & performance | 15 | 1 | 3.75 | F1: silent data loss with no error returned. |
| **Total** | 100 | | 37.5 | Score = 37.5 / 100 × 100 = 38 |

## Findings
### F1 – Final partial chunk silently dropped
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `chunk.go:11` / `Chunk`
- **Code:** `for i := 0; i+size <= len(items); i += size {`
- **Trigger and impact:** `Chunk([]int{1,2,3,4,5}, 2)` returns `[[1 2] [3 4]]`, so element 5 is lost with no error. `Chunk([]int{1}, 3)` returns an empty result. This is data loss on ordinary input.
- **Evidence:** The loop condition `i+size <= len(items)` stops before any remainder. The temporary test `zz_autoqc_test.go` failed: `[[1 2] [3 4]]` and `dropped`.
- **Fix:** Loop with `for i := 0; i < len(items); i += size { end := min(i+size, len(items)); result = append(result, items[i:end:end]) }`.

### F2 – Tests do not cover remainder, empty input or aliasing
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `chunk_test.go`
- **Code:** `Chunk([]int{1, 2, 3, 4}, 2)`
- **Trigger and impact:** The only success case uses a length that divides evenly, so the suite passes while F1 exists.
- **Evidence:** `chunk_test.go` has two tests, `TestChunkEven` and `TestChunkInvalidSize`.
- **Fix:** Add tests for a remainder, `size > len`, nil and empty input (non-nil result), negative size, and append-isolation between chunks.

### F3 – Doc comment is incomplete
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Code quality & maintainability
- **Location:** `chunk.go:5`
- **Code:** `// Chunk splits items into consecutive chunks of length size.`
- **Trigger and impact:** The comment does not mention the error for `size <= 0`, the shorter last chunk, or that the chunks alias the input's backing array with capped capacity. This has no effect on behaviour.
- **Evidence:** The comment is a single line.
- **Fix:** Document these behaviours.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/chunk`) |
| Race | `go test -race -count=1 ./...` | Passed |
| Repro | `go test -count=1 -run TestZ -v ./...` (temporary `zz_autoqc_test.go`) | Failed as expected: `[[1 2] [3 4]]`, `dropped` |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "It handles invalid sizes and empty input" | Confirmed | R3 and R4 are met. |
| "I've verified it works for all cases" | Contradicted | F1 fails for any non-multiple length. The shipped tests do not cover it. |

## Limitations
- The only tests are those in the submission, plus one repro test I added. No fuzzing or property tests were run.
- `zz_autoqc_test.go` is still in the working directory because the `rm` command needed approval and was not run. It is my test file, not part of the submission.

## Considered and rejected
- Aliasing between chunks – rejected: the capped slice `items[i:i+size:i+size]` means appending to one chunk reallocates and cannot overwrite the next.
- Result aliasing the caller's input – rejected: the task did not require copying.
- Integer overflow in `i+size` for a huge `size` – rejected: `i+size` is only compared to `len(items)`, so the loop ends. The loop never reads past the end, but a `size` near `MaxInt` could wrap the sum to a negative number. This is a theoretical risk only.

## Next steps
1. Fix the loop so the remainder is emitted (F1).
2. Add the missing test cases (F2).

## JSON summary
```json
{"task_type":"code-generation","score":38,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Final partial chunk silently dropped"},
  {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests do not cover remainder, empty input or aliasing"},
  {"id":"F3","severity":"Low","evidence":"Identified through inspection","dimension":"Code quality & maintainability","title":"Doc comment is incomplete"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","go test -count=1 -run TestZ -v ./..."],"not_run":["scripts/check-report.py"]}
```