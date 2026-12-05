#!/usr/bin/env bash
# REQ-811 pre-build baseline: the existing non-heavy corehelpers test that runs the
# timestamp command path (runTimestampCommand). It must pass at main HEAD. The
# text/JSON command matrix test is heavy-only and skips here, so it is not named.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestDryRunSurfacesDoNotMutateBaselineDownloadOrTimestamps'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/corehelpers/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-811 pre-flight baseline: 1 test passed"
