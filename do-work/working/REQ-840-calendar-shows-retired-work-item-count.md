---
id: REQ-840
title: 'Addendum: show the retired work-item count in the Kanban calendar'
status: claimed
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

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed prime_files and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run git diff --stat and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: See UR-230 (show the retired work-item count in the Kanban calendar) for the verbatim request and screenshot.*
