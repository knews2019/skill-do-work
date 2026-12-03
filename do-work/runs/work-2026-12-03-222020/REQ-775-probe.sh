#!/usr/bin/env bash
# The focused-test runner passes these bytes to sh -c on Unix.
exec bash -s <<'BASH'
set -euo pipefail

repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root/skills/do-work/tools/do-work-cli"

test_names=(
  # REQ-775: baseline-areas tally and its registration
  TestBaselineAreasTalliesPrimeNamesDomainsAndUnprimedRequests
  TestBaselineAreasTreatsEscapingPrimeNameAsMissingAndRefusesArguments
  TestHandlersRegisterKnowledgeCommands
)
test_pattern=$(IFS='|'; printf '^(%s)$' "${test_names[*]}")
test_output=$(go test -count=1 -timeout 25s -v -run "$test_pattern" ./internal/knowledgecommands/ 2>&1) || {
  test_status=$?
  printf '%s\n' "$test_output" >&2
  exit "$test_status"
}
for test_name in "${test_names[@]}"; do
  if ! grep -Eq "^--- PASS: ${test_name} \(" <<<"$test_output"; then
    printf '%s\n' "$test_output" >&2
    printf 'Missing PASS for %s\n' "$test_name" >&2
    exit 1
  fi
done
cd "$repo_root"
bash _dev/tests/shipped-package-reference-contract.sh
printf 'REQ-775 probe PASS (%s named tests + shipped reference contract)\n' "${#test_names[@]}"
BASH
