#!/usr/bin/env bash
# REQ-798 GREEN probe: the report-only "fix none" default is stated exactly once,
# in review-work.md Step 10, on one line that also names the "remove the rule"
# option and its third-caller condition. Checks whichever tree it runs in.
set -euo pipefail
top=$(git rev-parse --show-toplevel)
cd "$top"
matches=$(grep -rn -i 'fix none' skills || true)
count=$(grep -c . <<<"$matches" || true)
if [ "$count" != "1" ]; then
  printf 'FAIL: expected exactly one "fix none" line under skills/, found %s\n%s\n' "$count" "$matches" >&2
  exit 1
fi
if ! grep -q '^skills/do-work/actions/review-work.md:' <<<"$matches"; then
  printf 'FAIL: the "fix none" line is not in review-work.md\n%s\n' "$matches" >&2
  exit 1
fi
if ! grep -q -i 'remove the rule' <<<"$matches"; then
  printf 'FAIL: the line does not offer "remove the rule"\n' >&2
  exit 1
fi
if ! grep -q -i 'third caller' <<<"$matches"; then
  printf 'FAIL: the line does not name the third-caller condition\n' >&2
  exit 1
fi
if ! grep -q -i 'report-only' <<<"$matches"; then
  printf 'FAIL: the line does not name report-only findings\n' >&2
  exit 1
fi
step10=$(grep -n '^### Step 10:' skills/do-work/actions/review-work.md | cut -d: -f1)
step11=$(grep -n '^### Step 1[1-9]\|^## ' skills/do-work/actions/review-work.md | cut -d: -f1 | awk -v s="$step10" '$1 > s {print; exit}')
line=$(cut -d: -f2 <<<"$matches")
if [ "$line" -le "$step10" ] || { [ -n "$step11" ] && [ "$line" -ge "$step11" ]; }; then
  printf 'FAIL: the line (%s) is not inside Step 10 (starts %s)\n' "$line" "$step10" >&2
  exit 1
fi
echo "PASS REQ-798 fix-none default stated once in review-work.md Step 10 (line $line)"
