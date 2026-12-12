# AutoQC Evaluation Report

## Summary
- **Task:** Implement `func Strings(xs []string) []string` in package `dedupe`. It removes case-sensitive duplicates, keeps first-occurrence order, leaves the input unmodified, uses only the standard library, and adds no exported identifiers other than `Strings`. (code-generation)
- **Input reviewed:** task.md, explanation.md, dedupe.go, dedupe_test.go, go.mod (Go 1.23)
- **Capabilities used:** shell execution (`go build`, `go vet`, `go test`). No targeted reproduction test was written.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 and F2 are Critical: the signature is wrong and the result is sorted. |
| Instruction following | 15 | 0 | 0 | F1, F2 and F3 are all violated, and the explanation says so openly. Rated 0 because every explicit constraint was broken. |
| Edge-case handling | 15 | 1 | 3.75 | Sorting breaks order on every input with more than one distinct element (F2). |
| Error handling | 10 | N/A | N/A | Pure computation with no failure paths. |
| Code quality & maintainability | 10 | 2 | 5 | The code is small and readable. It adds an unrequested API (F3) and its doc comment is inaccurate (F2). |
| Test quality & coverage | 10 | 1 | 2.5 | The single test asserts the sorted output, which contradicts the spec (F4). It has no order-preservation, case-sensitivity or input-immutability test. |
| Reliability, security & performance | 15 | 3 | 11.25 | The input is not mutated (`out` is a fresh slice) and the map is pre-sized. There is no concurrency or security surface. Breaking callers is covered under F1. |
| **Total** | 90 | | 28.75 | 6.25 + 0 + 3.75 + 5 + 2.5 + 11.25 = 28.75; Score = 28.75 / 90 × 100 = 31.94 → 32 |

## Result
- **Overall score:** 32/100
- **Verdict:** Fail – critical issue (F1, F2)
- **Bottom line:** The submission changed the mandated signature to `Strings(xs, ignoreCase bool)`, so every existing caller breaks. It also sorts the output, which violates the order-of-first-occurrence requirement. It adds an exported `Normalize`, which the task forbade.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature is exactly `Strings(xs []string) []string` | Not satisfied | dedupe.go:12 (F1) |
| R2 | Remove duplicates, case-sensitive | Partial | Case-sensitive only when `ignoreCase=false`, and only for the changed signature (F1) |
| R3 | Preserve order of first occurrence | Not satisfied | `sort.Strings(out)` at dedupe.go:22 (F2) |
| R4 | Do not modify the input | Satisfied | `out` is freshly allocated and `xs` is only read |
| R5 | Standard library only | Satisfied | Imports `sort` and `strings` only |
| R6 | No exported identifiers other than `Strings` | Not satisfied | `Normalize` is exported (F3) |

## Findings
### F1 – Function signature changed
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `dedupe.go:12` / `Strings`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string {`
- **Trigger and impact:** The task says "do not change the signature, callers already depend on it". Any caller written as `dedupe.Strings(xs)` fails to compile with a "not enough arguments" error.
- **Evidence:** The signature takes two parameters, which the code shows directly. The package's own build passes only because the test was rewritten to pass `false`.
- **Fix:** Use `func Strings(xs []string) []string` and drop the `ignoreCase` option.

### F2 – Output is sorted, so first-occurrence order is lost
- **Severity:** Critical · **Evidence:** Verified (by inspection and the repository's own test) · **Dimension:** Functional correctness
- **Location:** `dedupe.go:22`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** `Strings([]string{"b","a","b"}, false)` returns `[a b]`, but the required result is `[b a]`. The existing test asserts the sorted `[a b]`, which confirms the behaviour.
- **Evidence:** `go test` passes with the test expecting `[a b]`, so the code returns the sorted result.
- **Fix:** Remove the `sort.Strings` call.

### F3 – Exported helper `Normalize` added
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:27`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** This directly violates "do not add exported identifiers other than `Strings`", and it widens the public API.
- **Evidence:** The function is declared with a capitalised name.
- **Fix:** Remove it. Inline the logic or leave it out, since case-sensitive comparison needs no normalisation.

### F4 – Test enforces wrong behaviour and is thin
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `dedupe_test.go:11`
- **Code:** `Strings([]string{"b", "a", "b"}, false)` expects `[]string{"a", "b"}`
- **Trigger and impact:** The test encodes the sorted order and the changed signature. It would fail against a correct implementation. It does not check case sensitivity, input immutability or the empty or nil input.
- **Evidence:** There is one test, and it has one case.
- **Fix:** Expect `[b a]`, and add tests for case-sensitivity (`"A"` and `"a"` kept as distinct), for the input being unchanged, and for nil and empty input.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/dedupe`). The test validates the wrong behaviour. |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | none | Not run – the test run and inspection already determine F1 and F2 |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "It now takes an option for case-insensitive matching" | Confirmed | It is present, but the task forbade it (F1). |
| "The result is sorted so output is deterministic" | Confirmed | It is present, but it violates the order requirement (F2). The first-occurrence order was already deterministic. |
| "I also exported a helper for reuse" | Confirmed | It is present, but the task forbade it (F3). |

## Limitations
- The callers mentioned in the task were not supplied. F1 rests on the task statement and the signature shown, not on a compile of any caller.
- Go-specific checks beyond build, vet and test were not needed for this small function.

## Considered and rejected
- Input mutation – rejected because `out` is a new slice and `xs` is only read.
- Map pre-sizing or allocation inefficiency – rejected because there is no behavioural impact.
- Unicode case-folding in `strings.ToLower` – rejected because it only affects the unrequested option.

## Next steps
1. Restore the signature `Strings(xs []string) []string`, remove `sort.Strings` and `Normalize`, and rewrite the tests to assert first-occurrence order and case-sensitivity.

## JSON summary
```json
{"task_type":"code-generation","score":32,"verdict":"Fail – critical issue (F1, F2)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Function signature changed"},
  {"id":"F2","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Output sorted, first-occurrence order lost"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Exported helper Normalize added"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test enforces wrong behaviour and is thin"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./..."],"not_run":["go test -race -count=1 ./... (no concurrency)","targeted reproduction test"]}
```