#!/usr/bin/env bash
# REQ-769 pre-build baseline: the existing tests of the cleanup functions this REQ changes
# (safeCheckout, worktreeDirtyPaths, gitDir, cleanupCandidates, ApplyWorktreeRepairs).
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
go test -count=1 -run '^(TestMergedCleanBuilderWorktreeIsAutomaticButUnmergedNeedsExactConsent|TestCleanupRetainsActiveOrAmbiguousBuilderRequests|TestDetachedAttributedWorktreeIsStillEnumerated|TestWorktreeEnumerationHandlesNULNewlineDetachedAndAbsentConsent|TestCleanupIncludesUnprefixedWorktreesAndContentMergedT3Branches|TestBranchDeletionRefusesChangedTips|TestWorktreeCleanupRefusesDirtyWorktreeBeforeAnySideEffect|TestWorktreeStatusAndCleanupSurviveMissingWorktreeFolder|TestPass5RemovesMergedWorktreeWhoseOnlyDirtIsAnOwnedLink)$' ./internal/cleanup/
