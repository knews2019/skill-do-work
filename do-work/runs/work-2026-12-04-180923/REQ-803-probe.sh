#!/usr/bin/env bash
# REQ-803 GREEN probe: the review remedy "delete a restatement to a pointer,
# never reword" is stated once, in review-work.md Step 6 item 3, and the two
# callers point to Step 6 instead of restating it. Grep-only, runs on any tree.
set -euo pipefail
top=$(git rev-parse --show-toplevel)
cd "$top"
fail() { printf 'FAIL: %s\n' "$1"; exit 1; }

hits=$(git grep -n -i 'never reword' -- skills ':!*CHANGELOG.md' || true)
count=$(printf '%s' "$hits" | grep -c . || true)
[ "$count" = "1" ] || fail "'never reword' must appear exactly once under skills (outside CHANGELOG.md); found $count: $hits"
grep -q '^skills/do-work/actions/review-work.md:' <<<"$hits" || fail "'never reword' is not in review-work.md: $hits"

item3=$(grep -n '^3\. \*\*Every stale restatement is a finding' skills/do-work/actions/review-work.md || true)
[ -n "$item3" ] || fail "review-work.md Step 6 item 3 not found"
grep -q 'never reword' <<<"$item3" || fail "item 3 does not carry the remedy"
grep -q 'pointer' <<<"$item3" || fail "item 3 does not name the pointer"
grep -q 'widening the home' <<<"$item3" || fail "item 3 lacks the widen-the-home case"

caller=$(grep -n '^\*\*Restatement sweep (MUST)\.\*\*' skills/do-work/actions/work-review-reference.md || true)
[ -n "$caller" ] || fail "work-review-reference.md Restatement sweep (MUST) line not found"
grep -q 'review-work.md` Step 6' <<<"$caller" || fail "work-review-reference.md line does not point to Step 6"
if grep -q 'contract token' <<<"$caller"; then fail "work-review-reference.md still restates the trigger examples"; fi

fanout=$(awk '/^## Restatement sweep and wave-end set-aside/{f=1;next} f&&NF{print;exit}' skills/do-work/actions/fan-out-reference.md)
[ -n "$fanout" ] || fail "fan-out-reference.md section not found"
if grep -q 'Restatement sweep (MUST)' <<<"$fanout"; then fail "fan-out-reference.md still restates the sweep trigger"; fi
grep -q 'review-work.md` Step 6' <<<"$fanout" || fail "fan-out-reference.md does not point to Step 6"

echo "PASS: REQ-803 remedy stated once; callers point to Step 6"
