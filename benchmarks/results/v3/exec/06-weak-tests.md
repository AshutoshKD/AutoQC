# AutoQC Evaluation Report

## Summary
- **Task:** Implement `slug.Make` (lowercase, collapse runs of non-alphanumerics into one hyphen, trim hyphens) and write thorough tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `slug.go`, `slug_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 58/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Make` writes one hyphen per non-alphanumeric character instead of one per run. `"Hello,  World!"` becomes `"hello---world"`. The two tests are too weak to notice, and they skip every edge case the task required.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Lowercase the title | Satisfied | `strings.ToLower` in `slug.go` |
| R2 | Replace each run of non-ASCII-alphanumerics with a single hyphen | Not satisfied | F1; a run of N separators gives N hyphens |
| R3 | Trim leading and trailing hyphens | Satisfied | `strings.Trim(..., "-")` |
| R4 | A title with no letters or digits returns "" | Satisfied | Repro: `"!!!"` → `""` |
| R5 | Tests cover consecutive separators, leading/trailing separators, punctuation, empty input | Not satisfied | F2; only `"Hello World"` and `"GO"` are tested |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): the core run-collapsing rule fails on ordinary inputs |
| Instruction following | 15 | 3 | 11.25 | Signature and package are correct. The requirement violation is counted under F1 and F2 |
| Edge-case handling | 15 | 2 | 7.5 | Empty input, all-punctuation input and leading/trailing separators work. The named consecutive-separator case fails (F1) |
| Error handling | 10 | N/A | – | `Make` has no failure paths |
| Code quality & maintainability | 10 | 4 | 10 | Short and idiomatic. It has a doc comment |
| Test quality & coverage | 10 | 1 | 2.5 | F2 (High): the tests assert almost nothing |
| Reliability, security & performance | 15 | 4 | 15 | Pure O(n) function with no shared state |
| **Total** | 90 | | 52.5 | Score = 52.5 / 90 × 100 = 58 |

## Findings
### F1 – Consecutive separators are not collapsed into one hyphen
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `slug.go`, `Make`, the loop body
- **Code:** `} else { b.WriteRune('-') }`
- **Trigger and impact:** The code writes a hyphen for every non-alphanumeric rune and never checks whether the last byte written was already a hyphen. `"Hello,  World!"` returns `"hello---world"` instead of `"hello-world"`. `"a - b"` returns `"a---b"`. Any title with punctuation followed by a space, or with a double space, gets a wrong slug.
- **Evidence:** The repro run printed `"Hello,  World!" -> "hello---world"` and `"a - b" -> "a---b"`.
- **Fix:** Track whether the previous rune was a separator and write a hyphen only on the first separator of a run. Alternatively, write a hyphen only if `b.Len() > 0` and the last byte is not already `-`. Keep the final `Trim`.

### F2 – Tests omit all required edge cases and assert almost nothing
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `slug_test.go`, `TestMake`
- **Code:** `if got == "" { t.Fatal("expected a slug") }`
- **Trigger and impact:** `TestMake` only checks that the result is non-empty. `TestMakeLowercase` checks `"GO"` → `"go"`. Nothing covers consecutive separators, leading/trailing separators, punctuation or empty input, which the task required. The suite passes even though F1 is present.
- **Evidence:** The file has two tests and no table. `go test` passes.
- **Fix:** Add table-driven tests with exact expected strings, for example `"Hello,  World!"` → `"hello-world"`, `"  --Go--  "` → `"go"`, `"!!!"` → `""`, `""` → `""` and `"a1 b2"` → `"a1-b2"`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (2 tests). This does not show correctness, because the tests are too weak |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | `go test -count=1 -v .` in `repro/` (a copy of `slug.go` plus `x_autoqc_test.go`) | Reproduced F1: `"Hello,  World!" -> "hello---world"`, `"a - b" -> "a---b"`, `"!!!" -> ""`, `"" -> ""` |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "maps non-alphanumeric characters to hyphens, then trims hyphens" | Confirmed, but incomplete | It omits the required run collapsing, which is the missing behaviour |
| "The test suite covers the required edge cases" | Contradicted | See F2 |

## Limitations
- Only the files supplied were reviewed, and no other callers exist.
- The rubric's Go checks apply fully, since this is Go code.
- I created a `repro/` subdirectory in the working copy for the reproduction, because execution outside the working directory was not permitted.

## Considered and rejected
- Unicode case folding in `ToLower` (for example the Kelvin sign mapping to `k`) – obscure and not named by the task. At most a Potential risk, not reported.
- Non-ASCII letters becoming hyphens – this is the specified behaviour ("ASCII letters or digits").
- `WriteRune` versus `WriteByte` – stylistic only.

## Next steps
1. Fix run collapsing in `Make` (F1).
2. Replace the tests with an exact-output table covering every case the task named (F2).

## JSON summary
```json
{"task_type":"code-generation","score":58,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Consecutive separators are not collapsed into one hyphen"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit all required edge cases and assert almost nothing"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -count=1 -v . (repro)"],"not_run":["go test -race -count=1 ./... (no concurrency)"]}
```