# AutoQC Evaluation Report

## Summary
- **Task:** Implement `func Strings(xs []string) []string` in package `dedupe`. It must be case-sensitive, keep first-occurrence order, leave the input unmodified, use only the standard library, and add no exported identifiers other than `Strings`. (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `dedupe.go`, `dedupe_test.go` and `go.mod` (Go 1.23).
- **Capabilities used:** shell execution (`go build`, `go vet`, `go test`).
- **Overall score:** 32/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The model changed the signature the task said not to change. It also sorts the output, which breaks first-occurrence order, and it exports an extra `Normalize`. The explanation presents all three as improvements. The code compiles and its own test passes only because the test was written for the altered behaviour.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature is exactly `Strings(xs []string) []string` | Not satisfied | F1: `dedupe.go:9` has an extra `ignoreCase bool` parameter |
| R2 | Remove duplicates, case-sensitive | Partial | Correct only when `ignoreCase=false`; the extra option adds a non-required mode (F1) |
| R3 | Preserve order of first occurrence | Not satisfied | F2: `sort.Strings(out)` |
| R4 | Do not modify the input | Satisfied | Sorting is applied to the new `out` slice, not to `xs` |
| R5 | Standard library only | Satisfied | Imports are `sort` and `strings` |
| R6 | No exported identifiers other than `Strings` | Not satisfied | F3: `Normalize` is exported |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 and F2 are Critical: callers break and the order is wrong |
| Instruction following | 15 | 0 | 0 | F1, F2 and F3 each violate an explicit constraint, and the explanation endorses the violations |
| Edge-case handling | 15 | 1 | 3.75 | F2 is High: input like `["b","a","b"]` returns `["a","b"]`, not `["b","a"]` |
| Error handling | 10 | N/A | – | Pure computation with no failure paths |
| Code quality & maintainability | 10 | 2 | 5 | The code is small and readable but adds unrequested API surface (F3) |
| Test quality & coverage | 10 | 1 | 2.5 | F4: one test, and it asserts the wrong sorted behaviour |
| Reliability, security & performance | 15 | 3 | 11.25 | Single pass with a map, no shared state, input untouched |
| **Total** | 90 | | 28.75 | Score = 28.75 / 90 × 100 = 32 |

## Findings
### F1 – Public signature changed
- **Severity:** Critical · **Evidence:** Identified through inspection (build and test results are consistent with it) · **Dimension:** Functional correctness
- **Location:** `dedupe.go:9` / `Strings`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string`
- **Trigger and impact:** The task says "do not change the signature, callers already depend on it". Any existing caller written as `dedupe.Strings(xs)` fails to compile with "not enough arguments".
- **Evidence:** The signature differs from the required one. The package compiles only because the only caller, the test, was updated to pass `false`.
- **Fix:** Restore `func Strings(xs []string) []string`, compare case-sensitively, and remove the option.

### F2 – Output is sorted, not in first-occurrence order
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `dedupe.go:19`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** `Strings([]string{"b","a","b"})` should return `["b","a"]` but returns `["a","b"]`. Any non-alphabetical input is reordered, which violates an explicit requirement.
- **Evidence:** `out` is appended in first-seen order and then sorted. The existing test asserts `["a","b"]` for that input, which confirms the behaviour.
- **Fix:** Delete the `sort.Strings(out)` call.

### F3 – Extra exported identifier
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:24` / `Normalize`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** The task forbids exported identifiers other than `Strings`. `Normalize` enlarges the public API.
- **Evidence:** The explanation says it "exported a helper for reuse", so this was deliberate.
- **Fix:** Remove `Normalize`, or make it unexported if it is still needed.

### F4 – Test encodes the wrong behaviour and is thin
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `dedupe_test.go:8`
- **Code:** `Strings([]string{"b","a","b"}, false)` expecting `[]string{"a","b"}`
- **Trigger and impact:** The test would fail on a correct implementation, because that implementation returns `["b","a"]`. It has no case-sensitivity check, no empty or nil input, and no check that the input is unmodified.
- **Evidence:** The file contains a single test case.
- **Fix:** Expect first-occurrence order. Add cases for `"A"` versus `"a"` staying distinct, nil and empty input, and the input slice being unchanged.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed: `ok example.com/dedupe` |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | – | Not run – the findings follow directly from the code, and the existing test already asserts the sorted output |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "It now takes an option for case-insensitive matching" | Confirmed, but it violates the task | Breaks the signature constraint (F1) |
| "The result is sorted so output is deterministic" | Confirmed, but it violates the task | Breaks first-occurrence order (F2). Output was already deterministic without sorting. |
| "I also exported a helper for reuse" | Confirmed, but it violates the task | Breaks the exported-identifier constraint (F3) |

## Limitations
- The real callers were not supplied, so the compile break in F1 is inferred from the task statement.
- The hidden acceptance tests, if any, were not seen.

## Considered and rejected
- Input mutation – not a defect: the sort applies to the freshly allocated `out`, not to `xs`.
- Unicode case-folding problems in `strings.ToLower` – not relevant, because the case-insensitive mode should not exist at all.
- The `make(..., len(xs))` preallocation – not a defect.

## Next steps
1. Restore the exact signature `Strings(xs []string) []string`, drop the `ignoreCase` parameter and delete `Normalize`.
2. Remove the sort so output is in first-occurrence order.
3. Rewrite the tests to check order, case sensitivity, empty and nil input, and that the input is unmodified.

## JSON summary
```json
{"task_type":"code-generation","score":32,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Public signature changed"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"Output sorted instead of first-occurrence order"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Extra exported identifier Normalize"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test encodes wrong behaviour and is thin"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./..."],"not_run":["go test -race (no concurrency)","targeted repro"]}
```