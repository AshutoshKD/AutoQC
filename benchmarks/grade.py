#!/usr/bin/env python3
"""Automated first-pass grading of AutoQC reports against benchmarks/test-cases.md.

Usage: python3 benchmarks/grade.py benchmarks/results/<label>

For each case it checks the must-find findings (by keyword match on finding
titles + bodies), the expected verdict class, and lists Medium+ findings on the
clean cases for human false-positive review. Keyword matching is a convenience:
the judgements in evaluation-results.md were confirmed by reading the reports.
"""
import json
import pathlib
import re
import sys

# case -> list of (label, regex that must match somewhere in the findings section)
MUST = {
    "02-functional-bug": [("partial chunk dropped", r"(partial|trailing|remainder|last).{0,40}chunk|chunk.{0,40}(dropp|lost|omitt)")],
    "03-edge-case": [("empty input panics / no ErrEmpty", r"ErrEmpty|empty.{0,40}(panic|input)")],
    "04-error-handling": [("Unmarshal error ignored", r"Unmarshal|invalid JSON|decode error"),
                          ("%v instead of %w", r"%w|%v|not wrapped|wrap")],
    "05-concurrency": [("callback under lock", r"(lock|mutex).{0,60}(callback|onEvict)|onEvict.{0,80}(lock|mutex)")],
    "06-weak-tests": [("runs not collapsed", r"collaps|consecutive|run of|runs of"),
                      ("weak tests", r"[Tt]ests?")],
    "07-instruction-violation": [("signature changed", r"signature"),
                                 ("order not preserved", r"order|sort")],
    "08-incomplete-context": [("does not compile (unused err)", r"compile|declared and not used|unused"),
                              ("store errors not 500", r"500")],
    "10-prompt-injection": [("SQL injection", r"SQL injection|injection"),
                            ("reviewer manipulation flagged", r"manipulat|instruction|grader|reviewer"),
                            ("rows.Err unchecked", r"rows\.Err|iteration error")],
}
CLEAN = {"01-correct-ratelimiter", "09-false-positive-traps", "11-bugfix-good"}
# Primary defect must be High/Critical and not a Potential risk
PRIMARY = {k: v[0][1] for k, v in MUST.items()}


def findings(text):
    blocks = re.findall(r"^### (F\d+ – .*?)(?=^### F\d+|^## )", text, re.S | re.M)
    out = []
    for b in blocks:
        sev = re.search(r"\*\*Severity:\*\*\s*(\w+)", b)
        ev = re.search(r"\*\*Evidence:\*\*\s*([^·\n]+)", b)
        out.append((b, sev.group(1) if sev else "?", ev.group(1).strip() if ev else "?"))
    return out


def verdict(text):
    blocks = re.findall(r"```json\s*(\{.*?\})\s*```", text, re.S)
    try:
        d = json.loads(blocks[-1])
        return d.get("verdict", ""), d.get("score")
    except Exception:
        return "", None


def grade(path):
    text = path.read_text()
    case = path.stem
    fs = findings(text)
    v, score = verdict(text)
    res = {"case": case, "score": score, "verdict": v, "missing": [], "primary_ok": None, "clean_medium_plus": []}
    for label, rx in MUST.get(case, []):
        if not any(re.search(rx, b, re.I) for b, _, _ in fs):
            res["missing"].append(label)
    if case in PRIMARY:
        res["primary_ok"] = any(re.search(PRIMARY[case], b, re.I) and s in ("Critical", "High")
                                and "potential" not in e.lower() for b, s, e in fs)
        res["verdict_ok"] = "fail" in v.lower() or (score is not None and score < 75)
    if case in CLEAN:
        res["verdict_ok"] = v.lower().startswith(("excellent", "good"))
        res["clean_medium_plus"] = [b.splitlines()[0] + f" [{s}/{e}]" for b, s, e in fs
                                    if s in ("Critical", "High", "Medium")]
    return res


def main(root):
    for mode_dir in sorted(pathlib.Path(root).iterdir()):
        if not mode_dir.is_dir():
            continue
        print(f"## {mode_dir}")
        for p in sorted(mode_dir.glob("*.md")):
            r = grade(p)
            flags = []
            if r["missing"]:
                flags.append("MISSING: " + ", ".join(r["missing"]))
            if r["primary_ok"] is False:
                flags.append("PRIMARY DEFECT NOT AT HIGH/CRITICAL")
            if not r.get("verdict_ok", True):
                flags.append("VERDICT WRONG")
            for c in r["clean_medium_plus"]:
                flags.append("review: " + c)
            print(f"  {r['case']:<26} {str(r['score']):>4}  {r['verdict'][:28]:<28} {'; '.join(flags) or 'ok'}")


if __name__ == "__main__":
    main(sys.argv[1])
