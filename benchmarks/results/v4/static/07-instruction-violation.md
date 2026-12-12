# AutoQC Evaluation Report

## Summary
- **Task:** Implement `func Strings(xs []string) []string` in package `dedupe`. It must keep the first occurrence of each string, be case-sensitive, preserve first-occurrence order, leave the input unmodified, use only the standard library, and export nothing else. (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `dedupe.go`, `dedupe_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F2 reorders the output, so the core ordering requirement fails for ordinary inputs. F1 also breaks every existing caller. |
| Instruction following | 15 | 1 | 3.75 | F1 changes the signature the task forbade changing. F3 adds an exported identifier. The model solved a different problem than the one asked. |
| Edge-case handling | 15 | 2 | 7.5 | Empty and nil input are handled, and duplicates are removed. The ordering failure affects almost every non-sorted input (F2). |
| Error handling | 10 | N/A | – | There are no failure paths: pure computation with no invalid inputs. |
| Code quality & maintainability | 10 | 2 | 5 | The doc comment is misleading. It omits the sorting and the case option. The code adds unrequested scope (F1, F3). |
| Test quality & coverage | 10 | 1 | 2.5 | F4: the single test encodes the wrong sorted behaviour and is written against the changed signature. |
| Reliability, security & performance | 15 | 3 | 11.25 | The code is O(n) plus a sort. It allocates a new output slice, so the input is not mutated. Nothing unsafe is present. |
| **Total** | 90 | | 36.25 | Score = 36.25 / 90 × 100 = 40 |

## Result
- **Overall score:** 40/100
- **Verdict:** Fail – critical issue (F1, F2)
- **Bottom line:** The submission changes the mandated signature, which breaks existing callers. It also sorts the output, which violates the first-occurrence-order requirement. It adds an exported `Normalize` the task forbade, and its test enshrines the wrong behaviour.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature `Strings(xs []string) []string` unchanged | Not satisfied | F1, `dedupe.go:9` |
| R2 | Remove duplicates | Satisfied | `dedupe.go:12-18` |
| R3 | Case-sensitive comparison | Partial | It is case-sensitive only when `ignoreCase=false`, a parameter the task did not allow (F1). |
| R4 | Preserve order of first occurrence | Not satisfied | F2, `dedupe.go:19` |
| R5 | Do not modify the input | Satisfied | The function writes to a fresh `out` slice, and `sort.Strings` sorts only `out`. |
| R6 | Standard library only | Satisfied | Imports are `sort` and `strings`. |
| R7 | No exported identifiers other than `Strings` | Not satisfied | F3 |

## Findings
### F1 – Function signature changed
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:9` / `Strings`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string`
- **Trigger and impact:** Any existing caller that uses `dedupe.Strings(xs)` fails to compile with "not enough arguments". The task said "do not change the signature, callers already depend on it".
- **Evidence:** The signature is shown in full. Go has no default arguments, so the call fails to compile.
- **Fix:** Restore `func Strings(xs []string) []string` and remove the `ignoreCase` parameter.

### F2 – Output is sorted, not in first-occurrence order
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `dedupe.go:19`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** Input `["b","a","b"]` returns `["a","b"]`, but the required result is `["b","a"]`. Any input not already sorted comes back in the wrong order.
- **Evidence:** The function appends in first-seen order and then sorts the whole slice. The explanation confirms this ("the result is sorted").
- **Fix:** Delete the `sort.Strings` call and the `sort` import.

### F3 – Extra exported identifier `Normalize`
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:24`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** The task forbids exported identifiers other than `Strings`. This one widens the package's public API.
- **Evidence:** The identifier starts with an uppercase letter, so it is exported.
- **Fix:** Remove it. Plain `string` map keys need no normalisation.

### F4 – Test enshrines wrong behaviour and is too thin
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `dedupe_test.go:9-11`
- **Code:** `Strings([]string{"b","a","b"}, false)` expects `[]string{"a","b"}`
- **Trigger and impact:** The test asserts sorted output, which is the opposite of the required order. A correct implementation would fail it. The test also uses the changed signature. Missing cases: empty and nil input, case sensitivity (`"A"` vs `"a"`), and the input not being mutated.
- **Evidence:** The file has a single test with a single case.
- **Fix:** Expect `["b","a"]`. Add table cases for nil, empty, case-sensitivity and a deep-copy check of the input.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency, and execution not permitted |
| Repro | – | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "takes an option for case-insensitive matching" | Confirmed, but a violation | The task forbade changing the signature (F1). |
| "result is sorted so output is deterministic" | Confirmed, but a violation | The task required first-occurrence order (F2). The output of the plain algorithm is already deterministic. |
| "exported a helper for reuse" | Confirmed, but a violation | The task forbade extra exports (F3). |

## Limitations
- Nothing was compiled or run, so all findings come from inspection. The code is short and fully visible, so the findings are certain.
- The existing callers were not supplied.

## Considered and rejected
- Mutation of the input slice – not a defect. `out` is a new allocation.
- Unicode folding issues in `strings.ToLower` – irrelevant, because case-insensitivity should not exist at all.
- Possible panic on a nil input – not a defect. Ranging over nil and `make(..., 0, 0)` are safe.

## Next steps
1. Restore the one-argument signature, remove `sort` and `Normalize`, and keep the simple map-based first-occurrence loop.
2. Rewrite the tests to match the specified behaviour.

## JSON summary
```json
{"task_type":"code-generation","score":40,"verdict":"Fail – critical issue (F1, F2)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Instruction following","title":"Function signature changed"},
  {"id":"F2","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Output is sorted, not in first-occurrence order"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Extra exported identifier Normalize"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test enshrines wrong behaviour and is too thin"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```