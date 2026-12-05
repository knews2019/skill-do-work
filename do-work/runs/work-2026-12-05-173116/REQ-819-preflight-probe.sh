#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
output=$(go test -count=1 -v -run '^(TestDeferGateCreatePublishesOneAtomicDependencyLifecycle|TestDeferGateCreateRefusesRetiredRepairID|TestDeferGateLegacyReservationAliasBlocksCreate)$' ./internal/publication/)
printf '%s\n' "$output"
grep -q '^--- PASS: TestDeferGateCreatePublishesOneAtomicDependencyLifecycle ' <<<"$output"
grep -q '^--- PASS: TestDeferGateCreateRefusesRetiredRepairID ' <<<"$output"
grep -q '^--- PASS: TestDeferGateLegacyReservationAliasBlocksCreate ' <<<"$output"

output=$(go test -count=1 -v -run '^(TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts|TestCollisionEvidenceNormalizesNumericFrontmatterIdentity)$' ./internal/repositorymodel/)
printf '%s\n' "$output"
grep -q '^--- PASS: TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts ' <<<"$output"
grep -q '^--- PASS: TestCollisionEvidenceNormalizesNumericFrontmatterIdentity ' <<<"$output"
