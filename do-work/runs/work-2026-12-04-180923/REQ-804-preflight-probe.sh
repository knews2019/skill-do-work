#!/usr/bin/env bash
# REQ-804 pre-build baseline: the existing static gallery tests that render the
# sample-designs section, the month groups and the search script. All must pass
# at main HEAD.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestAIReportGalleryOpensOnRepositoryReportsBeforeSamples|TestAIReportGalleryGroupsReportsByMonthNewestFirst|TestAIReportGalleryShowsWorkedReportsAndKeepsProjectSamples|TestAIReportGalleryPageLinksLatestRealReportsAndAssets'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/toolboxcommands/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-804 pre-flight baseline: 4 tests passed"
