#!/usr/bin/env bash
# GREEN probe for REQ-799: one shared coordinator folder at _dev/coordinated-runs/ with the
# three guides, the dispatch prompts and nine helpers; no run name in any of them; gate.sh and
# heavy.sh take the run id as their first argument; nothing under skills/ cites the folder;
# smaller than one run's copy (380 lines). Fails at base by design (the folder does not exist).
# Read-only, under 2 s, checks whichever tree it runs in.
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
folder="$root/_dev/coordinated-runs"
failed=0
passes=0
pass() { printf 'PASS: %s\n' "$1"; passes=$((passes + 1)); }
fail() { printf 'FAIL: %s\n' "$1"; failed=1; }

files="PREDISPATCH-GUIDE.md INTEGRATOR-GUIDE.md PLAN-AND-BUILD-GUIDE.md DISPATCH-PROMPTS.md"
helpers="add-lesson.py dw.sh gate.sh heavy.sh insert-section.py make-manifests.py pau.py prep-payloads.py set-estimate.py"
for name in $files; do
  if [ -f "$folder/$name" ]; then pass "$name exists"; else fail "$name missing"; fi
done
for name in $helpers; do
  if [ -f "$folder/helpers/$name" ]; then pass "helpers/$name exists"; else fail "helpers/$name missing"; fi
done
if [ "$failed" -ne 0 ]; then
  printf 'REQ-799 probe FAIL\n'
  exit 1
fi

# No run name, absolute home path or session scratch id in any shared file.
leaks="$(grep -rlE 'work-20[0-9][0-9]-|/Users/|scratchpad/[0-9a-f]{8}' "$folder" || true)"
if [ -z "$leaks" ]; then pass "no run name or machine path in the folder"; else fail "per-run values in: $leaks"; fi

# Shell helpers parse; Python helpers compile without writing __pycache__.
for name in dw.sh gate.sh heavy.sh; do
  if bash -n "$folder/helpers/$name"; then pass "bash -n helpers/$name"; else fail "bash -n helpers/$name"; fi
done
for name in add-lesson.py insert-section.py make-manifests.py pau.py prep-payloads.py set-estimate.py; do
  if python3 -c 'import sys; compile(open(sys.argv[1]).read(), sys.argv[1], "exec")' "$folder/helpers/$name"; then
    pass "compile helpers/$name"
  else
    fail "compile helpers/$name"
  fi
done

# gate.sh and heavy.sh take the run id first: a call without it stops with usage (exit 2).
for name in gate.sh heavy.sh; do
  status=0
  usage="$(bash "$folder/helpers/$name" 2>&1)" || status=$?
  if [ "$status" -eq 2 ] && grep -qF -- "usage: $name <run-id> <revision> <log>" <<<"$usage"; then
    pass "helpers/$name takes <run-id> first"
  else
    fail "helpers/$name usage (exit $status): $usage"
  fi
done

# The integrator guide sends every per-run value to the brief.
integrator="$(<"$folder/INTEGRATOR-GUIDE.md")"
if grep -qF -- "Every per-run value comes from your brief" <<<"$integrator"; then
  pass "INTEGRATOR-GUIDE names the brief as the source of per-run values"
else
  fail "INTEGRATOR-GUIDE does not name the brief as the source of per-run values"
fi

# Nothing shipped points at the maintainer-only folder.
cites="$(grep -rlF 'coordinated-runs' "$root/skills" || true)"
if [ -z "$cites" ]; then pass "nothing under skills/ cites the folder"; else fail "skills/ cites the folder: $cites"; fi

# Net smaller than one run's copy (guides plus helpers: 380 lines).
line_count="$(cat "$folder"/*.md "$folder"/helpers/* | wc -l | tr -d ' ')"
if [ "$line_count" -lt 380 ]; then pass "folder has $line_count lines, fewer than 380"; else fail "folder has $line_count lines, want fewer than 380"; fi

if [ "$failed" -ne 0 ]; then
  printf 'REQ-799 probe FAIL\n'
  exit 1
fi
printf 'REQ-799 probe PASS (%s required PASS checks)\n' "$passes"
