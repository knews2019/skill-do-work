#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
if ! output=$(go test -count=1 -v -run '^TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth$' ./internal/publication/); then
  printf '%s\n' "$output" >&2
  exit 1
fi
printf '%s\n' "$output"
grep -q '^--- PASS: TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth ' <<<"$output"
