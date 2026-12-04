#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

advance_test=TestAdvanceCLIBinaryTempDirCleanup
next_test=TestNextSelectionCLIBinaryTempDirCleanup
finalization_test=TestFinalizationSharedTempDirCleanup
selection="^($advance_test|$next_test|$finalization_test)$"

if ! output="$(DO_WORK_HEAVY_TESTS=1 go test -count=1 -short=false -v -run "$selection" \
  ./internal/lifecycleadvance/ ./internal/nextselection/ ./internal/finalization/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi

required_passes=(
  "$advance_test" "$advance_test/pass" "$advance_test/fail"
  "$next_test" "$next_test/pass" "$next_test/fail"
  "$finalization_test" "$finalization_test/pass" "$finalization_test/fail"
  "$finalization_test/semantic-setup-fail" "$finalization_test/planned-setup-fail"
)
for test_name in "${required_passes[@]}"; do
  if ! grep -Eq "^[[:blank:]]*--- PASS: $test_name \\(" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done
printf 'REQ-783 probe PASS (%s required PASS checks)\n' "${#required_passes[@]}"
