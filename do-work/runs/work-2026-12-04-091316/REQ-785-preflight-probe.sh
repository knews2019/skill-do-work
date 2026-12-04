#!/usr/bin/env bash
# REQ-785 pre-build baseline: the existing tests of the code this REQ changes — cleanup's link
# rewriter and retire's link repoint, the lifecycle UR-closure move and its planned postimages,
# and the release guard's primary-commit path collection.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

run_named_tests() {
  local package_path="$1"
  shift
  local selection output test_name
  selection="$(IFS='|'; printf '%s' "$*")"
  if ! output="$(go test -count=1 -v -run "^($selection)$" "$package_path" 2>&1)"; then
    printf '%s\n' "$output" >&2
    exit 1
  fi
  for test_name in "$@"; do
    if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
      printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
      exit 1
    fi
  done
}

run_named_tests ./internal/cleanup/ \
  TestDocumentationLinkRewritePreservesAnchorAndBareMention \
  TestDocumentationRewritesComposeTwoMovesOnce \
  TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks
run_named_tests ./internal/requeststate/ \
  TestLifecycleApplySynchronizesClaimUnblockCompleteFailAndCancel \
  TestLifecycleStalePreimageRollsBackAndDirtyTargetRefuses \
  TestPlannedPostimagesNamesExactlyTheDeclaredTargets \
  TestPlannedPostimagesPreservesRealFileModes
run_named_tests ./internal/finalization/ \
  TestReleaseRefusedWhenTheImplementationShipsNothing \
  TestReleaseGuardUsesCommitPathsUnderPrimaryCommitProvenance
printf 'REQ-785 preflight PASS (9 named tests)\n'
