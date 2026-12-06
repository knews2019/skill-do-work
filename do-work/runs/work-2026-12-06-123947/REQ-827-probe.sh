#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
rm_output=$(go test -count=1 -v -run '^TestSetScalarReplacesMultilineBlockScalar$' ./internal/requestmodel/) || {
  echo "$rm_output"
  exit 1
}
echo "$rm_output"
grep -q '^--- PASS: TestSetScalarReplacesMultilineBlockScalar ' <<<"$rm_output"
ch_output=$(go test -count=1 -v -run '^TestFrontmatterSetReplacesEntireMultilineSummary$' ./internal/corehelpers/) || {
  echo "$ch_output"
  exit 1
}
echo "$ch_output"
grep -q '^--- PASS: TestFrontmatterSetReplacesEntireMultilineSummary ' <<<"$ch_output"
