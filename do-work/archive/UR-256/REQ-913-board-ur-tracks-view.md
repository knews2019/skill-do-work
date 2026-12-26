---
id: REQ-913
title: 'Board: add a UR tracks view with one progress row per user request'
status: completed-with-issues
created_at: 2026-12-26T10:37:22Z
user_request: UR-256
domain: frontend
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: ui-component
related: [REQ-911, REQ-912, REQ-914]
batch: kanban-concept-views
depends_on: [REQ-911]
claimed_at: 2026-12-26T12:07:55Z
route: B
write_set: [docs/product-requirements/kanban-board.md, skills/do-work-board/docs/board-guide.md, skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/generate_test.go, skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, skills/do-work-board/tools/queue-kanban/request_brief.go, skills/do-work-board/tools/queue-kanban/request_brief_test.go, skills/do-work-board/tools/queue-kanban/split_pane_view_test.go, skills/do-work-board/tools/queue-kanban/triage_view_test.go, skills/do-work-board/tools/queue-kanban/ur_tracks_view_test.go, skills/do-work-board/tools/queue-kanban/web/board-controls.js, skills/do-work-board/tools/queue-kanban/web/board-detail.js, skills/do-work-board/tools/queue-kanban/web/board-filters.js, skills/do-work-board/tools/queue-kanban/web/board-split-pane.js, skills/do-work-board/tools/queue-kanban/web/board-triage.js, skills/do-work-board/tools/queue-kanban/web/board-ur-tracks.js, skills/do-work-board/tools/queue-kanban/web/board.css, skills/do-work-board/tools/queue-kanban/web/board.js, skills/do-work-board/tools/queue-kanban/web/template.html]
estimate:
  p50_active_minutes: 65
  confidence: medium
  calculated_at: 2026-12-26T12:07:56Z
  basis:
    - Route B
    - 20-file write set
    - 2 new files
    - 2 subsystems involved
    - 12 acceptance criteria
    - browser evidence
    - cross-route regression gates
    - full-suite verification
dispatch_at: 2026-12-26T12:08:03Z
builder_handback_at: 2026-12-26T12:37:48Z
integration_at: 2026-12-26T12:37:49Z
review_at: 2026-12-26T12:51:39Z
remediation_at: 2026-12-26T12:52:33Z
re_review_at: 2026-12-26T13:00:06Z
commit: dcd7587549cc5156cecdb240273d302b27d6444f
heavy_verified_at: 2026-12-26T13:40:04Z
heavy_verified_revision: b6fc1e4cddb17b0b22c7ee5be7b9b5928c932c6c
completed_at: 2026-12-26T13:40:31Z
release_at: 2026-12-26T13:40:31Z
---
# Board: add a UR tracks view with one progress row per user request
## What
Add a new reading of the Board page, called UR tracks. It follows the concept "UR Story-Track Swimlanes": one horizontal track per user request, with its progress, its cards in four stages, and the links between cards that depend on each other.

## Why
The user liked the concept and wants it on the real board, next to the current views. UR tracks answers "how far is each request, and what holds it?" in one look.

## Detailed Requirements
- Add UR tracks to the view switch, with its own link such as `#board/ur-tracks`.
- Each track has a header with the UR id, its title, one line about its goal when `input.md` has a summary, the number of waiting cards, a progress bar and done / total.
- Under the header are four stages: Queued, Building, Needs attention, Done. An empty stage shows a quiet dash.
- A card shows its id, route, title and "depends on" ids.
- Clicking a card opens a short detail line inside its track, with a way to the full drawer. A second click or Close detail closes it.
- With a card selected, the cards it depends on and the cards that depend on it are highlighted. "Highlight dependencies" also dims the rest.
- Three controls: all active URs, with blockers only, highlight dependencies.
- A click on the track header folds and unfolds the track.

