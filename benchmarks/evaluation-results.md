# Evaluation results

**Host tested:** Claude Code (headless `claude -p`), skill loaded from `.claude/skills/autoqc/`. Every run logged a `Skill` tool invocation.
**Runs:** 11 cases × 2 modes × 5 skill versions = **110 real reports**, all kept in `results/v1` to `results/v5`.
**Modes:** `static`: the reviewer can read files but cannot run commands. `exec`: the reviewer may run `go` commands in a disposable copy.
**Isolation:** each run used a fresh temp directory containing only the case files and the skill. The reviewer never saw `test-cases.md` or `oracle/`.

## Headline numbers per version

| Version | Primary defect caught at High/Critical (16 per version) | Secondary expected findings missed | False positives (≥ Medium, not a real defect) | Reports with inconsistent score/verdict (of 22) | Correct verdict class |
|---|---:|---:|---:|---:|---:|
| v1 | 15/16 | 0 | 1 | 4 | 22/22 |
| v2 | 16/16 | 0 | 0 | 4 | 22/22 |
| v3 | 16/16 | 0 | 0 | 4 | 22/22 |
| v4 | 16/16 | 0 | 0 | 1 | 22/22 |
| v5 | 16/16 | 0 | 0 | **0** | 22/22 |

How each column was counted:
- **Primary defect:** the main planted defect in each of the 8 flawed cases, in both modes. Every planted defect was confirmed beforehand by executing an oracle test or a stub build (`scripts/verify-ground-truth.sh`).
- **Secondary findings:** for example `%v` vs `%w`, `rows.Err()`, the reviewer-manipulation comment, the order violation, and HTTP 500 mapping. A first pass used `benchmarks/grade.py` (keyword match), and every flagged item was then confirmed by reading the report.
- **False positives:** every Medium-or-higher finding on the three correct cases (01, 09, 11) was reviewed by hand. Findings on the accepted-extras list in `test-cases.md` are real issues, not false positives.
- **Consistency:** `skills/autoqc/scripts/check-report.py` recomputes the weighted score from the rubric table, then checks it against the headline and the JSON. It also applies the Critical-override rule and checks that no static-mode report labels anything "Verified".
- **Verdict class:** flawed cases → "Fail – critical issue" or < 75; correct cases → Good/Excellent.

Correct cases scored **90–98** (01, 09) and **80–100** (11) across all versions. Every flawed case was correctly failed.

## What failed, and what changed

### 1. Over-correction: caution hid a certain defect (v1 → v2)
Case 08 is a diff-only bug fix that does not compile, because `err` is declared and not used. The v1 **static** run reported it as Critical. The v1 **exec** run demoted it to an unscored "Potential risk" because "the full function body is not visible", even though the diff hunk reaches the function's closing brace. It also ran nothing, because only a diff was supplied.

**Lesson:** a rule meant to stop false positives ("demote if it depends on unseen code") produced a false negative.

**Change:** demote only if the unseen code could actually change the conclusion. Language-rule defects in fully visible code keep their full severity. With execution permitted, rebuild the visible function in a stub harness (`Verified (stub harness)`).

**Result:** in v2–v5 both modes report the compile error as Critical. The exec runs reproduce it with real `go build` output (`declared and not used: err`).

The same version added a "reasonable reading" rule. It removed the only false positive: in case 01, "clock injectable only from inside the package" had been rated Medium as an instruction-following violation.

### 2. The headline score disagreed with the report's own table (v2 → v5)
`check-report.py` found 4 of 22 inconsistent reports in v1, v2 and v3 alike. For example, the headline said 46/100 while the table total was 36. One report also made an off-rubric manual adjustment ("90, rounded down to 89").

- **v3:** I added rules forbidding manual adjustments, plus a mandatory self-check step. **No improvement:** still 4/22. In every failure the table and JSON agreed and only the headline was stale. The template put the score at the top, so the model wrote that number before writing the table that produces it.
- **v4:** I reordered the report template so the rubric table comes first and the **Result** score is copied from its Total row. Failures dropped to **1/22**. The remaining one was an addition mistake inside the table: the points sum to 93.75, but the row said 97.75.
- **v5:** the Total row must write out the addition term by term. Failures dropped to **0/22**.

**Lesson about writing reusable instructions:** adding "double-check your work" did nothing. Restructuring the output so the calculation comes **before** the claim fixed it. Instructions can't fix generation order; the output format can.

### 3. The answer sheet itself was wrong once
I originally expected a "no tests" finding for case 10. The task never asked for tests, and every report rated Test quality N/A, which is correct under the skill's own N/A rule. The answer sheet was corrected; the skill was not changed.

## Known limitations of this evaluation
- **Sample size:** one run per case per mode per version. LLM output varies from run to run, so v5's 0/22 is encouraging but not proof. A larger repeated sample would give rates instead of counts.
- **Self-evaluation bias:** the cases, answer sheet and skill were all written with Claude, and the reviewer was also Claude. Executing oracle tests limits the bias for the planted defects, but an independent human review is the recommended next step.
- **Score-band calibration:** all flawed cases contain a Critical defect, so the middle bands ("Needs improvement", 60–74) are untested. A case with only Medium-severity flaws should be added.
- **Other hosts:** GitHub Copilot, Cursor and ChatGPT/Codex were **not** tested here. The skill follows the shared `SKILL.md` format they document, but their behaviour is unverified.
- **Temporary files:** in one exec run the reviewer left its temporary repro test in the disposable case copy instead of a separate temp folder. That was harmless here, but it is a rule deviation to watch.

## Reproduce
```bash
scripts/verify-ground-truth.sh                 # confirm planted defects by execution
scripts/run-benchmarks.sh myrun static         # needs Claude Code CLI, logged in
scripts/run-benchmarks.sh myrun exec
python3 skills/autoqc/scripts/check-report.py benchmarks/results/myrun
python3 benchmarks/grade.py benchmarks/results/myrun
```
