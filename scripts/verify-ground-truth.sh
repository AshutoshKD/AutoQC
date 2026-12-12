#!/usr/bin/env bash
# Copies each benchmark case to a temp dir, adds its oracle test, and runs it.
# Flawed cases are EXPECTED to fail the oracle ("BUG CONFIRMED"); correct cases are expected to pass.
set -u
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
for oracle in "$ROOT"/benchmarks/oracle/*_test.go; do
  name="$(basename "$oracle" _test.go)"
  tmp="$(mktemp -d)"
  cp -r "$ROOT/benchmarks/cases/$name/." "$tmp/"
  cp "$oracle" "$tmp/zz_oracle_test.go"
  echo "=== $name"
  (cd "$tmp" && go test -race -count=1 -run Oracle ./... 2>&1 | grep -E 'BUG CONFIRMED|^(ok|FAIL|---)|panic:|leak' | head -8)
  rm -rf "$tmp"
done