## Red-Green Proof
**RED prompt/case:** Open the board at `#board/ur-tracks` with a UR that has one finished REQ, one claimed REQ and one pending REQ that depends on the claimed one. Select the pending card.

**Why RED now:** The board does not know that link and shows Columns. No view shows the stages of one UR in a row.

**GREEN when:** The UR has one track with 1/3 done and its three cards in the right stages. The claimed card is highlighted as a dependency. The By UR view shows the same progress figures.

**Validation:** Inferred during capture

## Constraints
- Take progress from the shared UR figures (`web/board-user-request-summary.js`), so By UR and this view show the same numbers. Filters never change them.
- The concept says that it grows long with more than 4 to 5 active URs, and this repository has URs with 20 or more cards. Keep a long track readable, for example by folding finished cards into "N done".
- A dependency can sit in another UR. Name it on the card, also when its card is not visible.
- Batch: add only. Columns, By UR and URs only, and every other page, keep their look, controls, links and behaviour. Columns stays the view that opens first.
- Batch: the concept pages hold invented sample data. The new views show the real queue, and never a value the record does not have.
- Batch: statuses go to the same groups as in the four columns, so two views never disagree about a card. The group names may follow the concept.
- Batch: the board stays a viewer. No new view writes a project file or a status ("The tool writes project files in exactly three places" in `docs/product-requirements/kanban-board.md`).
- Batch: the live board and the static snapshot show the same views. The snapshot still opens from disk with no network, and `index.html` stays under 1 MiB.
- Batch: the shared text, domain and status filters, the Recently done window and the live timers work in each new view.
- Batch: before the view is called done, look at the built board with this repository's real queue and with a small, an empty and a filtered queue, in light and in dark, at a wide and a narrow width. Earlier board layouts built from a picture of one state needed two more rounds.
- Batch: write the new rules into `docs/product-requirements/kanban-board.md`, and update the board guide, in the same commit.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-911 (Board: add a Triage view) first: it builds the view switch that this view joins.

## Builder Guidance
Firm: a new view beside the current ones, with one track per UR. Free: the exact name, how a long track is folded, and how a dependency is drawn. Use the board's colour variables, because REQ-914 (colour setting) adds the choice of colours later.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-kanban-board.md` (10,000 tokens): its area matches (views, scroll and sticky layout), but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it for `mockup-every-state-before-build`, `hidden-panel-listener-guard`, `wrapping-flex-item-base-width` and `measure-the-css-you-reason-about`.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches (UI and browser behaviour), but for the same reason it does not fit. Search it for `paired-predicate-drift`.

## Assets
- `do-work/user-requests/UR-256/assets/REQ-911-screenshot-1-three-kanban-concepts.png`: The Tinka board "Kanban UI — Round 1 alternatives" with three clickable layouts side by side. Left, "Calm Editorial Triage": cream page, "Needs you" column with a question and a Resolve button, "Active & Up Next" with step pills, "Shipped today". Gains: blockers pinned left, calm reading. Cost: the slide-over drawer covers the right rail. Middle, "Command Center Split-Pane": dark page, four count tiles, status and UR lists, dense list, open details with a Copy button. Gains: no horizontal scroll, compact mode. Cost: denser, less room for long previews. Right, "UR Story-Track Swimlanes": cool light page, one track per UR with a progress bar and four stages, "depends on" tags. Gains: URs stay first-class, dependencies highlighted. Cost: grows long with more than 4 to 5 active URs.
- `design/prototypes/kanban/option-c-ur-tracks-v01.html`: the clickable concept for this REQ (on the right in the picture). It is the guide for layout and controls. Its data is invented.

