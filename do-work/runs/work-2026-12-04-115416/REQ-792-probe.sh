#!/usr/bin/env bash
# REQ-792 GREEN probe: retire refreshes the lessons-index Tokens of satellites it rewrites,
# through the one exported helper shared with PlanMoveRewrites.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

parent_test=TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite
subtests=(
  refreshes-row-in-retire-commit
  no-index-changes-nothing-else
  no-tokens-header-leaves-index
  no-row-leaves-index
  mismatched-row-refuses
  dirty-index-refuses
)
if ! output="$(go test -count=1 -v -run "^${parent_test}$" ./internal/cleanup/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
if ! grep -q "^--- PASS: ${parent_test} (" <<<"$output"; then
  printf 'Missing PASS for %s\n%s\n' "$parent_test" "$output" >&2
  exit 1
fi
for subtest in "${subtests[@]}"; do
  if ! grep -q "^    --- PASS: ${parent_test}/${subtest} (" <<<"$output"; then
    printf 'Missing PASS for %s/%s\n%s\n' "$parent_test" "$subtest" "$output" >&2
    exit 1
  fi
done

# One helper, shared: retire calls the exported helper, and the token rule has one copy.
retire_plan="$(cat internal/cleanup/retire_plan.go)"
if ! grep -q 'markdownlinks\.RefreshLessonsIndexTokens(' <<<"$retire_plan"; then
  printf 'retire_plan.go does not call markdownlinks.RefreshLessonsIndexTokens\n' >&2
  exit 1
fi
move_rewrites="$(cat internal/markdownlinks/move_rewrites.go)"
if ! grep -q 'RefreshLessonsIndexTokens(repositoryRoot, rewrites)' <<<"$move_rewrites"; then
  printf 'PlanMoveRewrites does not call RefreshLessonsIndexTokens\n' >&2
  exit 1
fi
rule_copies="$(grep -rlE --include='*.go' --exclude='*_test.go' '\+ 3\) / 4' internal || true)"
if [ "$rule_copies" != "internal/markdownlinks/move_rewrites.go" ]; then
  printf 'the ceil(bytes / 4) rule must live only in internal/markdownlinks/move_rewrites.go; found in:\n%s\n' "$rule_copies" >&2
  exit 1
fi
printf 'REQ-792 probe PASS (1 test, %s subtests, shared helper checks)\n' "${#subtests[@]}"
