#!/usr/bin/env bash
# GREEN probe for REQ-776 (retire command removes old covered archived URs, plus show and the
# retire action). Checks whichever tree it runs in.
# Expected to FAIL at base: the new tests do not exist yet, so the first check stops it.
# The focused-test runner passes these bytes to sh -c on Unix.
exec bash -s <<'BASH'
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
cd "$root"

fail() { printf 'REQ-776 probe FAIL: %s\n' "$*" >&2; exit 1; }

cli_package=skills/do-work/tools/do-work-cli
model_folder=$cli_package/internal/repositorymodel
cleanup_folder=$cli_package/internal/cleanup
board_folder=skills/do-work-board/tools/queue-kanban

model_tests='TestParseAreaMapReadsBothTablesByTheParseContract TestParseAreaMapRefusesMalformedMaps TestAreaMapMapsRequestOnlyWhenEveryPrimeMatchesOrAssigned TestRetiredRecordLinesRoundTripThroughTheSharedParser TestRetiredRecordsLookupReadsPathAndBatchCommit'
retire_tests='TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks TestShowPrintsRetiredRequestByteForByteFromGit TestRetireHoldsURForEveryUnsafeCondition TestRetireRefusesUnreadableInputsAndInvalidAreaMap TestRetireCommitRollsBackWhenAnyDeleteFails TestRetireCommitRefusesWhenPlanChangesBeforeMutation TestRetireUsageRefusesBadFlags'
kept_tests='TestDocumentationLinkRewritePreservesAnchorAndBareMention TestDocumentationRewritesComposeTwoMovesOnce TestCleanupHandlerIsRegisteredAndJSONUsesSharedResult TestURClosureUsesVacuousMembershipExcludesHoldAndReportsMissingCaptureIDs TestRetiredRecordsHasIDMatchesWholeIDTokensOnly TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse'

# 1. Every new test exists by name (REQ-776 D-16).
[ -f "$cleanup_folder/retire_test.go" ] || fail "$cleanup_folder/retire_test.go does not exist"
[ -f "$model_folder/area_map_test.go" ] || fail "$model_folder/area_map_test.go does not exist"
model_test_text="$(cat "$model_folder/area_map_test.go" "$model_folder/retired_records_test.go")"
retire_test_text="$(cat "$cleanup_folder/retire_test.go")"
for test_name in $model_tests; do
  grep -qF -- "func $test_name(" <<<"$model_test_text" || fail "repositorymodel has no $test_name"
done
for test_name in $retire_tests; do
  grep -qF -- "func $test_name(" <<<"$retire_test_text" || fail "cleanup has no $test_name"
done

# 2. The shared fixture blocks of the retired grammar are unchanged and still identical in both
#    modules (REQ-777 D-03, REQ-778 D-02, REQ-776 D-08).
for marker in retired-grammar-fixture retired-id-fixture; do
  cli_block="$(sed -n "/^\/\/ ${marker}:begin\$/,/^\/\/ ${marker}:end\$/p" "$model_folder/retired_records_test.go")"
  board_block="$(sed -n "/^\/\/ ${marker}:begin\$/,/^\/\/ ${marker}:end\$/p" "$board_folder/retired_records_test.go")"
  [ -n "$cli_block" ] || fail "the CLI retired test has no $marker block"
  [ "$cli_block" = "$board_block" ] || fail "the CLI and board $marker blocks differ"
done

# 3. The action exists and is routed, listed in help, and staged (REQ-776 D-15).
[ -f skills/do-work/actions/retire.md ] || fail 'skills/do-work/actions/retire.md does not exist'
skill_text="$(cat skills/do-work/SKILL.md)"
grep -qF -- './actions/retire.md' <<<"$skill_text" || fail 'SKILL.md does not route to ./actions/retire.md'
help_text="$(cat skills/do-work/actions/help.md)"
grep -qF -- 'do-work retire' <<<"$help_text" || fail 'help.md has no do-work retire line'
staged_text="$(cat _dev/tests/staged-skills-contract.sh)"
grep -qF -- 'skills/do-work/actions/retire.md' <<<"$staged_text" || fail 'staged-skills-contract.sh does not list the retire action'

# 4. gofmt is clean on the touched Go packages.
unformatted="$(gofmt -l "$model_folder" "$cleanup_folder")"
[ -z "$unformatted" ] || fail "gofmt reports: $unformatted"

# 5. The new tests pass, and the kept cleanup and parser tests still do. A skip is not a pass.
test_pattern="^($(tr ' ' '|' <<<"$model_tests $retire_tests $kept_tests"))\$"
test_output="$(cd "$cli_package" && go test -count=1 -timeout 120s -v -run "$test_pattern" ./internal/repositorymodel/ ./internal/cleanup/ 2>&1)" \
  || fail "go test failed: $test_output"
for test_name in $model_tests $retire_tests $kept_tests; do
  grep -Eq -- "^--- PASS: ${test_name} \(" <<<"$test_output" || fail "$test_name did not PASS (a skip is not a pass): $test_output"
done

printf 'REQ-776 probe PASS (5 model tests, 8 retire tests, 6 kept tests, fixture blocks identical)\n'
BASH
