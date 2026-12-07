# REQ-840 Hand-Back

- **Route:** A (pre-flight recorded: no — Route A skips pre-flight per `PLAN-AND-BUILD-GUIDE.md`)
- **Worktree:** `/Users/t2/.t3/worktrees/skill-do-work2/t3-7bd290b2-26efdaed9901c8cf`
- **Branch:** `t3/kanban-retired-count`
- **Base commit:** `74a9259c`
- **Branch tip:** `f569c4c15a00bed3bd9e236e47a4da186f6b8335`
- **GREEN probe:** `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-840-probe.sh`

## Commits

1. `1e1c74a3ce038a7899cef276b29955cc780b60e3` — `[REQ-840] Add failing Calendar retired work-item count tests (RED)`
2. `f569c4c15a00bed3bd9e236e47a4da186f6b8335` — `[REQ-840] Show retired work-item count in Kanban Calendar summary (GREEN)`

## Files

Exact file manifest changed in worktree (`git diff --stat 74a9259c..HEAD`, 3 files, +340/-2):

- `skills/do-work-board/tools/queue-kanban/web/board-calendar.js` (modify, +18/-1) — added `calendarSummaryBreakdown(entries, retiredNumbers)` and wired `renderCalendar()` to pass `boardData.retiredRequestNumbers` on the unfiltered summary path, leaving `calendarDayBreakdown`, daily rows, and the active-filter summary unchanged.
- `skills/do-work-board/tools/queue-kanban/web/board.css` (modify, +2/-1) — styled `.calendar-count-part[data-status-group="retired"]` with `color: var(--ink-faint)` alongside `cancelled`.
- `skills/do-work-board/tools/queue-kanban/retired_readers_test.go` (modify, +320/-0) — added `TestJavaScriptBehaviorCalendarSummaryShowsRetiredRequestCount` and `TestJavaScriptBehaviorCalendarRetiredCountUpdatesAfterLiveBoardRefresh` plus shared `runCalendarRenderProbe` helper.

ROOT metadata/run files written (uncommitted in ROOT per write boundary):

- `do-work/working/REQ-840-calendar-shows-retired-work-item-count.md` (persisted canonical `estimate:`, added `## Decisions`, checked off `## AI Execution State (P-A-U Loop)`)
- `do-work/runs/work-2026-12-07-133239/REQ-840-probe.sh`
- `do-work/runs/work-2026-12-07-133239/REQ-840-progress.log`
- `do-work/runs/work-2026-12-07-133239/REQ-840-handback.md`

## Scope changes

None. Used existing `boardData.retiredRequestNumbers` without changing Go board data generation, `web/template.html`, Durations, Timeline, release files, or `do-work/` paths in the worktree.

## Red-green evidence

- **RED (`1e1c74a3`):** Executed `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-840-probe.sh` before production edits. Both tests executed in Node (not skipped) and failed for the stated reason:
  - `TestJavaScriptBehaviorCalendarSummaryShowsRetiredRequestCount`: `unfiltered retired summary parts = [{Group:done Text:1 done ClassName:calendar-count-part} {Group:pending Text:1 pending ClassName:calendar-count-part}], want [... {Group:retired Text:2 retired ClassName:calendar-count-part}]` (`0.06s`)
  - `TestJavaScriptBehaviorCalendarRetiredCountUpdatesAfterLiveBoardRefresh`: `after retirement summary parts = [{Group:pending Text:1 pending ClassName:calendar-count-part}], want [{Group:pending Text:1 pending ClassName:calendar-count-part} {Group:retired Text:2 retired ClassName:calendar-count-part}]` (`0.12s`)
- **GREEN (`f569c4c1`):** Re-executed `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-840-probe.sh` on clean worktree after GREEN commit. Both tests printed `--- PASS:` and exited 0 (`ok 0.731s`; `0.31s` + `0.18s`).

## Verification

All commands executed in worktree `/Users/t2/.t3/worktrees/skill-do-work2/t3-7bd290b2-26efdaed9901c8cf` (no `_dev/tests/maintainer-verify.sh`, no push):

1. `cd skills/do-work-board/tools/queue-kanban && go vet ./...` — PASS (exit 0)
2. `cd skills/do-work-board/tools/queue-kanban && QUEUE_KANBAN_JAVASCRIPT_PROBES=on QUEUE_KANBAN_BROWSER_PROBES=off go test -count=1 -run '^(TestBuildBoardTreatsRetired|...|TestLiveTreeCalendar)' .` — PASS (`ok 1.499s`)
3. `cd skills/do-work-board/tools/queue-kanban && QUEUE_KANBAN_JAVASCRIPT_PROBES=on QUEUE_KANBAN_BROWSER_PROBES=off DO_WORK_GO_TEST_EXCLUDE_PREFIXES=TestBrowserBehavior go test -count=1 .` — PASS (`ok 25.226s`, covers entire `queue-kanban` Go + JS behavior suite including `TestTemplateStatesRetentionWindowInHistoryViews`, `TestBoardJavaScriptAssemblyStructure`, `TestJavaScriptBehaviorCalendarDayBreakdownGroupsStatuses`, and all `retired_readers_test.go` cases)
4. `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-840-probe.sh` (post-GREEN clean tree) — PASS (`ok 0.731s`, asserts `--- PASS:` for both fixed `TestJavaScriptBehavior*` tests)
5. `git diff --check 74a9259c..HEAD` — PASS (exit 0, no whitespace issues)
6. `prime-kanban-board.md` / `prime-do-kanban.md` rules applied:
   - Embedded `web/` assets (`web/board-calendar.js`, `web/board.css`) require rebuilding `queue-kanban` at runtime (`serve`/`generate` share the embedded bundle); no compiled `queue-kanban` binary or `build/` artifact was committed.
   - Versioning is folded into the skill (`CHANGELOG.md`/`VERSION` untouched in worktree; left to integrator).
   - Parser/schema/column bucketing (`model.go`, `generate.go`, `testing.go`) untouched — existing `retiredRequestNumbers` payload field reused without schema drift.

