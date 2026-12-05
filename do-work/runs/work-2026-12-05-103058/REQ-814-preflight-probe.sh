#!/usr/bin/env bash
# REQ-814 pre-build baseline: the existing capture-plan collision and bootstrap tests
# of BuildCapturePlan, the function REQ-814 changes. They must pass at main HEAD.
# The board next-req collision test is left out: it builds the board with go run.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestCaptureLegacyReservationAliasBlocksCanonicalCreate|TestRemediationF9CaptureRefusesCollisionAtEveryCreatePosition|TestBuildCapturePlanBootstrapsAbsentDoWorkAndPinsRawInput|TestRemediationMinorCaptureMutationOrderIsMarkerURAssetsREQFold'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/publication/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-814 pre-flight baseline: 4 tests passed"
