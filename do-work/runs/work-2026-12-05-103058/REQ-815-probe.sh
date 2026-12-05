#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"
output="$(go test -count=1 -v -run '^TestStageExactDeletionRefuses(ModifiedFile|TrackedDirectory)$' ./internal/corehelpers/)" || {
  printf '%s\n' "$output"
  exit 1
}
printf '%s\n' "$output"
grep -q '^--- PASS: TestStageExactDeletionRefusesModifiedFile (' <<<"$output"
grep -q '^--- PASS: TestStageExactDeletionRefusesTrackedDirectory (' <<<"$output"
