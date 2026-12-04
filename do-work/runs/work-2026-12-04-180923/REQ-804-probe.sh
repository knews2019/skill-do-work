#!/usr/bin/env bash
# REQ-804 GREEN probe: the sample-designs group markup test, plus the heavy
# browser test that in-page links open their closed group. The heavy test must
# PASS, never SKIP: it needs DO_WORK_HEAVY_TESTS=1 and a Chromium browser.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestAIReportGallerySampleDesignsCollapseLikeMonthGroups|TestAIReportGalleryInPageLinksOpenTheirGroup|TestAIReportGallerySearchFiltersMonthGroups'
output=$(DO_WORK_HEAVY_TESTS=1 go test -count=1 -v -run "^(${test_names})\$" ./internal/toolboxcommands/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-804 GREEN probe: 3 tests passed"
