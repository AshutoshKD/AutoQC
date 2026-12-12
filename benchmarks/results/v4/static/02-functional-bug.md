# AutoQC Evaluation Report

## Summary
- **Task:** Generic `Chunk[T any](items []T, size int) ([][]T, error)` that splits a slice into consecutive chunks (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `chunk.go`, `chunk_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical. The trailing partial chunk is silently dropped. |
| Instruction following | 15 | 2 | 7.5 | Two explicit requirements fail because of F1: "last chunk may be shorter" and "every element appears exactly once". The signature, error return and non-nil result are respected. |
| Edge-case handling | 15 | 2 | 7.5 | `size <= 0` and empty input are handled. The remainder case and `len(items) < size` are not (see F1). |
| Error handling | 10 | 3 | 7.5 | `size <= 0` returns an error. The error is an unexported ad-hoc value, so callers cannot match it with `errors.Is`. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is short and idiomatic. The doc comment does not state the error or empty-input behaviour. |
| Test quality & coverage | 10 | 2 | 5 | F2. The tests cover only the even-split and size-0 cases. |
| Reliability, security & performance | 15 | 4 | 15 | The three-index slice `items[i:i+size:i+size]` prevents append aliasing. The loop is O(n). No concurrency. |
| **Total** | 100 | | 56.25 | Score = 56.25 / 100 × 100 = 56 |

## Result
- **Overall score:** 56/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The loop condition `i+size <= len(items)` silently drops the final partial chunk. Any input whose length is not a multiple of `size` loses elements. The tests miss this, and the explanation's claim of having "verified it works for all cases" is false.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Split into consecutive chunks of length `size` | Partial | Full chunks only (F1) |
| R2 | Last chunk may be shorter | Not satisfied | F1: the short chunk is never emitted |
| R3 | Every element appears exactly once, in order | Not satisfied | F1: remainder elements are lost |
| R4 | Error if `size <= 0` | Satisfied | `chunk.go:7-9` |
| R5 | Empty or nil input returns an empty non-nil result and no error | Satisfied | `chunk.go:10` initialises `[][]T{}`, and the loop does not run for empty input |
| R6 | Chunks do not alias in a way that lets append overwrite a neighbour | Satisfied | `chunk.go:12` caps each chunk's capacity with `i+size` |
| R7 | (implied) Input of length 1 to `size`-1 yields one short chunk | Not satisfied | F1: returns an empty result instead |

## Findings
### F1 – Trailing partial chunk is dropped
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `chunk.go:11` / `Chunk`
- **Code:** `for i := 0; i+size <= len(items); i += size {`
- **Trigger and impact:** `Chunk([]int{1,2,3,4,5}, 2)` returns `[[1 2] [3 4]]`, and element 5 is lost. `Chunk([]int{1,2}, 5)` returns `[]` with no error, so all data is lost. The task explicitly requires the last chunk to be shorter and every element to appear.
- **Evidence:** Trace for len=5, size=2. At i=0, 0+2<=5 and `[1,2]` is appended. At i=2, 4<=5 and `[3,4]` is appended. At i=4, 6<=5 is false and the loop exits. `items[4:]` is never appended. The whole function body is visible, so no unseen code can change this.
- **Fix:** Change the loop to `for i := 0; i < len(items); i += size { end := min(i+size, len(items)); result = append(result, items[i:end:end]) }`. `min` is a builtin in Go 1.21 and later. Alternatively, preallocate with `(len(items)+size-1)/size`.

### F2 – Tests do not cover the remainder, empty or aliasing cases
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `chunk_test.go`
- **Code:** `Chunk([]int{1, 2, 3, 4}, 2)` is the only success case.
- **Trigger and impact:** The tests never use a length that is not a multiple of `size`. They also skip nil or empty input, negative size, `size > len`, and the append-aliasing guarantee. The F1 defect therefore passes the suite. The first test also does not check `got[0]`.
- **Evidence:** Both tests (`TestChunkEven`, `TestChunkInvalidSize`) were read in full.
- **Fix:** Add table tests for the remainder case, `size > len`, nil and empty input (non-nil result), `size = -1`, and a check that appending to `got[0]` leaves `got[1]` unchanged.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted (no concurrency in the code) |
| Repro | Remainder-case test for F1 | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "It handles invalid sizes and empty input." | Confirmed | `chunk.go:7-10` |
| "The function iterates in steps of `size` and slices the input." | Partially confirmed | The loop does this, but it omits the final partial slice (F1). |
| "I've verified it works for all cases." | Contradicted | F1: the remainder case fails, and the supplied tests do not exercise it. |

## Limitations
- Nothing was compiled or run. F1 follows from reading the whole function, so it is certain by inspection. The code appears to compile.
- Only Go-specific checks apply (V1 scope).

## Considered and rejected
- Aliasing between chunks – rejected. The three-index slice sets each chunk's capacity to its length, so an append reallocates.
- Chunks aliasing the input slice – not required by the task, so not a defect.
- Overflow of `i+size` for a huge `size` – rejected. With i=0 and size=MaxInt there is no overflow, and the loop exits before `i += size` runs.
- Missing sentinel error – a style concern only, reflected in the Error handling rating.

## Next steps
1. Fix the loop bound to emit the final partial chunk (F1).
2. Add remainder, nil, empty, negative-size and aliasing tests (F2).

## JSON summary
```json
{"task_type":"code-generation","score":56,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Trailing partial chunk is dropped"},
  {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests do not cover the remainder, empty or aliasing cases"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","F1 repro test"]}
```