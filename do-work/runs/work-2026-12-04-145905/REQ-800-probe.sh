#!/usr/bin/env bash
# REQ-800 GREEN probe: the path-rule table through qualify (pins VERSION,
# os.Lstat, 0.335.28, and the REQ's mixed path-and-identifier bullet), and
# scope-drift ignoring REQ-792's archived Scope identifiers. Each named test must print a
# PASS line; a skip is not a pass. Expected to fail at base, where these tests
# do not exist yet.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
if grep -n 'func firstBacktickedPaths' internal/corehelpers/checks.go; then
  echo "the unused first-token reader is still defined" >&2
  exit 1
fi
test_names='TestBacktickedTokenIsPathOnlyWithSlashExtensionOrRootFile|TestScopeDriftIgnoresBacktickedIdentifiersInScope'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/corehelpers/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
if grep -q -- "--- SKIP:" <<<"$output"; then
  printf '%s\n' "$output"
  echo "a REQ-800 test skipped; a skip is not a pass" >&2
  exit 1
fi
echo "REQ-800 GREEN probe: 2 tests passed"
