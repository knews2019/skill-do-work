---
id: REQ-840
title: 'Addendum: show the retired work-item count in the Kanban calendar'
status: claimed
builder_handback_at: 2026-12-07T13:43:56Z
dispatch_at: 2026-12-07T13:33:12Z
route: A
created_at: 2026-12-07T13:27:27Z
user_request: UR-230
addendum_to: REQ-778
domain: frontend
prime_files: [_dev/primes/prime-kanban-board.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-07T13:38:45Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-07T13:32:13Z
---
# Show the Retired Work-Item Count in the Kanban Calendar

## What
Show how many work items have been retired in the Calendar view's summary, alongside the existing status totals or retirement notice. Read the count for the repository being displayed; the screenshot's project and numbers are examples, not constants.

## Prior Implementation

REQ-778 (archive readers treat retired IDs as resolved), commit 6f65b3d737709ea9504198e82c3449fa0c2c9eb9, added separate retired REQ and UR number sets to board data, retirement-aware references, live-cache invalidation and retention notices in Calendar, Durations and Timeline. The Calendar currently explains the omission but gives no retired total. Relevant surfaces include `skills/do-work-board/tools/queue-kanban/web/board-calendar.js`, `web/template.html`, board data generation and `retired_readers_test.go`. This request extends the Calendar summary; retired cards remain absent from daily rows.

## Requirements

- Display a clearly labelled retired work-item count in the Calendar summary.
- Count retired REQ work items, not parent UR groups; use existing retirement data and preserve its distinction between an empty and unreadable retirement list.
- Keep existing status totals and daily cards accurate. Rebuilding or refreshing the board after retirement must update the displayed count.

## Red-Green Proof

**RED prompt/case:** Use the existing board fixture and JavaScript test harness with two distinct retired REQ IDs and one retired UR ID. Render the Calendar summary and assert a visible total of two retired work items. The current view only shows the generic retirement notice, so this assertion fails.

**GREEN when:** The Calendar displays the correct retired count, excludes UR entries from that count and does not create retired daily cards. An empty retirement list has no phantom retired items. Existing retirement-reader and Calendar tests continue to pass. Candidate test homes: `skills/do-work-board/tools/queue-kanban/retired_readers_test.go` and `javascript_behavior_c_test.go`.

**Validation:** Inferred during capture from the user's request and supplied screenshot. No implementation tests were run during capture.

## Assets

- `do-work/user-requests/UR-230/assets/REQ-840-screenshot-1-calendar-retired-count.png`

The screenshot shows the Calendar view headed “Queue activity, by day” for a consumer project whose displayed name starts with glw-game-find-the-differen. Its summary shows 1634 done, 83 with issues, 3 claimed, 44 pending, 1 needs answers, 4 blocked, 2 failed and 76 cancelled. Beneath the totals is a notice that retired requests are not shown and their records are in history, listed in do-work/archive/retired.md. No retired count appears. An “Up next / In the queue” section precedes dated rows for 7 and 6 December 2026. Cards use status colors and the daily rows show status subtotals. The screenshot is UI evidence from another repository, not a source for this repository's totals.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-kanban-board.md` — 10,000 tokens; relevant to Calendar views and board payload inputs. Partial family coverage prevents targeted selection; exceeds the 2,000-token budget.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — 10,000 tokens; relevant to board UI and retirement data. Partial family coverage prevents targeted selection; exceeds the 2,000-token budget.

## Decisions

- **D-01 (Calendar retired summary placement and empty/unreadable handling):** Render the retired REQ total inside `#calendar-summary` via a pure `calendarSummaryBreakdown(entries, retiredNumbers)` helper called by `renderCalendar()` when `!hasActiveFilters()`, appending `{ group: "retired", label: "retired", count: retiredCount }` (`<span class="calendar-count-part" data-status-group="retired">N retired</span>`, styled muted like `cancelled` in `web/board.css`) only when `boardData.retiredRequestNumbers` is a non-empty array. This reuses the existing Go payload (`boardData.retiredRequestNumbers` already excludes UR entries and is omitted when `retired.md` is empty or unreadable, while `board.Warnings` still carries unreadable-file errors), leaves daily row counts/cards untouched, leaves `template.html` and Durations/Timeline untouched, and preserves `"N of M REQs match the current filters"` when filters are active.
- **D-02 (Fixed GREEN probe test names):** `TestJavaScriptBehaviorCalendarSummaryShowsRetiredRequestCount` and `TestJavaScriptBehaviorCalendarRetiredCountUpdatesAfterLiveBoardRefresh` in `skills/do-work-board/tools/queue-kanban/retired_readers_test.go` (prefixed `TestJavaScriptBehavior` so the fast Go lane excludes them and the heavy JS lane runs them).

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Read `_dev/primes/prime-kanban-board.md`, `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`, both dropped lesson files (`_dev/primes/lessons-kanban-board.md`, `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md`), `coding-guardrails.md`, REQ-778, `web/board-calendar.js`, `web/board.css`, `generate.go`, `serve.go`, and `retired_readers_test.go`. Approach: add `calendarSummaryBreakdown` in `web/board-calendar.js` called from `renderCalendar()` to append `<N> retired` from existing `boardData.retiredRequestNumbers` only when non-empty and unfiltered, add muted styling for `[data-status-group="retired"]` in `web/board.css`, and lock with two `TestJavaScriptBehavior*` tests in `retired_readers_test.go`.
- [x] **[APPLY]:** Committed RED tests (`1e1c74a3`) in `retired_readers_test.go` failing on the missing `2 retired` Calendar summary segment, then committed GREEN (`f569c4c1`) in `web/board-calendar.js` and `web/board.css` strictly within the 3 planned files.
- [x] **[UNIFY]:** Ran `git diff --stat 74a9259c..HEAD`, `git diff --check 74a9259c..HEAD`, `gofmt`, `go vet ./...`, the full `queue-kanban` Go + JS behavior suite (`ok 25.226s`), and `REQ-840-probe.sh` (`ok 0.731s`). Verified all 3 files: `retired_readers_test.go` (focused Node-executed Calendar render + live-refresh coverage, no skipped assertions), `web/board-calendar.js` (`calendarSummaryBreakdown` pure helper + `renderCalendar` call site, active-filter path untouched, daily rows untouched), `web/board.css` (muted `var(--ink-faint)` rule for `[data-status-group="retired"]`). No debug artifacts, no build outputs, no release or `do-work/` edits in worktree.

*Source: See UR-230 (show the retired work-item count in the Kanban calendar) for the verbatim request and screenshot.*
