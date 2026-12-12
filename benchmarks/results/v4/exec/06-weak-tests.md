# AutoQC Evaluation Report

## Summary
- **Task:** Implement `slug.Make(title string) string` and write thorough unit tests (code-generation).
- **Input reviewed:** `task.md`, `explanation.md`, `go.mod` (Go 1.23), `slug.go`, `slug_test.go`.
- **Capabilities used:** shell execution (commands listed below). I did not run `scripts/check-report.py`.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): runs of separators are not collapsed. |
| Instruction following | 15 | 1 | 3.75 | F1 breaks an explicit rule. F2 shows the "thorough tests" instruction was not met. |
| Edge-case handling | 15 | 1 | 3.75 | Leading and trailing separators and empty or no-alphanumeric input work. Consecutive separators, the first edge case the task lists, fail (F1). |
| Error handling | 10 | N/A | – | The function is pure and has no failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is short and readable. The logic is wrong, but that is already counted under F1. |
| Test quality & coverage | 10 | 1 | 2.5 | F2: two happy-path tests that don't cover the required edge cases. |
| Reliability, security & performance | 15 | 3 | 11.25 | No panics, races or leaks. The code is linear and uses `strings.Builder`. |
| **Total** | 90 | | 35 | Score = 35 / 90 × 100 = 39 |

## Result
- **Overall score:** 39/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Make` writes one hyphen per non-alphanumeric character instead of one per run. `Make("Hello,  World!")` returns `"hello---world"`. The tests are too weak to notice this.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Lowercase the title | Satisfied | `strings.ToLower` in `slug.go`. `TestMakeLowercase` checks it. |
| R2 | Replace each run of non-ASCII-alphanumeric characters with a single hyphen | Not satisfied | F1 |
| R3 | Trim leading and trailing hyphens | Satisfied | `strings.Trim(..., "-")`. No test covers it. |
| R4 | A title with no letters or digits returns `""` | Satisfied | Every character becomes `-`, and trimming leaves `""`. No test covers it. |
| R5 | Tests cover consecutive separators, leading/trailing separators, punctuation and empty input | Not satisfied | F2 |

## Findings
### F1 – Consecutive separators are not collapsed into one hyphen
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `slug.go`, `Make` (the loop body)
- **Code:** `} else { b.WriteRune('-') }`
- **Trigger and impact:** `Make("Hello,  World!")` returns `"hello---world"`, and `Make("a---b")` returns `"a---b"`. The spec requires `"hello-world"` and `"a-b"`. Any title with punctuation next to a space, or with a double space, gets the wrong slug. That is ordinary input.
- **Evidence:** The temporary test `r_autoqc_test.go`, run with `go test -run TestR`, logged `"hello---world"` and `"a---b"`, then failed with `not collapsed` for `Make("a  b") != "a-b"`.
- **Fix:** Track the previous rune. Write `-` only if the builder is non-empty and the last byte written is not `-`. Keep the final `Trim`, or drop a trailing `-` explicitly.

### F2 – Tests are not thorough and miss every required edge case
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `slug_test.go`, `TestMake` and `TestMakeLowercase`
- **Code:** `if got == "" { t.Fatal("expected a slug") }` and `if Make("GO") != "go"`
- **Trigger and impact:** `TestMake` only checks that the result is non-empty. No test covers consecutive separators, leading or trailing separators, punctuation or empty input. All of these were explicitly required. The suite passes even though F1 is present.
- **Evidence:** `go test` passed both tests against the buggy implementation.
- **Fix:** Add table-driven tests with exact expected strings. Cases to include: `"a  b"`, `"a---b"`, `"  hi  "`, `"!!hi!!"`, `"Hello, World!"`, `""`, `"!!!"`, digits, and non-ASCII input.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 -v ./...` | Passed (2 tests) |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | `r_autoqc_test.go` (added to the disposable copy), `go test -count=1 -v -run TestR ./...` | Failed as expected: `"hello---world"`, `"a---b"`, `not collapsed` |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "`Make` lowercases the input and maps non-alphanumeric characters to hyphens, then trims hyphens." | Confirmed | This describes the code accurately. It also shows the code maps each character, not each run, which is the bug in F1. |
| "The test suite covers the required edge cases." | Contradicted | See F2. Only a non-empty check and a lowercase check exist. |

## Limitations
- The task is fully specified, so execution gave strong evidence for F1.
- Behaviour for non-ASCII input was not tested. It follows from the code: all non-ASCII runes become `-` after `ToLower`.

## Considered and rejected
- Unicode folding: `strings.ToLower` maps a few non-ASCII runes, such as the Kelvin sign (U+212A), to ASCII letters. The spec says to lowercase first, so this is a reasonable reading and not a defect.
- `WriteRune` on non-ASCII input: it only ever writes ASCII, so there is no encoding issue.
- Error handling: no failure paths exist, so the dimension is N/A.

## Next steps
1. Fix `Make` so a run of separators produces one hyphen (F1).
2. Replace the tests with a table-driven suite that asserts exact outputs for every required edge case (F2).

## JSON summary
```json
{"task_type":"code-generation","score":39,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Consecutive separators are not collapsed into one hyphen"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests are not thorough and miss every required edge case"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 -v ./...","go test -count=1 -v -run TestR ./... (temporary repro test)"],
 "not_run":["go test -race -count=1 ./... (no concurrency)","scripts/check-report.py"]}
```