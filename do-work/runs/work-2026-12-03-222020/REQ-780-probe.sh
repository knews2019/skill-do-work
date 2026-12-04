#!/usr/bin/env bash
# GREEN probe for REQ-780: cleanup and the router name `retire` for deleting old requests.
# Fails at base (cleanup.md has no retire pointer; SKILL.md has no delete trigger word).
# About 25 s: greps, then three contract scripts (SKILL.md is reading-volume budgeted).
set -euo pipefail
root=$(git rev-parse --show-toplevel)
cleanup="$root/skills/do-work/actions/cleanup.md"
skill="$root/skills/do-work/SKILL.md"

# Hunk 1: the "User wants to *delete*" bullet keeps REQ-781's exception and names retire.
bullet=$(grep -F -- '- User wants to *delete* or discard work' "$cleanup")
for needle in '--sweep-stale-runs' 'actions/retire.md'; do
  if ! grep -qF -- "$needle" <<<"$bullet"; then
    echo "FAIL: cleanup.md delete bullet lacks: $needle" >&2
    exit 1
  fi
done

# Hunk 2: the "What This Action Does NOT Do" first bullet keeps its claim and points to retire.
nodo=$(grep -F -- '- Delete work items' "$cleanup")
for needle in '--sweep-stale-runs' 'actions/retire.md'; do
  if ! grep -qF -- "$needle" <<<"$nodo"; then
    echo "FAIL: cleanup.md Does-NOT-Do bullet lacks: $needle" >&2
    exit 1
  fi
done

# Hunk 3: one retire routing row, carrying the delete trigger words; no second row.
rows=$(grep -F -- '`./actions/retire.md`' "$skill")
row_count=$(grep -c . <<<"$rows")
if [ "$row_count" -ne 1 ]; then
  echo "FAIL: expected exactly one SKILL.md row for ./actions/retire.md, found $row_count" >&2
  exit 1
fi
for needle in '`retire old requests`' '`delete old requests`' '`remove old requests`' '`show a retired REQ`'; do
  if ! grep -qF -- "$needle" <<<"$rows"; then
    echo "FAIL: SKILL.md retire row lacks: $needle" >&2
    exit 1
  fi
done

# The cited action resolves from the edited file's package.
if [ ! -f "$root/skills/do-work/actions/retire.md" ]; then
  echo "FAIL: skills/do-work/actions/retire.md does not exist" >&2
  exit 1
fi

# SKILL.md is budgeted by the reading-volume audit; both contract scripts stay green.
(cd "$root" && python3 _dev/tests/instruction-reading-volume.py >/dev/null)
(cd "$root" && bash _dev/tests/shipped-package-reference-contract.sh >/dev/null)
(cd "$root" && bash _dev/tests/contract-regressions.sh >/dev/null)
echo "PASS: REQ-780 retire routing present and contracts green"
