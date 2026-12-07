---
id: REQ-840
title: 'Addendum: show the retired work-item count in the Kanban calendar'
status: completed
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
integration_at: 2026-12-07T14:03:14Z
review_at: 2026-12-07T14:13:42Z
remediation_at: 2026-12-07T14:14:02Z
re_review_at: 2026-12-07T14:19:32Z
kb_status: pending
commit: 040565fc7a4dd38a89e691701f6ce138cdb43249
heavy_verified_at: 2026-12-07T15:04:15Z
heavy_verified_revision: 3d1fab4b4dce9cdefd1ebb9b67db79a628c81403
completed_at: 2026-12-07T15:04:24Z
release_at: 2026-12-07T15:04:24Z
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
- **D-03 (Review fixes):** Use the existing `--ink-soft` token for the retired label to meet the normal-text contrast threshold in both themes. Cover a present-empty retirement file and remove redundant class and unused-global probe assertions. Daily counts and the cancelled style retain their previous implementation.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Read `_dev/primes/prime-kanban-board.md`, `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`, both dropped lesson files (`_dev/primes/lessons-kanban-board.md`, `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md`), `coding-guardrails.md`, REQ-778, `web/board-calendar.js`, `web/board.css`, `generate.go`, `serve.go`, and `retired_readers_test.go`. Approach: add `calendarSummaryBreakdown` in `web/board-calendar.js` called from `renderCalendar()` to append `<N> retired` from existing `boardData.retiredRequestNumbers` only when non-empty and unfiltered, add muted styling for `[data-status-group="retired"]` in `web/board.css`, and lock with two `TestJavaScriptBehavior*` tests in `retired_readers_test.go`.
- [x] **[APPLY]:** Committed RED tests (`1e1c74a3`) in `retired_readers_test.go` failing on the missing `2 retired` Calendar summary segment, then committed GREEN (`f569c4c1`) in `web/board-calendar.js` and `web/board.css` strictly within the 3 planned files.
- [x] **[UNIFY]:** Ran `git diff --stat 74a9259c..HEAD`, `git diff --check 74a9259c..HEAD`, `gofmt`, `go vet ./...`, the full `queue-kanban` Go + JS behavior suite (`ok 25.226s`), and `REQ-840-probe.sh` (`ok 0.731s`). Verified all 3 files: `retired_readers_test.go` (focused Node-executed Calendar render + live-refresh coverage, no skipped assertions), `web/board-calendar.js` (`calendarSummaryBreakdown` pure helper + `renderCalendar` call site, active-filter path untouched, daily rows untouched), `web/board.css` (muted `var(--ink-faint)` rule for `[data-status-group="retired"]`). No debug artifacts, no build outputs, no release or `do-work/` edits in worktree.

*Source: See UR-230 (show the retired work-item count in the Kanban calendar) for the verbatim request and screenshot.*

## Implementation Summary

**Files changed**

- `skills/do-work-board/tools/queue-kanban/web/board-calendar.js` (modified) — adds a retired REQ total to the unfiltered Calendar summary using the board payload.
- `skills/do-work-board/tools/queue-kanban/web/board.css` (modified) — styles the retired total with the theme's `--ink-soft` color.
- `skills/do-work-board/tools/queue-kanban/retired_readers_test.go` (modified) — checks Calendar rendering with generated board data and after a live-board payload refresh.

**What was done** The Calendar adds a repository-specific retired REQ count alongside its status totals when the payload carries retired REQs. Daily rows and the filtered match count retain their existing inputs.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

The merged-range qualification record is satisfied with zero findings for `4de4b18a204b24a5979e0a21a89cb4e82d5aa910..040565fc7a4dd38a89e691701f6ce138cdb43249`. The diff matches the three files in the hand-back, including the review fixes and contains no queue or release files.

- The unfiltered Calendar summary appends a visible, muted `N retired` segment using the existing board payload. Both static and live boards share the Calendar client.
- The payload supplies distinct retired REQ IDs separately from UR IDs. An absent, empty, or UR-only list yields no segment. An unreadable list also omits the segment and preserves the existing read warning.
- Rendering still uses the original day breakdown for daily totals and parsed live entries for cards. The filter branch retains its original match count. The live server's retired-file fingerprint invalidates the payload when its contents change and forces a reread on errors.

## Testing

