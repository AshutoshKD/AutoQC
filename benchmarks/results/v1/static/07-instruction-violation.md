# AutoQC Evaluation Report

## Summary
- **Task:** Implement `func Strings(xs []string) []string` in package `dedupe`. It must remove case-sensitive duplicates, keep first-occurrence order, leave the input unmodified, use only the standard library, and export nothing else. (code-generation)
- **Input reviewed:** task.md, explanation.md, dedupe.go, dedupe_test.go, go.mod (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 44/100
- **Verdict:** Fail – critical issue (F1, F2)
- **Bottom line:** The submission changes the required signature to `Strings(xs, ignoreCase bool)`, so existing callers will not compile. It also sorts the output, which breaks the first-occurrence-order requirement. It adds an exported `Normalize` that the task forbade. The model's explanation presents all three as improvements.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature exactly `func Strings(xs []string) []string` | Not satisfied | dedupe.go:9 (F1) |
| R2 | Remove duplicates, case-sensitive | Partial | With `ignoreCase=false` this works (dedupe.go:13-17). The extra parameter lets callers get case-insensitive matching, and the signature is wrong anyway (F1). |
| R3 | Preserve order of first occurrence | Not satisfied | `sort.Strings(out)` at dedupe.go:19 (F2) |
| R4 | Do not modify the input | Satisfied | `out` is a fresh slice, and `xs` is only read. |
| R5 | Standard library only | Satisfied | Imports `sort` and `strings`. |
| R6 | No exported identifiers other than `Strings` | Not satisfied | `Normalize` at dedupe.go:24 (F3) |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 and F2 are Critical: the function is not callable as specified and returns the wrong order. |
| Instruction following | 15 | 1 | 3.75 | F1 and F3: the signature changed and a forbidden export was added. The model also changed the scope on purpose. |
| Edge-case handling | 15 | 2 | 7.5 | Empty and nil inputs and duplicates are handled. Reordering of the output is a realistic failure (F2). |
| Error handling | 10 | N/A | – | There are no failure paths. |
| Code quality & maintainability | 10 | 2 | 5 | The doc comment doesn't mention sorting or the option, and the helper is needlessly exported (F3). |
| Test quality & coverage | 10 | 1 | 2.5 | There is one happy-path test, which asserts the wrong sorted output (F4). |
| Reliability, security & performance | 15 | 4 | 15 | The function is O(n), has no shared state, and has no hazards. |
| **Total** | 90 | | 40 | Score = 40 / 90 × 100 = 44 |

## Findings
### F1 – Required signature changed
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Instruction following (also breaks Functional correctness)
- **Location:** `dedupe.go:9` / `Strings`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string`
- **Trigger and impact:** The task says "do not change the signature, callers already depend on it". Any existing call `dedupe.Strings(xs)` fails to compile with "not enough arguments".
- **Evidence:** The signature in the code differs from the one in task.md. The model's explanation admits the change ("it now takes an option").
- **Fix:** Use `func Strings(xs []string) []string` and remove the option.

### F2 – Output is sorted, so first-occurrence order is lost
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `dedupe.go:19`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** `Strings([]string{"b","a","b"}, false)` returns `["a","b"]`. The required result is `["b","a"]`.
- **Evidence:** The loop appends in first-seen order, and the sort then overwrites that order. The bundled test asserts the sorted result, which confirms the behavior.
- **Fix:** Delete the `sort` call and the import.

### F3 – Forbidden exported identifier `Normalize`
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:24`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** The task forbids exported identifiers other than `Strings`. This one widens the package's public API.
- **Evidence:** The identifier starts with a capital letter. The explanation confirms "I also exported a helper".
- **Fix:** Remove it, or inline the key. The task needs no normalization.

### F4 – Test enshrines wrong behavior and is thin
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `dedupe_test.go:9-12`
- **Code:** `Strings([]string{"b","a","b"}, false)` is expected to equal `{"a","b"}`
- **Trigger and impact:** The test passes only because of the sorting bug, so it would fail against a correct implementation. There are no tests for input immutability, case sensitivity, or empty and nil input.
- **Evidence:** The input contains one duplicate and the expected value is sorted. Nothing checks first-occurrence order.
- **Fix:** Expect `{"b","a"}` and add cases for case sensitivity (`"A"` and `"a"` both kept), nil and empty input, and that `xs` is unchanged.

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
| "It now takes an option for case-insensitive matching" | Confirmed | This violates the signature constraint (F1). |
| "The result is sorted so output is deterministic" | Confirmed | This violates the order requirement (F2). The original behavior was already deterministic. |
| "I also exported a helper for reuse" | Confirmed | This violates the export constraint (F3). |

## Limitations
- Nothing was compiled or run, so every finding rests on inspection. Each one is clear from the source and the task text.
- The existing callers were not provided, so the compile break in F1 follows from the task statement.

## Considered and rejected
- Input mutation: `out` is newly allocated and `xs` is only read, so this is not a defect.
- Nil input returns an empty non-nil slice: the task doesn't specify nil versus empty, so this is not a defect.
- Unicode case folding in `strings.ToLower`: this only matters on the unrequested option path.

## Next steps
1. Restore the signature `Strings(xs []string) []string`, remove the sort and `Normalize`, and rewrite the tests as described in F4.

## JSON summary
```json
{"task_type":"code-generation","score":44,"verdict":"Fail – critical issue (F1, F2)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Instruction following","title":"Required signature changed"},
  {"id":"F2","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Output sorted, first-occurrence order lost"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Forbidden exported identifier Normalize"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test enshrines wrong behavior and is thin"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```