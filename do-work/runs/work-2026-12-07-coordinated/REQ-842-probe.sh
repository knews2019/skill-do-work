#!/usr/bin/env bash
exec bash -s <<'BASH'
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"
test_names=(
  TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder
  TestRetireStandaloneDryRunIgnoresCoverage
  TestRetireDryRunIgnoresMissingOrInvalidAreaMap
)
test_pattern="$(IFS='|'; printf '%s' "${test_names[*]}")"
output="$(go test -count=1 -v -run "^(${test_pattern})$" ./internal/cleanup/)" || {
  printf '%s\n' "$output"
  exit 1
}
for test_name in "${test_names[@]}"; do
  grep -q "^--- PASS: ${test_name} (" <<<"$output" || {
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output"
    exit 1
  }
done
printf '%s\n' "$output"
BASH