## P-A-U

- **[PLAN]:** Read `_dev/primes/prime-kanban-board.md`, `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`, `_dev/primes/lessons-kanban-board.md`, `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md`, `coding-guardrails.md`, REQ-778, `web/board-calendar.js`, `web/board.css`, `generate.go`, `serve.go`, and `retired_readers_test.go`. Planned a 3-file change adding `calendarSummaryBreakdown` in `web/board-calendar.js`, muted styling in `web/board.css`, and two `TestJavaScriptBehavior*` tests in `retired_readers_test.go`.
- **[APPLY]:** Committed RED tests (`1e1c74a3`), then committed GREEN implementation (`f569c4c1`) strictly within the 3 planned files.
- **[UNIFY]:** Reviewed `git diff --stat 74a9259c..HEAD` and full diff; ran `gofmt`, `git diff --check`, `go vet ./...`, full `queue-kanban` Go+JS test suite, and the GREEN probe. Verified all 3 changed files (`web/board-calendar.js`, `web/board.css`, `retired_readers_test.go`) contain no debug artifacts, no unrelated edits, no build outputs, and clean git status.

## Decisions

- **D-01 (Calendar retired summary placement and empty/unreadable handling):** Render the retired REQ total inside `#calendar-summary` via `calendarSummaryBreakdown(entries, retiredNumbers)` called from `renderCalendar()` only when `!hasActiveFilters()`, appending `{ group: "retired", label: "retired", count: retiredCount }` (`<span class="calendar-count-part" data-status-group="retired">N retired</span>`, styled muted like `cancelled`) only when `boardData.retiredRequestNumbers` is a non-empty array. Reuses the existing Go payload (which already deduplicates REQ numbers, separates `retiredUserRequestNumbers`, omits `retiredRequestNumbers` on empty/unreadable lists, and emits `board.Warnings` on unreadable `retired.md`), leaves daily rows and `web/template.html` untouched, and preserves `"N of M REQs match the current filters"` when filters are active.
- **D-02 (Fixed GREEN probe test names):** `TestJavaScriptBehaviorCalendarSummaryShowsRetiredRequestCount` and `TestJavaScriptBehaviorCalendarRetiredCountUpdatesAfterLiveBoardRefresh` in `retired_readers_test.go`, named with `TestJavaScriptBehavior` prefix so the fast Go lane (`DO_WORK_GO_TEST_EXCLUDE_PREFIXES=TestJavaScriptBehavior,TestBrowserBehavior`) excludes them cleanly and the heavy JS lane (`-run '^TestJavaScriptBehavior'`) executes both.

## Discovered Tasks

None.

## Integration seams

Run members: REQ-838 (CLI inventory/finalization/docs) and REQ-840 (`skills/do-work-board/tools/queue-kanban/` frontend + tests). Zero shared production files or test files. Note for integrator: `REQ-840-probe.sh` sets `QUEUE_KANBAN_JAVASCRIPT_PROBES=on` and requires `node` on `PATH` (passes in ~0.7s).

## Proposed CHANGELOG entry

- **Calendar summary displays retired work-item count** (REQ-840): The Kanban board's Calendar summary now appends `<N> retired` alongside existing status totals when the repository has retired REQ records, excluding retired UR groups, keeping retired cards out of daily rows, preserving active-filter summaries, and updating on rebuild or live refresh.
  - What changes for an installed copy: Rebuilding or running `do-work-board board` / `do-work-board static` shows the repository's retired REQ work-item total in the Calendar summary line (and omits it when no REQs are retired or `do-work/archive/retired.md` is unreadable).

## Proposed lesson

none

## Lessons read

Both dropped lesson files from REQ-840 were read in full prior to editing:

- `_dev/primes/lessons-kanban-board.md`: consulted `[family: cache-fingerprint-inventory]` (REQ-778 — live cache invalidation on `retired.md`), `[family: hidden-panel-listener-guard]` (REQ-682 — probe must assert `--- PASS:` lines because JS probes skip silently without `QUEUE_KANBAN_JAVASCRIPT_PROBES=on`), `[REQ-305]` (drive `renderCalendar()` call site rather than only calling a pure helper directly).
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md`: consulted `0.218.0` (calendar entries carry every in-tree REQ in render order; `calendarDayBreakdown` non-zero status group convention) and `[family: unknown-reads-as-clean]` (REQ-458 — unreadable state must not fabricate a clean/zero count).
