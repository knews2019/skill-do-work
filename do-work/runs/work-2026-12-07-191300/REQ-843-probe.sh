#!/usr/bin/env bash
set -euo pipefail
repository_root="$(git rev-parse --show-toplevel)"
cd "$repository_root/skills/do-work/tools/do-work-cli"
go test -count=1 -run 'TestAdvanceExecutesPreflightAndProjectsGreenEvidence|TestAdvanceOrdinaryPreflightDemandsNoGateRunButRepairStillDoes|TestAdvanceRepairGreenGateMissRequiresDirectRunThenRecordsIt|TestAdvanceEvidenceGatesReturnTypedMissingInputs|TestAdvanceMergeGateIsUnavailableAtPreflight' ./internal/lifecycleadvance/
