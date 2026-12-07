#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
test_log="$(mktemp)"
trap 'rm -f -- "$test_log"' EXIT

if ! go -C "$repo_root/skills/do-work/tools/do-work-cli" test -count=1 -v -timeout=25s \
    -run '^(TestQueueCommandsRejectRetiredOptions|TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim)$' \
    ./internal/lifecycleadvance > "$test_log" 2>&1; then
  cat "$test_log"
  exit 1
fi

cat "$test_log"
for test_name in \
    TestQueueCommandsRejectRetiredOptions \
    TestQueueCommandsRejectRetiredOptions/next \
    TestQueueCommandsRejectRetiredOptions/advance \
    TestQueueCommandsRejectRetiredOptions/advance_saved_member \
    TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim; do
  grep -Eq -- "^[[:space:]]*--- PASS: ${test_name} \\(" "$test_log"
done
test "$(grep -Ec '^[[:space:]]*--- PASS:' "$test_log")" -eq 5