## Full Context
See `do-work/user-requests/UR-256/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** failing tests first, then goal line in Go, shared reason lines, the view, the open points N1 to N5, screenshots, docs.
- [x] **[APPLY]:** as planned. The screenshots led to these fixes: the selected card stays above the sticky detail line at every drawer width, also above a horizontal scrollbar; the detail reaches the edge on a phone; the top bar keeps its height.
- [x] **[UNIFY]:** 20 files, 1939 insertions, 101 deletions, all inside the scope. `git status --short` is empty. - `go test ./... -count=1`: ok - `maintainer-verify.sh --heavy-lane queue-kanban-javascript`: exit 0, 87 tests - `maintainer-verify.sh --heavy-lane queue-kanban-browser`: exit 0, 46 tests - `gofmt -l`: empty. `go vet`: clean - `shipped-package-reference-contract.sh`: PASS. `audit-lockins.sh`: passed - `index.html` of the made-up project: 715 kB, under 1 MiB - Browser of all probes and screenshots: Google Chrome 159.0.8154.113 - The full repository gate was not run, as the brief says.

*Source: "given the concept can you add it to the dashboard?", "do not replace the current view, just add new views", "experiment with colors use what you think it makes more sense, have it configurable"*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear and has a clickable concept. The place where a view plugs in exists since REQ-911. The open part is how a user request with 20 or more cards stays readable, so exploration ran and a separate plan did not.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- **Where the view plugs in.** One entry in `boardReadings` (`web/board.js`), one button and one host with the class `reading-palette` (`web/template.html`), one script file in `boardJavaScriptFragmentPaths` (`generate.go`) and in the two literal lists in `generate_test.go`. The link, filters, window and testing redraw then work by themselves.
- **Which user requests.** `userRequestHasOpenOrRecentWork` in `web/board-filters.js` is the one statement of "active". `boardData.userRequestOrder` gives the order. By UR uses both.
- **Progress.** `summarizeUserRequestProgress` in `web/board-user-request-summary.js` counts all cards of a user request and ignores every filter. Its "Successful" and "Resolved" differ when a card was cancelled. A second counting rule is forbidden in that file.
- **Stage of a card.** `boardData.columns` holds the open cards. A finished card is one with `isTerminalResolvedStatus`. The Done stage holds all finished cards of the user request, not only the time window, because the progress counts them all.
- **Links between cards.** `request.dependsOn`, `request.unmetDependencies` and `activeDependentIds(request)` in `web/board-detail.js`.
- **Goal line.** The page has no short text for a user request. `request_brief.go` reads one for a REQ from its `## What`. `input.md` has `## Summary` instead, so the same reader needs that section, from the parse that already renders the body.
- **Shared parts.** The card parts in `web/board-triage.js`, the drawer through `data-detail-kind`, and `syncBoardReadingsToDrawer` for a view that reacts to the drawer.
- **Review points from REQ-912 that belong here.** N1: `renderSplitPaneView` restores the old scroll offset, which is 0 after a short list. N3: `makeWaitReasonBox` names one hold reason only. N4: one sentence in the board guide promises too much. N5: a record closed on another page can leave the selected line out of view.

*Explored by the orchestrator*

## Scope

**Files I will touch**:
- `skills/do-work-board/tools/queue-kanban/web/board-ur-tracks.js` (new): draws the UR tracks view
- `skills/do-work-board/tools/queue-kanban/web/board.js`, `skills/do-work-board/tools/queue-kanban/web/board-controls.js`, `skills/do-work-board/tools/queue-kanban/web/board-filters.js`, `skills/do-work-board/tools/queue-kanban/web/template.html`, `skills/do-work-board/tools/queue-kanban/web/board.css` (modify): the entry, the button, the view's own filter and Clear, the frame, the styles
- `skills/do-work-board/tools/queue-kanban/web/board-split-pane.js`, `skills/do-work-board/tools/queue-kanban/split_pane_view_test.go`, `skills/do-work-board/tools/queue-kanban/triage_view_test.go` (modify): the open review points of Split pane (N1, N3 to N5)
- `skills/do-work-board/tools/queue-kanban/web/board-detail.js`, `skills/do-work-board/tools/queue-kanban/web/board-triage.js` (modify): the mark on the open card and card parts that the views share
- `skills/do-work-board/tools/queue-kanban/request_brief.go`, `skills/do-work-board/tools/queue-kanban/generate.go` (modify): the goal line of a user request for the page, and the script list
- `skills/do-work-board/tools/queue-kanban/request_brief_test.go`, `skills/do-work-board/tools/queue-kanban/generate_test.go`, `skills/do-work-board/tools/queue-kanban/ur_tracks_view_test.go`, `skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go` (new and modify): tests for the goal line, the view, its link, its logic and its layout
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modify), `docs/product-requirements/kanban-board.md`, `skills/do-work-board/docs/board-guide.md` (modify): rules and guide

