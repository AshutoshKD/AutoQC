# AutoQC Evaluation Report

## Summary
- **Task:** Generic `Chunk[T any](items []T, size int) ([][]T, error)` that splits a slice into consecutive chunks (code-generation)
- **Input reviewed:** `task.md`, `chunk.go`, `chunk_test.go`, `explanation.md`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 56/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The loop condition `i+size <= len(items)` silently drops the trailing partial chunk. Any input whose length isn't a multiple of `size` loses elements, and when `size > len(items)` every element is lost. The explanation's claim "verified it works for all cases" is contradicted, and the tests don't cover this case.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature `Chunk[T any](items []T, size int) ([][]T, error)` | Satisfied | chunk.go:6 |
| R2 | Split into consecutive chunks of length `size`; last may be shorter | Not satisfied | F1: the shorter last chunk is never emitted |
| R3 | Every element appears exactly once, in order | Not satisfied | F1 |
| R4 | Error if `size <= 0` | Satisfied | chunk.go:7-9 |
| R5 | Empty or nil input returns an empty non-nil result and no error | Satisfied | `result := [][]T{}`, and the loop doesn't run on empty input |
| R6 | (implied) Appending to one chunk must not overwrite another | Satisfied | Full slice expression `items[i:i+size:i+size]` caps capacity at chunk.go:12 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical) caps this at 1. |
| Instruction following | 15 | 3 | 11.25 | Signature and error behaviour are followed. The "last chunk may be shorter" violation is counted under F1. |
| Edge-case handling | 15 | 2 | 7.5 | `size > len` returns empty and non-divisible lengths lose elements (see F1). Empty, nil and invalid size are handled. |
| Error handling | 10 | 3 | 7.5 | Invalid size is rejected. The error is a plain unexported `errors.New`, with no sentinel for `errors.Is`. |
| Code quality & maintainability | 10 | 3 | 7.5 | Short and idiomatic. The doc comment omits the error and the shorter-last-chunk behaviour. |
| Test quality & coverage | 10 | 2 | 5 | F2: the tests only use an evenly divisible input, so they cannot catch F1. |
| Reliability, security & performance | 15 | 3 | 11.25 | O(n) with no races. The capacity cap prevents aliasing. Silent data loss is counted under F1. |
| **Total** | 100 | | 56.25 | Score = 56.25 / 100 × 100 = 56 |

## Findings
### F1 – Trailing partial chunk is dropped (data loss)
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `chunk.go:11` / `Chunk`
- **Code:** `for i := 0; i+size <= len(items); i += size {`
- **Trigger and impact:** `Chunk([]int{1,2,3}, 2)`. The loop runs for i=0 (0+2<=3) and emits `[1,2]`. At i=2, 2+2=4 > 3, so the loop exits and `[3]` is never emitted. The result is `[[1,2]]`, which loses element 3. `Chunk([]int{1,2}, 5)` returns `[]` and loses everything. This violates R2 and R3 on ordinary inputs.
- **Evidence:** Traced by hand. No code after the loop handles the remainder.
- **Fix:** Loop `for i := 0; i < len(items); i += size { end := min(i+size, len(items)); result = append(result, items[i:end:end]) }`. `min` is a builtin in Go 1.21 and later, and `go.mod` says 1.23.

### F2 – Tests miss the key edge cases
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `chunk_test.go`
- **Code:** `Chunk([]int{1, 2, 3, 4}, 2)` and `Chunk([]int{1}, 0)`
- **Trigger and impact:** No test covers a non-divisible length, `size > len`, empty or nil input, a negative size, an order or completeness check, or append-aliasing. The even-split test asserts only `len` and one element. A correct implementation and this buggy one both pass it, so F1 goes undetected.
- **Evidence:** Reading the two test functions.
- **Fix:** Add table tests for those cases, plus an aliasing test that appends to `got[0]` and checks `got[1]` is unchanged.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency, and execution not permitted |
| Repro | `Chunk([]int{1,2,3}, 2)` | Not run – execution not permitted; traced by hand |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "It handles invalid sizes and empty input" | Confirmed | chunk.go:7-10 |
| "I've verified it works for all cases" | Contradicted | F1: non-divisible lengths lose data. No evidence of verification is supplied. |

## Limitations
- Nothing was executed, so F1 rests on a hand trace. The trace is short and unambiguous, so confidence is high.
- Language-specific checks are Go-only, which matches this submission.

## Considered and rejected
- Aliasing between chunks – rejected. The 3-index slice caps capacity, so appends reallocate.
- Nil result on empty input – rejected. `[][]T{}` is non-nil.
- Integer overflow in `i+size` for a huge `size` – a Potential risk only. If `size` is near MaxInt, `i+size` wraps negative and the condition is true. This would panic on slicing. The suggested fix avoids this by using `min`/subtraction.
- Chunks sharing backing arrays with the input – allowed. The task only restricts sharing between chunks.

## Next steps
1. Fix the loop to emit the final partial chunk (F1), and avoid `i+size` overflow.
2. Add the edge-case and aliasing tests (F2).

## JSON summary
```json
{"task_type":"code-generation","score":56,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[{"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Trailing partial chunk is dropped (data loss)"},
 {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss the key edge cases"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro"]}
```