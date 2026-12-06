#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
output=$(go test -v -count=1 -run '^TestRetireCommitPreservesMemberOutcomes$' ./internal/cleanup)
echo "$output"
grep -q '^--- PASS: TestRetireCommitPreservesMemberOutcomes ' <<<"$output"
