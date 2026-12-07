#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"
DO_WORK_HEAVY_TESTS=1 go test -v -count=1 -timeout=30s -run '^(TestNextCommandMixedFixture|TestAdvanceQueueModeClaimsDefaultAndExplicitTargets|TestAdvanceQueueCommitsNestedArchiveCollisionAndCycleHolds|TestTargetedSerialContinuationReachesDone|TestSimpleAndWaveRunsFreezeOnlySelectedRequests|TestWorktreeLifecycleNewMergeCleanupLeavesNothingBehind)$' ./internal/nextselection ./internal/lifecycleadvance ./internal/cleanup
