#!/usr/bin/env bash
# REQ-786 GREEN probe: the two new tests that pin a second retire --commit run.
# At main HEAD before the builder's commits it fails: neither test exists yet.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

new_tests=(
  TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes
  TestRetireSecondCommitRollbackKeepsExistingRetiredList
)
selection="$(IFS='|'; printf '%s' "${new_tests[*]}")"
if ! output="$(go test -count=1 -v -run "^($selection)$" ./internal/cleanup/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${new_tests[@]}"; do
  if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done
printf 'REQ-786 probe PASS (%s named tests)\n' "${#new_tests[@]}"
