#!/usr/bin/env bash
# The focused-test runner passes these bytes to sh -c on Unix.
exec bash -s <<'BASH'
set -euo pipefail

repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root/skills/do-work/tools/do-work-cli"

test_names=(
  # REQ-772: flag rule, unrunnable filter, survey hidden edit
  TestCleanupAsksConsentForEveryPresentOrDeletedAssumeUnchangedFile
  TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty
  TestHandoffSurveyReportsHiddenEditInLinkedWorktree
  # REQ-772 review fixes: one main-tree branch helper (F1, F2, F5); the survey's flag evidence (F3)
  TestPass5ComparesWithTheBranchCheckedOutInTheMainTree
  # REQ-769 tests that still apply (the hidden-edit test keeps its sparse control)
  TestCleanupKeepsCheckoutWithHiddenTrackedEdit
  TestCleanupReadsRequestStateFromInvokingCheckout
  TestCleanupPassesOfflineLockedWorktree
  # Neighbours of the flat group check, the single list parse, the inlined recovery and Pass 5's base
  TestOperationGroupPrerequisitesFailClosed
  TestURClosureWaitsForRequiredMemberArchival
  TestURClosureAppliesAfterAllRequiredMemberArchival
  TestDetachedAttributedWorktreeIsStillEnumerated
  TestBlankedRestorationRequiresExactConsentAndUsesGitHistory
  TestMergedCleanBuilderWorktreeIsAutomaticButUnmergedNeedsExactConsent
  TestCleanupIncludesUnprefixedWorktreesAndContentMergedT3Branches
  TestPass5RemovesMergedWorktreeWhoseOnlyDirtIsAnOwnedLink
  TestWorktreeLifecycleNewMergeCleanupLeavesNothingBehind
  TestWorktreeCleanupRefusesDirtyWorktreeBeforeAnySideEffect
  TestWorktreeStatusAndCleanupSurviveMissingWorktreeFolder
  TestHandoffSurveyNamesIntegrationAndDirtyCheckout
)
test_pattern=$(IFS='|'; printf '^(%s)$' "${test_names[*]}")
test_output=$(go test -count=1 -timeout 25s -v -run "$test_pattern" ./internal/cleanup/ ./internal/corehelpers/ 2>&1) || {
  test_status=$?
  printf '%s\n' "$test_output" >&2
  exit "$test_status"
}
for test_name in "${test_names[@]}"; do
  if ! grep -Eq "^--- PASS: ${test_name} \(" <<<"$test_output"; then
    printf '%s\n' "$test_output" >&2
    printf 'Missing PASS for %s\n' "$test_name" >&2
    exit 1
  fi
done
printf '%s\n' "$test_output"
printf 'REQ-772 probe PASS (%s named tests)\n' "${#test_names[@]}"
BASH
