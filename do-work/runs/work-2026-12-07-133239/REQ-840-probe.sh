#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/skills/do-work-board/tools/queue-kanban"
output=$(QUEUE_KANBAN_JAVASCRIPT_PROBES=on go test -count=1 -v -run '^(TestJavaScriptBehaviorCalendarSummaryShowsRetiredRequestCount|TestJavaScriptBehaviorCalendarRetiredCountUpdatesAfterLiveBoardRefresh)$' .) || { echo "$output"; exit 1; }
echo "$output"
for name in TestJavaScriptBehaviorCalendarSummaryShowsRetiredRequestCount TestJavaScriptBehaviorCalendarRetiredCountUpdatesAfterLiveBoardRefresh; do
  grep -Fq -- "--- PASS: $name " <<<"$output"
done
