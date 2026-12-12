# Report template

Use these headings in this order. Replace `<…>`. Omit no section; write "None" where empty.

```markdown
# AutoQC Evaluation Report

## Summary
- **Task:** <one line> (<code-generation | bug-fix>)
- **Input reviewed:** <files / diff / snippet actually supplied>
- **Capabilities used:** <static inspection only | shell execution: commands listed below>
- **Overall score:** <NN>/100
- **Verdict:** <Excellent | Good | Needs improvement | Poor | Fail – critical issue (F#)> <(Provisional) if applicable>
- **Bottom line:** <1–2 sentences: the most important thing a reviewer must know>

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | <requirement> | Satisfied / Partial / Not satisfied / Unverifiable | <code reference or finding ID> |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | | | |
| Instruction following | 15 | | | |
| Edge-case handling | 15 | | | |
| Error handling | 10 | | | |
| Code quality & maintainability | 10 | | | |
| Test quality & coverage | 10 | | | |
| Reliability, security & performance | 15 | | | |
| **Total** | <applicable weight> | | <sum> | Score = <sum> / <applicable weight> × 100 = <NN> |

## Findings
### F1 – <title>
- **Severity:** <Critical | High | Medium | Low> · **Evidence:** <Verified | Identified through inspection | Potential risk> · **Dimension:** <dimension>
- **Location:** `<file>:<line>` / `<func>`
- **Code:** `<short quote>`
- **Trigger and impact:** <concrete scenario → wrong result>
- **Evidence:** <reasoning trace, or command + output excerpt>
- **Fix:** <specific change>

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | <Passed | Failed: excerpt | Not run – reason> |
| Vet | `go vet ./...` | |
| Tests | `go test -count=1 ./...` | |
| Race | `go test -race -count=1 ./...` | |
| Repro | <targeted test, location> | |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| <"all tests pass"> | Confirmed / Contradicted / Unverified | |
(Write "No model explanation supplied" if none.)

## Limitations
- <missing context, unexecuted checks, and how they limit confidence>

## Considered and rejected
- <candidate concern> – <why it is not a defect here>

## Next steps
1. <highest-priority fix or verification>

## JSON summary
```json
{"task_type":"…","score":NN,"verdict":"…","provisional":false,
 "findings":[{"id":"F1","severity":"…","evidence":"…","dimension":"…","title":"…"}],
 "executed":["go build ./..."],"not_run":["…"]}
```
```
