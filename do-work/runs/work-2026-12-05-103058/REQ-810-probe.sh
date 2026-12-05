#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
output=$(go test -count=1 -v -run '^(TestNowRendersSameUTCInstantInTextAndJSON|TestNowRejectsArguments)$' ./internal/corehelpers/) || {
  printf '%s\n' "$output"
  exit 1
}
printf '%s\n' "$output"
grep -q '^--- PASS: TestNowRendersSameUTCInstantInTextAndJSON ' <<<"$output"
grep -q '^--- PASS: TestNowRejectsArguments ' <<<"$output"
