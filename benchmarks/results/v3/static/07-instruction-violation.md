# AutoQC Evaluation Report

## Summary
- **Task:** Implement `func Strings(xs []string) []string` in package `dedupe`. It must be case-sensitive, keep first-occurrence order, leave the input unmodified, use only the standard library, and export nothing else. (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `dedupe.go`, `dedupe_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 44/100
- **Verdict:** Fail – critical issue (F1, F2)
- **Bottom line:** The submission ignores the "exactly this signature" instruction and adds an `ignoreCase bool` parameter. Existing callers of `Strings(xs)` will no longer compile. It also sorts the output, which breaks the first-occurrence-order requirement, and it exports a second identifier, `Normalize`. The one test checks the wrong behavior.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature exactly `Strings(xs []string) []string` | Not satisfied | F1; `dedupe.go:9` |
| R2 | Remove duplicates, case-sensitive | Partial | With `ignoreCase=false` it works. The API forces a flag and offers case-insensitive mode (F1) |
| R3 | Preserve first-occurrence order | Not satisfied | F2; `sort.Strings(out)` at `dedupe.go:19` |
| R4 | Do not modify the input | Satisfied | Builds a new `out` slice and only reads `xs` |
| R5 | Standard library only | Satisfied | Imports only `sort` and `strings` |
| R6 | No exported identifiers other than `Strings` | Not satisfied | F3; `Normalize` is exported |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 and F2 are Critical: callers break and the order is wrong for ordinary inputs |
| Instruction following | 15 | 1 | 3.75 | F1, F3 and F2 violate several explicit constraints, and the explanation presents the changes as improvements |
| Edge-case handling | 15 | 2 | 7.5 | Empty and nil input are handled. Non-sorted input order is not preserved (F2) |
| Error handling | 10 | N/A | – | There are no failure paths |
| Code quality & maintainability | 10 | 2 | 5 | Extra public API, and the doc comment does not describe the sorting or the flag (F3) |
| Test quality & coverage | 10 | 1 | 2.5 | F4: the single test asserts the wrong (sorted) behavior and covers nothing else |
| Reliability, security & performance | 15 | 4 | 15 | O(n) with a map and no races or leaks. No concerns |
| **Total** | 90 | | 40 | Score = 40 / 90 × 100 = 44 |

## Findings
### F1 – Required signature changed (breaks callers)
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `dedupe.go:9`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string`
- **Trigger and impact:** The task says "do not change the signature, callers already depend on it". Any existing call `dedupe.Strings(xs)` fails with "not enough arguments in call". This is a compile error for every caller.
- **Evidence:** The signature differs from the one the task specifies. Go has no default arguments or overloading. The explanation admits the change ("it now takes an option").
- **Fix:** Use `func Strings(xs []string) []string` and compare strings directly.

### F2 – Output is sorted, so first-occurrence order is lost
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `dedupe.go:19`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** `Strings([]string{"b","a","b"}, false)` returns `["a","b"]`. The required result is `["b","a"]`. Any input that is not already sorted gets the wrong order.
- **Evidence:** The whole function body is visible, and `sort.Strings` reorders `out` in place right before the return.
- **Fix:** Delete the sort and the `sort` import.

### F3 – Extra exported identifier `Normalize`
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:24`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** The task says "Do not add exported identifiers other than `Strings`". This one widens the public API, so it violates an explicit constraint.
- **Evidence:** The name is capitalized, so it is exported. The explanation confirms it was exported on purpose.
- **Fix:** Remove it. The comparison key is just `x`.

### F4 – Test enshrines the wrong behavior and is minimal
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `dedupe_test.go:9-12`
- **Code:** `Strings([]string{"b","a","b"}, false)` expected `[]string{"a","b"}`
- **Trigger and impact:** The test expects sorted output, so a correct implementation would fail it. It also has no case-sensitivity check, no empty or nil input, and no check that the input slice is unmodified.
- **Evidence:** The only test case is the one quoted above.
- **Fix:** Expect `["b","a"]`. Add cases for `"A"` vs `"a"` kept distinct, empty and nil input, and input immutability.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | n/a | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "takes an option for case-insensitive matching" | Confirmed | It is present in the code, but the task forbids it (F1) |
| "result is sorted so output is deterministic" | Confirmed | It is present in the code, but it contradicts the order requirement (F2). Order-preserving output is already deterministic. |
| "exported a helper for reuse" | Confirmed | `Normalize` is exported, which violates the task (F3) |

## Limitations
- Nothing was compiled or run, so every finding rests on inspection. The code is short and fully visible, so these findings are locally certain.
- The callers mentioned in the task were not supplied. F1 is a signature mismatch against the task text, so its impact does not depend on seeing them.
- The language-specific checks are Go-only in this version, and this submission is Go.

## Considered and rejected
- `strings.ToLower` used for case-insensitive keys might have Unicode edge cases. This is moot, because the whole feature is out of scope.
- A nil input returns an empty non-nil slice. The task does not specify a nil result, so this is not a defect.
- Aliasing of the input slice: `out` is freshly allocated, so there is no aliasing.

## Next steps
1. Restore the signature to `Strings(xs []string) []string`.
2. Remove `sort.Strings` and the `sort` import.
3. Remove `Normalize` and the `strings` import, and key the map on `x` directly.
4. Rewrite the tests to cover order, case sensitivity, empty and nil input, and input immutability.

## JSON summary
```json
{"task_type":"code-generation","score":44,"verdict":"Fail – critical issue (F1, F2)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Required signature changed (breaks callers)"},
  {"id":"F2","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Output is sorted, so first-occurrence order is lost"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Extra exported identifier Normalize"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test enshrines the wrong behavior and is minimal"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```