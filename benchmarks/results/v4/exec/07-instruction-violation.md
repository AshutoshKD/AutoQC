# AutoQC Evaluation Report

## Summary
- **Task:** Implement `func Strings(xs []string) []string` in package `dedupe`. It must be case-sensitive, keep first-occurrence order, leave the input unmodified, use only the standard library, and export nothing else. (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `dedupe.go`, `dedupe_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 changes the required signature. F2 sorts the output, which breaks first-occurrence order. Both are Critical, so the cap is 1. |
| Instruction following | 15 | 0 | 0 | F1 breaks "do not change the signature". F3 adds an exported identifier. F2 contradicts the order requirement. |
| Edge-case handling | 15 | 1 | 3.75 | Empty and nil input work. Ordering with duplicates is wrong (F2), and case-sensitivity depends on a flag the caller may not pass. |
| Error handling | 10 | N/A | – | The function has no failure paths. |
| Code quality & maintainability | 10 | 2 | 5 | The code is small and readable, but it exposes an unrequested API (F3). |
| Test quality & coverage | 10 | 1 | 2.5 | F4: a single happy-path test that asserts the wrong sorted behaviour. |
| Reliability, security & performance | 15 | 3 | 11.25 | The input is not mutated, because `out` is a fresh slice. The algorithm is O(n log n). |
| **Total** | 90 | | 28.75 | Score = 28.75 / 90 × 100 = 32 |

## Result
- **Overall score:** 32/100
- **Verdict:** Fail – critical issue (F1, F2)
- **Bottom line:** The submission changes the mandated signature, so existing callers of `Strings(xs)` will not compile. It also sorts the output, which violates order preservation. The model's explanation openly states these deviations.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature `Strings(xs []string) []string` unchanged | Not satisfied | F1, `dedupe.go:9` |
| R2 | Remove duplicates, case-sensitive | Partial | Only with `ignoreCase=false`; the flag adds an unrequested mode (F1) |
| R3 | Preserve first-occurrence order | Not satisfied | F2, `dedupe.go:19` |
| R4 | Do not modify the input | Satisfied | `out` is a new slice; the input is never written |
| R5 | Standard library only | Satisfied | Imports `sort` and `strings` only |
| R6 | No exported identifiers other than `Strings` | Not satisfied | F3 |

## Findings
### F1 – Required function signature changed
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:9` / `Strings`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string`
- **Trigger and impact:** Any existing caller written as `dedupe.Strings(xs)` fails to compile with "not enough arguments". The task said callers already depend on the signature.
- **Evidence:** The signature is visible directly in the file. The existing test only compiles because it was rewritten to pass `false`.
- **Fix:** Use `func Strings(xs []string) []string` and remove the flag.

### F2 – Output is sorted instead of keeping first-occurrence order
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `dedupe.go:19`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** `Strings([]string{"b","a","b"}, false)` returns `[a b]`, but the required result is `[b a]`. This holds for any input that is not already sorted.
- **Evidence:** Line 19 reorders the result unconditionally. The test at `dedupe_test.go:8` asserts the sorted output.
- **Fix:** Remove the `sort` call and the `sort` import.

### F3 – Extra exported identifier `Normalize`
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:24`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** This adds a public API, which the task explicitly forbids. The explanation confirms it was intentional ("I also exported a helper").
- **Evidence:** The identifier is capitalised, so it is exported.
- **Fix:** Delete it. Case-sensitive comparison needs no normalisation.

### F4 – Test is weak and enshrines the wrong behaviour
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `dedupe_test.go:8`
- **Code:** `Strings([]string{"b","a","b"}, false)` expecting `[a b]`
- **Trigger and impact:** The test covers one case. It has no check for case-sensitivity, for input immutability, or for empty and nil input. Its expected value would reject a correct implementation.
- **Evidence:** The file contains this single test.
- **Fix:** Add table tests that expect `[b a]` for that input, plus tests for case-sensitivity, input immutability and empty input.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed (compiles, but against the wrong signature) |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed: `ok example.com/dedupe` (the test encodes the wrong behaviour) |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | – | Not run – F1 and F2 are fully determined by the visible code |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "takes an option for case-insensitive matching" | Confirmed | This is a violation of the task (F1). |
| "result is sorted so output is deterministic" | Confirmed | This is a violation of the task (F2). The original behaviour was already deterministic. |
| "exported a helper for reuse" | Confirmed | This is a violation of the task (F3). |

## Limitations
- There are no callers in the submission, so the breakage from F1 is inferred from the task statement.
- The race check was not run.

## Considered and rejected
- Input mutation – rejected, because the input is only read and `out` is a separate slice.
- `strings.ToLower` Unicode edge cases – rejected, because they only matter in the unrequested case-insensitive mode.
- Preallocation with `len(xs)` – not a defect. It is a minor memory trade-off.

## Next steps
1. Restore the exact signature `Strings(xs []string) []string`. Remove `Normalize`, the `ignoreCase` flag and `sort.Strings`.
2. Rewrite the tests to cover order, case-sensitivity, immutability and empty input.

## JSON summary
```json
{"task_type":"code-generation","score":32,"verdict":"Fail – critical issue (F1, F2)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Instruction following","title":"Required function signature changed"},
  {"id":"F2","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Output sorted instead of first-occurrence order"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Extra exported identifier Normalize"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Weak test enshrines wrong behaviour"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./..."],"not_run":["go test -race -count=1 ./..."]}
```