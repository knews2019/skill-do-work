#!/usr/bin/env bash
# REQ-852 focused probe: the three captured cases plus the rewritten refusal tests in the four other packages.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
go -C skills/do-work/tools/do-work-cli build ./...
go -C skills/do-work/tools/do-work-cli test ./internal/gittransaction/
go -C skills/do-work/tools/do-work-cli test ./internal/cleanup/ ./internal/doctor/ ./internal/publication/ ./internal/toolboxcommands/ -run "^(TestRetireReportsRevertWhenCommitVerificationFails|TestRetireStandaloneTransactionGuards|TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks|TestConsumedUntrackedRunCommitRefusesScratchOnlyAndMixedDeletion|TestRepairTimestampsDryRunAndCommitTouchOnlyTheExactTarget|TestRemediationF9CommitGuardsAndPostCommitRiskExposeExactRevert|TestArchitecturePublishCommitCommitsPublishedBundle)$"
