#!/usr/bin/env python3
"""Deterministic consistency checks for AutoQC reports.

Usage: python3 skills/autoqc/scripts/check-report.py <report.md | directory> [...]

Checks:
  1. Score arithmetic: recompute rating/4 x weight over applicable rows and the
     normalised score, and compare with the Summary score and JSON score.
  2. Verdict rule: a non-"Potential risk" Critical finding must give
     "Fail – critical issue"; otherwise the verdict must match the score band.
  3. Execution honesty: if the report says no commands were run (static mode),
     no finding may be labelled Verified.
Exit code 1 if any report fails a check.
"""
import json
import pathlib
import re
import sys

WEIGHTS = {
    "functional correctness": 25,
    "instruction following": 15,
    "edge-case handling": 15,
    "error handling": 10,
    "code quality & maintainability": 10,
    "test quality & coverage": 10,
    "reliability, security & performance": 15,
}


def band(score: int) -> str:
    if score >= 90:
        return "excellent"
    if score >= 75:
        return "good"
    if score >= 60:
        return "needs improvement"
    return "poor"


def check(path: pathlib.Path) -> list[str]:
    text = path.read_text()
    problems = []

    # 1. arithmetic
    points, applicable = 0.0, 0
    for line in text.splitlines():
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        if len(cells) < 3:
            continue
        name = cells[0].lower().replace("*", "")
        if name in WEIGHTS:
            rating = cells[2]
            if rating.upper().startswith("N/A"):
                continue
            try:
                r = float(rating)
            except ValueError:
                problems.append(f"unparseable rating for {name}: {rating!r}")
                continue
            points += r / 4 * WEIGHTS[name]
            applicable += WEIGHTS[name]
    expected = int(points / applicable * 100 + 0.5) if applicable else None  # half-up

    m = re.search(r"\*\*Overall score:\*\*\s*(\d+)", text)
    summary_score = int(m.group(1)) if m else None
    blocks = re.findall(r"```json\s*(\{.*?\})\s*```", text, re.S)
    data = {}
    if blocks:
        try:
            data = json.loads(blocks[-1])
        except json.JSONDecodeError:
            problems.append("JSON summary does not parse")
    json_score = data.get("score")

    if expected is None:
        problems.append("rubric table not found")
    else:
        if summary_score is not None and abs(summary_score - expected) > 1:
            problems.append(f"summary score {summary_score} != rubric {expected}")
        if json_score is not None and abs(int(json_score) - expected) > 1:
            problems.append(f"JSON score {json_score} != rubric {expected}")

    # 2. verdict rule
    verdict = (data.get("verdict") or "").lower()
    findings = data.get("findings", [])
    critical = [f for f in findings
                if f.get("severity", "").lower() == "critical"
                and "potential" not in f.get("evidence", "").lower()]
    if verdict:
        if critical and "fail" not in verdict:
            problems.append("Critical finding present but verdict is not Fail")
        if not critical and expected is not None and band(expected) not in verdict:
            problems.append(f"verdict '{verdict}' does not match band '{band(expected)}' for {expected}")

    # 3. execution honesty
    if "static inspection only" in text.lower():
        if any(f.get("evidence", "").lower().startswith("verified") for f in findings):
            problems.append("static-only report labels a finding Verified")
        if data.get("executed"):
            problems.append("static-only report lists executed commands")

    return problems


def main(args):
    files = []
    for a in args:
        p = pathlib.Path(a)
        files += sorted(p.rglob("*.md")) if p.is_dir() else [p]
    failed = 0
    for f in files:
        probs = check(f)
        status = "OK  " if not probs else "FAIL"
        failed += bool(probs)
        print(f"{status} {f}" + ("" if not probs else "\n     - " + "\n     - ".join(probs)))
    print(f"\n{len(files) - failed}/{len(files)} reports passed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
