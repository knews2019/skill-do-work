#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"
test_names=(
  TestHandoffSurveyReportsNonAgentLinkedWorktreeCommitsBeforeMain
  TestHandoffSurveyReportsDetachedWorktreeUnmergedCommits
  TestHandoffSurveyWarnsOnWorktreeStatusFailureAndContinues
)
test_pattern="$(IFS='|'; printf '%s' "${test_names[*]}")"
output="$(go test -count=1 -timeout=20s -v -run "^(${test_pattern})$" ./internal/corehelpers/)" || {
  printf '%s\n' "$output"
  exit 1
}
printf '%s\n' "$output"
for test_name in "${test_names[@]}"; do
  grep -q "^--- PASS: ${test_name} (" <<<"$output" || {
    printf 'Missing executed pass for %s\n' "$test_name" >&2
    exit 1
  }
done

cd "$repo_root"
new_action="skills/do-work/actions/session-handoff.md"
old_action="skills/do-work/actions/restart-with-parallel-handoff.md"
test -f "$new_action" || { printf 'Missing %s\n' "$new_action" >&2; exit 1; }
test ! -e "$old_action" || { printf 'Old action still exists: %s\n' "$old_action" >&2; exit 1; }
grep -q '^# Session Handoff Action$' "$new_action" || { printf 'Missing Session Handoff Action heading\n' >&2; exit 1; }
grep -q -- '--integration-branch' "$new_action" || { printf 'Missing --integration-branch guidance in %s\n' "$new_action" >&2; exit 1; }
grep -q 'session-handoff' "skills/do-work/SKILL.md" || { printf 'Missing session-handoff route in SKILL.md\n' >&2; exit 1; }
grep -q 'session-handoff' "skills/do-work/crew-members/communication-style.md" || { printf 'Missing session-handoff alias in communication-style.md\n' >&2; exit 1; }

stale_refs="$(git grep -n -E 'restart-with-parallel-handoff|run-parallel-handoff|\bphandoff\b' -- skills/ ':(exclude)*CHANGELOG*' || true)"
if [ -n "$stale_refs" ]; then
  printf 'Stale shipped handoff references remain:\n%s\n' "$stale_refs" >&2
  exit 1
fi
