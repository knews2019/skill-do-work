#!/usr/bin/env bash
# REQ-817 pre-build baseline: the existing cleanup tests that exercise the Pass 5
# candidate set (cleanupCandidates) through ApplyWorktreeRepairs. They must pass at main HEAD.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestPass5ComparesWithTheBranchCheckedOutInTheMainTree|TestCleanupIncludesUnprefixedWorktreesAndContentMergedT3Branches|TestMergedCleanBuilderWorktreeIsAutomaticButUnmergedNeedsExactConsent|TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/cleanup/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-817 pre-flight baseline: 4 tests passed"
