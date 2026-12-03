#!/usr/bin/env bash
# Pre-flight baseline for REQ-777: the existing allocator tests of the CLI repository model and the
# board module, named one by one. They must stay green after the change.
# The focused-test runner passes these bytes to sh -c on Unix.
exec bash -s <<'BASH'
set -euo pipefail

repo_root=$(git rev-parse --show-toplevel)

run_named_tests() {
  local package_folder=$1 test_pattern=$2 test_output test_status
  shift 2
  cd "$repo_root/$package_folder"
  test_output=$(go test -count=1 -timeout 25s -v -run "$test_pattern" "$@" 2>&1) || {
    test_status=$?
    printf '%s\n' "$test_output" >&2
    exit "$test_status"
  }
  for test_name in $(tr -d '^()$' <<<"$test_pattern" | tr '|' ' '); do
    if ! grep -Eq "^--- PASS: ${test_name} \(" <<<"$test_output"; then
      printf '%s\n' "$test_output" >&2
      printf 'Missing PASS for %s\n' "$test_name" >&2
      exit 1
    fi
  done
}

run_named_tests skills/do-work/tools/do-work-cli \
  '^(TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts|TestReserveNextRequestIDIsCollisionFreeAcrossEvidenceAndRaces|TestReservationDirectorySymlinkIsRefused)$' \
  ./internal/repositorymodel/

run_named_tests skills/do-work-board/tools/queue-kanban \
  '^(TestNextRequestNumber|TestNextRequestNumberHonorsFrontmatterIdAboveFilename|TestNextRequestNumberReservesNumberForTheNextCall|TestNextRequestNumberRejectsSymlinkedReservationDirectory)$' \
  .

printf 'REQ-777 pre-flight probe PASS\n'
BASH
