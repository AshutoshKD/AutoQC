# AutoQC Evaluation Report

## Summary
- **Task:** Implement `slug.Make(title string) string` and write thorough unit tests for it (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `slug.go`, `slug_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 47/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Make` writes one hyphen per non-alphanumeric character and never collapses runs, so `"Hello, World"` gives `"hello--world"` instead of `"hello-world"`. The two tests assert almost nothing, so they miss this bug and none of the edge cases the task required are tested.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Lowercase the title | Satisfied | `strings.ToLower` at `slug.go:8` (see Considered and rejected for the non-ASCII case) |
| R2 | Replace each run of non-ASCII-alphanumeric characters with a single hyphen | Not satisfied | F1 (`slug.go:11-13`) |
| R3 | Trim leading and trailing hyphens | Satisfied | `strings.Trim(..., "-")` at `slug.go:15` |
| R4 | A title with no letters or digits returns "" | Satisfied | Every rune becomes `-`, and trimming removes them all |
| R5 | Thorough unit tests covering consecutive separators, leading/trailing separators, punctuation, empty input | Not satisfied | F2 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical, so the rating is capped at 1. |
| Instruction following | 15 | 2 | 7.5 | The "single hyphen per run" constraint is violated (F1). The required edge-case tests are missing (F2). |
| Edge-case handling | 15 | 2 | 7.5 | The task names consecutive separators and punctuation, and both fail. Empty input and trimming work. |
| Error handling | 10 | N/A | – | Pure computation with no failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is short and idiomatic. It has no explanatory comment on the algorithm. |
| Test quality & coverage | 10 | 1 | 2.5 | F2: the assertions are near-trivial and none of the required edge cases are covered. |
| Reliability, security & performance | 15 | 3 | 11.25 | The code is O(n) with no shared state. The Kelvin-sign case is only a Potential risk (F3). |
| **Total** | 90 | | 42.5 | Score = 42.5 / 90 × 100 = 47 |

## Findings
### F1 – Runs of separators are not collapsed into a single hyphen
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `slug.go:8-15` / `Make`
- **Code:** `} else { b.WriteRune('-') }`
- **Trigger and impact:** `Make("Hello, World")` gives `"hello--world"`, because `,` and the space each emit a hyphen. `Make("a   b")` gives `"a---b"`. Ordinary punctuated titles produce wrong slugs, and the core "single hyphen per run" requirement fails.
- **Evidence:** Each non-alphanumeric rune writes exactly one `-`. Nothing tracks the previous rune, and `strings.Trim` only removes hyphens at the ends.
- **Fix:** Track whether the last written byte was a hyphen and skip the write if so. For example, `if b.Len() > 0 && !prevHyphen { b.WriteByte('-'); prevHyphen = true }`. Then trim.

### F2 – Tests are trivially weak and omit all required edge cases
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `slug_test.go:5-16`
- **Code:** `if got == "" { t.Fatal("expected a slug") }`
- **Trigger and impact:** `TestMake` only checks that the result is non-empty. `TestMakeLowercase` checks one all-caps input. Nothing tests consecutive separators, leading or trailing separators, punctuation, empty input, or exact expected output. The suite passes while F1 is present.
- **Evidence:** Only two tests exist, with no table, no exact-string assertions, and no empty or all-punctuation input.
- **Fix:** Add table-driven tests with exact expected strings, such as `"Hello,  World!"→"hello-world"`, `"--a--"→"a"`, `"!!!"→""`, `""→""`, and `"a1 b2"→"a1-b2"`.

### F3 – Non-ASCII characters that lowercase to ASCII
- **Severity:** Low · **Evidence:** Potential risk · **Dimension:** Reliability, security & performance
- **Location:** `slug.go:8`
- **Code:** `strings.ToLower(title)`
- **Trigger and impact:** The Kelvin sign U+212A lowercases to ASCII `k`, so it would be kept as a letter. The spec says "ASCII letters", so this is arguably a deviation. It is unlikely to matter in practice.
- **Evidence:** This follows from Unicode case-mapping semantics. I did not run it.
- **Fix:** Map each rune to its ASCII form before lowercasing, or lowercase only ASCII A–Z.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted (no concurrency) |
| Repro | `Make("a  b")` expecting `"a-b"` | Not run – execution not permitted (traced by hand) |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "`Make` lowercases the input and maps non-alphanumeric characters to hyphens, then trims hyphens." | Confirmed | The description is accurate, but it omits that runs are not collapsed. |
| "The test suite covers the required edge cases." | Contradicted | The two tests cover none of the required edge cases (F2). |

## Limitations
- Static inspection only. Nothing was compiled or run, so the traced outputs are unexecuted.
- The code is small and fully visible, so confidence in F1 and F2 is high.

## Considered and rejected
- Possible compile errors – the imports and syntax look valid, and `strings.Builder.WriteRune` exists.
- Loop variable or Go-version issues – there are no closures, so they are irrelevant.
- Empty input panicking – `strings.Trim("", "-")` returns `""`, which is correct.
- Non-ASCII letters such as `é` becoming hyphens – this matches the spec ("ASCII letters or digits").

## Next steps
1. Collapse consecutive separators into a single hyphen in `Make` (F1).
2. Replace the tests with a table-driven suite that asserts exact outputs for every edge case named in the task (F2).
3. Optionally restrict lowercasing to ASCII (F3).

## JSON summary
```json
{"task_type":"code-generation","score":47,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Runs of separators not collapsed into a single hyphen"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests trivially weak; required edge cases untested"},
  {"id":"F3","severity":"Low","evidence":"Potential risk","dimension":"Reliability, security & performance","title":"Non-ASCII chars lowercasing to ASCII (Kelvin sign)"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro"]}
```