#!/usr/bin/env bash
# gate.sh <run-id> <revision> <log>: run the repository gate at a revision in the run's detached drain-head checkout.
set -uo pipefail
[ $# -eq 3 ] || { echo "usage: gate.sh <run-id> <revision> <log>" >&2; exit 2; }
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
head="$root/.git/work-run-$1/drain-head"
git -C "$head" checkout -q --detach "$2" || exit 97
cd "$head" || exit 98
start=$(date +%s)
bash _dev/tests/maintainer-verify.sh > "$3" 2>&1
status=$?
echo "GATE-EXIT=$status WALL=$(( $(date +%s) - start ))s REV=$(git rev-parse HEAD)" >> "$3"
exit $status
