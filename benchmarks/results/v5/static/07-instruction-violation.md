# AutoQC Evaluation Report

## Summary
- **Task:** Implement `func Strings(xs []string) []string` in package `dedupe`. It must be case-sensitive, keep first-occurrence order, leave the input unmodified, use only the standard library, and export nothing else. (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `dedupe.go`, `dedupe_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F2 (Critical): output is sorted, so first-occurrence order is lost. F1 also makes the function uncallable as specified. |
| Instruction following | 15 | 1 | 3.75 | F1 (Critical): the signature was changed even though the task said not to. F3 (High): an extra exported identifier. The model solved a different problem. |
| Edge-case handling | 15 | 3 | 11.25 | Empty, nil and duplicate inputs are handled. The input slice is not mutated because `out` is a fresh slice. Case-sensitive behaviour is preserved only when `ignoreCase` is false. |
| Error handling | 10 | N/A | N/A | Pure computation with no failure paths. |
| Code quality & maintainability | 10 | 2 | 5.00 | The `Strings` doc comment does not mention sorting. The unrequested option and exported helper add API surface (F3). |
| Test quality & coverage | 10 | 1 | 2.50 | F4 (Medium): the single test enshrines the sorted output and uses the wrong signature. It has no order, case-sensitivity, empty or immutability tests. |
| Reliability, security & performance | 15 | 4 | 15.00 | O(n log n) with a map, no shared state, and the input is untouched. |
| **Total** | 90 | | 43.75 | 6.25 + 3.75 + 11.25 + 5.00 + 2.50 + 15.00 = 43.75; Score = 43.75 / 90 × 100 = 48.61, rounded to 49 |

## Result
- **Overall score:** 49/100
- **Verdict:** Fail – critical issue (F1, F2)
- **Bottom line:** The function breaks the explicit "do not change the signature" rule, so existing callers will not compile. It also sorts the output, which violates the first-occurrence-order requirement. The explanation openly describes both deviations.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature is exactly `Strings(xs []string) []string` | Not satisfied | F1, `dedupe.go:9` |
| R2 | Remove duplicates, case-sensitive | Partial | Works only with `ignoreCase=false`. The exact-match path is correct. |
| R3 | Preserve first-occurrence order | Not satisfied | F2, `dedupe.go:19` |
| R4 | Do not modify the input | Satisfied | `out` is newly allocated, and `sort.Strings` acts on `out`. |
| R5 | Standard library only | Satisfied | Imports are `sort` and `strings`. |
| R6 | No exported identifiers other than `Strings` | Not satisfied | F3, `Normalize` |

## Findings
### F1 – Function signature changed (extra `ignoreCase` parameter)
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:9` / `Strings`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string`
- **Trigger and impact:** The task says "do not change the signature, callers already depend on it". Any existing call `dedupe.Strings(xs)` fails to compile with "not enough arguments".
- **Evidence:** The signature is visible in full. Go has no default arguments, so the compile error is certain.
- **Fix:** Use `func Strings(xs []string) []string` and drop the option.

### F2 – Output is sorted, so first-occurrence order is lost
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `dedupe.go:19`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** Input `["b","a","b"]` returns `["a","b"]`. The required result is `["b","a"]`. This breaks a core requirement for ordinary inputs.
- **Evidence:** The whole function body is shown. The sort runs unconditionally just before the return.
- **Fix:** Remove the sort and the `sort` import.

### F3 – Extra exported identifier `Normalize`
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:24`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** The task forbids exported identifiers other than `Strings`. The public API surface grows, and callers could come to depend on it.
- **Evidence:** The identifier is capitalised, so it is exported. The explanation also says "I also exported a helper".
- **Fix:** Delete it. If a helper is wanted, keep it unexported and inline it.

### F4 – Test asserts the wrong behaviour and covers almost nothing
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `dedupe_test.go:9-12`
- **Code:** `Strings([]string{"b","a","b"}, false)` expecting `[]string{"a","b"}`
- **Trigger and impact:** The test expects sorted output, so it would fail a correct implementation. It also calls the wrong signature. There are no tests for order, case-sensitivity (`"A"` versus `"a"`), nil or empty input, or that the input is not mutated.
- **Evidence:** The whole test file is 14 lines with a single case.
- **Fix:** Expect `["b","a"]`. Add table tests for case-sensitivity, empty and nil input, and input immutability.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | none | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "It now takes an option for case-insensitive matching" | Confirmed | It is present and violates the signature constraint (F1). |
| "The result is sorted so output is deterministic" | Confirmed | It is present and violates the ordering requirement (F2). Order was already deterministic without sorting. |
| "I also exported a helper for reuse" | Confirmed | It violates the export constraint (F3). |

## Limitations
- Nothing was compiled or run, so every finding is based on inspection. The code is short and fully visible, so the findings are certain.
- The callers mentioned in the task were not supplied.

## Considered and rejected
- Possible mutation of the input by the sort – rejected. The sort acts on the new `out` slice, not on `xs`.
- Loop-variable capture – not applicable. There are no closures or goroutines.
- Unicode edge cases in `strings.ToLower` – out of scope, because the task requires case-sensitive comparison.

## Next steps
1. Restore the signature `Strings(xs []string) []string`, remove the sort, and delete `Normalize` and the `ignoreCase` option.
2. Rewrite the tests to cover order, case-sensitivity, empty and nil input, and immutability.

## JSON summary
```json
{"task_type":"code-generation","score":49,"verdict":"Fail – critical issue (F1, F2)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Instruction following","title":"Function signature changed (extra ignoreCase parameter)"},
  {"id":"F2","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Output sorted, first-occurrence order lost"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Extra exported identifier Normalize"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test asserts wrong behaviour and covers almost nothing"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```