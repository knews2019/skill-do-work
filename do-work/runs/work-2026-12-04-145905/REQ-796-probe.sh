#!/usr/bin/env bash
# REQ-796 GREEN probe: the four finish-gap tests (T1 the 13:50 state with a
# cancelled ticket that must not reset the clock, T2 no claim, T3 the morning
# case, T4 the healthy day) and the C7 guide label. Each named test must print
# a PASS line; a skip is not a pass. Expected to fail at base, where these
# tests do not exist yet.
set -euo pipefail
repository_root=$(git rev-parse --show-toplevel)
if grep -n 'claim past 3 hours' "$repository_root/skills/do-work/docs/status-guide.md"; then
  echo "status guide still names the 3-hour number" >&2
  exit 1
fi
cd "$repository_root/skills/do-work-board/tools/queue-kanban"
test_names='TestVerifyFinishGapReportsOnceWhenClaimsWaitAndNothingFinishes|TestVerifyFinishGapSilentWithoutClaims|TestVerifyFinishGapSilentForTheFirstClaimAfterAQuietNight|TestVerifyFinishGapAndClaimSilentOnAHealthyDay'
output=$(go test -count=1 -v -run "^(${test_names})\$" . 2>&1) || { printf '%s\n' "$output"; exit 1; }
for test_name in ${test_names//|/ }; do
  if ! grep -q -- "--- PASS: ${test_name} " <<<"$output"; then
    printf '%s\n' "$output"
    echo "missing PASS line for ${test_name}" >&2
    exit 1
  fi
done
if grep -q -- "--- SKIP:" <<<"$output"; then
  printf '%s\n' "$output"
  echo "a REQ-796 test skipped; a skip is not a pass" >&2
  exit 1
fi
echo "REQ-796 GREEN probe: 4 tests passed"
