#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

private_tmp="$(mktemp -d "${TMPDIR:-/tmp}/req-783-preflight.XXXXXX")"
trap 'rm -rf -- "$private_tmp"' EXIT

existing_tests=(
  TestAdvanceCommandIsByteForByteReadOnlyInTextAndJSON
  TestAdvanceCommandRejectsInvalidArguments
  TestNextCommandProjectsGateSelectionPriority
  TestPublicRecoverFinalizationMovesURThenAllowsRealClaim
  TestPreparedRecoveryTemplateIsolation
)
selection="$(IFS='|'; printf '%s' "${existing_tests[*]}")"
if ! output="$(TMPDIR="$private_tmp" DO_WORK_HEAVY_TESTS=1 go test -count=1 -short=false -v \
  -run "^($selection)$" ./internal/lifecycleadvance/ ./internal/nextselection/ ./internal/finalization/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${existing_tests[@]}"; do
  if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done

# The existing behaviors are the baseline. Report any observed leak without failing them.
shopt -s nullglob
residue=("$private_tmp"/advance-cli-test-* "$private_tmp"/do-work-cli-test-* "$private_tmp"/finalization-*-template-*)
printf 'REQ-783 preflight PASS (%s named tests, %s matching residual directories)\n' "${#existing_tests[@]}" "${#residue[@]}"
for path in ${residue[@]+"${residue[@]}"}; do
  printf '  residual directory: %s\n' "${path##*/}"
done
