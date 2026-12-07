#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
(
  cd "$repo_root/skills/do-work/tools/do-work-cli"
  go test -count=1 -timeout=20s -run '^(TestWorktreeLifecycleNewMergeCleanupLeavesNothingBehind|TestWorktreeMergeRefusesBuilderCommitUnderDoWork|TestWorktreeDirtyPathsMatchesHiddenFlagFixture)$' ./internal/cleanup
)
(
  cd "$repo_root/skills/do-work-board/tools/queue-kanban"
  go test -count=1 -timeout=20s -run '^(TestRequestActivityCountsALiveWorktreeAgentBranchTip|TestVerifyAllowsWriteSetOverlapWithoutMutatingRequests|TestVerifyFlagsQueueStateCommittedOnABuilderBranch)$' .
)
