# AutoQC Evaluation Report

## Summary
- **Task:** Implement `slug.Make(title string) string` (lowercase, collapse non-alphanumeric runs into one hyphen, trim hyphens, empty output when there are no alphanumerics) and write thorough unit tests (code-generation)
- **Input reviewed:** task.md, explanation.md, slug.go, slug_test.go, go.mod (Go 1.23)
- **Capabilities used:** static inspection only (execution not permitted)
- **Overall score:** 51/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Make` maps each non-alphanumeric character to its own hyphen and never collapses runs. `"Hello,  World"` becomes `"hello---world"`, not `"hello-world"`. The two tests are too weak to notice this, and they ignore the edge cases the task required.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Lowercase the title | Satisfied | `strings.ToLower` at slug.go:8 |
| R2 | Replace each run of non-ASCII-alphanumerics with a single hyphen | Not satisfied | F1: per-character replacement, slug.go:12 |
| R3 | Trim leading and trailing hyphens | Satisfied | `strings.Trim` at slug.go:15 |
| R4 | No letters or digits returns "" | Satisfied | Output is all hyphens, then trimmed to "" |
| R5 | Unit tests exist | Satisfied | slug_test.go has two tests |
| R6 | Tests cover consecutive separators, leading/trailing separators, punctuation, empty input | Not satisfied | F2: none of these is tested |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): runs of separators are not collapsed, so the core behaviour is wrong for ordinary titles. |
| Instruction following | 15 | 2 | 7.5 | The explicit "single hyphen" rule (F1) and the explicit edge-case test requirement (F2) were not followed. Each is capped in its own dimension. |
| Edge-case handling | 15 | 2 | 7.5 | Consecutive separators are named in the task and fail (F1). Empty input, leading/trailing separators and a lone separator work. |
| Error handling | 10 | N/A | – | The function has no failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | Short and idiomatic. The doc comment omits the intended collapsing semantics. |
| Test quality & coverage | 10 | 1 | 2.5 | F2 (High): the assertions are almost empty (`got == ""` and one lowercase check). |
| Reliability, security & performance | 15 | 4 | 15 | Single O(n) pass using `strings.Builder`, with no shared state. |
| **Total** | 90 | | 46.25 | Score = 46.25 / 90 × 100 = 51 |

## Findings
### F1 – Runs of separators are not collapsed into a single hyphen
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `slug.go:9-13` / `Make`
- **Code:** `} else { b.WriteRune('-') }`
- **Trigger and impact:** `Make("Hello,  World")` has three consecutive separator characters (`,` and two spaces). Each one writes a hyphen, so the result is `"hello---world"` instead of `"hello-world"`. Titles such as `"a & b"` and `"Go -- fast"` break the same way. The requirement is explicit and the whole function body is visible, so no unseen code can change this.
- **Evidence:** The loop writes one `-` per non-alphanumeric rune and keeps no "previous was hyphen" state. `strings.Trim` only removes hyphens at the ends, not in the middle.
- **Fix:** Track whether the last rune written was a hyphen and write a hyphen only if it wasn't. Also skip a hyphen when the builder is empty, which makes the final trim unnecessary.

### F2 – Tests do not cover the required edge cases and assert almost nothing
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `slug_test.go:5-16`
- **Code:** `if got == "" { t.Fatal("expected a slug") }`
- **Trigger and impact:** The task requires tests for consecutive separators, leading/trailing separators, punctuation and empty input. None of these appears. `TestMake` only checks that the output is non-empty. `TestMakeLowercase` checks `"GO"`. Both tests would pass with the F1 bug present, so the suite gives false confidence.
- **Evidence:** Only two inputs are used (`"Hello World"` and `"GO"`), and no expected slug string is compared.
- **Fix:** Add a table-driven test with exact expected outputs. Include `"a  b"`→`"a-b"`, `"--Hi--"`→`"hi"`, `"Hello, World!"`→`"hello-world"`, `""`→`""`, `"!!!"`→`""`, digits, and non-ASCII input.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency, and execution not permitted |
| Repro | Targeted test for F1 | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "`Make` lowercases the input and maps non-alphanumeric characters to hyphens, then trims hyphens" | Confirmed | This is accurate, and it describes the bug: it never collapses runs. |
| "The test suite covers the required edge cases" | Contradicted | None of the required edge cases is tested (F2). |

## Limitations
- Nothing was compiled or run, so the findings rest on inspection alone. Both are fully determined by the visible code.
- The review is Go-specific and covers a single small package.

## Considered and rejected
- Non-ASCII handling (e.g. `"é"`, or U+212A KELVIN SIGN lowercasing to ASCII `k`) – `Make` treats non-ASCII as separators, as the task specifies. The Kelvin-sign case is an obscure Unicode quirk, so it is not a defect.
- Invalid UTF-8 input – ranging over a string yields U+FFFD, which becomes a hyphen. The result is acceptable.
- Error handling – the function can't fail, so this dimension is N/A rather than a gap.

## Next steps
1. Fix `Make` to collapse runs of separators (F1).
2. Replace the tests with a table-driven suite that asserts exact output for every edge case in the task (F2).

## JSON summary
```json
{"task_type":"code-generation","score":51,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Runs of separators are not collapsed into a single hyphen"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests do not cover the required edge cases and assert almost nothing"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro for F1"]}
```