#!/usr/bin/env bash
# REQ-814 GREEN probe: the new capture lock-in tests. A new REQ number that a REQ file
# (any folder, any width, filename or frontmatter id) or the retired list holds is
# refused before any write; an unreadable retired list refuses; addenda and folds pass.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestCaptureRefusesNumberHeldByRequestWithoutMarker|TestCaptureRefusesRetiredRequestNumber|TestCaptureRefusesWhenRetiredListUnreadable|TestCaptureAllowsAddendumAndFoldForHeldNumber'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/publication/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-814 probe: 4 tests passed"
