#!/usr/bin/env bash
# REQ-793 GREEN probe: each caller's LINK-REWRITE-BLOCKED refusal names its own retry
# (answer, defer-gate, complete, finalize), never "transition", and stakeholder-answers
# Step 7 says "planned targets". Fails at base: the defer-gate test does not exist yet.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

named_tests=(
  TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty
  TestDeferGateLinkRefusalNamesTheDeferGateRetry
  TestURClosureRefusesWhenALinkingDocumentIsDirty
  TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths
)
selection="$(IFS='|'; printf '%s' "${named_tests[*]}")"
if ! output="$(go test -count=1 -v -run "^($selection)$" \
  ./internal/publication/ ./internal/requeststate/ ./internal/finalization/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${named_tests[@]}"; do
  if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done

planner="$(cat internal/markdownlinks/move_rewrites.go)"
if grep -q 'run the transition again' <<<"$planner"; then
  printf 'move_rewrites.go still says "run the transition again"\n' >&2
  exit 1
fi
step_seven="$(cat "$repo_root/skills/do-work/actions/stakeholder-answers.md")"
if grep -q 'stages only its declared paths' <<<"$step_seven" || ! grep -q 'stages only its planned targets' <<<"$step_seven"; then
  printf 'stakeholder-answers.md Step 7 does not say "stages only its planned targets"\n' >&2
  exit 1
fi
printf 'REQ-793 probe PASS (%s named tests, planner and Step 7 wording)\n' "${#named_tests[@]}"
