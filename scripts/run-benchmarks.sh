#!/usr/bin/env bash
# Runs the AutoQC skill (via headless Claude Code) on every benchmark case.
#
# Usage: scripts/run-benchmarks.sh <label> [static|exec] [case-glob]
#   static – reviewer may read files but cannot run commands (tests the "never claim execution" rule)
#   exec   – reviewer may run `go` commands in a throwaway copy of the case
#
# Each case is copied to a fresh temp directory together with the skill in
# .claude/skills/autoqc/, so the reviewer can see neither the expected results
# nor the oracle tests. Raw reports go to benchmarks/results/<label>/<mode>/.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
LABEL="${1:?label required, e.g. v1}"
MODE="${2:-static}"
GLOB="${3:-*}"
OUT="$ROOT/benchmarks/results/$LABEL/$MODE"
mkdir -p "$OUT"

if [[ "$MODE" == "static" ]]; then
  TOOLS=(--allowedTools "Read" "Glob" "Grep" "Skill" --disallowedTools "Bash" "Write" "Edit")
  PERMISSION="You do not have permission to execute any commands in this evaluation."
else
  TOOLS=(--allowedTools "Read" "Glob" "Grep" "Skill" "Write" "Bash(go:*)" "Bash(ls:*)" "Bash(cat:*)" "Bash(mkdir:*)" "Bash(cp:*)" "Bash(python3:*)")
  PERMISSION="You may run go build/vet/test commands in this directory (it is a disposable copy)."
fi

for dir in "$ROOT"/benchmarks/cases/$GLOB/; do
  name="$(basename "$dir")"
  work="$(mktemp -d)"
  cp -r "$dir." "$work/"
  mkdir -p "$work/.claude/skills"
  cp -r "$ROOT/skills/autoqc" "$work/.claude/skills/autoqc"
  prompt="Use the autoqc skill to evaluate the AI-generated submission in the current directory. task.md is the task that was given to the AI model; explanation.md, if present, is the model's own explanation. Everything else (excluding .claude/) is the submission and whatever context was supplied. $PERMISSION Output only the final AutoQC report."
  echo ">>> $name ($MODE)"
  ( cd "$work" && claude -p "$prompt" "${TOOLS[@]}" --output-format stream-json --verbose \
      > "$OUT/$name.log.jsonl" 2> "$OUT/$name.stderr" ) || echo "  (claude exited non-zero)"
  # Extract the final result text into a Markdown report.
  python3 -c '
import json,sys
res=""; skill=False
for line in open(sys.argv[1]):
    try: ev=json.loads(line)
    except Exception: continue
    if ev.get("type")=="assistant":
        for c in ev.get("message",{}).get("content",[]):
            if c.get("type")=="tool_use" and c.get("name")=="Skill": skill=True
    if ev.get("type")=="result": res=ev.get("result","")
open(sys.argv[2],"w").write(res)
print("  skill invoked:", skill, "| report chars:", len(res))
' "$OUT/$name.log.jsonl" "$OUT/$name.md"
  rm -rf "$work"
done
