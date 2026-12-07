# REQ-840 review · Calendar retired work-item total

**Approve.** The unfiltered Calendar shows the displayed repository’s distinct retired REQ total beside its status totals. Retired URs add nothing, daily cards remain accurate, and the total changes when the data is rebuilt. The new label’s contrast is the only user-visible finding.

Route A. Reviewed the full first-parent range `4de4b18a204b24a5979e0a21a89cb4e82d5aa910..6220af582816dde9a9d7fda1c2da0988b8597213`. The UR-230 screenshot shows the unfiltered summary and a separate retention notice. Its counts are examples. All three REQ criteria are delivered. The builder recorded placement, filter behavior and test selection, and checked all three execution boxes.

### Acceptance and entry paths

| Path | Evidence at the merge |
| --- | --- |
| Static generate, first Calendar render and rebuild | **Executed.** Built the CLI and regenerated a scratch board four times. Node ran the Calendar functions from the emitted `index.html` against each sibling `board-data.js` with a minimal DOM. With zero in-tree requests, two distinct retired REQs, a duplicate and a retired UR produced exactly `2 retired` and zero daily rows. |
| Missing, present-empty, UR-only and unreadable retirement lists | **Executed.** The scratch generator omitted the segment for a missing file and a zero-byte regular file, with zero retirement warnings in both. A directory at the same path omitted the segment and produced a retirement warning. The focused probe covered a readable UR-only list. `allocate.go:106`, `retired_records.go:20`, `model.go:551` and `generate.go:792` explain the different outcomes. Warning-banner display was traced through `web/board.js:76` and `web/board-cards.js:593`. |
| Live first render and page reload | **Executed at the model/render boundary.** The focused probe called `refreshBoardData()` on the same live server before and after fixture changes and rendered each result. The summary went from `1 done, 1 pending` to `1 pending, 2 retired`, then to `1 pending` with a read warning. **Traced** the HTTP page and its revalidated `board-data.js` through `serve.go:123,149,187,347`. The static and live pages load the same assembled client. A static snapshot needs regeneration to see new records. |
| Calendar tab, direct `#calendar`, hash changes and reentry | **Traced.** The tab click and hash-change handlers call `applyView()`. Startup resolves the fragment in `wireControls()` before `web/board.js:81` calls `applyView()`. First entry invokes `renderCalendar()`; reentry reuses the panel until invalidated. See `web/board-controls.js:78,165,270,290,297`. |
| Set and clear shared filters, including while Calendar is hidden | **Executed** the filtered summary `1 of 2 REQs match the current filters` in the focused probe. The scratch check set and cleared filter state on the same summary node and recovered the original segments exactly once. **Traced** the search/domain/status and Clear handlers to `onFiltersChanged()`, which redraws a visible Calendar and invalidates a hidden one for reentry (`web/board-controls.js:337,360`, `web/board-filters.js:169`). |
| Daily rows and status totals | **Executed.** With pending and completed cards present, the focused probe returned `1 done, 1 pending, 2 retired`, only the two live chips, and zero retired day segments. The existing day-breakdown test passed. `web/board-calendar.js:115,149,154` still builds each day from matched calendar entries. |

### Checks and provenance

All commands used the requested Command Line Tools PATH prefix, `GOFLAGS=-p=2`, `GIT_CONFIG_NOSYSTEM=1` and `GIT_CONFIG_GLOBAL=/dev/null`. Board source references in this report are relative to `skills/do-work-board/tools/queue-kanban/`.

- Verified `git rev-parse HEAD` against the full merge SHA before running `bash do-work/runs/work-2026-12-07-133239/REQ-840-probe.sh`. Both required tests printed PASS (0.34s and 0.20s, package 0.986s).
- From the board module, `QUEUE_KANBAN_JAVASCRIPT_PROBES=on go test -count=1 -v -run '^(TestGeneratedBoardDataCarriesRetiredNumbers|TestTemplateStatesRetentionWindowInHistoryViews|TestJavaScriptBehaviorCalendarDayBreakdownGroupsStatuses|TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable)$' .` passed, including `live_cache` (package 1.499s).
- Independent scratch check used `go build -o /tmp/req840-review.iZGRtsdw/board .`, then `/tmp/req840-review.iZGRtsdw/board generate --repo-root /tmp/req840-review.iZGRtsdw/fixture --out /tmp/req840-review.iZGRtsdw/site` and `node /tmp/req840-review.iZGRtsdw/check.cjs /tmp/req840-review.iZGRtsdw/site STATE` for `missing`, `empty`, `populated` and `unreadable`. All assertions passed.
- Inspected RED `1e1c74a3ce038a7899cef276b29955cc780b60e3` (tests only) and its child GREEN `f569c4c15a00bed3bd9e236e47a4da186f6b8335` (JS and CSS only). The merge has the specified base and GREEN parents. The board module is byte-identical between GREEN and the merge. The integrator’s `red-replay.log` records both tests failing on the missing `2 retired`, exit 1. The builder recorded both passing at GREEN.
- Inspected the integrator’s `gate.log` and `testing.json`. The recorded gate passed at the exact merge in 243s (447 board and 1,167 CLI fast tests). The recorded focused run passed both named tests and matched the merge revision. The independent review ran only focused checks. `git diff --check 4de4b18a..6220af58` passed.

