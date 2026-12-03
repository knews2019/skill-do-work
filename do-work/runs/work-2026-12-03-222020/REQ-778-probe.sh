#!/usr/bin/env bash
# GREEN probe for REQ-778 (archive readers treat an id listed in do-work/archive/retired.md as
# resolved, never as missing). Checks whichever tree it runs in.
# Expected to FAIL at base: the new tests do not exist yet, so the first check stops it.
# The focused-test runner passes these bytes to sh -c on Unix.
exec bash -s <<'BASH'
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
cd "$root"

fail() { printf 'REQ-778 probe FAIL: %s\n' "$*" >&2; exit 1; }

cli_package=skills/do-work/tools/do-work-cli
cli_internal=$cli_package/internal
board_folder=skills/do-work-board/tools/queue-kanban

# 1. Every new test exists by name in the file REQ-778 D-14 assigns it.
require_test() {
  local test_file=$1 test_name=$2 test_text
  [ -f "$test_file" ] || fail "missing test file $test_file"
  test_text="$(cat "$test_file")"
  grep -qF -- "func $test_name(" <<<"$test_text" || fail "$test_file has no $test_name"
}
require_test "$cli_internal/repositorymodel/retired_records_test.go" TestRetiredRecordsHasIDMatchesWholeIDTokensOnly
require_test "$cli_internal/repositorymodel/retired_records_test.go" TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable
require_test "$cli_internal/dependencygraph/retired_dependency_test.go" TestBuildGraphResolvesRetiredDependency
require_test "$cli_internal/dependencygraph/retired_dependency_test.go" TestBuildGraphKeepsRetiredDependencyMissingWhenRetiredFileUnreadable
require_test "$cli_internal/dependencygraph/retired_dependency_test.go" TestBuildGraphJudgesLiveRecordBeforeRetiredLine
require_test "$cli_internal/nextselection/retired_selection_test.go" TestSelectionSelectsRequestWhoseOnlyDependencyIsRetired
require_test "$cli_internal/requeststate/retired_claim_test.go" TestClaimAcceptsRequestWhoseOnlyDependencyIsRetired
require_test "$cli_internal/cleanup/retired_cleanup_test.go" TestCleanupPlanStaysSilentForRetiredCaptureID
require_test "$cli_internal/cleanup/retired_cleanup_test.go" TestCleanupPlanStaysSilentForLooseRequestOfRetiredUserRequest
require_test "$cli_internal/doctor/retired_doctor_test.go" TestDoctorStaysSilentForRetiredIDs
require_test "$board_folder/retired_records_test.go" TestRetiredRecordsHasIDMatchesWholeIDTokensOnly
for test_name in TestBuildBoardTreatsRetiredDependencyAsMetWithoutWarning TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable TestVerifyStaysSilentForRetiredCheckpointAndCalibrationIDs TestClassifyRequestPipelineStateTreatsRetiredIDAsSettled TestGeneratedBoardDataCarriesRetiredNumbers TestTemplateStatesRetentionWindowInHistoryViews TestJavaScriptBehaviorRetiredIDRendersWithoutMissingWarning; do
  require_test "$board_folder/retired_readers_test.go" "$test_name"
done

# 2. The two modules share both fixture blocks byte for byte (REQ-777 D-03, REQ-778 D-02).
for block_name in retired-grammar-fixture retired-id-fixture; do
  cli_block="$(sed -n "/^\/\/ ${block_name}:begin\$/,/^\/\/ ${block_name}:end\$/p" "$cli_internal/repositorymodel/retired_records_test.go")"
  board_block="$(sed -n "/^\/\/ ${block_name}:begin\$/,/^\/\/ ${block_name}:end\$/p" "$board_folder/retired_records_test.go")"
  [ -n "$cli_block" ] || fail "the CLI grammar test has no $block_name block"
  [ "$cli_block" = "$board_block" ] || fail "the CLI and board $block_name blocks differ"
