#!/usr/bin/env bash
# REQ-792 pre-build baseline: the existing tests of every function this REQ changes
# (the lessons-index token refresh, its lifecycle and publication callers, and retire).
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

existing_tests=(
  TestRewriteTargetsRepointsRelativeAndBlobLinks
  TestURClosureRewritesLinksToMovedRecordsInTheSameCommit
  TestURClosureRefusesWhenALinkingDocumentIsDirty
  TestClarifyAnswerClosingURRewritesLinksToMovedRecords
  TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty
  TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason
  TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks
  TestRetireCommitRollsBackWhenAnyDeleteFails
  TestRetireCommitRefusesWhenPlanChangesBeforeMutation
)
selection="$(IFS='|'; printf '%s' "${existing_tests[*]}")"
if ! output="$(go test -count=1 -v -run "^($selection)$" \
  ./internal/markdownlinks/ ./internal/requeststate/ ./internal/publication/ ./internal/cleanup/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${existing_tests[@]}"; do
  if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done
printf 'REQ-792 preflight PASS (%s named tests)\n' "${#existing_tests[@]}"
