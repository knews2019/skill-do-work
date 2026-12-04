#!/usr/bin/env bash
# REQ-788 pre-build baseline: the existing tests of every function this REQ changes
# (the request-state link-rewrite planner, the publication plan finalizer, and the
# answer and defer-gate planners whose plans pass through it). Run from any tree.
set -euo pipefail
root=$(git rev-parse --show-toplevel)
cd "$root/skills/do-work/tools/do-work-cli"
go test -count=1 -run '^(TestURClosureRewritesLinksToMovedRecordsInTheSameCommit|TestURClosureRefusesWhenALinkingDocumentIsDirty|TestBatchedExistingUntrackedAndDirtyTrackedPaths)$' ./internal/requeststate/
go test -count=1 -run '^(TestRewriteTargetsRepointsRelativeAndBlobLinks)$' ./internal/markdownlinks/
go test -count=1 -run '^(TestRemediationF3TerminalFollowUpUsesExistingArchivedUR|TestBuildAnswerPlanTerminalClosureInventoriesAssets|TestDeferGateCreatePublishesOneAtomicDependencyLifecycle|TestDeferGateClassifiesTrackedDirtyTrackedCleanAndUntrackedPreimagesIndependently|TestRemediationF9ApplyPlanDryRunAndCommitExposeSameExactTargets|TestRemediationF9ReplaceAndMoveRollbackRestoreBytesAndModes)$' ./internal/publication/
go test -count=1 -run '^(TestFinalizationCommitCarriesClosureLinkRewrites)$' ./internal/finalization/