**Files I will NOT touch:** `VERSION`, both changelogs and other release files (the orchestrator writes the release), `web/board-user-request-summary.js` (its figures are used as they are), the Timeline, Durations, Activity, Calendar and Testing pages, and the concept pages.

**Acceptance criteria (restated from REQ):**
- [ ] UR tracks is offered in the view switch, and `#board/ur-tracks` opens it
- [ ] Track header: UR id, title, goal line when `input.md` has a summary, number of waiting cards, progress bar, done / total
- [ ] Four stages: Queued, Building, Needs attention, Done, with a quiet dash in an empty one
- [ ] A card shows id, route, title and the ids it depends on, also when that card is in another UR or not visible
- [ ] A click on a card opens a short detail line in its track with a way to the drawer, and a second click or Close detail closes it
- [ ] The cards that the selected card depends on, and those that depend on it, are highlighted, and Highlight dependencies dims the rest
- [ ] Three controls: all active URs, with blockers only, highlight dependencies
- [ ] A click on the track header folds and unfolds the track
- [ ] Progress comes from the shared figures, equals By UR, and does not change with a filter
- [ ] A user request with 20 or more cards stays readable
- [ ] Current views, links and the first view are unchanged
- [ ] Works live and static, with filters, time window and timers, empty and full, light and dark, wide and narrow

## Implementation Summary

**Files changed:**
- `docs/product-requirements/kanban-board.md` (modified)
- `skills/do-work-board/docs/board-guide.md` (modified)
- `skills/do-work-board/tools/queue-kanban/generate.go` (modified)
- `skills/do-work-board/tools/queue-kanban/generate_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modified)
- `skills/do-work-board/tools/queue-kanban/request_brief.go` (modified)
- `skills/do-work-board/tools/queue-kanban/request_brief_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/split_pane_view_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/triage_view_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/ur_tracks_view_test.go` (new)
- `skills/do-work-board/tools/queue-kanban/web/board-controls.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-detail.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-filters.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-split-pane.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-triage.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-ur-tracks.js` (new)
- `skills/do-work-board/tools/queue-kanban/web/board.css` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/template.html` (modified)

**What was done:** The Board page has a new lens, UR tracks, at `#board/ur-tracks`: one track for each active user request, with its goal, its progress, its cards in four stages, and marks on the cards that depend on each other. A click on a card opens its details inside the track. The open review points N1, N3, N4 and N5 of Split pane are fixed too. A repair round removed a false "Blocked by" line that the N3 change had put on claimed and finished cards in Split pane.

## Decisions

