#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root"

test ! -e _dev/coordinated-runs
test ! -e skills/do-work/actions/fan-out-reference.md
test -f skills/do-work/actions/session-handoff.md

reference=skills/do-work/actions/worktree-isolation-reference.md
for heading in 'Worktree Dispatch Mode (Step 1)' 'Sole integrator' \
  'When to merge, and the range every evidence step reads' \
  'Post-merge verification, before finalization' 'Cleanup — crash path' \
  'Run directory, briefs and hand-backs' 'Mid-Run Messages (any step)'; do
  rg -q -F "$heading" "$reference"
done

bash _dev/tests/shipped-package-reference-contract.sh
python3 _dev/tests/instruction-reading-volume.py
