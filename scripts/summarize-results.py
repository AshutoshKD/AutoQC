#!/usr/bin/env python3
"""Print a table of score / verdict / findings from AutoQC reports.

Usage: python3 scripts/summarize-results.py benchmarks/results/<label>/<mode>
Reads the JSON summary block at the end of each report. FP/FN judgement against
benchmarks/test-cases.md is done by a human reading the full reports.
"""
import json
import pathlib
import re
import sys


def summary(path: pathlib.Path):
    text = path.read_text()
    blocks = re.findall(r"```json\s*(\{.*?\})\s*```", text, re.S)
    if not blocks:
        return None, text
    try:
        return json.loads(blocks[-1]), text
    except json.JSONDecodeError:
        return None, text


def main(dirpath: str):
    rows = []
    for p in sorted(pathlib.Path(dirpath).glob("*.md")):
        data, text = summary(p)
        if data is None:
            m = re.search(r"Overall score:\*\*\s*(\d+)", text)
            rows.append((p.stem, m.group(1) if m else "?", "(no JSON block)", ""))
            continue
        sev = [f'{f.get("severity","?")[0]}:{f.get("evidence","?")[:4]}' for f in data.get("findings", [])]
        verdict = data.get("verdict", "?") + (" (Prov)" if data.get("provisional") else "")
        rows.append((p.stem, str(data.get("score", "?")), verdict, " ".join(sev)))
    w = max(len(r[0]) for r in rows) if rows else 10
    for r in rows:
        print(f"{r[0]:<{w}}  {r[1]:>4}  {r[2]:<32}  {r[3]}")


if __name__ == "__main__":
    main(sys.argv[1])
