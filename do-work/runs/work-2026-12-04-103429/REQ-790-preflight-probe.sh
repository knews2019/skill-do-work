#!/usr/bin/env bash
# REQ-790 pre-build baseline: the existing tests of every function this REQ changes
# (the auto-manifest handler, validateManifest's provenance switch, the earlier-merge
# validator and the release guard's per-merge reading). Run from any tree.
set -euo pipefail
root=$(git rev-parse --show-toplevel)
cd "$root/skills/do-work/tools/do-work-cli"
go test -count=1 -run '^(TestFinalizeAutoManifestEmitsAManifestFinalizeAccepts|TestFinalizeAutoManifestRefusesAStagedPathBeforeAnyJournal|TestFinalizeAutoManifestRefusesWithoutAMessageFile|TestFinalizeAutoManifestRefusesAStaleReleaseVersionBeforeWriting|TestFinalizeAutoManifestEmitsEarlierMergeHashes|TestReleaseGuardCountsEveryListedMergeOfTheRequest|TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine|TestReleaseGuardDistinguishesFunctionalManifestEdits)$' ./internal/finalization/
