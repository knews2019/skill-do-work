#!/usr/bin/env bash
# REQ-805 GREEN probe: the board verify finish-gap line ignores a future-dated
# completion stamp (T5) and the four REQ-796 finish-gap tests still pass.
set -euo pipefail
top=$(git rev-parse --show-toplevel)
cd "$top/skills/do-work-board/tools/queue-kanban"
names='TestVerifyFinishGapReportsOnceWhenClaimsWaitAndNothingFinishes|TestVerifyFinishGapSilentWithoutClaims|TestVerifyFinishGapSilentForTheFirstClaimAfterAQuietNight|TestVerifyFinishGapAndClaimSilentOnAHealthyDay|TestVerifyFinishGapIgnoresAFutureDatedCompletion'
output=$(go test -count=1 -v -run "^(${names})\$" . 2>&1) || { printf '%s\n' "$output"; echo "FAIL: go test exited non-zero"; exit 1; }
for name in ${names//|/ }; do
  grep -q -- "--- PASS: ${name} " <<<"$output" || { printf '%s\n' "$output"; echo "FAIL: no PASS line for ${name}"; exit 1; }
done
echo "PASS: REQ-805 finish-gap T1-T5"
