#!/usr/bin/env bash
# gate.sh <run-id> <revision> <log>: run the repository gate at a revision in the run's detached drain-head checkout.
set -uo pipefail
[ $# -eq 3 ] || { echo "usage: gate.sh <run-id> <revision> <log>" >&2; exit 2; }
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
head="$root/.git/work-run-$1/drain-head"
git -C "$head" checkout -q --detach "$2" || exit 97
cd "$head" || exit 98
start=$(date +%s)
gate_argv=(bash _dev/tests/maintainer-verify.sh)
"${gate_argv[@]}" > "$3" 2>&1
status=$?
echo "GATE-EXIT=$status WALL=$(( $(date +%s) - start ))s REV=$(git rev-parse HEAD)" >> "$3"
[ "$status" -eq 0 ] || exit "$status"
bash skills/do-work/tools/do-work-cli.sh --repo-root "$head" --format json record-green-gate --gate-exit-status 0 -- "${gate_argv[@]}"
