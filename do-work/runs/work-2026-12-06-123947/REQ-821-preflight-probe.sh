#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
output=$(go test -v -count=1 -run '^TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason$' ./internal/cleanup/) || {
  printf '%s\n' "$output"
  exit 1
}
printf '%s\n' "$output"
grep -q '^--- PASS: TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason ' <<<"$output"
