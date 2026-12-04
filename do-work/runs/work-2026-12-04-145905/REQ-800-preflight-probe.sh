#!/usr/bin/env bash
# REQ-800 pre-build baseline: the existing corehelpers tests of the backticked
# path readers (scope-drift, qualify, association). All must pass at main HEAD.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
cd "$repository_root/skills/do-work/tools/do-work-cli"
test_names='TestAssociationParserRetainsEveryClosedToken|TestQualificationTreatsMovedMarkerAsWarningAndOrdersPaths|TestQualificationReporterLibraryRenameAndBinaryBoundaries|TestQualifyImplementationSummarySectionNotFound|TestQualifyImplementationSummaryListsNoBacktickedPaths|TestAssociationSkipsUnparseableSummaryAndKeepsWalking|TestGenericAssociationNeverOwnsSharedDoWorkMetadata'
output=$(go test -count=1 -v -run "^(${test_names})\$" ./internal/corehelpers/ 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
echo "REQ-800 pre-flight baseline: 7 tests passed"