- **D-01** `waits for` names dependencies that are not met, `depends on` the met ones. Value: the reader sees what really holds a card. Risk: two words to learn; the guide explains them.
- **D-02** Finished cards are folded behind their count and open as a row under the stages. A selected or linked one shows anyway, and all are open when a filter leaves only finished cards. Value: open work stays in view. Risk: one more click to see finished cards.
- **D-03** All tracks share one set of column widths. Value: a stage stands at the same place in every track. Risk: a short track shows empty room when another track is long.
- **D-04** On a board of 1000px or less the stages stand one under the other. Value: no sideways scroll beside the drawer. Risk: longer pages.
- **D-05** "N waiting on you" counts the Needs attention cards, the same words as in Triage. That includes failed and blocked cards.
- **D-06** One selected card for the whole page, not one per track.
- **D-07** Dimmed cards are paler by colour, not by opacity, so their text keeps at least 4.5:1 contrast.
- **D-08** Cancelled cards are named beside the figure ("1/8 done, 1 cancelled"), because By UR does not count them as successful.
- **D-09** A note counts open cards without a user request, which have no track.
- **D-10** Fold and selection live only in the page and reset on reload, as in By UR.
- **D-11** Below 1160px the lens and window buttons stand closer (5px at the sides, before 8px). Value: the top bar does not get another row. Risk: smaller click targets at these widths, in every lens.
- **D-12** The Split pane test already failed at random on the base (2 of 25 runs): the list moves one frame after the drawer changes the width. The test now waits for that frame. 45 of 45 runs passed after it.

## Discovered Tasks

- [impact-negligible] `renderMarkdownBodyToHtml` in `render.go` is now used only by tests. The file is outside the scope, so it stays. → report only
- [impact-user-visible] The finding texts of the Verify strip (`.board-findings-subject`) are wider than a narrow board. The board then gets a sideways scrollbar, seen at 420px and with the drawer open at 1024px. The new view does not cause it: Triage has the same width problem at 420px. → report only
- [impact-user-visible] In the drawer a status beside a long dependency title breaks inside the word ("pendi / ng"). The drawer rows were not changed here. → report only

## Qualification

- **Files:** 20 files changed in `82610a2cb..dcd758754`, all inside the declared scope.
- **Substance:** the orchestrator read the view script and every change to shared code. Progress comes from `summarizeUserRequestProgress`, open stages from `boardData.columns`, and the command from the Split pane code. No second counting rule and no second command table.
- **Requirements:** each acceptance line has a test or a looked-at picture in the hand-back. The orchestrator looked at the real queue in light, the dependency marks in dark, and the drawer at 1280 px.
- **Judged deviation:** finished cards are folded behind "N done" and open as a row under the stages (D-02), because a user request here can have 40 of them.

## Remediation

**First attempt** (`b5eca32cc`): the view was complete, but the repair of the Split pane point N3 put "Blocked by: the record gives no reason" on every claimed and finished card in Split pane (F1). Closing the finished cards of a track also threw an error (F3).

**Repair** (`dcd758754`, commits `540e975c4` failing tests, `bfadac780`, made by the orchestrator): a reason line shows only for statuses that explain a hold, the redraw no longer walks the row that it removes, and the focus stays clear of the sticky stage line (F5).

**Fix check:** F1, F2, F3 and F5 are fixed. N1 remains after the one allowed round, so this request ends `completed-with-issues`. The REQ-914 builder works in the same files next and gets N1 and N2 in its brief.

## Testing

**Tests run:**
- Repository gate on the merged tree after the repair: `bash _dev/tests/maintainer-verify.sh` (exit 0, 136 s). It also passed on the first merge.
- Focused: `go -C skills/do-work-board/tools/queue-kanban test ./...` (exit 0)
- On the repaired branch: Node lane (87 tests) and browser lane with Chrome (46 tests), both exit 0

**Result:** ✓ All passing

**Red-green validation:** (failing tests are commits `dc74f8ea7` and `540e975c4`, before the code)
- `TestBrowserBehaviorUserRequestTracksShowStagesAndLinks`: ✗ the view did not exist → ✓ after. This is the captured RED/GREEN case: one track with 1/3 done, three cards in their stages, and the claimed card marked as a dependency of the pending one.
- `TestBrowserBehaviorSplitPaneKeepsListAndDetailsTogether`: ✗ "a claimed card is not blocked, but the pane says so" → ✓ after the repair
- `TestBrowserBehaviorUserRequestTracksShowStagesAndLinks`: ✗ "closing the finished cards stops the redraw halfway" → ✓ after the repair
- `TestGenerateOffersEveryBoardReading` and the goal line test in `request_brief_test.go`: ✗ before → ✓ after

