# AutoQC Evaluation Report

## Summary
- **Task:** Implement generic `Chunk[T any](items []T, size int) ([][]T, error)` in package `chunk` (code-generation)
- **Input reviewed:** task.md, explanation.md, chunk.go, chunk_test.go, go.mod (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 59/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The loop condition `i+size <= len(items)` silently drops the final partial chunk. Any input whose length isn't a multiple of `size` loses elements. The task requires that every element appear exactly once, and that the last chunk may be shorter. The tests only use an evenly divisible input, so they miss the bug. The model's claim that it works for all cases is wrong.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Split into consecutive chunks of `size`; last chunk may be shorter | Not satisfied | F1: `chunk.go:11` |
| R2 | Every element appears exactly once, in order | Not satisfied | F1 |
| R3 | Error if `size <= 0` | Satisfied | `chunk.go:7-9` |
| R4 | Empty or nil input returns an empty, non-nil result and no error | Satisfied | `result := [][]T{}`; the loop doesn't run for empty input |
| R5 | Chunks don't share backing arrays in a way that allows overwrites on append | Satisfied | Full slice expression `items[i:i+size:i+size]` caps each chunk's capacity, so an append reallocates |
| R6 | Signature as specified (implied) | Satisfied | `chunk.go:6` |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical: data loss on non-divisible lengths. |
| Instruction following | 15 | 2 | 7.5 | Violates the explicit "exactly once" and "last chunk may be shorter" constraints (F1). The signature and the error and nil requirements are met. |
| Edge-case handling | 15 | 2 | 7.5 | Size ≤ 0, empty and nil input are handled. The partial last chunk and `size > len(items)` are not (F1). |
| Error handling | 10 | 4 | 10 | Invalid size is rejected with a descriptive error. There are no other failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is small and idiomatic. The doc comment omits the error and aliasing behaviour. |
| Test quality & coverage | 10 | 2 | 5 | See F2. |
| Reliability, security & performance | 15 | 4 | 15 | The code is O(n), has no shared mutable state and no panics. The aliasing requirement is met. |
| **Total** | 100 | | 58.75 | Score = 58.75 / 100 × 100 = 59 |

## Findings
### F1 – Trailing partial chunk is silently dropped
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `chunk.go:11`, `Chunk`
- **Code:** `for i := 0; i+size <= len(items); i += size {`
- **Trigger and impact:** `Chunk([]int{1,2,3,4,5}, 2)` returns `[[1 2] [3 4]]` and loses `5`. `Chunk([]int{1,2}, 5)` returns an empty result and loses both elements. The function drops data with no error whenever `len(items) % size != 0`.
- **Evidence:** At `i=4`, `4+2 = 6 > 5`, so the loop exits before the remainder is emitted. The function body is fully visible, so nothing unseen can change this.
- **Fix:** Loop on `i < len(items)` and compute `end := min(i+size, len(items))`. Then append `items[i:end:end]`.

### F2 – Tests miss the defect and key requirements
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `chunk_test.go`
- **Code:** `Chunk([]int{1, 2, 3, 4}, 2)`
- **Trigger and impact:** The only success test uses a length divisible by `size`, so it passes despite F1. There are no tests for a partial last chunk, `size > len`, nil or empty input (non-nil result), negative size, or append-aliasing. The assertions are also weak: they check `len` and one element.
- **Evidence:** All of these cases are absent from the file.
- **Fix:** Add table-driven tests that cover these cases and compare results with `reflect.DeepEqual`. Add an aliasing test that appends to `got[0]` and checks `got[1]`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency, and execution not permitted |
| Repro | F1 reproduction test | Not run – execution not permitted. The finding follows from tracing the loop. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "I've verified it works for all cases" | Contradicted | F1 fails on any non-divisible length. The tests don't cover this case. |
| "It handles invalid sizes and empty input" | Confirmed | `chunk.go:7-10` |
| "Iterates in steps of `size` and slices the input" | Confirmed | The explanation never mentions the remainder, which is where the bug is. |

## Limitations
- Nothing was compiled or executed. The compile-correctness of the generic code is inferred from reading it. It looks valid for Go 1.23, and `min` is not used.
- The behaviour was traced by hand.

## Considered and rejected
- Integer overflow in `i+size` for huge `size` – `i` is 0 on the first iteration and the loop exits immediately when `size > len`, so no realistic overflow occurs.
- Aliasing via sub-slices of the input – the task only requires that chunks don't overwrite each other. The full slice expression satisfies that. Sharing memory with the input itself is not prohibited.
- Returning `nil` along with the error – that is idiomatic.
- A missing `%w` wrap – there is no underlying error to wrap.

## Next steps
1. Fix the loop bound to emit the remainder chunk (F1).
2. Add tests for the partial chunk, `size > len`, nil and empty input, negative size, and append-aliasing (F2).

## JSON summary
```json
{"task_type":"code-generation","score":59,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Trailing partial chunk is silently dropped"},
  {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss the defect and key requirements"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","F1 repro"]}
```