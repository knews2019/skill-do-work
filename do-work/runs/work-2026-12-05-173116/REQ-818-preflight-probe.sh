#!/usr/bin/env bash
# REQ-818 pre-flight: the existing zero-probe strict-lane test this REQ speeds up.
set -euo pipefail
repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root/skills/do-work-board/tools/queue-kanban"
output=$(go test -count=1 -run '^TestLegacyStrictEntryPointsRejectZeroProbes$' -v . 2>&1)
printf '%s\n' "$output"
grep -q -- '--- PASS: TestLegacyStrictEntryPointsRejectZeroProbes/JavaScript ' <<<"$output"
grep -q -- '--- PASS: TestLegacyStrictEntryPointsRejectZeroProbes/browser ' <<<"$output"
grep -q -- '--- PASS: TestLegacyStrictEntryPointsRejectZeroProbes ' <<<"$output"