### Scope, restatements and test size

Three existing files changed. The runtime gained one helper, `calendarSummaryBreakdown`, one CSS selector and 18 net lines. It reuses `calendarDayBreakdown` and `appendCalendarCounts`. Added files, options, dependencies and payload fields all total zero.

The 320 test lines add two test cases, two top-level Go helpers (`runCalendarRenderProbe`, `assertCalendarSummaryParts`), one local closure (`renderCurrent`) and three result types (`calendarSummaryPartProbe`, `calendarDayRowProbe`, `calendarRenderProbeResult`). The embedded harness defines `makeStubElement`, `extractParts` and two filter stand-ins. Both new tests demonstrated the missing count on RED. The earlier `TestGeneratedBoardDataCarriesRetiredNumbers/live_cache` already owns payload invalidation. The new live case earns its place by checking what the Calendar renders after invalidation. F3 identifies assertions and setup that add no coverage.

The changed contract is the **unfiltered Calendar summary**. The baseline at `docs/product-requirements/kanban-board.md:375` describes status counts only. The integrator’s proposed `kanban-board-baseline.patch` updates that rule, reason and proof with the correct count, omission, warning and refresh behavior. `git apply --check` passed against the current baseline. The patch is pending integration. The filtered-summary rule, retention notice, board guide, status-group test and live-cache contract still agree. F4 records the stale CSS comment. The cross-request wave sweep remains deferred while REQ-841 is building.

### Domain review and self-validation

The label uses ordinary text in the existing wrapping flex container and adds no interactive controls. I checked the declared 13px text size and computed contrast from the opaque sRGB foreground and Calendar body background in both themes. Browser layout, zoom and accessibility-tree behavior were not exercised. Self-validation added the zero-byte and all-retired static cases and distinguished full-page navigation from the server/renderer probe.

**Suggested testing (1).** Consumer live acceptance is unassessed. Open a rebuilt consumer board at `#calendar`, inspect the label at 320px, 768px and 1280px in both themes, and clear a shared filter. Installation or deployment was outside this local merge review.

### Proposed block for the working request

## Review

**Overall: 96%** | 2026-12-07T14:12:25Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None.

**Minor findings:**

- F1. `web/board.css:1761` assigns the new 13px count `--ink-faint`. Against the Calendar background its contrast is 4.08:1 in dark mode and 4.40:1 in light mode, below 4.5:1 for normal text. The existing `--ink-soft` token gives 7.41:1 and 5.69:1 respectively. — impact-user-visible → report only
- F2. `retired_readers_test.go:505` calls a missing `retired.md` the “empty retirement list.” A regression that warns on a readable zero-byte file could pass this test. Add a zero-byte fixture and check the warning as well as the absent segment. — impact-negligible → report only
- F3. `retired_readers_test.go:406` selects by the exact CSS class and then returns that class for every expectation. Drop `ClassName` from the transport and expected literals. Lines 353–354 also declare two unused retirement globals. Keep the rendered group, text, chips and live-refresh checks that caught the original defect. — impact-negligible → report only
- F4. `web/board.css:1668` says the subhead carries the same count segments as a day label. Only the subhead can now carry `retired`. Delete the stale comparison and leave the flex wrapping rule in place. — impact-negligible → report only

**Acceptance:** Pass — implementation and local integration exercised. The generated static board and live-server payload rendered the correct count and preserved daily cards, filter text and warnings. Consumer browser acceptance remains unassessed.

**Restatement sweep:** redefined the unfiltered Calendar summary to append a positive, distinct retired REQ total. The proposed baseline patch covers the product rule. F4 records the remaining CSS comment.

**Suggested testing:** 1 item

**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*
