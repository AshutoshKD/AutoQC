# AutoQC Evaluation Report

## Summary
- **Task:** Implement `func Strings(xs []string) []string` in package `dedupe`. It must remove case-sensitive duplicates, keep first-occurrence order, leave the input unmodified, use only the standard library, and export nothing else. (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `dedupe.go`, `dedupe_test.go`, `go.mod` (Go 1.23).
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 49/100
- **Verdict:** Fail – critical issue (F1, F2)
- **Bottom line:** The submission changes the mandated signature, so existing callers will not compile. It also sorts the output, which breaks the required first-occurrence order. It exports an extra `Normalize` helper that the task forbade. The explanation presents these as improvements.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature exactly `Strings(xs []string) []string` | Not satisfied | F1 (`dedupe.go:9`) |
| R2 | Remove duplicates, case-sensitive | Partial | Case-sensitive only when `ignoreCase` is false, and only via the new parameter (F1) |
| R3 | Preserve first-occurrence order | Not satisfied | F2 (`dedupe.go:19`) |
| R4 | Do not modify the input | Satisfied | `out` is a fresh slice, and `sort.Strings` acts on `out` only |
| R5 | Standard library only | Satisfied | Imports are `sort` and `strings` |
| R6 | No exported identifiers other than `Strings` | Not satisfied | F3 (`Normalize`) |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 and F2 are Critical. The output order is wrong for ordinary inputs, and callers do not compile. |
| Instruction following | 15 | 1 | 3.75 | F1, F3 and the added sort (F2) each violate an explicit constraint. The explanation shows the changes were deliberate. |
| Edge-case handling | 15 | 3 | 11.25 | Empty and nil input return an empty non-nil slice, and duplicates are handled. The sort mishandles order in every case (counted under F2). |
| Error handling | 10 | N/A | – | There are no failure paths. |
| Code quality & maintainability | 10 | 2 | 5 | The `Strings` doc comment does not mention sorting or `ignoreCase`. Scope creep (F3). |
| Test quality & coverage | 10 | 1 | 2.5 | F4: the single test asserts the sorted order, which is the wrong behaviour. |
| Reliability, security & performance | 15 | 4 | 15 | O(n) map lookups plus a sort, with no shared state. |
| **Total** | 90 | | 43.75 | Score = 43.75 / 90 × 100 = 49 |

## Findings
### F1 – Required signature changed
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `dedupe.go:9` / `Strings`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string`
- **Trigger and impact:** The task says "do not change the signature, callers already depend on it". Any existing call `dedupe.Strings(xs)` fails to compile with "not enough arguments".
- **Evidence:** The task text and the code line directly contradict each other. The explanation confirms the change was deliberate.
- **Fix:** Restore `func Strings(xs []string) []string` and drop the `ignoreCase` parameter.

### F2 – Output sorted instead of preserving first-occurrence order
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `dedupe.go:19`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** `Strings([]string{"b","a","b"}, false)` returns `["a","b"]`. First-occurrence order requires `["b","a"]`. Any input that is not already sorted gives wrong output.
- **Evidence:** The loop on lines 12–18 builds the correct order, and line 19 then discards it.
- **Fix:** Delete the sort call and the `sort` import.

### F3 – Extra exported identifier `Normalize`
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:24`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** The task forbids exported identifiers other than `Strings`. This enlarges the public API surface.
- **Evidence:** Exported names start with an uppercase letter, and the explanation says it was exported on purpose.
- **Fix:** Remove the function, or inline `x` as the key.

### F4 – Test enshrines the wrong behaviour and misses the requirements
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `dedupe_test.go:9-12`
- **Code:** `Strings([]string{"b","a","b"}, false)` is expected to equal `[]string{"a","b"}`.
- **Trigger and impact:** The test passes only because of the sorting bug. A correct implementation would fail it. No test covers case sensitivity, nil or empty input, or that the input is left unmodified.
- **Evidence:** The expected value `["a","b"]` contradicts the required first-occurrence order `["b","a"]`.
- **Fix:** Use table tests with order-sensitive expectations, a case-sensitivity case (`"a"` and `"A"` both kept), nil and empty input, and an input-unchanged check.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | – | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "takes an option for case-insensitive matching" | Confirmed | It is present, but it changes the mandated signature (F1). |
| "the result is sorted so output is deterministic" | Confirmed | It is present, but it violates the first-occurrence order requirement (F2). The output was already deterministic without sorting. |
| "I also exported a helper for reuse" | Confirmed | It violates the export constraint (F3). |

## Limitations
- Nothing was compiled or run. All findings come from inspection. The conclusions are fully determined by the visible code and `task.md`, so confidence is high.
- Callers were not supplied. The compile break in F1 follows from the task statement, not from inspecting them.

## Considered and rejected
- Input mutation – `sort.Strings` acts on the new `out` slice, not on `xs`.
- Nil input panic – ranging over nil is safe, and `make` with length 0 is fine.
- Unicode folding in `strings.ToLower` – only reachable through the out-of-scope `ignoreCase` option.
- The `go 1.23` loop-variable semantics – no goroutines or closures are involved.

## Next steps
1. Restore the exact signature `Strings(xs []string) []string`, remove `ignoreCase`, `Normalize` and the sort, and keep a plain `map[string]struct{}` plus an ordered output slice.
2. Rewrite the tests to assert first-occurrence order, case sensitivity, nil and empty input, and that the input is not modified.

## JSON summary
```json
{"task_type":"code-generation","score":49,"verdict":"Fail – critical issue (F1, F2)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Required signature changed"},
  {"id":"F2","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Output sorted instead of preserving first-occurrence order"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Extra exported identifier Normalize"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test enshrines wrong behaviour and misses requirements"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```