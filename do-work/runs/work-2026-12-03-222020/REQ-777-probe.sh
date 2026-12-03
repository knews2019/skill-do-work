#!/usr/bin/env bash
# GREEN probe for REQ-777 (both REQ id allocators and the UR id rule also read the highest id in
# do-work/archive/retired.md). Checks whichever tree it runs in.
# Expected to FAIL at base: the new tests and parsers do not exist yet, so the first check stops it.
# The focused-test runner passes these bytes to sh -c on Unix.
exec bash -s <<'BASH'
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
cd "$root"

fail() { printf 'REQ-777 probe FAIL: %s\n' "$*" >&2; exit 1; }

cli_package=skills/do-work/tools/do-work-cli
cli_folder=$cli_package/internal/repositorymodel
board_folder=skills/do-work-board/tools/queue-kanban

# 1. Every new test exists by name in its module (REQ-777 D-07).
cli_test_text="$(cat "$cli_folder/retired_records_test.go" "$cli_folder/repository_model_test.go")"
board_test_text="$(cat "$board_folder/retired_records_test.go" "$board_folder/allocate_test.go")"
for test_name in TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse TestReserveNextRequestIDSkipsRetiredIDs TestReserveNextRequestIDRefusesUnreadableRetiredFile; do
  grep -qF -- "func $test_name(" <<<"$cli_test_text" || fail "the CLI package has no $test_name"
done
for test_name in TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse TestNextRequestNumberSkipsRetiredIDs TestNextRequestNumberRefusesUnreadableRetiredFile; do
  grep -qF -- "func $test_name(" <<<"$board_test_text" || fail "the board module has no $test_name"
done

# 2. The two grammar tests embed the same fixture block, byte for byte (REQ-777 D-03).
cli_block="$(sed -n '/^\/\/ retired-grammar-fixture:begin$/,/^\/\/ retired-grammar-fixture:end$/p' "$cli_folder/retired_records_test.go")"
board_block="$(sed -n '/^\/\/ retired-grammar-fixture:begin$/,/^\/\/ retired-grammar-fixture:end$/p' "$board_folder/retired_records_test.go")"
[ -n "$cli_block" ] || fail 'the CLI grammar test has no retired-grammar-fixture block'
[ "$cli_block" = "$board_block" ] || fail 'the CLI and board retired-grammar-fixture blocks differ'

# 3. The prose names the new source for both id kinds.
capture_text="$(cat skills/do-work/actions/capture.md)"
grep -qF -- 'do-work/archive/retired.md' <<<"$capture_text" || fail 'capture.md does not name do-work/archive/retired.md'
prime_text="$(cat $board_folder/prime-do-kanban.md)"
grep -qF -- 'retired.md' <<<"$prime_text" || fail 'prime-do-kanban.md does not name retired.md'

# 4. gofmt is clean on the Go files of the write set.
unformatted="$(gofmt -l "$cli_folder" "$board_folder"/allocate.go "$board_folder"/allocate_test.go "$board_folder"/retired_records.go "$board_folder"/retired_records_test.go)"
[ -z "$unformatted" ] || fail "gofmt reports: $unformatted"

# 5. The new tests pass in both modules, and the old allocator tests still do. A skip is not a pass.
run_named_tests() {
  local package_directory=$1 test_pattern=$2 test_output
  shift 2
  test_output="$(cd "$package_directory" && go test -count=1 -timeout 25s -v -run "$test_pattern" "$@" 2>&1)" \
    || fail "go test in $package_directory failed: $test_output"
  for test_name in $(tr -d '^()$' <<<"$test_pattern" | tr '|' ' '); do
    grep -Eq -- "^--- PASS: ${test_name} \(" <<<"$test_output" || fail "$test_name did not PASS (a skip is not a pass): $test_output"
  done
}
run_named_tests "$cli_package" '^(TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse|TestReserveNextRequestIDSkipsRetiredIDs|TestReserveNextRequestIDRefusesUnreadableRetiredFile|TestReserveNextRequestIDIsCollisionFreeAcrossEvidenceAndRaces)$' ./internal/repositorymodel/
run_named_tests "$board_folder" '^(TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse|TestNextRequestNumberSkipsRetiredIDs|TestNextRequestNumberRefusesUnreadableRetiredFile|TestNextRequestNumber)$' .

printf 'REQ-777 probe PASS (3 CLI tests, 3 board tests, fixture blocks identical)\n'
BASH
