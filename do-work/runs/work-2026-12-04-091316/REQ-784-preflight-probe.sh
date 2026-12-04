#!/usr/bin/env bash
# REQ-784 pre-build baseline: the existing tests of the finalization functions this
# REQ changes (release guard, manifest validation, auto-manifest). Expected green at base.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

existing_tests=(
  TestReleaseRefusedWhenTheImplementationShipsNothing
  TestReleaseGuardPreservesExactSuppliedCommitPaths
  TestReleaseGuardReadsAMergeByItsFirstParent
  TestReleaseGuardUsesCommitPathsUnderPrimaryCommitProvenance
  TestReleaseGuardIgnoresARepositoryWithoutAModuleDeclaration
  TestReleaseGuardDistinguishesFunctionalManifestEdits
  TestReleaseGuardKeepsCommentedTOMLSectionsDistinct
  TestValidateManifestRequiresExplicitProvenanceMode
  TestFinalizeAutoManifestEmitsAManifestFinalizeAccepts
  TestFinalizeAutoManifestRefusesAStagedPathBeforeAnyJournal
  TestFinalizeAutoManifestRefusesWithoutAMessageFile
  TestFinalizeAutoManifestRefusesAStaleReleaseVersionBeforeWriting
)
selection="^($(IFS='|'; printf '%s' "${existing_tests[*]}"))\$"

if ! output="$(go test -count=1 -v -run "$selection" ./internal/finalization/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${existing_tests[@]}"; do
  if ! grep -Eq "^--- PASS: $test_name \\(" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done
printf 'REQ-784 pre-flight probe PASS (%s existing tests)\n' "${#existing_tests[@]}"
