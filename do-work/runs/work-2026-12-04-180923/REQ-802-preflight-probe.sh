#!/usr/bin/env bash
# REQ-802 pre-build baseline: the existing tests of the advance classifier branches this REQ changes.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test -count=1 -run '^(TestAdvanceCommandPhaseMatrix|TestAdvanceAllowsOnlyRouteAToOmitLessons|TestAdvanceFinalizationRunsTerminalPathMatrix|TestAdvanceFinalizesEarlyFailureWithoutAdmittingEarlyCompletion)$' ./internal/lifecycleadvance/
