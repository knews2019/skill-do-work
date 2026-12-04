#!/usr/bin/env bash
# GREEN probe for REQ-806: the live cache hit rebuilds Recently done and future-stamp flags.
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
cd "$root/skills/do-work-board/tools/queue-kanban"
output="$(go test -count=1 -v -run 'TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags|TestServeMtimeCacheRefreshesTimelineAgainstCurrentTime' . 2>&1)"
for name in TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags TestServeMtimeCacheRefreshesTimelineAgainstCurrentTime; do
  grep -q -- "--- PASS: $name " <<<"$output" || { echo "missing PASS: $name"; echo "$output"; exit 1; }
done
echo "probe ok"
