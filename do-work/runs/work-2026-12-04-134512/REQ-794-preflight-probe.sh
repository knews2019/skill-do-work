#!/usr/bin/env bash
# REQ-794 pre-build baseline: the existing tests of every function this REQ changes
# (the move-link planner and its refusal sentence, the lessons-index token refresh, and
# its lifecycle, publication, finalization and retire callers), run at main HEAD.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

existing_tests=(
  TestRewriteTargetsRepointsRelativeAndBlobLinks
  TestURClosureRewritesLinksToMovedRecordsInTheSameCommit
  TestURClosureRefusesWhenALinkingDocumentIsDirty
  TestClarifyAnswerClosingURRewritesLinksToMovedRecords
  TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty
  TestDeferGateLinkRefusalNamesTheDeferGateRetry
  TestDeferGateRewritesLinksToTheRequeuedParent
  TestFinalizationCommitCarriesClosureLinkRewrites
  TestReleaseGuardIgnoresClosureLinkRewrites
  TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths
  TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths
  TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks
  TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite
)
selection="$(IFS='|'; printf '%s' "${existing_tests[*]}")"
if ! output="$(go test -count=1 -v -run "^($selection)$" \
  ./internal/markdownlinks/ ./internal/requeststate/ ./internal/publication/ ./internal/finalization/ ./internal/cleanup/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${existing_tests[@]}"; do
  if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done
printf 'REQ-794 preflight PASS (%s named tests)\n' "${#existing_tests[@]}"
