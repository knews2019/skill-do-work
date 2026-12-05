#!/usr/bin/env bash
# GREEN probe for REQ-807: the Testing API counts its limits in characters.
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
cd "$root/skills/do-work-board/tools/queue-kanban"
output="$(go test -count=1 -v -run 'TestTestingApiCountsLimitsInCharacters|TestTestingApiValidation' . 2>&1)"
for name in TestTestingApiCountsLimitsInCharacters TestTestingApiValidation; do
  grep -q -- "--- PASS: $name " <<<"$output" || { echo "missing PASS: $name"; echo "$output"; exit 1; }
done
echo "probe ok"
