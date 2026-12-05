#!/usr/bin/env bash
# REQ-811 GREEN probe: the new report-only lock-in test. A report-only audit of an
# unrepairable archived stamp must end with outcome findings; a clean archive with success.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_name='TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp'
output=$(go test -count=1 -v -run "^${test_name}\$" ./internal/corehelpers/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
  printf '%s\n' "$output"
  echo "missing PASS line for ${test_name}" >&2
  exit 1
fi
echo "REQ-811 probe: 1 test passed"
