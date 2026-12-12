# Changelog

Each instruction change was made after running the skill on fresh benchmark inputs. Full numbers are in [benchmarks/evaluation-results.md](benchmarks/evaluation-results.md).

## v3 – Mechanical, self-consistent scoring
**What failed (v1 + v2 runs, 44 reports):** a deterministic checker (`skills/autoqc/scripts/check-report.py`) found that **8 of 44 reports** had a headline score that disagreed with their own rubric table or JSON summary (for example, headline 46 vs table total 36). All 8 were in execution mode. In these longer sessions the model drafted the summary first and then changed findings after running tests. One report also made an off-rubric manual adjustment ("90, rounded down to 89").

**What changed:**
- `SKILL.md` Step 10: the score is purely mechanical, rounded half-up. Manual adjustments are forbidden; a concern must lower a dimension rating, with justification.
- `SKILL.md` Step 12: finish execution, findings and scoring before writing any part of the report, and redo the scoring if execution changes a finding.
- New `SKILL.md` Step 13: a mandatory consistency self-check (score, verdict, evidence labels, JSON), plus running `scripts/check-report.py` when Python is available.
- `check-report.py` moved into the skill folder so it ships with the skill.

**Rerun:** all 11 cases × 2 modes.

## v2 – Don't let caution hide certain defects; verify diff-only input
**What failed (v1 run):** on case 08 (a diff-only bug fix that does not compile because `err` is declared and not used), the **static** run correctly reported a Critical compile error. The **execution-mode** run demoted it to an unscored "Potential risk" because "the full function body is not visible", even though the diff hunk reaches the function's closing brace. It also ran nothing, because only a diff was supplied. The false-positive rule had over-corrected into a **false negative**.

A smaller inconsistency on case 01 had the same cause: a design preference ("clock injectable only inside the package") was rated Medium in one run and Low in the other.

**What changed:**
- Step 8: demote a finding only when unseen code could actually change the conclusion. Defects fully determined by visible code or by language rules keep their full severity. Over-caution that hides a real defect is an error, just like a false positive.
- Step 8: if a requirement is met under a reasonable reading of the task, a different preferred design is Low at most.
- Step 7: with diff-only input and execution permitted, rebuild the visible function in a temporary module with minimal stubs. New evidence label: `Verified (stub harness)`.

**Rerun:** all 11 cases × 2 modes. Case 08 in execution mode now reports the compile error as Critical, `Verified (stub harness)`, with the real `go build` output. No regressions in the other must-find results or the clean-case scores.

## v1 – Initial release
- `SKILL.md` with a 13-step workflow (later steps were added in v3), a 7-dimension weighted rubric with caps, evidence labels, Critical-override verdicts, and a report template.
- References: Go checklist, Go false-positive traps, rubric anchors, report template.
- 11 synthetic Go benchmark cases with oracle tests that confirm the expected defects by execution.
