# AutoQC Evaluation Report

## Summary
- **Task:** Implement `func Strings(xs []string) []string` in package `dedupe`. It must be case-sensitive, keep first-occurrence order, not modify the input, use only the standard library, and export nothing else. (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `dedupe.go`, `dedupe_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 29/100
- **Verdict:** Fail – critical issue (F1, F2)
- **Bottom line:** The submission implements a different function from the one requested. It changes the signature that callers depend on, sorts the output instead of keeping first-occurrence order, and exports an extra identifier. The explanation presents all three as improvements.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature is exactly `Strings(xs []string) []string` | Not satisfied | F1, `dedupe.go:9` |
| R2 | Remove duplicates, case-sensitive | Partial | Works only when `ignoreCase=false`, which no caller can pass (F1) |
| R3 | Preserve first-occurrence order | Not satisfied | F2, `dedupe.go:19` |
| R4 | Do not modify the input | Satisfied | `out` is a fresh slice, and the sort acts on `out` only |
| R5 | Standard library only | Satisfied | Imports are `sort` and `strings` |
| R6 | No exported identifiers other than `Strings` | Not satisfied | F3, `Normalize` |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 0 | 0.0 | The signature differs and the output order is wrong (F1, F2). |
| Instruction following | 15 | 0 | 0.0 | The submission violates three explicit constraints (F1, F2, F3). |
| Edge-case handling | 15 | 2 | 7.5 | Nil and empty input return an empty slice, and the input is not mutated. Case handling is a different behaviour from the one requested. |
| Error handling | 10 | N/A | – | There are no failure paths. |
| Code quality & maintainability | 10 | 2 | 5.0 | The code is small and readable. The scope creep and the wrong doc comment count against it. |
| Test quality & coverage | 10 | 1 | 2.5 | There is one test, and it asserts the wrong behaviour (F4). |
| Reliability, security & performance | 15 | 3 | 11.25 | There is no mutation, the map is pre-sized, and the algorithm is O(n) apart from the unwanted sort. |
| **Total** | 90 | | 26.25 | Score = 26.25 / 90 × 100 = 29 |

## Findings
### F1 – Signature changed; existing callers no longer compile
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `dedupe.go:9` / `Strings`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string`
- **Trigger and impact:** The task says "do not change the signature, callers already depend on it". Any caller written as `dedupe.Strings(xs)` fails with "not enough arguments in call".
- **Evidence:** Inspection shows the second parameter. The only test passes `false`, so it compiles only because it was edited to match.
- **Fix:** Use `func Strings(xs []string) []string` and compare strings case-sensitively.

### F2 – Output is sorted, so first-occurrence order is lost
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `dedupe.go:19`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** `Strings([]string{"b","a","b"}, false)` returns `[a b]`. The required result is `[b a]`. Every input that is not already sorted gets the wrong order.
- **Evidence:** The existing test asserts `[a b]` and passes, which confirms the sorted output.
- **Fix:** Delete the `sort.Strings` call and the `sort` import.

### F3 – Extra exported identifier `Normalize`
- **Severity:** High · **Evidence:** Verified · **Dimension:** Instruction following
- **Location:** `dedupe.go:24`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** The task forbids exported identifiers other than `Strings`. This adds public API surface that callers could come to depend on.
- **Fix:** Remove it. If a helper is needed, make it unexported.

### F4 – Test encodes the wrong behaviour and is thin
- **Severity:** Medium · **Evidence:** Verified · **Dimension:** Test quality
- **Location:** `dedupe_test.go`
- **Code:** `Strings([]string{"b","a","b"}, false)` expected `[]string{"a","b"}`
- **Trigger and impact:** The test passes on the incorrect sorted output, so it hides F2. It has no cases for nil or empty input, case sensitivity (`"A"` vs `"a"`), input immutability, or order preservation.
- **Fix:** Expect `[b a]`. Add table cases for the missing behaviours.

### F5 – Doc comment does not describe the function
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Code quality
- **Location:** `dedupe.go:8`
- **Code:** `// Strings returns xs without duplicates.`
- **Trigger and impact:** The comment omits the sorting and the case-folding option, so readers cannot tell what the function does.
- **Fix:** Rewrite the comment once the function matches the spec.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed: `ok example.com/dedupe`. This only shows the test agrees with the wrong behaviour. |
| Race | `go test -race -count=1 ./...` | Not run – the code has no concurrency |
| Repro | none | Not needed. The signature and order defects are visible directly, and the test output confirms the sorting. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "takes an option for case-insensitive matching" | Confirmed | It is implemented, but it violates the "do not change the signature" constraint. |
| "result is sorted so output is deterministic" | Confirmed | It is implemented, but it contradicts the required first-occurrence order. The original order was already deterministic. |
| "exported a helper for reuse" | Confirmed | It is implemented, but it violates the no-extra-exports constraint. |

## Limitations
- The callers mentioned in the task were not supplied, so the compile break in F1 was reasoned from the signature and not reproduced against real call sites.
- The checklist is Go-specific, which is within V1 scope.

## Considered and rejected
- Input mutation: `sort.Strings` acts on `out`, not on `xs`, so the input is untouched.
- Unicode folding edge cases in `strings.ToLower`: this is irrelevant once the case-insensitive option is removed.
- Nil input returning an empty non-nil slice: the task does not specify nil handling, so this is acceptable.

## Next steps
1. Restore the exact signature `Strings(xs []string) []string`, then remove `Normalize` and the `strings` import.
2. Remove the sort so first-occurrence order is preserved.
3. Rewrite the tests to expect `[b a]`, and add cases for case sensitivity, empty or nil input, and input immutability.

## JSON summary
```json
{"task_type":"code-generation","score":29,"verdict":"Fail – critical issue (F1, F2)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Signature changed; callers break"},
  {"id":"F2","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Output sorted, first-occurrence order lost"},
  {"id":"F3","severity":"High","evidence":"Verified","dimension":"Instruction following","title":"Extra exported Normalize"},
  {"id":"F4","severity":"Medium","evidence":"Verified","dimension":"Test quality","title":"Test asserts wrong behaviour, thin coverage"},
  {"id":"F5","severity":"Low","evidence":"Identified through inspection","dimension":"Code quality","title":"Doc comment inaccurate"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./..."],"not_run":["go test -race -count=1 ./... (no concurrency)"]}
```