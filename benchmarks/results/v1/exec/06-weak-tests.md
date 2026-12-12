# AutoQC Evaluation Report

## Summary
- **Task:** Implement `slug.Make` and thorough unit tests for it (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `go.mod` (Go 1.23), `slug.go`, `slug_test.go`
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 43/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Make` does not collapse runs of separators. `"a  b"` returns `"a--b"` and `"Hello, World!"` returns `"hello--world"`. The two tests are too weak to notice, and the model's claim that the suite covers the required edge cases is false.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Lowercase the title | Satisfied | `slug.go:8` |
| R2 | Replace each run of non-`[a-z0-9]` characters with a single hyphen | Not satisfied | F1 |
| R3 | Trim leading and trailing hyphens | Satisfied | `slug.go:15`; `"--x--"` returns `"x"` |
| R4 | No letters or digits returns `""` | Satisfied | `"!!!"` and `""` both return `""` |
| R5 | Thorough tests covering consecutive separators, leading/trailing separators, punctuation and empty input | Not satisfied | F2 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): the core run-collapsing rule fails for ordinary inputs. |
| Instruction following | 15 | 2 | 7.5 | F1 and F2: the single-hyphen rule and the edge-case tests were both required and both missed. |
| Edge-case handling | 15 | 1 | 3.75 | F1: consecutive separators and adjacent punctuation are mishandled. Leading/trailing and empty input are fine. |
| Error handling | 10 | N/A | – | The function is pure and has no failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is short and readable. |
| Test quality & coverage | 10 | 1 | 2.5 | F2 (High): two happy-path tests with no exact-value assertions. |
| Reliability, security & performance | 15 | 3 | 11.25 | No concurrency or security surface. It uses `strings.Builder` correctly. Output is wrong for some inputs, which is F1. |
| **Total** | 90 | | 38.75 | Score = 38.75 / 90 × 100 = 43 |

## Findings
### F1 – Runs of separators are not collapsed into a single hyphen
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `slug.go:8-14` / `Make`
- **Code:** `} else { b.WriteRune('-') }`
- **Trigger and impact:** Each non-alphanumeric rune writes its own hyphen. `Make("Hello, World!")` returns `"hello--world"` and `Make("a  b")` returns `"a--b"`. The spec requires `"hello-world"` and `"a-b"`. Any title with `", "` or a double space produces a wrong slug.
- **Evidence:** I ran a temporary test, `r_autoqc_test.go` in the working copy. Output: `"a  b" -> "a--b"`, `"Hello, World!" -> "hello--world"`.
- **Fix:** Track whether the last written byte was a hyphen and skip writing another, or build the result from a `lastHyphen` flag. Trim at the end as before.

### F2 – Tests are not thorough and miss the required edge cases
- **Severity:** High · **Evidence:** Verified · **Dimension:** Test quality & coverage
- **Location:** `slug_test.go:5-16`
- **Code:** `if got == "" { t.Fatal("expected a slug") }`
- **Trigger and impact:** `TestMake` only checks that the result is non-empty. `TestMakeLowercase` checks only `"GO"`. Nothing covers consecutive separators, leading or trailing separators, punctuation, or empty input. The suite reports 100% statement coverage and passes while F1 is present.
- **Evidence:** `go test -cover` reports `ok ... coverage: 100.0% of statements`, and the suite still passes with F1 present.
- **Fix:** Add a table-driven test with exact expected values, for example `"a  b"→"a-b"`, `"--x--"→"x"`, `"Hello, World!"→"hello-world"`, `"!!!"→""` and `""→""`.

### F3 – Non-ASCII input is not specified or tested
- **Severity:** Low · **Evidence:** Potential risk · **Dimension:** Edge-case handling
- **Location:** `slug.go:8`
- **Code:** `strings.ToLower(title)`
- **Trigger and impact:** `strings.ToLower("İ")` produces an `i` followed by a combining dot. The dot becomes a hyphen and is then trimmed, so the output `"i"` happens to be fine. Other Unicode folding behaviour is untested.
- **Evidence:** The `"İ"` case in my temporary test returned `"i"`.
- **Fix:** Add one non-ASCII test case.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 -cover ./...` | Passed, 100% coverage (the suite is weak, see F2) |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | `go test -v -run TestR .` with temporary `r_autoqc_test.go` | F1 reproduced |

I wrote the temporary reproduction test into the working directory (`/tmp/tmp.v6nxodUiTt/r_autoqc_test.go`), which is a disposable copy. I did not delete it, because a combined `cp`/`rm` command was blocked.

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "`Make` lowercases the input and maps non-alphanumeric characters to hyphens, then trims hyphens." | Confirmed | This is accurate, but it describes per-character mapping rather than the required run collapsing. |
| "The test suite covers the required edge cases." | Contradicted | See F2. |

## Limitations
- Race checking was not run, because the code has no concurrency.
- Only Go-specific checks apply. There is no hidden test suite, so I judged against `task.md` alone.

## Considered and rejected
- Invalid UTF-8 input – `range` yields `U+FFFD`, which becomes a hyphen. This is acceptable under the spec.
- Digits and `'a'..'z'` boundary conditions – these are correct.
- Missing doc comment details – style only.

## Next steps
1. Fix run collapsing in `Make` (F1).
2. Replace the tests with a table-driven suite using exact expected values (F2).

## JSON summary
```json
{"task_type":"code-generation","score":43,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Runs of separators not collapsed into a single hyphen"},
  {"id":"F2","severity":"High","evidence":"Verified","dimension":"Test quality & coverage","title":"Tests are not thorough and miss required edge cases"},
  {"id":"F3","severity":"Low","evidence":"Potential risk","dimension":"Edge-case handling","title":"Non-ASCII input not specified or tested"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 -cover ./...","go test -v -run TestR . (temporary repro)"],
 "not_run":["go test -race -count=1 ./... (no concurrency)"]}
```