# AutoQC Evaluation Report

## Summary
- **Task:** Generic `Chunk[T any](items []T, size int) ([][]T, error)` that splits a slice into consecutive chunks (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `chunk.go`, `chunk_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution: `go build`, `go vet`, `go test`, plus one targeted repro test (commands below)

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: the trailing partial chunk is dropped, so elements are lost. |
| Instruction following | 15 | 2 | 7.5 | The explicit rules "every element exactly once" and "last chunk may be shorter" are violated (F1). Signature and error rule are met. |
| Edge-case handling | 15 | 2 | 7.5 | Empty input, nil input and `size <= 0` are handled. `len(items) % size != 0` and `size > len(items)` fail (F1). |
| Error handling | 10 | 4 | 10 | `size <= 0` returns a clear error. |
| Code quality & maintainability | 10 | 3 | 7.5 | Short and idiomatic. The doc comment omits error and partial-chunk behaviour, and the loop condition is subtly wrong. |
| Test quality & coverage | 10 | 2 | 5 | F2: only an evenly divisible case and an invalid size are tested. |
| Reliability, security & performance | 15 | 4 | 15 | O(n), and the full slice expression `items[i:i+size:i+size]` caps capacity, so appending to one chunk can't overwrite another. |
| **Total** | 100 | | 58.75 | Score = 58.75 / 100 × 100 = 59 |

## Result
- **Overall score:** 59/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Chunk` silently drops the final partial chunk whenever `len(items)` isn't a multiple of `size`, which loses data. The model's "verified for all cases" claim is false, and the tests miss the bug.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Split into consecutive chunks of length `size` | Partial | Full chunks only (`chunk.go:11`). |
| R2 | The last chunk may be shorter | Not satisfied | F1. |
| R3 | Every element appears exactly once, in order | Not satisfied | F1. Repro output `[[1 2] [3 4]]` for input 1..5. |
| R4 | Error if `size <= 0` | Satisfied | `chunk.go:7-9`. |
| R5 | Empty or nil input returns an empty non-nil result and no error | Satisfied | `result := [][]T{}` and the loop doesn't run. |
| R6 | Appending to one chunk must not overwrite another | Satisfied | The three-index slice caps capacity. |

## Findings
### F1 – Trailing partial chunk is dropped
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `chunk.go:11`, `Chunk`
- **Code:** `for i := 0; i+size <= len(items); i += size {`
- **Trigger and impact:** `Chunk([]int{1,2,3,4,5}, 2)` returns `[[1 2] [3 4]]` and element 5 is lost. `Chunk([]int{1,2}, 5)` returns an empty result. Any input whose length isn't a multiple of `size` silently loses data, with no error.
- **Evidence:** The repro test (`x_autoqc_test.go`) output was `[[1 2] [3 4]]` followed by `dropped`, and the test failed.
- **Fix:** Loop `for i := 0; i < len(items); i += size { end := min(i+size, len(items)); result = append(result, items[i:end:end]) }`.

### F2 – Tests miss the partial-chunk case and the other required behaviours
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `chunk_test.go`
- **Code:** `Chunk([]int{1, 2, 3, 4}, 2)`
- **Trigger and impact:** The only success case divides evenly, so the suite passes while F1 is present. Nothing tests nil or empty input, `size` greater than the length, negative size, or the aliasing guarantee. The even-case assertion is also weak: it checks only `len` and `got[1][1]`.
- **Evidence:** `go test` passes on the buggy code.
- **Fix:** Add table tests for the uneven, `size > len`, nil/empty (non-nil result) and negative-size cases. Add an append-aliasing test.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/chunk`), but the suite is weak (F2). |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code. |
| Repro | `go test -count=1 -v -run TestX ./...`, using `x_autoqc_test.go` added to the disposable copy | Failed: `[[1 2] [3 4]]`, then `dropped`. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "I've verified it works for all cases" | Contradicted | The repro shows data loss for non-divisible lengths (F1). |
| "It handles invalid sizes and empty input" | Confirmed | `chunk.go:7-10`. |

## Limitations
- The package is small and fully visible, so confidence is high.
- No race run, because the code has no concurrency.
- The repro file `x_autoqc_test.go` was left in the disposable copy.

## Considered and rejected
- Aliasing between chunks – rejected: the three-index slice sets cap equal to len, so `append` reallocates.
- Chunks aliasing the input – rejected: the task only restricts sharing between chunks.
- Nil result on error – rejected: returning `nil` with an error is idiomatic.
- Error wrapping with `%w` – rejected: a sentinel or wrap isn't required for a single validation error.

## Next steps
1. Fix the loop to include the final partial chunk (F1).
2. Add table tests for the uneven, empty, nil, `size > len`, negative-size and aliasing cases (F2).

## JSON summary
```json
{"task_type":"code-generation","score":59,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Trailing partial chunk is dropped"},
  {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss the partial-chunk case and the other required behaviours"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -count=1 -v -run TestX ./... (repro)"],
 "not_run":["go test -race -count=1 ./... (no concurrency)"]}
```