#!/usr/bin/env bash
# REQ-769 GREEN probe: the three cleanup Pass 5 regression tests (hidden tracked edits,
# request state from the invoking checkout, offline locked worktree). Each must report PASS;
# a SKIP or a missing test is a failure. Checks whichever tree it runs in.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestCleanupKeepsCheckoutWithHiddenTrackedEdit|TestCleanupReadsRequestStateFromInvokingCheckout|TestCleanupPassesOfflineLockedWorktree'
status=0
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/cleanup/ 2>&1) || status=$?
printf '%s\n' "$output"
if [ "$status" -ne 0 ]; then
  printf 'FAIL: go test exited %s\n' "$status" >&2
  exit 1
fi
for test_name in TestCleanupKeepsCheckoutWithHiddenTrackedEdit TestCleanupReadsRequestStateFromInvokingCheckout TestCleanupPassesOfflineLockedWorktree; do
  if ! grep -q -- "^--- PASS: ${test_name} " <<<"$output"; then
    printf 'FAIL: %s did not report PASS\n' "$test_name" >&2
    exit 1
  fi
  if grep -q -- "^--- SKIP: ${test_name}" <<<"$output"; then
    printf 'FAIL: %s was skipped\n' "$test_name" >&2
    exit 1
  fi
done
printf 'REQ-769 probe: all three regression tests passed\n'
