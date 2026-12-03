#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

top_level_tests=(
  TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers
  TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord
)
required_pass_lines=(
  TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers
  TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers/relative-paths
  TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers/unmatched-gitdir
  TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord
)

test_pattern="$(IFS='|'; printf '^(%s)$' "${top_level_tests[*]}")"
if ! output="$(go test -count=1 -v -run "$test_pattern" ./internal/cleanup/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi

for test_name in "${required_pass_lines[@]}"; do
  if ! grep -Eq "^[[:space:]]*--- PASS: ${test_name} \\(" <<<"$output"; then
    printf '%s\nREQ-773 probe missing PASS for %s\n' "$output" "$test_name" >&2
    exit 1
  fi
done
printf '%s\n' "$output"
printf 'REQ-773 probe PASS (%s required PASS checks)\n' "${#required_pass_lines[@]}"
