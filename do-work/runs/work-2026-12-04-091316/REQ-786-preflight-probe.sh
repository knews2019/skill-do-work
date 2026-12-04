#!/usr/bin/env bash
# REQ-786 pre-build baseline: the existing retire tests around the code the new tests cover
# (planChanges, writeRetiredList, verifyRetiredList and the delete-failure rollback).
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

existing_tests=(
  TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks
  TestRetireCommitRollsBackWhenAnyDeleteFails
  TestRetireCommitRefusesWhenPlanChangesBeforeMutation
  TestRetireHoldsURForEveryUnsafeCondition
  TestShowPrintsRetiredRequestByteForByteFromGit
)
selection="$(IFS='|'; printf '%s' "${existing_tests[*]}")"
if ! output="$(go test -count=1 -v -run "^($selection)$" ./internal/cleanup/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${existing_tests[@]}"; do
  if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done
printf 'REQ-786 preflight PASS (%s named tests)\n' "${#existing_tests[@]}"