done

# 3. The prose names the retired file where the two rules live (REQ-778 D-07, D-13).
cleanup_pass_one="$(sed -n '/^### Pass 1/,/^### Pass 2/p' skills/do-work/actions/cleanup.md)"
grep -qF -- 'do-work/archive/retired.md' <<<"$cleanup_pass_one" || fail 'cleanup.md Pass 1 does not name do-work/archive/retired.md'
source_ready_section="$(sed -n '/^### Dependency-source-ready status set$/,/^### Terminal-resolved status set$/p' skills/do-work/actions/work-reference.md)"
grep -qF -- 'do-work/archive/retired.md' <<<"$source_ready_section" || fail 'work-reference.md dependency-source-ready set does not name do-work/archive/retired.md'

# 4. gofmt is clean on the Go files of the write set.
unformatted="$(gofmt -l "$cli_internal/repositorymodel" "$cli_internal/dependencygraph" "$cli_internal/cleanup/cleanup_plan.go" "$cli_internal/cleanup/retired_cleanup_test.go" "$cli_internal/nextselection/retired_selection_test.go" "$cli_internal/requeststate/retired_claim_test.go" "$cli_internal/doctor/retired_doctor_test.go" "$board_folder"/retired_records.go "$board_folder"/retired_records_test.go "$board_folder"/retired_readers_test.go "$board_folder"/model.go "$board_folder"/verify.go "$board_folder"/generate.go)"
[ -z "$unformatted" ] || fail "gofmt reports: $unformatted"

# 5. The new tests pass in both modules. A skip is not a pass, so the board's JavaScript
#    behavior lane is switched on for its one new test.
run_named_tests() {
  local package_directory=$1 test_pattern=$2 test_output
  shift 2
  test_output="$(cd "$package_directory" && go test -count=1 -timeout 120s -v -run "$test_pattern" "$@" 2>&1)" \
    || fail "go test in $package_directory failed: $test_output"
  for test_name in $(tr -d '^()$' <<<"$test_pattern" | tr '|' ' '); do
    grep -Eq -- "^--- PASS: ${test_name} \(" <<<"$test_output" || fail "$test_name did not PASS (a skip is not a pass): $test_output"
  done
}
run_named_tests "$cli_package" '^(TestRetiredRecordsHasIDMatchesWholeIDTokensOnly|TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable|TestBuildGraphResolvesRetiredDependency|TestBuildGraphKeepsRetiredDependencyMissingWhenRetiredFileUnreadable|TestBuildGraphJudgesLiveRecordBeforeRetiredLine|TestSelectionSelectsRequestWhoseOnlyDependencyIsRetired|TestClaimAcceptsRequestWhoseOnlyDependencyIsRetired|TestCleanupPlanStaysSilentForRetiredCaptureID|TestCleanupPlanStaysSilentForLooseRequestOfRetiredUserRequest|TestDoctorStaysSilentForRetiredIDs)$' \
  ./internal/repositorymodel/ ./internal/dependencygraph/ ./internal/nextselection/ ./internal/requeststate/ ./internal/cleanup/ ./internal/doctor/
export QUEUE_KANBAN_JAVASCRIPT_PROBES=on
run_named_tests "$board_folder" '^(TestRetiredRecordsHasIDMatchesWholeIDTokensOnly|TestBuildBoardTreatsRetiredDependencyAsMetWithoutWarning|TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable|TestVerifyStaysSilentForRetiredCheckpointAndCalibrationIDs|TestClassifyRequestPipelineStateTreatsRetiredIDAsSettled|TestGeneratedBoardDataCarriesRetiredNumbers|TestTemplateStatesRetentionWindowInHistoryViews|TestJavaScriptBehaviorRetiredIDRendersWithoutMissingWarning)$' .

printf 'REQ-778 probe PASS (10 CLI tests, 8 board tests, both fixture blocks identical)\n'
BASH
