# AutoQC Evaluation Report

## Summary
- **Task:** Implement `slug.Make` (lowercase, collapse runs of non-alphanumerics to one hyphen, trim hyphens) and write thorough unit tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `go.mod` (Go 1.23), `slug.go`, `slug_test.go`
- **Capabilities used:** shell execution (commands listed below)

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: runs of separators are not collapsed, so ordinary titles give wrong output (Critical cap). |
| Instruction following | 15 | 1 | 3.75 | F1 breaks the explicit "single hyphen" rule. F2: the tests the task required are missing. |
| Edge-case handling | 15 | 1 | 3.75 | F1: consecutive separators are the named edge case and fail. Leading/trailing trim and all-punctuation input work. |
| Error handling | 10 | N/A | – | Pure string function with no failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | Short and readable. It misses the one core behaviour and has no doc detail on semantics. |
| Test quality & coverage | 10 | 1 | 2.5 | F2: two happy-path tests with weak assertions. They cover none of the required edge cases (High cap). |
| Reliability, security & performance | 15 | 3 | 11.25 | No panics, no shared state, linear time with a `strings.Builder`. F3 is a minor Low point. |
| **Total** | 90 | | 35 | 6.25 + 3.75 + 3.75 + 7.5 + 2.5 + 11.25 = 35; Score = 35 / 90 × 100 = 39 |

## Result
- **Overall score:** 39/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Make` writes one hyphen per non-alphanumeric rune and never collapses runs, so `"Hello,  World!"` becomes `"hello---world"`. The two tests are happy-path only, so they pass and hide the bug. The explanation's claim that the suite covers the required edge cases is false.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Lowercase the title | Satisfied | `strings.ToLower`; `TestMakeLowercase` |
| R2 | Replace each run of non-ASCII-alphanumerics with a single hyphen | Not satisfied | F1 |
| R3 | Trim leading and trailing hyphens | Satisfied | `strings.Trim`; `"--x--"` → `"x"` |
| R4 | No letters or digits returns `""` | Satisfied | `"!!!"` → `""`, `""` → `""` |
| R5 | Tests cover consecutive separators | Not satisfied | F2 |
| R6 | Tests cover leading/trailing separators | Not satisfied | F2 |
| R7 | Tests cover punctuation | Not satisfied | F2 |
| R8 | Tests cover empty input | Not satisfied | F2 |
| R9 | Tests are thorough (implied) | Not satisfied | F2 |

## Findings
### F1 – Runs of separators are not collapsed into a single hyphen
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `slug.go:8-13` / `Make`
- **Code:** `} else { b.WriteRune('-') }`
- **Trigger and impact:** `Make("Hello,  World!")` returns `"hello---world"` instead of `"hello-world"`. `Make("a - b")` returns `"a---b"`. Any title with punctuation next to a space, or with a double space, gives a wrong slug.
- **Evidence:** The loop writes a hyphen for every non-alphanumeric rune and never checks whether the previous byte was already a hyphen. A repro test in `slug_autoqc_test.go` logged `"Hello,  World!" -> "hello---world"` and `"a - b" -> "a---b"`.
- **Fix:** Track a `pendingHyphen` flag. Set it on a separator, and emit one `-` only when the next alphanumeric follows a non-empty builder. This also makes the final `Trim` unnecessary.

### F2 – Tests do not cover the required edge cases and assert weakly
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `slug_test.go:5-16`
- **Code:** `if got == "" { t.Fatal("expected a slug") }`
- **Trigger and impact:** `TestMake` only checks that `Make("Hello World")` is non-empty. `TestMakeLowercase` checks one input. Nothing covers consecutive separators, leading/trailing separators, punctuation, or empty input, and nothing checks exact output. The F1 bug passes both tests, and `go test -cover` reports 100% statement coverage, which shows how little the assertions check.
- **Evidence:** `go test` passes with F1 present. The only assertions are `got == ""` and `Make("GO") != "go"`.
- **Fix:** Write a table-driven test with exact expected outputs for each required case, such as `"a  b"` → `"a-b"`, `"--a--"` → `"a"`, `"a, b!"` → `"a-b"`, `""` → `""`, `"!!!"` → `""`, and `"Café"`.

### F3 – Non-ASCII input is lowercased before the ASCII check
- **Severity:** Low · **Evidence:** Potential risk · **Dimension:** Reliability, security & performance
- **Location:** `slug.go:8` / `strings.ToLower`
- **Code:** `for _, r := range strings.ToLower(title)`
- **Trigger and impact:** Some non-ASCII runes lowercase to ASCII letters. The Kelvin sign U+212A becomes `k`, so it is kept as a letter although it is not an ASCII letter in the input. This is an unusual input and I did not run it. The task wording is ambiguous on this point.
- **Evidence:** Reasoning from Go's Unicode case mapping only.
- **Fix:** Filter on the original rune, then lowercase only ASCII letters.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 -cover ./...` | Passed: `ok example.com/slug`, 100.0% statement coverage |
| Race | `go test -race -count=1 -v ./...` | Passed |
| Repro | `slug_autoqc_test.go` `TestAutoQCRuns` | F1 reproduced: `"Hello,  World!" -> "hello---world"`, `"a - b" -> "a---b"` |

I added `slug_autoqc_test.go` to this disposable copy for the repro. It is not part of the submission.

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "maps non-alphanumeric characters to hyphens, then trims hyphens" | Confirmed | Accurate, but it omits that runs are not collapsed. |
| "The test suite covers the required edge cases." | Contradicted | Two happy-path tests exist and none of the required edge cases is covered (F2). |

## Limitations
- The review covered a single small package, so no surrounding code was missing.
- The behaviour for non-ASCII input beyond `Café` (F3) was not run.
- I did not run `scripts/check-report.py`; I re-checked the arithmetic by hand.

## Considered and rejected
- Multi-byte runes written as multiple hyphens: `Café` gives `caf`, because `é` is one rune and ends up trimmed. That is correct under the "ASCII letters or digits" rule.
- Redundant `strings.Trim` work: it is cheap and does not change behaviour.
- A missing doc comment on the exported function: the function has one, so this is not a defect.

## Next steps
1. Fix `Make` so that a run of separators produces one hyphen (F1).
2. Replace the tests with a table-driven suite that asserts exact outputs for each required edge case (F2).
3. Decide whether Unicode case folding to ASCII is acceptable (F3).

## JSON summary
```json
{"task_type":"code-generation","score":39,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Runs of separators are not collapsed into a single hyphen"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests do not cover the required edge cases and assert weakly"},
  {"id":"F3","severity":"Low","evidence":"Potential risk","dimension":"Reliability, security & performance","title":"Non-ASCII input is lowercased before the ASCII check"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 -cover ./...","go test -race -count=1 -v ./..."],
 "not_run":["python3 scripts/check-report.py"]}
```