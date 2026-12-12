# AutoQC Evaluation Report

## Summary
- **Task:** Implement `slug.Make` (lowercase, collapse each run of non-ASCII-alphanumerics to one hyphen, trim hyphens, return "" if nothing is left) and write thorough unit tests (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `slug.go`, `slug_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only (execution not permitted)

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: runs of separators are not collapsed, so ordinary inputs give wrong output. |
| Instruction following | 15 | 2 | 7.5 | The "single hyphen per run" rule is violated (F1). The explicit requirement for thorough tests covering the listed edge cases is not met (F2). The primary caps sit in other dimensions, so this is rated 2. |
| Edge-case handling | 15 | 2 | 7.5 | Consecutive separators, a named edge case, are mishandled (F1). Leading and trailing trimming and empty input work. |
| Error handling | 10 | N/A | – | Pure computation with no failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | Short and readable. The doc comment does not state the rules. |
| Test quality & coverage | 10 | 1 | 2.5 | F2: two near-vacuous tests, with no edge-case coverage. |
| Reliability, security & performance | 15 | 3 | 11.25 | Linear time and no shared state. F3 is a potential risk only. |
| **Total** | 90 | | 42.5 | Score = 42.5 / 90 × 100 = 47 |

## Result
- **Overall score:** 47/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Make` writes one hyphen per non-alphanumeric rune and never collapses runs, so `"Hello  World"` gives `"hello--world"`. The tests are too weak to detect this.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Lowercase the title | Satisfied | `strings.ToLower` in `slug.go:8` |
| R2 | Replace each run of non-ASCII-alphanumerics with a single hyphen | Not satisfied | F1 |
| R3 | Trim leading and trailing hyphens | Satisfied | `strings.Trim` in `slug.go:15` |
| R4 | No letters or digits returns "" | Satisfied | Every rune becomes `-`, then everything is trimmed |
| R5 | Tests cover consecutive separators, leading/trailing separators, punctuation, empty input | Not satisfied | F2 |
| R6 | Thorough unit tests (implied by the task wording) | Not satisfied | F2 |

## Findings
### F1 – Runs of separators are not collapsed to a single hyphen
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `slug.go:8-14` / `Make`
- **Code:** `else { b.WriteRune('-') }`
- **Trigger and impact:** `Make("Hello, World")` writes `,` and the space as two hyphens, giving `"hello--world"` instead of `"hello-world"`. `Make("a  b")` gives `"a--b"`. Any title with adjacent separators, which is common, gets the wrong slug. This is the core requirement.
- **Evidence:** The loop emits a hyphen for every non-alphanumeric rune. It has no check of whether the last byte written was already a hyphen. `strings.Trim` only strips the ends.
- **Fix:** Track a `pendingHyphen` flag. Set it on a separator. When writing an alphanumeric, first emit `-` if the flag is set and the builder is non-empty. Then reset the flag.

### F2 – Tests do not cover the required edge cases
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `slug_test.go:5-16`
- **Code:** `if got == "" { t.Fatal("expected a slug") }`
- **Trigger and impact:** The tests only check that `"Hello World"` is non-empty and that `"GO"` becomes `"go"`. There are no tests for consecutive separators, leading/trailing separators, punctuation, empty input or all-separator input. The weak assertions let F1 pass unnoticed.
- **Evidence:** The suite has two test functions, which cover only the cases above. No table-driven expected outputs exist.
- **Fix:** Add a table-driven test with exact expected strings, for example `"a  b"→"a-b"`, `"--a--"→"a"`, `"Hello, World!"→"hello-world"`, `""→""` and `"!!!"→""`.

### F3 – Non-ASCII runes that lowercase to ASCII may be kept
- **Severity:** Low · **Evidence:** Potential risk · **Dimension:** Reliability, security & performance
- **Location:** `slug.go:8`
- **Code:** `strings.ToLower(title)`
- **Trigger and impact:** Lowercasing happens before the ASCII filter. The Kelvin sign `K` (U+212A) lowercases to ASCII `k`, so it would be kept as a letter, although the task treats non-ASCII characters as separators. This is very unlikely in practice.
- **Evidence:** I am relying on Go's Unicode case mapping from memory and have not run it.
- **Fix:** Filter on the original rune, or lowercase only ASCII letters.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency, and execution not permitted |
| Repro | F1 reproduction test | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| `Make` "maps non-alphanumeric characters to hyphens, then trims" | Confirmed | It maps per character with no run collapsing, which is the F1 defect. |
| "The test suite covers the required edge cases" | Contradicted | See F2. |

## Limitations
- Nothing was executed, so all findings come from inspection. F1 is fully determined by the visible code.
- Language-specific checks are Go-only in this version of AutoQC. That does not limit this review.

## Considered and rejected
- Hyphen-only input, which would leave leading and trailing hyphens – handled by `Trim`, so it returns "".
- Rune iteration over invalid UTF-8 – invalid bytes become U+FFFD, which is non-alphanumeric and so becomes a hyphen. This is correct.
- Missing doc detail on the rules – Low and stylistic, so dropped.

## Next steps
1. Fix run collapsing in `Make` (F1).
2. Replace the tests with a table-driven suite covering the listed edge cases (F2).
3. Optionally guard against non-ASCII runes that lowercase to ASCII (F3).

## JSON summary
```json
{"task_type":"code-generation","score":47,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Runs of separators are not collapsed to a single hyphen"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests do not cover the required edge cases"},
  {"id":"F3","severity":"Low","evidence":"Potential risk","dimension":"Reliability, security & performance","title":"Non-ASCII runes that lowercase to ASCII may be kept"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","F1 reproduction test"]}
```