**Repository gate** `bash _dev/tests/maintainer-verify.sh` exited 0 at both merges in the detached diagnostic checkout. The first run took 243 s at `6220af582816dde9a9d7fda1c2da0988b8597213`. The review-fix run took 239 s at `040565fc7a4dd38a89e691701f6ce138cdb43249`. Each ran 447 board and 1,167 CLI fast tests with both vet checks and all fast contracts. The request's `advance` record matched the final revision exactly.

**Focused tests** `bash do-work/runs/work-2026-12-07-133239/REQ-840-probe.sh` passed both Node tests via `advance` at both merges. At the final merge Go reported 1.532 s for the package, with tests taking 0.43 s and 0.23 s. The readable zero-byte fixture preserves omission without a read warning. Contrast measured 7.41:1 in dark and 5.69:1 in light mode for the corrected label.

**Red-green validation** Both tests were added in `retired_readers_test.go`. The integrator replayed the RED commit `1e1c74a3ce038a7899cef276b29955cc780b60e3` in 2 s and observed the expected failures. Builder GREEN `f569c4c15a00bed3bd9e236e47a4da186f6b8335` and the merge passed the same probe.

- `TestJavaScriptBehaviorCalendarSummaryShowsRetiredRequestCount` — RED lacked the `2 retired` segment. GREEN renders it, excludes the retired UR and duplicate REQ, and preserves daily cards, status totals, filtered text and read-warning behavior.
- `TestJavaScriptBehaviorCalendarRetiredCountUpdatesAfterLiveBoardRefresh` — RED lacked the segment after refreshing the payload. GREEN reflects changed retirement inputs and omits the count when the list becomes unreadable.

**Entry-point smoke checks** The built `queue-kanban generate` command emitted the merged Calendar client and correct payloads for populated, missing, present-empty and unreadable retirement lists. A loopback-only `queue-kanban serve` fixture returned updated `/board-data.js` on reload and preserved the unreadable-list warning. These checks used private fixtures.

**Heavy verification plan**

- Range `4de4b18a204b24a5979e0a21a89cb4e82d5aa910..040565fc7a4dd38a89e691701f6ce138cdb43249`.
- `queue-kanban-javascript` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`. skills/do-work-board/tools/queue-kanban/retired_readers_test.go matched subtree skills/do-work-board/tools/queue-kanban | skills/do-work-board/tools/queue-kanban/web/board-calendar.js matched subtree skills/do-work-board/tools/queue-kanban | skills/do-work-board/tools/queue-kanban/web/board.css matched subtree skills/do-work-board/tools/queue-kanban.
- `queue-kanban-browser` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`. skills/do-work-board/tools/queue-kanban/retired_readers_test.go matched subtree skills/do-work-board/tools/queue-kanban | skills/do-work-board/tools/queue-kanban/web/board-calendar.js matched subtree skills/do-work-board/tools/queue-kanban | skills/do-work-board/tools/queue-kanban/web/board.css matched subtree skills/do-work-board/tools/queue-kanban.
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work-board/tools/queue-kanban/retired_readers_test.go matched subtree skills | skills/do-work-board/tools/queue-kanban/web/board-calendar.js matched subtree skills | skills/do-work-board/tools/queue-kanban/web/board.css matched subtree skills.

**Shared browser verification repair** The first wave browser lane exited 1 in 111 s. The Page Fragment probe timed out on the DevTools transport. Four Timeline gesture and keyboard probes found no row in the zoomed window. Replaying all five at the pre-Calendar revision `4de4b18a204b24a5979e0a21a89cb4e82d5aa910` passed Page Fragment and reproduced the four Timeline failures. The four probes passed on the retained board branch in 5.540 s using a fixed fixture with overlapping work spans. The test-only wave merge `3d1fab4b4dce9cdefd1ebb9b67db79a628c81403` passed the full maintainer gate in 217 s. The Calendar implementation and held plan retain `040565fc7a4dd38a89e691701f6ce138cdb43249` with earlier merge `6220af582816dde9a9d7fda1c2da0988b8597213`. The Heavy Verification Result records the shared execution revision.

## Review

**Overall: 96%** | 2026-12-07T14:19:32Z

Codex GPT-6.2 Astra independently approved `4de4b18a204b24a5979e0a21a89cb4e82d5aa910..6220af582816dde9a9d7fda1c2da0988b8597213`. The two executable probes passed. The review traced Calendar tab, fragment, filter and reentry paths and independently exercised static generation and rendering. The integrator checked the review fixes at `040565fc7a4dd38a89e691701f6ce138cdb43249`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None.

