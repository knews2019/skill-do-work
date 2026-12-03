#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

go test -count=1 -v -run '^(TestCleanupHandlerIsRegisteredAndJSONUsesSharedResult|TestCleanupDestructiveFlagsRequireExactTargets|TestBuildPlanCoversStrandedArchiveURClosureAndConsumedRuns|TestConsumedUntrackedRunIsDeletedWithTruthfulNonRollbackEvidence|TestConsumedUntrackedRunCommitRefusesScratchOnlyAndMixedDeletion|TestConsumedUntrackedRunCommitRefusesDirtyIndexBeforeDeletion)$' ./internal/cleanup/
go test -count=1 -v -run '^(TestDiscoverRepositoryRetainsRootRunManifestEvidence|TestDiscoverRepositoryProjectsCheckpointClaimsInSourceOrder|TestCheckpointDiscoveryUsesCanonicalOrLegacyClaimRange)$' ./internal/repositorymodel/
