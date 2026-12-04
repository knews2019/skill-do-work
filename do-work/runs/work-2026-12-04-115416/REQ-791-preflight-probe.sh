#!/usr/bin/env bash
# REQ-791 pre-build baseline: the existing tests of the stale-run listing and
# the cleanup apply paths this REQ changes. All must pass at main HEAD.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestCleanupReportsStaleRunsWithoutDeleting|TestCleanupSweepsStaleRunsOnlyWithExplicitConsent|TestCleanupRevalidatesStaleRunsBeforeDeletion|TestCleanupKeepsPass4OutputWithoutStaleRuns|TestConsumedUntrackedRunIsDeletedWithTruthfulNonRollbackEvidence|TestConsumedUntrackedRunCommitRefusesScratchOnlyAndMixedDeletion|TestDirtyGroupIsRefusedWithoutBlockingIndependentSafeGroup'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/cleanup/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-791 pre-flight baseline: 7 tests passed"
