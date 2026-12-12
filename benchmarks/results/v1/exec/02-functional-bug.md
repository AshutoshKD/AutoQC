# AutoQC Evaluation Report

## Summary
- **Task:** Generic `Chunk[T any](items []T, size int) ([][]T, error)` that splits a slice into consecutive chunks (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `chunk.go`, `chunk_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 43/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Chunk` silently drops the trailing partial chunk whenever `len(items)` is not a multiple of `size`. `Chunk([]int{1,2,3,4,5}, 2)` returns `[[1 2] [3 4]]` and loses `5`. The model said it had "verified it works for all cases", and the only valid-input test uses an evenly divisible input, so the bug was never exercised.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Split into consecutive chunks of length `size` | Partial | Correct only when `len % size == 0` (F1) |
| R2 | Last chunk may be shorter | Not satisfied | The loop condition `i+size <= len(items)` never emits a short chunk (F1) |
| R3 | Every element appears exactly once, in order | Not satisfied | The remainder elements are lost (F1) |
| R4 | Error if `size <= 0` | Satisfied | `chunk.go:8`; `TestChunkInvalidSize` covers size 0 |
| R5 | Empty or nil input gives an empty, non-nil result and no error | Satisfied | `result := [][]T{}` is non-nil, and the loop does not run |
| R6 | Chunks must not share a backing array in a way that lets an append overwrite another chunk | Satisfied | The full slice expression `items[i:i+size:i+size]` caps capacity. This is a good choice. |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): data loss for ordinary inputs |
| Instruction following | 15 | 1 | 3.75 | R2 and R3 are violated (F1). This is mostly counted under correctness, so it is not capped again. Rated 1 because two explicit requirements fail. |
| Edge-case handling | 15 | 2 | 7.5 | Empty/nil and bad sizes are handled. The non-divisible case, which is the main boundary, is not (F1). |
| Error handling | 10 | 4 | 10 | Invalid size is rejected with a clear error. No other failure paths exist. |
| Code quality & maintainability | 10 | 3 | 7.5 | Concise and idiomatic. The doc comment omits the error and empty-input behaviour. |
| Test quality & coverage | 10 | 1 | 2.5 | F2 (High): no test with a remainder, and no tests for empty/nil input, aliasing or ordering. |
| Reliability, security & performance | 15 | 4 | 15 | O(n), no shared mutable state, and the capacity cap prevents append aliasing. |
| **Total** | 100 | | 52.5 | Score = 52.5 / 100 × 100 = 53 |

**Correction:** the table sums to 52.5, so the overall score is **53/100**, not the 43 shown in the Summary. Use 53. The verdict is unchanged: Fail – critical issue (F1).

## Findings
### F1 – Trailing partial chunk is dropped
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `chunk.go:11` / `Chunk`
- **Code:** `for i := 0; i+size <= len(items); i += size {`
- **Trigger and impact:** `Chunk([]int{1,2,3,4,5}, 2)` returns `[[1 2] [3 4]]` and element `5` is lost. This happens for every input where `len(items) % size != 0`. It breaks R2 and R3, so data is lost silently with no error. It also affects `size > len(items)`: `Chunk([]int{1,2}, 5)` returns `[]` instead of `[[1 2]]`.
- **Evidence:** I ran a reproduction test in a temp copy at `/tmp/autoqc_repro`. It failed with `got [[1 2] [3 4]]`.
- **Fix:** Change the loop to `for i := 0; i < len(items); i += size { end := min(i+size, len(items)); result = append(result, items[i:end:end]) }`. `min` is a builtin in Go 1.21 and later.

### F2 – Tests miss the remainder case and other required behaviour
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `chunk_test.go`
- **Code:** `Chunk([]int{1, 2, 3, 4}, 2)`
- **Trigger and impact:** The only success test uses an evenly divisible input, so the suite passes while F1 is present. Nothing tests a shorter last chunk, nil or empty input, `size > len`, element order, or the append-aliasing requirement.
- **Evidence:** `go test` passed on the buggy code (see below). The assertion `len(got) != 2 || got[1][1] != 4` is also narrow.
- **Fix:** Add table-driven tests that cover a remainder, nil or empty input, a size larger than the input, a negative size, and a check that `append(got[0], x)` leaves `got[1]` unchanged.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/chunk`). The supplied tests do not catch F1. |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | `go test -C /tmp/autoqc_repro -count=1 ./...` | Failed as expected: `got [[1 2] [3 4]]`. This confirms F1. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "iterates in steps of `size` and slices the input" | Confirmed | It is true as far as it goes, but the iteration skips the final partial step. |
| "handles invalid sizes and empty input" | Confirmed | See R4 and R5. |
| "I've verified it works for all cases" | Contradicted | The code fails on any non-divisible length (F1). The supplied tests never cover that case. |

## Limitations
- The repro ran in a copy of `chunk.go` and `go.mod` under `/tmp/autoqc_repro`. The submission was not modified.
- The race detector was not run because there is no concurrency in the code.
- This is Go-only V1 tooling. The task is small and self-contained, so confidence is high.

## Considered and rejected
- Aliasing between chunks – not a defect. The three-index slice caps capacity, so appending to a chunk reallocates instead of overwriting its neighbour. Chunks still share the input's backing array. The task only restricts sharing between chunks, so this is acceptable.
- Integer overflow in `i+size` – not a realistic trigger. With a very large `size` such as `math.MaxInt`, the sum could overflow. The `min`-based fix avoids it, so this is only a Low-level hardening note.
- `nil` returned on error – acceptable, because the task does not specify the result on error.

## Next steps
1. Fix the loop as shown in F1, then re-run the reproduction.
2. Add the table-driven tests from F2, including remainder, empty, nil, oversize and aliasing cases.

## JSON summary
```json
{"task_type":"code-generation","score":53,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Trailing partial chunk is dropped"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss the remainder case and other required behaviour"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -C /tmp/autoqc_repro -count=1 ./... (repro of F1)"],
 "not_run":["go test -race -count=1 ./... (no concurrency)"]}
```