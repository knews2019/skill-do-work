#!/usr/bin/env bash
# Pre-flight baseline for REQ-778 (archive readers treat a retired id as resolved): the existing
# tests of every reader this REQ changes, named one by one, in the CLI and the board module.
# They must stay green after the change.
# The focused-test runner passes these bytes to sh -c on Unix.
exec bash -s <<'BASH'
set -euo pipefail

repo_root=$(git rev-parse --show-toplevel)

run_named_tests() {
  local package_folder=$1 test_pattern=$2 test_output test_status
  shift 2
  cd "$repo_root/$package_folder"
  test_output=$(go test -count=1 -timeout 120s -v -run "$test_pattern" "$@" 2>&1) || {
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

# CLI: retired parser, dependency graph, next-selection and claim (both read the graph),
# cleanup Pass 1, doctor.
run_named_tests skills/do-work/tools/do-work-cli \
  '^(TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse|TestBuildGraphComputesReadinessReverseEdgesAndDepth|TestDependencySatisfactionUsesOnlyTerminalSuccess|TestClaimedDependencyWithCommitIsSourceReady|TestFilenameFrontmatterCollisionMakesDependencyAmbiguous|TestFilenameOnlyCollisionMakesAbsentDependencyAmbiguous|TestSameIdFilenameFrontmatterCollisionKeepsDependencyAmbiguous|TestExplicitREQOverridesDependencyAssignmentAndNegligibleFilters|TestWaveZeroIncludesDependentWithSatisfiedDuplicateRecords|TestClaimPreservesExplicitDependencyBypassButGatesURExpansion|TestURClosureUsesVacuousMembershipExcludesHoldAndReportsMissingCaptureIDs|TestScanRepositoryClassifiesCombinedCleanBlankTimestampAndCollisionFixture)$' \
  ./internal/repositorymodel/ ./internal/dependencygraph/ ./internal/nextselection/ ./internal/requeststate/ ./internal/cleanup/ ./internal/doctor/

# Board: retired parser, dependency annotation, verify readers, ticket-mention rendering.
# The JavaScript behavior tests skip unless this variable is on, and a skip is not a pass.
export QUEUE_KANBAN_JAVASCRIPT_PROBES=on
run_named_tests skills/do-work-board/tools/queue-kanban \
  '^(TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse|TestPendingSplitsOnDependencyReadiness|TestCancelledDependencyNeverSatisfiesGating|TestCompletedWithIssuesSatisfiesGating|TestDanglingDependencyWarnsAndBlocks|TestDependentsRecordTheReverseEdge|TestDependencyStateReachesGeneratedData|TestVerifyFlagsCheckpointNamingAMissingRequest|TestVerifyClassifiesWorktreeLeftoversByMergeState|TestVerifyReportsUnreconcilableCalibrationRowsSeparately|TestJavaScriptBehaviorTicketMentionTitlesAndGlossary|TestJavaScriptBehaviorClipboardAnnotatesBodiesAndAppendsOneGlossary|TestDrawerTicketMentionsCarryTitlesAndAGlossary)$' \
  .

printf 'REQ-778 pre-flight probe PASS\n'
BASH
