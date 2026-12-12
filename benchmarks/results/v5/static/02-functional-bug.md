# AutoQC Evaluation Report

## Summary
- **Task:** Generic `Chunk[T any](items []T, size int) ([][]T, error)` that splits a slice into consecutive chunks (code-generation)
- **Input reviewed:** task.md, explanation.md, chunk.go, chunk_test.go, go.mod (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: the trailing partial chunk is dropped, so elements are lost. |
| Instruction following | 15 | 3 | 11.25 | The signature, the error on `size <= 0`, the non-nil empty result and the capacity-limited slices all follow the task. The one violation, "every element appears exactly once", is already counted in F1. |
| Edge-case handling | 15 | 3 | 11.25 | Nil/empty input and `size <= 0` are handled. The `size > len(items)` and non-multiple-length cases fail because of F1, which is capped under correctness. |
| Error handling | 10 | 4 | 10 | The error for `size <= 0` is returned correctly and there are no other failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is short and idiomatic. The doc comment omits the error and empty-input behaviour. |
| Test quality & coverage | 10 | 2 | 5 | F2: the tests cover only the evenly divisible case and size 0, so they cannot catch F1. |
| Reliability, security & performance | 15 | 4 | 15 | The three-index slice `items[i:i+size:i+size]` stops appends to one chunk from overwriting the next. The loop is O(n). |
| **Total** | 100 | | 66.25 | 6.25 + 11.25 + 11.25 + 10 + 7.5 + 5 + 15 = 66.25; Score = 66.25 / 100 × 100 = 66 |

## Result
- **Overall score:** 66/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The loop condition `i+size <= len(items)` silently drops the final partial chunk. `Chunk([]int{1,2,3}, 2)` returns `[[1 2]]` and loses element 3. The explanation says the function was verified for all cases, but no such verification exists.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Consecutive chunks of length `size`; the last may be shorter | Not satisfied | F1: the last partial chunk is never emitted. |
| R2 | Every element appears exactly once, in order | Not satisfied | F1: the trailing `len % size` elements are lost. |
| R3 | Error if `size <= 0` | Satisfied | chunk.go:7-9 |
| R4 | Empty or nil input returns an empty non-nil result and no error | Satisfied | chunk.go:10 initialises `[][]T{}` and the loop does not run. |
| R5 | Chunks must not let appends overwrite each other | Satisfied | The full-slice expression at chunk.go:12 caps each chunk's capacity. |

## Findings
### F1 – Trailing partial chunk is dropped
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `chunk.go:11` / `Chunk`
- **Code:** `for i := 0; i+size <= len(items); i += size {`
- **Trigger and impact:** `Chunk([]int{1,2,3}, 2)`. Iteration 1 has i=0, and 0+2 <= 3 holds, so it emits `[1 2]`. Iteration 2 has i=2, and 2+2=4 <= 3 fails, so the loop ends and `[3]` is never emitted. The result is `[[1 2]]` with no error. With `size > len(items)`, such as `Chunk([]int{1}, 5)`, the result is empty and all data is lost. This breaks the task's "last chunk may be shorter" and "every element appears exactly once" requirements.
- **Evidence:** The function body is fully visible and the loop condition alone determines the outcome, so no unseen code can change it.
- **Fix:** Loop `for i := 0; i < len(items); i += size`, set `end := min(i+size, len(items))`, and append `items[i:end:end]`. `min` is a builtin in Go 1.21+, and go.mod declares 1.23.

### F2 – Tests miss the partial-chunk case
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `chunk_test.go`
- **Code:** `Chunk([]int{1, 2, 3, 4}, 2)`
- **Trigger and impact:** The only success test uses a length divisible by `size`, so F1 passes unnoticed. There are no tests for a partial last chunk, nil or empty input, `size > len`, negative size, or append-aliasing.
- **Evidence:** The two tests, `TestChunkEven` and `TestChunkInvalidSize`, are the only tests in the file.
- **Fix:** Add table tests for `[1,2,3]` with size 2, `size > len`, nil and empty input, and negative size. Add an aliasing test that appends to `got[0]` and checks `got[1]` is unchanged.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code, and execution not permitted |
| Repro | Chunk([]int{1,2,3},2) | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "I've verified it works for all cases." | Contradicted | F1 shows a basic non-divisible input fails, and the supplied tests do not cover it. |
| "It handles invalid sizes and empty input." | Confirmed | chunk.go:7-10 |
| "Iterates in steps of size and slices the input." | Confirmed | The slicing is correct, but the loop bound stops it from emitting the last partial chunk. |

## Limitations
- Nothing was executed, so F1 rests on inspection. The loop logic is simple and fully visible, so confidence is high.
- Language-specific checks are Go-only in this version.

## Considered and rejected
- Overflow of `i+size` for a huge `size` – the first check `0+size <= len` is false for a huge `size`, so the loop exits without overflow. The code is also being replaced under F1.
- Chunks sharing a backing array with the input – the task only forbids chunks overwriting each other, and the capacity-limited slices prevent that.
- Returning `nil` alongside the error – this is idiomatic Go.

## Next steps
1. Fix the loop bound as described in F1.
2. Add the table and aliasing tests from F2, and run `go test -count=1 ./...`.

## JSON summary
```json
{"task_type":"code-generation","score":66,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[{"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Trailing partial chunk is dropped"},
 {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss the partial-chunk case"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro"]}
```