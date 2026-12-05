#!/usr/bin/env bash
# REQ-813 GREEN probe: the strict version reader refuses a sign; the reader and comparator tests pass by name.
set -euo pipefail
top="$(git rev-parse --show-toplevel)"
cd "$top/skills/do-work/tools/do-work-cli"
output="$(go test -count=1 -v -run '^(TestParseSemanticVersionAcceptsBareThreePartVersionsOnly|TestCompareSemanticVersionsUsesTheStandardOrientation|TestCompareSemanticVersionsReportsUnparseableInputInsteadOfScoringItEqual)$' ./internal/sharedprimitives/ 2>&1)" || { printf '%s\n' "$output"; exit 1; }
for name in TestParseSemanticVersionAcceptsBareThreePartVersionsOnly TestCompareSemanticVersionsUsesTheStandardOrientation TestCompareSemanticVersionsReportsUnparseableInputInsteadOfScoringItEqual; do
  if ! grep -q -- "--- PASS: $name " <<<"$output"; then
    printf 'missing PASS line for %s\n%s\n' "$name" "$output"
    exit 1
  fi
done
printf 'REQ-813 probe: 3 tests passed\n'
