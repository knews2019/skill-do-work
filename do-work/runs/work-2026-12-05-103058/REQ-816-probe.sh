#!/usr/bin/env bash
# REQ-816 GREEN probe: FindRepositoryRoot and ReserveNextRequestID are absent from do-work-cli and discovery tests pass by name.
set -euo pipefail
top="$(git rev-parse --show-toplevel)"
cd "$top/skills/do-work/tools/do-work-cli"
matches="$(grep -rn -E 'FindRepositoryRoot|ReserveNextRequestID' . || true)"
if [ -n "$matches" ]; then
  printf 'deleted symbol still present:\n%s\n' "$matches"
  exit 1
fi
output="$(go test -count=1 -v -run '^(TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts|TestDiscoverRepositoryRefusesUnreadableRetiredFile)$' ./internal/repositorymodel/ 2>&1)" || { printf '%s\n' "$output"; exit 1; }
for name in TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts TestDiscoverRepositoryRefusesUnreadableRetiredFile; do
  if ! grep -q -- "--- PASS: $name " <<<"$output"; then
    printf 'missing PASS line for %s\n%s\n' "$name" "$output"
    exit 1
  fi
done
printf 'REQ-816 probe: deleted symbols absent and 2 tests passed\n'
