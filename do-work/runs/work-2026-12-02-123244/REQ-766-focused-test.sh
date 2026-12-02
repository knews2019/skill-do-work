#!/usr/bin/env bash
# Focused tests for REQ-766: the run-scope and capacity tests of queue-mode advance, with the periodic-check sequence test.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test ./internal/lifecycleadvance/ -count=1 -run 'PeriodicCheck|FanOut|FixedScope|FreshFanOut|OverCapacity|Ceiling|Continuous|SerialDefault|Returned|RunWith|MembersInFlight|FinishedScope|UnparseableMember|RunWaits|ReplayDuringBuild'
