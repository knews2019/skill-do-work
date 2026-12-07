#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"
test_names=(
  TestInventoryRequestRecordNames
  TestFinalizationArchivesCredentialNamedRequest
  TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside
  TestFinalizationPreservesExcludedSecretBesideArchiveAddition
)
test_pattern="$(IFS='|'; printf '%s' "${test_names[*]}")"
output="$(go test -count=1 -timeout=20s -v -run "^(${test_pattern})$" ./internal/corehelpers ./internal/finalization)" || {
  printf '%s\n' "$output"
  exit 1
}
printf '%s\n' "$output"
for test_name in "${test_names[@]}"; do
  grep -q "^--- PASS: ${test_name} (" <<<"$output" || {
    printf 'Missing executed pass for %s\n' "$test_name" >&2
    exit 1
  }
done
