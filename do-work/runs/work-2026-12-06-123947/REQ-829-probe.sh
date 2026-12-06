#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work-board/tools/queue-kanban"
output=$(go test -count=1 -v -run '^(TestHistoricalDurationCalibration|TestLiveBoardDurationSamplesMatchMeasurableTickets)$') || { printf '%s\n' "$output"; exit 1; }
printf '%s\n' "$output"
grep -q '^--- PASS: TestHistoricalDurationCalibration ' <<<"$output"
grep -q '^--- PASS: TestLiveBoardDurationSamplesMatchMeasurableTickets ' <<<"$output"
