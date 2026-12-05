#!/usr/bin/env bash
# REQ-818 GREEN probe: every browser probe looks up its browser first, and the
# zero-probe strict-lane check still rejects a lane where nothing ran.
set -euo pipefail
repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root/skills/do-work-board/tools/queue-kanban"
output=$(go test -count=1 -run '^(TestBrowserProbesLookUpTheBrowserFirst|TestLegacyStrictEntryPointsRejectZeroProbes)$' -v . 2>&1)
printf '%s\n' "$output"
grep -q -- '--- PASS: TestBrowserProbesLookUpTheBrowserFirst ' <<<"$output"
grep -q -- '--- PASS: TestLegacyStrictEntryPointsRejectZeroProbes/JavaScript ' <<<"$output"
grep -q -- '--- PASS: TestLegacyStrictEntryPointsRejectZeroProbes/browser ' <<<"$output"
grep -q -- '--- PASS: TestLegacyStrictEntryPointsRejectZeroProbes ' <<<"$output"
