#!/usr/bin/env bash
# REQ-790 GREEN probe: the new tests that pin "finalize --auto-manifest refuses a bad
# earlier merge as FINALIZATION-AUTO-INPUT before its dry run", the unresolved-hex
# validator subtest and the earlier-merge release-metadata guard test, plus a structural
# check that the provenance switch exists once and both entry paths call it.
# Expected to FAIL at the base commit: the new tests and subtest do not exist yet.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

top_level_tests='TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun|TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata|TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine'
if ! output="$(go test -count=1 -v -run "^($top_level_tests)$" ./internal/finalization/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi

required_passes=(
  'TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun'
  'TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun/non-hex_earlier_merge'
  'TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun/valid-hex_earlier_merge_that_names_no_commit'
  'TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun/primary_commit_provenance_with_an_earlier_merge'
  'TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata'
  'TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata/version-only_package.json_edit'
  'TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata/dependency_change_in_package.json'
  'TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine'
  'TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine/valid-hex_entry_that_names_no_commit'
)
for test_name in "${required_passes[@]}"; do
  if ! grep -qF -- "--- PASS: $test_name (" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done

# One provenance validator (D-02): the switch's refusal text exists once in production
# code, and both entry paths call validateProvenance.
switch_count="$(grep -rlF --include='*.go' --exclude='*_test.go' 'primary_commit provenance forbids earlier_merge_hashes' internal/finalization || true)"
if [ "$switch_count" != "internal/finalization/finalization_journal.go" ]; then
  printf 'the provenance refusal text is not defined exactly once in finalization_journal.go: %s\n' "$switch_count" >&2
  exit 1
fi
for caller_file in internal/finalization/finalization_journal.go internal/finalization/finalization_auto_manifest.go; do
  if ! grep -qF 'validateProvenance(repositoryRoot, manifest)' "$caller_file"; then
    printf '%s does not call validateProvenance\n' "$caller_file" >&2
    exit 1
  fi
done
printf 'REQ-790 probe PASS (%s named PASS lines, one provenance validator)\n' "${#required_passes[@]}"
