#!/usr/bin/env bash
# REQ-797 GREEN probe: the four browser-free gallery tests (C1 Markdown text
# preview, C2 placeholder cover, G1-G3 month groups with C4/C5 markup, C3
# regeneration without a browser). Each named test must print a PASS line; a
# skip is not a pass. The two heavy browser tests are not named here. Expected
# to fail at base, where these tests do not exist yet.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestAIReportGalleryMarkdownCardShowsTextPreview|TestAIReportGalleryHTMLCardWithoutPreviewShowsPlaceholder|TestAIReportGalleryGroupsReportsByMonthNewestFirst|TestAIReportGalleryRegenerationReportsMissingPreviewsWithoutBrowser'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/toolboxcommands/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
if grep -q -- "--- SKIP:" <<<"$output"; then
  printf '%s\n' "$output"
  echo "a REQ-797 test skipped; a skip is not a pass" >&2
  exit 1
fi
echo "REQ-797 GREEN probe: 4 tests passed"
