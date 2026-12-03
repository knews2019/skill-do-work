#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cli_dir="$repo_root/skills/do-work/tools/do-work-cli"
board_dir="$repo_root/skills/do-work-board/tools/queue-kanban"
claim_test=TestClaimExplicitGateDeferredParentWaitsForRepair
cleanup_test=TestWorktreeDirtyPathsMatchesHiddenFlagFixture
board_parity_test=TestVerifyMatchesHiddenFlagFixture
board_read_error_test=TestVerifyReportsUnreadableWorktreeIndexFlags

fixture_block() {
  awk '
    $0 == "// hidden-flag-fixture:begin" {
      if (begin_count++) exit 1
      in_fixture = 1
    }
    in_fixture { print }
    $0 == "// hidden-flag-fixture:end" {
      if (!in_fixture || end_count++) exit 1
      in_fixture = 0
    }
    END { if (begin_count != 1 || end_count != 1 || in_fixture) exit 1 }
  ' "$1"
}

cleanup_fixture_file="$cli_dir/internal/cleanup/worktree_dirty_parity_test.go"
board_fixture_file="$board_dir/verify_test.go"
if ! cleanup_fixture="$(fixture_block "$cleanup_fixture_file")"; then
  printf 'REQ-782 probe FAIL: missing or invalid hidden-flag fixture in %s\n' "$cleanup_fixture_file" >&2
  exit 1
fi
if ! board_fixture="$(fixture_block "$board_fixture_file")"; then
  printf 'REQ-782 probe FAIL: missing or invalid hidden-flag fixture in %s\n' "$board_fixture_file" >&2
  exit 1
fi
if [[ "$cleanup_fixture" != "$board_fixture" ]]; then
  printf 'REQ-782 probe FAIL: cleanup and board hidden-flag fixture blocks differ\n' >&2
  exit 1
fi

run_named_tests() {
  local package="$1" test_pattern="$2" output test_name
  shift 2
  if ! output="$(go test -count=1 -v -run "$test_pattern" "$package" 2>&1)"; then
    printf '%s\n' "$output" >&2
    return 1
  fi
  if grep -q '^[[:space:]]*--- SKIP:' <<<"$output"; then
    printf '%s\nREQ-782 probe FAIL: a focused test or subtest skipped\n' "$output" >&2
    return 1
  fi
  for test_name in "$@"; do
    if ! grep -q "^--- PASS: ${test_name} (" <<<"$output"; then
      printf '%s\nREQ-782 probe FAIL: no PASS line for %s\n' "$output" "$test_name" >&2
      return 1
    fi
  done
  printf '%s\n' "$output"
}

cd "$cli_dir"
run_named_tests ./internal/requeststate/ "^${claim_test}$" "$claim_test"
run_named_tests ./internal/cleanup/ "^${cleanup_test}$" "$cleanup_test"

cd "$board_dir"
run_named_tests . "^(${board_parity_test}|${board_read_error_test})$" "$board_parity_test" "$board_read_error_test"

printf 'REQ-782 probe PASS (claim, identical flag fixtures, board index-read error)\n'
