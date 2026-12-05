#!/usr/bin/env bash
# REQ-817 GREEN probe: the new lock-in test (a linked main worktree and refs/heads/main
# survive a real cleanup while the primary checkout is on another branch) and the
# REQ-772 base-branch test that must stay green.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch|TestPass5ComparesWithTheBranchCheckedOutInTheMainTree'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/cleanup/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-817 probe: 2 tests passed"
