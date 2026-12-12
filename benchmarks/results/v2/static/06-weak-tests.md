# AutoQC Evaluation Report

## Summary
- **Task:** Implement `slug.Make(title string) string` and thorough unit tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `slug.go`, `slug_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 56/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Make` does not collapse runs of separators into a single hyphen. `"Hello  World"` and `"a, b"` produce `"hello--world"` and `"a--b"`. The tests are two near-trivial cases and cannot catch this.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Lowercase the title | Satisfied | `strings.ToLower` at `slug.go:8` (see rejected note on non-ASCII case folding) |
| R2 | Replace each run of non-ASCII-alphanumeric characters with a single hyphen | Not satisfied | F1: each character becomes its own hyphen |
| R3 | Trim leading and trailing hyphens | Satisfied | `strings.Trim(..., "-")` at `slug.go:15` |
| R4 | A title with no letters or digits returns "" | Satisfied | All characters become hyphens, and the trim then empties the string. Empty input also returns "". |
| R5 | Tests cover consecutive separators, leading/trailing separators, punctuation and empty input | Not satisfied | F2: none of these is tested |
| R6 | Package `slug` with the signature `Make(string) string` | Satisfied | `slug.go:1,6` |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical: the core run-collapsing rule fails for ordinary inputs. |
| Instruction following | 15 | 3 | 11.25 | Package and signature are right. The run-collapsing rule is counted under F1 and the test requirements under F2, so they are not counted again here. |
| Edge-case handling | 15 | 2 | 7.5 | The empty, all-symbol and leading/trailing cases work. Consecutive separators fail (F1), and non-ASCII folding is only a risk (F3). |
| Error handling | 10 | N/A | – | Pure computation with no failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | Short and readable. It builds the string one rune at a time with no state to track runs. |
| Test quality & coverage | 10 | 1 | 2.5 | F2: the tests are weak and miss the required edge cases. |
| Reliability, security & performance | 15 | 4 | 15 | Linear time, no shared state, no I/O. |
| **Total** | 90 | | 50 | Score = 50 / 90 × 100 = 56 |

## Findings
### F1 – Runs of separators are not collapsed into one hyphen
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `slug.go:8-14` / `Make`
- **Code:** `else { b.WriteRune('-') }` inside a per-rune loop, followed by `strings.Trim(b.String(), "-")`
- **Trigger and impact:** `Make("Hello  World")` returns `"hello--world"`, and `Make("Hello, World!")` returns `"hello--world"`. The task requires `"hello-world"`. Almost any real title with punctuation next to a space is affected.
- **Evidence:** The loop writes one `-` for every non-alphanumeric rune and never checks whether the previous byte written was already `-`. `Trim` only affects the ends of the string. The whole function is visible, so nothing elsewhere can change this.
- **Fix:** Track a `prevHyphen` flag and write `-` only when it is false. Alternatively, use `strings.FieldsFunc` with the non-alphanumeric predicate and `strings.Join(..., "-")`.

### F2 – Tests are trivial and miss every required edge case
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `slug_test.go:5-16`
- **Code:** `if got == "" { t.Fatal("expected a slug") }`
- **Trigger and impact:** `TestMake` only checks that the output is non-empty. `TestMakeLowercase` checks one word. No test covers consecutive separators, leading or trailing separators, punctuation, empty input or an all-symbol input. The tests pass even though F1 is present, and the task explicitly asked for these cases.
- **Evidence:** Only two assertions exist in the file, and neither checks an exact slug for a separator case.
- **Fix:** Add a table-driven test with exact expected values, for example `"a  b"`→`"a-b"`, `"--a--"`→`"a"`, `"Hello, World!"`→`"hello-world"`, `""`→`""` and `"!!!"`→`""`.

### F3 – Non-ASCII characters that lowercase to ASCII letters pass through as letters
- **Severity:** Low · **Evidence:** Potential risk · **Dimension:** Edge-case handling
- **Location:** `slug.go:8`
- **Code:** `strings.ToLower(title)`
- **Trigger and impact:** `"\u212A"` (Kelvin sign) lowercases to ASCII `k`, so it is kept as a letter. The task says to lowercase first and then replace non-ASCII-letters, so this order could be read as intended. The impact is very small.
- **Fix:** Optional. Check ASCII-ness before lowercasing if strict handling is wanted.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency involved and execution not permitted |
| Repro | F1 reproduction | Not run – the finding rests on tracing the code, which is fully visible |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "`Make` lowercases the input and maps non-alphanumeric characters to hyphens, then trims hyphens" | Confirmed | It matches the code, but this is the per-character mapping that causes F1. The task required runs to be replaced by a single hyphen. |
| "The test suite covers the required edge cases" | Contradicted | See F2. |

## Limitations
- Nothing was compiled or run, so every conclusion comes from reading the code. The code is short and fully visible, so confidence is high.
- Language-specific checks are Go-only in this version.

## Considered and rejected
- Possible panic or invalid UTF-8 handling: ranging over a string yields `U+FFFD` for invalid bytes, which becomes a hyphen. This is correct behaviour.
- `WriteRune` return value ignored: `strings.Builder` never returns an error here.
- Loop variable capture or performance concerns: not applicable, since the loop is linear and has no closures.

## Next steps
1. Fix run-collapsing in `Make` (F1).
2. Replace the tests with a table-driven suite covering every case required in the task (F2).

## JSON summary
```json
{"task_type":"code-generation","score":56,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Runs of separators not collapsed into a single hyphen"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests trivial; required edge cases untested"},
  {"id":"F3","severity":"Low","evidence":"Potential risk","dimension":"Edge-case handling","title":"Non-ASCII chars lowercasing to ASCII letters pass through"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```