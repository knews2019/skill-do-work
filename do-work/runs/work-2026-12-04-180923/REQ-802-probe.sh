#!/usr/bin/env bash
# REQ-802 GREEN probe: a short Route A record reaches finalize and archives; Route A no longer waits for Triage, Plan or Orientation.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
output="$(go test -count=1 -v -run '^(TestAdvanceWalksShortRouteARecordToFinalization|TestAdvanceCommandPhaseMatrix|TestAdvanceAllowsOnlyRouteAToOmitLessons)$' ./internal/lifecycleadvance/ 2>&1)" || { printf '%s\n' "$output"; exit 1; }
for name in TestAdvanceWalksShortRouteARecordToFinalization TestAdvanceCommandPhaseMatrix TestAdvanceAllowsOnlyRouteAToOmitLessons; do
  grep -q -- "--- PASS: $name " <<<"$output" || { printf '%s\n' "$output"; echo "missing PASS for $name"; exit 1; }
done
echo "REQ-802 probe: PASS"
