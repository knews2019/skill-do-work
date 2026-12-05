#!/usr/bin/env bash
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
cd "$root/skills/do-work/tools/do-work-cli"
output="$(go test -count=1 -v -run '^(TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders|TestEveryDeclaredFailureKindProducesACompleteFinding)$' ./internal/gittransaction/)" || {
    printf '%s\n' "$output"
    exit 1
}
printf '%s\n' "$output"
grep -q '^--- PASS: TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders ' <<<"$output"
grep -q '^--- PASS: TestEveryDeclaredFailureKindProducesACompleteFinding ' <<<"$output"
