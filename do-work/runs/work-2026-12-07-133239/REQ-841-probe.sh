#!/usr/bin/env bash
set -euo pipefail

export PATH="/Library/Developer/CommandLineTools/usr/bin:$PATH"
export GOFLAGS=-p=2 GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
test_names=(
  TestFinalizationRefusesProtectedPreimages
  TestAutoManifestRefusesProtectedExtraPath
  TestFinalizationPreservesExcludedSecretBesideArchiveAddition
  TestReviewPreparedIdentityIncludesAdditionsAndDeletionsWithoutChangingIndex
  TestReviewRecoveryRecognizesTrackedAndNewFilesBeforePrimaryPhasePersisted
  TestFinalizationArchivesCredentialNamedRequest
  TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside
  TestInventoryRequestRecordNames
  TestInventoryMatchesRetainedSecretOriginAndAmbiguityMatrix
)
test_pattern="$(IFS='|'; printf '%s' "${test_names[*]}")"
output="$(go test -count=1 -timeout=30s -v -run "^(${test_pattern})$" ./internal/corehelpers ./internal/finalization)" || {
  printf '%s\n' "$output"
  exit 1
}
printf '%s\n' "$output"
for name in "${test_names[@]}"; do
  grep -Fq -- "--- PASS: $name (" <<<"$output" || exit 1
done
