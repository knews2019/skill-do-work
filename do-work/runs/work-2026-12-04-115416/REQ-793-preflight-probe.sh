#!/usr/bin/env bash
# REQ-793 pre-flight baseline: the existing tests of every function the REQ changes
# (the shared move-link planner and its request-state, publication and finalization callers).
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

existing_tests=(
  TestURClosureRewritesLinksToMovedRecordsInTheSameCommit
  TestURClosureRefusesWhenALinkingDocumentIsDirty
  TestClarifyAnswerClosingURRewritesLinksToMovedRecords
  TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty
  TestDeferGateRewritesLinksToTheRequeuedParent
  TestFinalizationCommitCarriesClosureLinkRewrites
  TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths
  TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths
)
selection="$(IFS='|'; printf '%s' "${existing_tests[*]}")"
if ! output="$(go test -count=1 -v -run "^($selection)$" \
  ./internal/requeststate/ ./internal/publication/ ./internal/finalization/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${existing_tests[@]}"; do
  if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done
printf 'REQ-793 preflight PASS (%s named tests)\n' "${#existing_tests[@]}"