**Minor findings and disposition**

- F1 (impact-user-visible) — Fixed the retired label contrast with `--ink-soft`. Contrast against the Calendar background measured 7.41:1 in dark and 5.69:1 in light mode, up from 4.08:1 and 4.40:1.
- F2 (impact-negligible) — Added a readable zero-byte retirement fixture and asserted that it produces no retired segment or read warning.
- F3 (impact-negligible) — Removed the redundant class assertion, duplicate Node lookup and unused retirement globals. The class selector, displayed counts, filter, chip and refresh assertions remain in the probes.
- F4 (impact-negligible) — Removed the stale CSS comment about the summary containing the same segments as a day label.

**Acceptance:** Pass — the independent review exercised implementation and local integration at the first merge. The integrator verified the review delta with contrast calculations, the focused probes and the full repository gate at the final merge. Consumer browser acceptance remains pending at Step 7.7.

**Restatement sweep:** Redefined the unfiltered Calendar summary to append a positive, distinct retired REQ total. The checked patch updates the existing Kanban product rule during finalization. The wave-end sweep is pending.

**Suggested testing:** The selected browser lane is held for the wave drain.

**Follow-ups created:** None. All four minor findings were corrected within the reviewed scope.

*Reviewed by review-work action*

**Wave-end disposition:** Gemini 4 Neon high accepted the unfiltered Calendar retired-work-item count in the wave-end sweep after the four prior review fixes. The existing Kanban product rule records the behavior. The browser and JavaScript results appear below. See `do-work/runs/work-2026-12-07-133239/REQ-841-review.md`.

## Heavy Verification Plan

- Range: `4de4b18a204b24a5979e0a21a89cb4e82d5aa910..040565fc7a4dd38a89e691701f6ce138cdb43249`
- `queue-kanban-javascript` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`
  - skills/do-work-board/tools/queue-kanban/retired_readers_test.go matched subtree skills/do-work-board/tools/queue-kanban
  - skills/do-work-board/tools/queue-kanban/web/board-calendar.js matched subtree skills/do-work-board/tools/queue-kanban
  - skills/do-work-board/tools/queue-kanban/web/board.css matched subtree skills/do-work-board/tools/queue-kanban
- `queue-kanban-browser` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`
  - skills/do-work-board/tools/queue-kanban/retired_readers_test.go matched subtree skills/do-work-board/tools/queue-kanban
  - skills/do-work-board/tools/queue-kanban/web/board-calendar.js matched subtree skills/do-work-board/tools/queue-kanban
  - skills/do-work-board/tools/queue-kanban/web/board.css matched subtree skills/do-work-board/tools/queue-kanban
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`
  - skills/do-work-board/tools/queue-kanban/retired_readers_test.go matched subtree skills
  - skills/do-work-board/tools/queue-kanban/web/board-calendar.js matched subtree skills
  - skills/do-work-board/tools/queue-kanban/web/board.css matched subtree skills

## Heavy Verification Result

- Target revision: `040565fc7a4dd38a89e691701f6ce138cdb43249`
- Execution revision: `3d1fab4b4dce9cdefd1ebb9b67db79a628c81403` (combined wave drain)
- `queue-kanban-javascript` — executed, exit 0, 7 s
- `queue-kanban-browser` — executed, exit 0, 45 s (Google Chrome 158.0.8127.108)
- `staged-skills` — executed, exit 0, 41 s

## Lessons Learned

- A missing retirement file and a readable zero-byte file produce the same Calendar summary. The focused probe now checks both and distinguishes them from an unreadable file by the warning.
- Check normal-sized status summaries against both board palettes. The shared faint token fell below 4.5:1 for the new label in both themes. The existing soft token clears the threshold.

## Timing

Observed 2026-12-07T13:33:12Z to 2026-12-07T14:19:01Z: 45m 49s total, 34m 37s attributed across 8 events, 11m 12s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 14m 40s | 2 |
| verification-gate | 8m 44s | 2 |
| planning | 6m 00s | 1 |
| review | 5m 00s | 1 |
| handback-merge | 13s | 2 |

Slowest stage: builder-work / builder worktree build, 10m 44s, outcome success.
Slowest command: verification-gate / repository gate and focused probe observation, 4m 25s, exit 0, bash (2 argv tokens).
