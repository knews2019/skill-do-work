#!/usr/bin/env bash
# REQ-796 pre-build baseline: the existing board tests of the claim probe and
# the verify wiring this REQ changes. All must pass at main HEAD.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work-board/tools/queue-kanban"
test_names='TestVerifyFlagsStaleAndMalformedClaims|TestCollectVerifyFindingsSeesAClaimGoStaleWithoutAnyFileChanging|TestGeneratedBoardDataCarriesVerifyFindingsWithoutTheOnesTheBoardAlreadyShows|TestVerifyPassesOnACleanTree'
output=$(go test -count=1 -v -run "^(${test_names})\$" . 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-796 pre-flight baseline: 4 tests passed"
