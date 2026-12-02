#!/usr/bin/env bash
# Focused tests for REQ-768: queue-mode advance (refused pass, full ceiling, replay provenance, run scope) and the result model.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
go test ./internal/lifecycleadvance/ -count=1 -run 'RefusedPass|BlockedMember|ExplicitMember|FanOut|FixedScope|FreshFanOut|OverCapacity|Ceiling|Continuous|SerialDefault|Returned|RunWith|RunWaits|MembersInFlight|FinishedScope|UnparseableMember|AdvanceQueue|SavedContinuation'
go test ./internal/resultmodel/ -count=1
