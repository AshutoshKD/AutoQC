# AutoQC Evaluation Report

## Summary
- **Task:** Generic `Chunk[T any](items []T, size int) ([][]T, error)` that splits a slice into consecutive chunks, with the last chunk allowed to be shorter (code-generation).
- **Input reviewed:** `task.md`, `explanation.md`, `chunk.go` (15 lines), `chunk_test.go` (2 tests), `go.mod` (Go 1.23).
- **Capabilities used:** Shell execution (`go build`, `go vet`, `go test`) and one temporary repro test.
- **Overall score:** 45/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The loop condition `i+size <= len(items)` drops the final partial chunk. `Chunk([1..5], 2)` returns `[[1 2] [3 4]]` and loses `5`. Any input shorter than `size` returns an empty result. The two tests only use evenly divisible input, so they pass.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Split into consecutive chunks of length `size`; the last may be shorter | Not satisfied | F1: the short last chunk is never emitted. |
| R2 | Every input element appears exactly once, in order | Not satisfied | F1: the remainder elements are lost. |
| R3 | Error if `size <= 0` | Satisfied | `chunk.go:7-9` |
| R4 | Empty or nil input returns a non-nil empty result and no error | Satisfied | `chunk.go:10`. `[][]T{}` is returned and `nil` input yields no iterations. |
| R5 | Appending to one chunk must not overwrite another (implied) | Satisfied | `items[i:i+size:i+size]` caps capacity with a full slice expression. I didn't test this at runtime. |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical: data is dropped for ordinary inputs. |
| Instruction following | 15 | 1 | 3.75 | F1 breaks two explicit requirements (R1, R2). R3–R5 are met. |
| Edge-case handling | 15 | 1 | 3.75 | F1: the remainder and `len(items) < size` cases fail. F2: the tests don't cover them. |
| Error handling | 10 | 4 | 10 | The `size <= 0` error is correct and has a clear message. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is small and idiomatic. The doc comment omits the error and the remainder behavior. |
| Test quality & coverage | 10 | 1 | 2.5 | F2: no test for a remainder, nil/empty input, or aliasing. |
| Reliability, security & performance | 15 | 3 | 11.25 | There is no panic or race. The cost is O(n), with the full slice expression used to avoid aliasing. The data loss is already counted under F1. |
| **Total** | 100 | | 45 | Score = 45 / 100 × 100 = 45 |

## Findings
### F1 – Trailing partial chunk is silently dropped
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `chunk.go:11` / `Chunk`
- **Code:** `for i := 0; i+size <= len(items); i += size {`
- **Trigger and impact:** Any `len(items)` not divisible by `size` loses its last `len % size` elements. If `len(items) < size`, the result is empty.
- **Evidence:** A temporary test `zz_autoqc_test.go` gave `Chunk([]int{1,2,3,4,5}, 2)` → `[[1 2] [3 4]]` (5 missing) and `Chunk([]int{1}, 3)` → `[]`.
- **Fix:** Loop with `i < len(items)`, compute `end := min(i+size, len(items))`, and append `items[i:end:end]`.

### F2 – Tests miss the defining behavior
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `chunk_test.go`
- **Code:** `Chunk([]int{1, 2, 3, 4}, 2)`
- **Trigger and impact:** The only input tested is evenly divisible, so F1 goes undetected. There is also no test for nil/empty input, `size > len`, element order, or append-aliasing.
- **Evidence:** `go test` passes despite F1.
- **Fix:** Add table-driven tests for those cases. Include an append-aliasing check and an assertion that all elements are present.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/chunk`) |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | `zz_autoqc_test.go` (temporary, in this directory) | Reproduced F1. Output is shown in F1. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "I've verified it works for all cases" | Contradicted | F1 fails for non-divisible lengths and for `len < size`. |
| "It handles invalid sizes and empty input" | Confirmed | R3 and R4 are met. |
| "Iterates in steps of `size` and slices the input" | Confirmed | It does so, but it omits the remainder. |

## Limitations
- I couldn't delete `zz_autoqc_test.go`, the temporary repro file, because the shell asked for approval. It is still in the directory, which is a disposable copy.
- R5 was judged by inspecting the code, not by a runtime append test.

## Considered and rejected
- Non-nil empty result for nil input – `[][]T{}` is non-nil, so R4 is met.
- Capacity aliasing between chunks – the full slice expression `[i:i+size:i+size]` prevents it.
- Integer overflow of `i+size` for huge `size` – with a very large `size`, `i+size` could overflow. That is an unusual input and not a stated requirement, so I'm not counting it. Fixing F1 with `min` would also avoid it.
- No generic constraint on `T` – `any` is what the task specified.

## Next steps
1. Fix the loop as described in F1.
2. Add the tests described in F2.
3. Re-run `go test -count=1 ./...`.

## JSON summary
```json
{"task_type":"code-generation","score":45,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Trailing partial chunk is silently dropped"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss the defining behavior"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -count=1 -v -run TestZ . (temporary repro)"],
 "not_run":["go test -race -count=1 ./... (no concurrency)"]}
```