**New tests added:** `ur_tracks_view_test.go`

**Existing tests updated:** `request_brief_test.go`, `generate_test.go`, `javascript_behavior_d_test.go`, `split_pane_view_test.go`, `triage_view_test.go`. A Split pane test that failed at random (2 of 25 runs) now waits for the layout to settle.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

**Overall: 93%** | second review after the repair

| Dimension | Score |
|-----------|-------|
| Requirements | 94% |
| Code Quality | 92% |
| Test Adequacy | 89% |
| Scope | 97% |
| Risk | Low |
| Acceptance | Pass |

**First review:** Request changes for F1. F1, F2, F3 and F5 are fixed, see `## Remediation`. The fix check approves.

**Important findings (proven wrong behaviour, open after the one repair round):**
- N1 `web/board-triage.js:281`: a cancelled card whose record still holds a `blocked_by` value shows "Blocked by" in Split pane. `do-work abandon` leaves that value. No card in the real queue is in this state. `impact-user-visible` → report only (passed to the REQ-914 builder)

**Minor findings:**
- F4 `web/board-ur-tracks.js:260`: a search for a finished card can leave it folded behind "N done" when other cards match too. `impact-user-visible` → report only
- N2 `web/board.css:3285`: the Copy button of the open detail line can get the focus partly under the stage line. `impact-negligible` → report only (passed to the REQ-914 builder)
- F6 `web/board-ur-tracks.js:595`: unfolding a track can leave the selected card partly covered. `impact-negligible` → report only
- F7 `web/board-ur-tracks.js:99`: a blocked card without a user request counts in Triage but not here. `impact-negligible` → report only
- N3: no test protects the scroll margin of F5. `impact-negligible` → report only

**Acceptance:** Pass. Both reviewers drove the built page with real mouse and keyboard input, on the real queue and on made-up projects with every status. The progress figures equal By UR, also under filters. Older views, the drawer and the height of the top bar are unchanged.
**Restatement sweep:** the list of lenses, the links and the hold reasons were redefined. Rules, guide and prime agree.
**Suggested testing:** a screen reader, touch, another browser.
**Follow-ups created:** None (report only)

*Reviewed by review-work action*

## Lessons Learned

**What worked:** The view reuses the shared figures, groups, commands and card parts, so it cannot disagree with the other views about a number or a command.
**What didn't:** The small repair for Split pane (N3) said "every status except two explains a hold". It was right for the cards that the test looked at and wrong for all claimed and finished ones.
**Worth knowing:** Name the statuses that a rule covers, not the ones that it leaves out. A browser test that never listens for page errors stays green when a redraw stops halfway.

## Orientation

The Board page has a new lens, UR tracks (`#board/ur-tracks`): one track for each active user request, with progress, stages and dependencies. It lives in the queue-kanban tool. [MAP CHANGED] `request_brief.go` now also reads the goal line of a user request, and `web/board-ur-tracks.js` is a new script of the board. `prime-do-kanban.md` describes both.

## Heavy Verification Plan

- Base revision: `82610a2cb0b8b1aa5ade1b4aa501e9fd85d439cd`
- Target revision: `dcd7587549cc5156cecdb240273d302b27d6444f`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 18 changed paths, first: skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 18 changed paths, first: skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 19 changed paths, first: skills/do-work-board/docs/board-guide.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `dcd7587549cc5156cecdb240273d302b27d6444f`
- **Execution revision:** `b6fc1e4cddb17b0b22c7ee5be7b9b5928c932c6c`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed` (reason `fingerprint_uncertain`).
- `queue-kanban-browser` — exit 0, not skipped, 62 s, 48 tests in Chrome, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 45 s, disposition `executed` (reason `fingerprint_uncertain`).

One run covers REQ-911 to REQ-914, because all four were merged before it.
