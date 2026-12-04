#!/usr/bin/env bash
# REQ-784 GREEN probe: the new tests that pin "the release guard judges every listed
# merge of a REQ". Expected to fail at base (the tests do not exist there yet).
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

new_tests=(
  TestReleaseGuardCountsEveryListedMergeOfTheRequest
  TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine
  TestFinalizeAutoManifestEmitsEarlierMergeHashes
)
selection="^($(IFS='|'; printf '%s' "${new_tests[*]}"))\$"

if ! output="$(go test -count=1 -v -run "$selection" ./internal/finalization/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${new_tests[@]}"; do
  if ! grep -Eq "^--- PASS: $test_name \\(" <<<"$output"; then
    printf 'Missing PASS for %s (a skip is not a pass)\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done
printf 'REQ-784 probe PASS (%s new tests)\n' "${#new_tests[@]}"
