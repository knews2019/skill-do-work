#!/usr/bin/env bash
# REQ-785 GREEN probe: the new tests that pin "a lifecycle move rewrites links to the moved file
# in the same commit, or refuses", plus one structural check that only one rewriter exists.
# Expected to FAIL at the base commit: the tests and internal/markdownlinks do not exist yet.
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

run_named_tests ./internal/markdownlinks/ \
  TestRewriteTargetsRepointsRelativeAndBlobLinks \
  TestBlobPrefixFromOriginRemote
run_named_tests ./internal/cleanup/ \
  TestDocumentationLinkRewriteRepointsBlobURL
run_named_tests ./internal/requeststate/ \
  TestURClosureRewritesLinksToMovedRecordsInTheSameCommit \
  TestURClosureRefusesWhenALinkingDocumentIsDirty
run_named_tests ./internal/finalization/ \
  TestFinalizationCommitCarriesClosureLinkRewrites \
  TestReleaseGuardIgnoresClosureLinkRewrites

# One rewriter (REQ constraint): the private copy in internal/cleanup must be gone.
if grep -rq 'func rewriteMarkdownTargets' internal/cleanup/; then
  printf 'internal/cleanup still defines its own rewriteMarkdownTargets\n' >&2
  exit 1
fi
printf 'REQ-785 probe PASS (7 named tests, one rewriter)\n'
