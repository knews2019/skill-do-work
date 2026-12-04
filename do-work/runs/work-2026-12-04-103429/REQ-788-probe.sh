#!/usr/bin/env bash
# REQ-788 GREEN probe: the new tests that pin "a publication plan that moves a record
# rewrites links to it in the same plan and commit, or refuses LINK-REWRITE-BLOCKED",
# plus a structural check that one move-link planner serves both packages.
# Expected to FAIL at the base commit: the tests and markdownlinks.PlanMoveRewrites do not exist yet.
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

run_named_tests ./internal/publication/ \
  TestClarifyAnswerClosingURRewritesLinksToMovedRecords \
  TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty \
  TestDeferGateRewritesLinksToTheRequeuedParent

# One planner (REQ requirement): both packages call the shared planner, and neither keeps
# its own tracked-Markdown scan or lessons-index refresh.
for package_directory in internal/requeststate internal/publication; do
  if ! grep -rqF --include='*.go' --exclude='*_test.go' 'markdownlinks.PlanMoveRewrites(' "$package_directory"; then
    printf '%s does not call markdownlinks.PlanMoveRewrites\n' "$package_directory" >&2
    exit 1
  fi
  if grep -rqF --include='*.go' --exclude='*_test.go' ':(exclude)do-work/**' "$package_directory"; then
    printf '%s still lists tracked Markdown itself\n' "$package_directory" >&2
    exit 1
  fi
  if grep -rq --include='*.go' --exclude='*_test.go' 'func lessonsIndexRefresh' "$package_directory"; then
    printf '%s still refreshes the lessons index itself\n' "$package_directory" >&2
    exit 1
  fi
done
printf 'REQ-788 probe PASS (3 named tests, one move-link planner)\n'
