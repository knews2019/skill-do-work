#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
output=$(go test -count=1 -v -run '^TestStageExactDeletionPreservesMissingStagedAddition$' ./internal/corehelpers/) || {
  echo "$output"
  exit 1
}
echo "$output"
grep -q '^--- PASS: TestStageExactDeletionPreservesMissingStagedAddition ' <<<"$output"
