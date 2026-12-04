#!/usr/bin/env bash
# REQ-791 GREEN probe: the new stale-run tests (mixed run swept whole, a
# late hand-back change refused intact, one listing/sweep predicate). Each
# named test must print a PASS line; a skip is not a pass. Expected to fail at
# base, where these tests do not exist yet.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestCleanupSweepsMixedTrackedAndUntrackedStaleRun|TestCleanupMixedStaleRunRefusesLateUntrackedChange|TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/cleanup/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
if grep -q -- "--- SKIP:" <<<"$output"; then
  printf '%s\n' "$output"
  echo "a REQ-791 test skipped; a skip is not a pass" >&2
  exit 1
fi
echo "REQ-791 GREEN probe: 3 tests passed"
