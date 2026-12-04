#!/usr/bin/env bash
# REQ-789 pre-build baseline: the existing tests of every function this REQ changes
# (the finalization planner core, the finalize and bound-finalize handlers, both
# auto-manifest dry runs, apply's lifecycle plan) and of the request-state dirt rule it
# feeds. Run from any tree.
set -euo pipefail
root=$(git rev-parse --show-toplevel)
cd "$root/skills/do-work/tools/do-work-cli"
go test -count=1 -run '^(TestURClosureRewritesLinksToMovedRecordsInTheSameCommit|TestURClosureRefusesWhenALinkingDocumentIsDirty)$' ./internal/requeststate/
go test -count=1 -run '^(TestFinalizationCommitCarriesClosureLinkRewrites|TestReleaseGuardIgnoresClosureLinkRewrites|TestFinalizeAcceptsWorkingRequestDirtWrittenByThePipeline|TestFinalizeAutoManifestEmitsAManifestFinalizeAccepts|TestFinalizeAutoManifestRefusesAStagedPathBeforeAnyJournal|TestFinalizeAutoManifestRefusesWithoutAMessageFile|TestFinalizeAutoManifestRefusesAStaleReleaseVersionBeforeWriting|TestFinalizeAutoManifestEmitsEarlierMergeHashes)$' ./internal/finalization/
