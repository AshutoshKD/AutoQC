#!/usr/bin/env python3
"""Render a real AutoQC report into a 3:2 preview card (HTML).

Usage: python3 scripts/render-preview.py <report.md> <out.html> "<caption>"
Every value shown is parsed from the report itself; nothing is invented.
Screenshot the HTML with scripts/screenshot.js (1200x800 CSS px at 2x = 2400x1600 PNG).
"""
import html
import json
import re
import sys


def section(text, name):
    m = re.search(rf"^## {re.escape(name)}\s*\n(.*?)(?=^## |\Z)", text, re.S | re.M)
    return m.group(1).strip() if m else ""


def table_rows(block):
    rows = []
    for line in block.splitlines():
        if line.startswith("|") and not re.match(r"^\|\s*-", line):
            rows.append([c.strip() for c in line.strip().strip("|").split("|")])
    return rows[1:]  # drop header


def md_inline(s):
    s = html.escape(s)
    s = re.sub(r"`([^`]+)`", r"<code>\1</code>", s)
    s = re.sub(r"\*\*([^*]+)\*\*", r"<b>\1</b>", s)
    return s


def bullet(block, key):
    m = re.search(rf"\*\*{key}:\*\*\s*(.+)", block)
    return m.group(1).strip() if m else ""


def main(src, out, caption):
    text = open(src).read()
    summary = section(text, "Summary")
    result = section(text, "Result") or summary
    task = bullet(summary, "Task")
    score = re.sub(r"[^0-9/].*$", "", bullet(result, "Overall score"))
    verdict = bullet(result, "Verdict")
    bottom = bullet(result, "Bottom line")
    rubric = table_rows(section(text, "Rubric breakdown"))
    tests = table_rows(section(text, "Tests and execution"))
    findings = re.findall(
        r"^### (F\d+) – (.+?)\n- \*\*Severity:\*\* (\w+) · \*\*Evidence:\*\* ([^·]+?) ·",
        text, re.M)

    sev_color = {"Critical": "#b42318", "High": "#c4320a", "Medium": "#b54708", "Low": "#475467"}
    rub_html = "".join(
        f"<tr><td>{md_inline(r[0])}</td><td class=n>{r[1]}</td><td class=n><b>{r[2]}</b></td><td class=n>{r[3]}</td></tr>"
        for r in rubric if len(r) >= 4)
    find_html = "".join(
        f"<li><span class=chip style='background:{sev_color.get(s, '#475467')}'>{s}</span>"
        f"<span class=ev>{html.escape(e.strip())}</span><div class=ft><b>{i}</b> {md_inline(t)}</div></li>"
        for i, t, s, e in findings[:5])
    def first_sentence(x):
        return x.split(". ")[0].rstrip(".") + "."  if ". " in x else x
    test_html = "".join(
        f"<tr><td>{md_inline(r[0])}</td><td>{md_inline(first_sentence(r[2]))}</td></tr>" for r in tests if len(r) >= 3)
    claims = table_rows(section(text, "Claims check"))
    claim_html = "".join(
        f"<tr><td>{md_inline(r[0])}</td><td class=n><b>{md_inline(r[1])}</b></td></tr>" for r in claims if len(r) >= 2)
    fail = "fail" in verdict.lower()

    page = f"""<!DOCTYPE html><html><head><meta charset=utf-8><style>
*{{box-sizing:border-box}} body{{margin:0;width:1200px;height:800px;font:14px/1.4 -apple-system,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#101828;background:#f2f4f7}}
.wrap{{display:grid;grid-template-columns:420px 1fr;gap:20px;padding:24px 30px 0;height:744px}}
.card{{background:#fff;border:1px solid #e4e7ec;border-radius:14px;padding:18px 20px}}
h1{{font-size:15px;letter-spacing:.08em;text-transform:uppercase;color:#475467;margin:0 0 4px}}
.brand{{font-size:26px;font-weight:700;margin:0 0 12px}} .brand span{{color:#6941c6}}
.task{{color:#344054;font-size:13px;margin-bottom:14px}}
.score{{font-size:64px;font-weight:800;line-height:1}} .score small{{font-size:24px;color:#667085}}
.verdict{{display:inline-block;margin:10px 0 12px;padding:5px 12px;border-radius:999px;font-weight:700;color:#fff;background:{'#b42318' if fail else '#067647'}}}
.bottom{{font-size:13px;color:#344054}}
table{{width:100%;border-collapse:collapse;font-size:12.5px}} td{{padding:4px 6px;border-bottom:1px solid #f2f4f7;vertical-align:top}} td.n{{text-align:right;white-space:nowrap}}
h2{{font-size:13px;text-transform:uppercase;letter-spacing:.06em;color:#475467;margin:0 0 8px}}
ul{{list-style:none;margin:0;padding:0}} li{{padding:5px 0;border-bottom:1px solid #f2f4f7}}
.chip{{color:#fff;font-size:11px;font-weight:700;padding:2px 8px;border-radius:6px;margin-right:8px}} .ev{{font-size:11.5px;color:#6941c6;font-weight:600}}
.ft{{margin-top:3px;font-size:13px}} code{{font:12px ui-monospace,Menlo,monospace;background:#f2f4f7;padding:0 3px;border-radius:4px}}
.right{{display:grid;grid-template-rows:auto 1fr;gap:16px}}
.foot{{height:48px;display:flex;align-items:center;padding:0 30px;color:#475467;font-size:12.5px}}
</style></head><body><div class=wrap>
<div style="display:grid;grid-template-rows:auto 1fr;gap:16px">
 <div class=card><h1>AutoQC · Auto Quality Check</h1><div class=brand>AI Code Quality <span>Evaluator</span></div>
  <div class=task>{md_inline(task)}</div>
  <div class=score>{html.escape(score.split('/')[0])}<small>/100</small></div>
  <div class=verdict>{html.escape(verdict)}</div><div class=bottom>{md_inline(bottom)}</div></div>
 <div class=card><h2>Tests &amp; execution</h2><table>{test_html}</table></div>
</div>
<div class=right>
 <div class=card><h2>Rubric breakdown</h2><table><tr style="color:#667085;font-size:11.5px"><td>Dimension</td><td class=n>Weight</td><td class=n>Rating 0–4</td><td class=n>Points</td></tr>{rub_html}</table></div>
 <div class=card><h2>Findings (severity · evidence status)</h2><ul>{find_html}</ul>
 <h2 style="margin-top:12px">Claims made by the generating model</h2><table>{claim_html}</table></div>
</div></div>
<div class=foot>{html.escape(caption)}</div></body></html>"""
    open(out, "w").write(page)


if __name__ == "__main__":
    main(*sys.argv[1:4])
