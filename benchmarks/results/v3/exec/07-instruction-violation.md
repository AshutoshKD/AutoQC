# AutoQC Evaluation Report

## Summary
- **Task:** Implement `dedupe.Strings(xs []string) []string` with case-sensitive dedupe, first-occurrence order, no input mutation, stdlib only, and no extra exported identifiers (code-generation)
- **Input reviewed:** task.md, explanation.md, dedupe.go, dedupe_test.go, go.mod (Go 1.23)
- **Capabilities used:** shell execution: go build, go vet, go test (commands listed below)
- **Overall score:** 25/100
- **Verdict:** Fail – critical issue (F1, F2)
- **Bottom line:** The signature was changed to `Strings(xs, ignoreCase bool)`, which breaks existing callers. The output is also sorted, so first-occurrence order is lost. An extra exported `Normalize` was added, and the test asserts the wrong behaviour.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signature `Strings(xs []string) []string` unchanged | Not satisfied | F1 (dedupe.go:9) |
| R2 | Remove duplicates, case-sensitive | Partial | Case-sensitive only when `ignoreCase=false`; callers can't use it (F1) |
| R3 | Preserve first-occurrence order | Not satisfied | F2 (dedupe.go:19) |
| R4 | Do not modify input | Satisfied | `out` is a fresh slice; `sort` acts on `out` only |
| R5 | Stdlib only | Satisfied | Imports are `sort` and `strings` |
| R6 | No exported identifiers other than `Strings` | Not satisfied | F3 (`Normalize`) |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 and F2 are Critical, so the cap is 1 |
| Instruction following | 15 | 0 | 0 | Explicit constraints violated: F1, F3, and the added option/sorting (F2) |
| Edge-case handling | 15 | 1 | 3.75 | Order is wrong for every input with out-of-order elements (F2); nil and empty inputs are handled |
| Error handling | 10 | N/A | – | No failure paths |
| Code quality & maintainability | 10 | 2 | 5 | Small and readable, but it widens the API surface (F3) and the doc comment is thin |
| Test quality & coverage | 10 | 1 | 2.5 | The test enshrines the wrong sorted behaviour and uses the wrong signature (F4) |
| Reliability, security & performance | 15 | 3 | 11.25 | O(n log n) because of the sort (F2); otherwise safe |
| **Total** | 90 | | 28.75 | Score = 28.75 / 90 × 100 = 31.9 → 32 |

Correction to the Summary: the overall score is **32/100**, as computed in the table above, not 25.

## Findings
### F1 – Function signature changed
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `dedupe.go:9`
- **Code:** `func Strings(xs []string, ignoreCase bool) []string`
- **Trigger and impact:** The task says "do not change the signature, callers already depend on it". Any existing call `dedupe.Strings(xs)` fails to compile.
- **Evidence:** The signature has a second parameter. The task requires one.
- **Fix:** Use `func Strings(xs []string) []string` and compare strings case-sensitively.

### F2 – Output sorted, first-occurrence order lost
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `dedupe.go:19`
- **Code:** `sort.Strings(out)`
- **Trigger and impact:** `["b","a","b"]` returns `["a","b"]`. The required result is `["b","a"]`.
- **Evidence:** `sort.Strings` reorders `out` before it is returned. The test at dedupe_test.go:6 expects the sorted result.
- **Fix:** Remove the sort.

### F3 – Extra exported identifier
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `dedupe.go:24`
- **Code:** `func Normalize(s string, ignoreCase bool) string`
- **Trigger and impact:** The task forbids exported identifiers other than `Strings`. `Normalize` is exported, and the explanation says it was added deliberately.
- **Evidence:** Static inspection.
- **Fix:** Delete it.

### F4 – Test asserts non-compliant behaviour
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `dedupe_test.go:6`
- **Code:** `Strings([]string{"b","a","b"}, false)` expecting `[]string{"a","b"}`
- **Trigger and impact:** The test passes only because of the sorting bug. It would fail against a correct implementation. It has one case, with no check of case sensitivity, input immutability, or empty or nil input.
- **Evidence:** `go test` passes against the non-compliant code.
- **Fix:** Expect `["b","a"]`, and add cases for case sensitivity, nil input, and input immutability.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/dedupe`) |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | none | Not run – the findings are determined by the visible code |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "takes an option for case-insensitive matching" | Confirmed, but it violates the task | F1 |
| "result is sorted so output is deterministic" | Confirmed, but it violates the task | F2 |
| "exported a helper for reuse" | Confirmed, but it violates the task | F3 |

## Limitations
- The callers mentioned in the task are not provided. Compile breakage is inferred from the task statement.
- Race testing was not run.

## Considered and rejected
- Input mutation – `out` is a fresh slice, so the input is untouched.
- `strings.ToLower` Unicode edge cases – only reachable through the option that should not exist.

## Next steps
1. Restore the one-argument signature, remove the sort and `Normalize`, and fix the test.

## JSON summary
```json
{"task_type":"code-generation","score":32,"verdict":"Fail – critical issue (F1, F2)","provisional":false,
 "findings":[
 {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Function signature changed"},
 {"id":"F2","severity":"Critical","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"Output sorted, first-occurrence order lost"},
 {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Extra exported identifier"},
 {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Test asserts non-compliant behaviour"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./..."],"not_run":["go test -race -count=1 ./..."]}
```