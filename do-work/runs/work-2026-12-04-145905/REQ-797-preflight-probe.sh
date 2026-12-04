#!/usr/bin/env bash
# REQ-797 pre-build baseline: the existing gallery tests whose markup pins and
# regeneration paths this REQ changes. All must pass at main HEAD.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestAIReportGalleryOpensOnRepositoryReportsBeforeSamples|TestUnusableInstalledLayoutPreservesGeneratedGallery|TestAIReportGalleryPageLinksLatestRealReportsAndAssets|TestAIReportGalleryEmptyListWritesNothingAndSourceCanCreatePage|TestAIReportGalleryDiscoversGeneratedAndLegacyPreviews|TestAIReportGalleryShowsWorkedReportsAndKeepsProjectSamples'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/toolboxcommands/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-797 pre-flight baseline: 6 tests passed"
