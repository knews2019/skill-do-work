#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

focused_tests=(
  TestCleanupReportsStaleRunsWithoutDeleting
  TestCleanupSweepsStaleRunsOnlyWithExplicitConsent
  TestCleanupRevalidatesStaleRunsBeforeDeletion
  TestCleanupKeepsPass4OutputWithoutStaleRuns
)
test_pattern="$(IFS='|'; printf '^(%s)$' "${focused_tests[*]}")"
if ! output="$(go test -count=1 -v -run "$test_pattern" ./internal/cleanup/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi

for test_name in "${focused_tests[@]}"; do
  if ! grep -Eq "^--- PASS: ${test_name} \\(" <<<"$output"; then
    printf '%s\nREQ-781 probe missing PASS for %s\n' "$output" "$test_name" >&2
    exit 1
  fi
done
printf '%s\n' "$output"
printf 'REQ-781 probe PASS (%s named tests)\n' "${#focused_tests[@]}"
