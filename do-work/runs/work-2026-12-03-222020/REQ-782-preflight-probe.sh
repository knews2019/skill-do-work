#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

go test -count=1 -v -run '^(TestClaimPreservesExplicitDependencyBypassButGatesURExpansion|TestLifecycleApplySynchronizesClaimUnblockCompleteFailAndCancel)$' ./internal/requeststate/
go test -count=1 -v -run '^TestExplicitREQOverridesDependencyAssignmentAndNegligibleFilters$' ./internal/nextselection/
go test -count=1 -v -run '^TestFreshExplicitDeferredParentWaitsForItsRepair$' ./internal/lifecycleadvance/
go test -count=1 -v -run '^(TestCleanupKeepsCheckoutWithHiddenTrackedEdit|TestPass5RemovesMergedWorktreeWhoseOnlyDirtIsAnOwnedLink|TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty)$' ./internal/cleanup/

cd "$repo_root/skills/do-work-board/tools/queue-kanban"
go test -count=1 -v -run '^(TestVerifyDoesNotAdvertiseADirtyMergedWorktreeAsFixable|TestVerifyStillAdvertisesCleanFinishedMergedResidueAsFixable|TestVerifyDoesNotAdvertiseAMergedWorktreeWithAnUnreadableStatusAsFixable)$' .
