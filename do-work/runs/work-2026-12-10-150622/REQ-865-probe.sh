#!/usr/bin/env bash
# REQ-865 focused probe: only the tests this request added or changed.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test -p 1 ./internal/cleanup/ -run '^(TestCleanupCommandKeepsSuccessForLoneCommitWarning|TestCleanupDoesNotLabelAppliedAMoveWhoseSourceWasRestored|TestCleanupReportsSuccessWhenCommitLandedWithKnownID|TestRetireDoesNotLabelAppliedWhatTheCommitRestored|TestRetireReportsRevertWhenCommitVerificationFails|TestRetireOmitsRevertForUnknownCommit|TestRetireRevertAfterForeignCommit)$' -count=1
