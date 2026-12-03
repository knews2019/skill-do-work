#!/usr/bin/env bash
# The focused-test runner passes these bytes to sh -c on Unix.
exec bash -s <<'BASH'
set -euo pipefail

repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root/skills/do-work/tools/do-work-cli"

test_names=(
  # REQ-771: one scope rule, repair first, one fold rule, old continuations refused
  TestTargetedRunClaimsGateRepairBeforeEarlierTokenMember
  TestFreshURRunFoldsGateRepairOfDeferredMember
  TestSimpleAndWaveRunsFreezeOnlySelectedRequests
  TestFreshExplicitDeferredParentWaitsForItsRepair
  TestContinuationFromOlderReleaseFailsWithUsage
  # REQ-770 tests that still apply, unchanged
  TestTargetedSerialContinuationReachesDone
  TestTargetedURReplayAdmitsFoldedGateRepair
  TestReplayClaimsGateRepairBeforeOrdinaryMember
  TestDeferredParentsDoNotCountInSelectionEstimates
  TestTargetedURReplayIgnoresForeignRepairOfUndeferredMember
  TestReturnedExplicitMemberWaitsForItsDependency
  TestReturnedExplicitMemberStaysOutBehindFailedDependency
  TestExplicitMemberWithUnmetDependencyIsClaimedOnReplay
  TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue
  TestMixedExplicitAndURTargetsKeepCallerAnchorsAndPriorityEachExpansion
  # Scope-rule neighbours: two retargeted by D-04, the rest unchanged
  TestMembersInFlightIsAWaitNotTheEnd
  TestRunWithOnlyBlockedMembersLeftIsDone
  TestRunWithHeldMemberReplaysAndEnds
  TestRefusedPassReportsNoStopReason
  TestFreshFanOutSelectionRefusesOverUnfinishedClaims
  TestSerialDefaultHasNoCeiling
)
test_pattern=$(IFS='|'; printf '^(%s)$' "${test_names[*]}")
test_output=$(go test -count=1 -timeout 25s -v -run "$test_pattern" ./internal/lifecycleadvance/ ./internal/nextselection/ 2>&1) || {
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
printf '%s\n' "$test_output"
printf 'REQ-771 probe PASS (%s named tests)\n' "${#test_names[@]}"
BASH
