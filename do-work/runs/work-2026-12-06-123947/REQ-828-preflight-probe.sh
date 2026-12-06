#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test -count=1 -run '^(TestCaptureRefusesNumberHeldByRequestWithoutMarker|TestDeferGateCreateRefusesRetiredRepairID|TestDeferGateFoldAcceptsMatchingLegacyReservationAlias)$' ./internal/publication/
