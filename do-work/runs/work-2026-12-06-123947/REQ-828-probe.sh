#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
output=$(go test -count=1 -v -run '^TestIssuanceRefusesUnreadableRequestDirectory$' ./internal/publication/) || { echo "$output"; exit 1; }
echo "$output"
for cmd in capture-files defer-gate; do
  grep -Fq -- "--- PASS: TestIssuanceRefusesUnreadableRequestDirectory/$cmd " <<<"$output"
done
