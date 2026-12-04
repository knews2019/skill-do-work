#!/usr/bin/env bash
# REQ-801 pre-build baseline: the existing finalize --auto-manifest tests, the
# CLI path the integrator guide switches to. All must pass at main HEAD.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestFinalizeAutoManifestEmitsAManifestFinalizeAccepts|TestFinalizeAutoManifestRefusesAStagedPathBeforeAnyJournal|TestFinalizeAutoManifestRefusesWithoutAMessageFile|TestFinalizeAutoManifestRefusesAStaleReleaseVersionBeforeWriting|TestFinalizeAutoManifestEmitsEarlierMergeHashes|TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/finalization/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-801 pre-flight baseline: 6 tests passed"
