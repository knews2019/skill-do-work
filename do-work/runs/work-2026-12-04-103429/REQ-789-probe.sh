#!/usr/bin/env bash
# REQ-789 GREEN probe: the new tests that pin "a closing finalization accepts a dirty
# linking document listed in commit_paths, and a refusal names every dirty path in
# affected_paths", plus a structural check that finalization adds no second move-link planner.
# Expected to FAIL at the base commit: the two tests do not exist yet.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

run_named_tests() {
  local package_path="$1"
  shift
  local selection output test_name
  selection="$(IFS='|'; printf '%s' "$*")"
  if ! output="$(go test -count=1 -v -run "^($selection)$" "$package_path" 2>&1)"; then
    printf '%s\n' "$output" >&2
    exit 1
  fi
  for test_name in "$@"; do
    if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
      printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
      exit 1
    fi
  done
}

run_named_tests ./internal/finalization/ \
  TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths \
  TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths

# One planner (REQ-788): finalization widens the request-state acceptance input and never
# plans link rewrites itself.
if grep -rqF --include='*.go' --exclude='*_test.go' 'PlanMoveRewrites(' internal/finalization; then
  printf 'internal/finalization calls the move-link planner directly\n' >&2
  exit 1
fi
printf 'REQ-789 probe PASS (2 named tests, one move-link planner)\n'
