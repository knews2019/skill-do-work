#!/usr/bin/env bash
# Focused tests for REQ-767: queue-mode advance (run scope, capacity, continuation) and the result model.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test ./internal/lifecycleadvance/ -count=1 -run 'FanOut|FixedScope|FreshFanOut|OverCapacity|Ceiling|Continuous|SerialDefault|Returned|RunWith|RunWaits|MembersInFlight|FinishedScope|UnparseableMember|AdvanceQueue|ExplicitQueueContinuation|SavedContinuation'
go test ./internal/resultmodel/ -count=1
