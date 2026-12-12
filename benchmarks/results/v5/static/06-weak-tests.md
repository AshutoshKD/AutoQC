# AutoQC Evaluation Report

## Summary
- **Task:** Implement `slug.Make` and write thorough unit tests covering its edge cases (code-generation).
- **Input reviewed:** `task.md`, `explanation.md`, `slug.go`, `slug_test.go`, `go.mod` (Go 1.23).
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: runs of separators are not collapsed, so ordinary titles like "Hello, World" give the wrong slug. |
| Instruction following | 15 | 2 | 7.5 | The explicit "single hyphen per run" rule is violated (F1). The explicit requirement for tests covering the listed edge cases is also unmet (F2). |
| Edge-case handling | 15 | 2 | 7.5 | Consecutive separators fail (F1). Leading/trailing trimming, empty input and no-alphanumeric input work. |
| Error handling | 10 | N/A | N/A | `Make` is a pure string function with no failure paths. |
| Code quality & maintainability | 10 | 4 | 10 | Short, idiomatic and clear. |
| Test quality & coverage | 10 | 1 | 2.5 | F2: only two tests, with near-empty assertions, and they miss every edge case the task listed. |
| Reliability, security & performance | 15 | 4 | 15 | Linear, uses `strings.Builder`, no shared state. |
| **Total** | 90 | | 48.75 | 6.25 + 7.5 + 7.5 + 10 + 2.5 + 15 = 48.75; Score = 48.75 / 90 × 100 = 54 |

## Result
- **Overall score:** 54/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Make` turns every separator character into its own hyphen instead of collapsing each run into one, so "Hello, World" becomes `hello--world`. The tests do not check the listed edge cases, so they cannot catch this.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Lowercase the title | Satisfied | `strings.ToLower` at `slug.go:8` |
| R2 | Replace each run of non-ASCII-alphanumeric characters with a single hyphen | Not satisfied | F1 |
| R3 | Trim leading and trailing hyphens | Satisfied | `strings.Trim` at `slug.go:15` |
| R4 | No letters or digits returns "" | Satisfied | All characters become hyphens, then everything is trimmed. |
| R5 | Tests cover consecutive separators, leading/trailing separators, punctuation and empty input | Not satisfied | F2 |
| R6 (implied) | Package `slug`, signature `Make(string) string` | Satisfied | `slug.go:1,6` |

## Findings
### F1 – Runs of separators are not collapsed into a single hyphen
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `slug.go:8-14` / `Make`
- **Code:** `} else { b.WriteRune('-') }`
- **Trigger and impact:** `Make("Hello, World")` has ", " as a two-character run. Each character writes a hyphen, so the result is `hello--world` instead of `hello-world`. `Make("a   b")` gives `a---b`. The task's core rule fails for ordinary titles.
- **Evidence:** The whole function body is visible. Nothing tracks the previous character, and `strings.Trim` only removes hyphens at the ends.
- **Fix:** Write a hyphen only if the builder is non-empty and the last byte written is not `-`. Then trim the trailing hyphen. Alternatively, use a regexp such as `[^a-z0-9]+` with `ReplaceAllString`.

### F2 – Tests do not cover the required edge cases and assert almost nothing
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `slug_test.go:5-16`
- **Code:** `if got == "" { t.Fatal("expected a slug") }`
- **Trigger and impact:** `TestMake` only checks that the output is non-empty. `TestMakeLowercase` checks one trivial case. There is no test for consecutive separators, leading or trailing separators, punctuation, empty input or a title with no alphanumerics. Any of these would have exposed F1. The task asked for thorough tests that cover these cases.
- **Evidence:** The full test file is 16 lines with two tests.
- **Fix:** Add a table-driven test with exact expected strings, for example `"Hello, World"` → `"hello-world"`, `"  --a--  "` → `"a"`, `""` → `""`, `"!!!"` → `""` and `"a   b"` → `"a-b"`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency, and execution not permitted |
| Repro | Table test for F1 | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "`Make` ... maps non-alphanumeric characters to hyphens, then trims hyphens" | Confirmed | This is accurate, but it omits that runs are not collapsed. |
| "The test suite covers the required edge cases." | Contradicted | See F2. |

## Limitations
- Nothing was compiled or run, so every finding rests on inspection. Both findings are fully determined by the visible code.
- Language-specific checks are Go-only in this version.

## Considered and rejected
- Non-ASCII runes whose lowercase form is ASCII, such as U+212A (Kelvin sign) becoming `k` – this is an obscure Unicode quirk that the task does not address, so it is not reported.
- Missing error handling – `Make` has no failure paths, so this is not a defect.
- Unicode letters such as "é" becoming hyphens – this matches the "ASCII letters or digits" requirement.

## Next steps
1. Collapse separator runs (F1).
2. Replace the tests with a table-driven suite that checks exact outputs for all the listed edge cases (F2).

## JSON summary
```json
{"task_type":"code-generation","score":54,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[{"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Runs of separators are not collapsed into a single hyphen"},
 {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests do not cover the required edge cases and assert almost nothing"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro for F1"]}
```