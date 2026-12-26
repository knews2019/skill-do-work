---
id: REQ-912
title: 'Board: add a Split pane view with a list and an always-open detail pane'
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
related: [REQ-911, REQ-913, REQ-914]
batch: kanban-concept-views
depends_on: [REQ-911]
claimed_at: 2026-12-26T11:13:15Z
route: B
write_set: [docs/product-requirements/kanban-board.md, skills/do-work-board/docs/board-guide.md, skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/generate_test.go, skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, skills/do-work-board/tools/queue-kanban/split_pane_view_test.go, skills/do-work-board/tools/queue-kanban/triage_view_test.go, skills/do-work-board/tools/queue-kanban/web/board-controls.js, skills/do-work-board/tools/queue-kanban/web/board-detail.js, skills/do-work-board/tools/queue-kanban/web/board-filters.js, skills/do-work-board/tools/queue-kanban/web/board-split-pane.js, skills/do-work-board/tools/queue-kanban/web/board-triage.js, skills/do-work-board/tools/queue-kanban/web/board.css, skills/do-work-board/tools/queue-kanban/web/board.js, skills/do-work-board/tools/queue-kanban/web/template.html]
estimate:
  p50_active_minutes: 60
  confidence: medium
  calculated_at: 2026-12-26T11:15:07Z
  basis:
    - Route B
    - 15-file write set
    - 2 new files
    - 2 subsystems involved
    - 12 acceptance criteria
    - browser evidence
    - cross-route regression gates
    - full-suite verification
dispatch_at: 2026-12-26T11:15:26Z
builder_handback_at: 2026-12-26T11:37:59Z
integration_at: 2026-12-26T11:38:03Z
review_at: 2026-12-26T11:47:09Z
remediation_at: 2026-12-26T11:58:15Z
re_review_at: 2026-12-26T12:07:40Z
commit: f94994d19648a57fbd6087a27757e58a2c44087c
heavy_verified_at: 2026-12-26T13:40:04Z
heavy_verified_revision: b6fc1e4cddb17b0b22c7ee5be7b9b5928c932c6c
completed_at: 2026-12-26T13:40:29Z
release_at: 2026-12-26T13:40:29Z
---
# Board: add a Split pane view with a list and an always-open detail pane
## What
Add a new reading of the Board page, called Split pane. It follows the concept "Command Center Split-Pane": a narrow navigation on the left, a dense list in the middle, and the details of the selected card always open on the right.

## Why
The user liked the concept and wants it on the real board, next to the current views. Split pane lets the reader go through many cards quickly, without opening and closing a drawer.

## Detailed Requirements
- Add Split pane to the view switch, with its own link such as `#board/split-pane`.
- Left: four count tiles (blocked, building, queued, done in the window), then a status list and a UR list, each with counts. A click on a status or a UR narrows the middle list.
- Middle: one line per card, grouped as Needs input / Blocked, Building now, Queued next and Done. A line shows the id, title, UR, route as small bars, and time. For a claimed card the time is elapsed / estimate when an estimate exists.
- A Compact rows switch makes the lines lower.
- Right: the details of the selected card. They show id, UR, status, title, summary, a command with a Copy button, route, domain, timing, the checklist and the declared files (`write_set`).
- The command fits the state of the card: `do-work clarify` when it waits on the user, `do-work catch-up REQ-NNN` when it is claimed, `do-work run REQ-NNN` when it is pending.
- A card is always selected when the list is not empty. When a filter hides the selected card, the first visible card becomes selected.
- No horizontal scrolling. On a narrow screen the three parts still work, for example stacked.
- The list works from the keyboard.

## Red-Green Proof
**RED prompt/case:** Open the board at `#board/split-pane`, click a card in the list, then type a filter that hides this card.

**Why RED now:** The board does not know that link and shows Columns.

**GREEN when:** The list and the details stand side by side. The click fills the right pane with that card and the command for its state. After the filter, the first visible card is selected.

**Validation:** Inferred during capture

## Constraints
- Render the details with the code of the existing drawer where possible, so the drawer and the pane never say different things. The drawer and the pane do not show the same card twice at the same time.
- A part without data (no declared files, no checklist) is left out, not shown empty.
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
Firm: a new view beside the current ones, with list and details side by side. Free: the exact name, the pane widths, the keyboard keys and what a finished card offers as its command. Use the board's colour variables, because REQ-914 (colour setting) adds the choice of colours later.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-kanban-board.md` (10,000 tokens): its area matches (views, scroll and sticky layout), but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it for `mockup-every-state-before-build`, `hidden-panel-listener-guard`, `wrapping-flex-item-base-width` and `measure-the-css-you-reason-about`.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches (UI and browser behaviour), but for the same reason it does not fit. Search it for `paired-predicate-drift`.

## Assets
- `do-work/user-requests/UR-256/assets/REQ-911-screenshot-1-three-kanban-concepts.png`: The Tinka board "Kanban UI — Round 1 alternatives" with three clickable layouts side by side. Left, "Calm Editorial Triage": cream page, "Needs you" column with a question and a Resolve button, "Active & Up Next" with step pills, "Shipped today". Gains: blockers pinned left, calm reading. Cost: the slide-over drawer covers the right rail. Middle, "Command Center Split-Pane": dark page, four count tiles, status and UR lists, dense list, open details with a Copy button. Gains: no horizontal scroll, compact mode. Cost: denser, less room for long previews. Right, "UR Story-Track Swimlanes": cool light page, one track per UR with a progress bar and four stages, "depends on" tags. Gains: URs stay first-class, dependencies highlighted. Cost: grows long with more than 4 to 5 active URs.
- `design/prototypes/kanban/option-b-command-v01.html`: the clickable concept for this REQ (in the middle in the picture). It is the guide for layout and controls. Its data is invented.

## Full Context
See `do-work/user-requests/UR-256/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** One table entry, one button, one host and one script file, as the prime describes. The frame is static HTML, so the focus and the scroll place belong to a node that no redraw replaces. The drawer's row builder gets a target node, and the pane uses its rows.
- [x] **[APPLY]:** Done as planned, only in the 15 scope files.
- [x] **[UNIFY]:** `git diff --stat cf6e4bce5..HEAD`: 15 files, 1770 insertions, 80 deletions, all in scope. `git status --short` is clean. Checks on `56b44a415`: - `go test -count=1 ./...` in the module: ok, 21.9 s - Node lane `queue-kanban-javascript`: exit 0, 86 tests - Browser lane `queue-kanban-browser`: exit 0, 43 tests, 47 s - `gofmt -l`: no output. `go vet ./...`: exit 0 - `shipped-package-reference-contract.sh`: PASS. `audit-lockins.sh`: passed - The full repository gate was not run, as ordered.

*Source: "given the concept can you add it to the dashboard?", "do not replace the current view, just add new views", "experiment with colors use what you think it makes more sense, have it configurable"*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear and has a clickable concept. REQ-911 built the place where a new view plugs in. The open part is how the pane and the existing drawer share the details, so exploration ran and a separate plan did not.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- **Where the view plugs in.** One entry in `boardReadings` (`web/board.js`), one button with `data-lens-target` and one host with the class `reading-palette` (`web/template.html`), one script file in `boardJavaScriptFragmentPaths` (`generate.go`) and in the two literal lists in `generate_test.go`. The link, filters, window and testing redraw then work by themselves.
- **Groups.** `boardData.columns` and `recentlyDoneIds(windowHours)`, as in Triage. No second status sort.
- **Click on a card.** `board-controls.js:412` opens the drawer for any element with `data-detail-kind`. A list line in Split pane must select, not open the drawer, so it must not carry that attribute.
- **Drawer.** `openRequestDetail` in `web/board-detail.js:505` builds the detail rows straight into the drawer nodes with `appendMetaRow`. To share them with the pane, the row builder must take the target node. `setDetailTarget` is the one place that knows which record the drawer shows.
- **Checklist.** Records hold checkboxes in several sections. Scope (acceptance criteria) and Requirements Checklist are about the request. P-A-U is the builder's own bookkeeping, and Open Questions is already shown as the question. `request.bodyHtml` is in the page, so the client can read the boxes from it and `index.html` does not grow.
- **Declared files.** `request.writeSet` is in the page data.
- **Shared parts of Triage.** `makeTriageValue`, `makeTriageTimeNode`, `makeTriageHoldLine`, `makeAnswerCommandRow`, `triageStepsFor` in `web/board-triage.js`. The copy handler takes any button with `data-copy-command`.
- **Review points from REQ-911 that belong here.** `web/board.css` uses a fixed `100vh - 170px` for the sticky part, which is wrong when the top bar has three rows. Each new lens button can add a row to the top bar. Two comments still count three lens buttons (`web/board-controls.js:105`, `generate_test.go:2782`). A card has no mark while its drawer is open.

*Explored by the orchestrator*

## Scope

**Files I will touch**:
- `skills/do-work-board/tools/queue-kanban/web/board-split-pane.js` (new): draws the Split pane view
- `skills/do-work-board/tools/queue-kanban/web/board.js`, `skills/do-work-board/tools/queue-kanban/web/board-controls.js`, `skills/do-work-board/tools/queue-kanban/web/template.html`, `skills/do-work-board/tools/queue-kanban/web/board.css` (modify): the entry, the button, the frame, the styles, the height that follows the real top bar
- `skills/do-work-board/tools/queue-kanban/web/board-detail.js` (modify): detail rows that the drawer and the pane share, and the mark on the open card
- `skills/do-work-board/tools/queue-kanban/web/board-filters.js` (modify, added during the build at the builder's request): one rule for the Clear button
- `skills/do-work-board/tools/queue-kanban/web/board-triage.js` (modify): card parts that both views use
- `skills/do-work-board/tools/queue-kanban/generate.go` (modify): the script list
- `skills/do-work-board/tools/queue-kanban/generate_test.go`, `skills/do-work-board/tools/queue-kanban/split_pane_view_test.go`, `skills/do-work-board/tools/queue-kanban/triage_view_test.go`, `skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go` (new and modify): tests for the view, its link, its logic and its layout
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modify), `docs/product-requirements/kanban-board.md`, `skills/do-work-board/docs/board-guide.md` (modify): rules and guide

**Files I will NOT touch:** `VERSION`, both changelogs and other release files (the orchestrator writes the release), the Timeline, Durations, Activity, Calendar and Testing pages, and the concept pages.

**Acceptance criteria (restated from REQ):**
- [ ] Split pane is offered in the view switch, and `#board/split-pane` opens it
- [ ] Left: four count tiles, a status list and a UR list with counts, and a click narrows the middle list
- [ ] Middle: one line per card in four groups, with id, title, UR, route bars and time (elapsed / estimate on a claimed card that has one)
- [ ] Compact rows makes the lines lower
- [ ] Right: id, UR, status, title, summary, command with Copy, route, domain, timing, checklist and declared files, and a part without data is left out
- [ ] The command fits the state of the card
- [ ] A card is always selected when the list is not empty, and the first visible card takes over when a filter hides the selected one
- [ ] The pane and the drawer never show the same card twice at the same time, and they never say different things
- [ ] No horizontal scrolling, and the three parts work on a narrow screen
- [ ] The list works from the keyboard
- [ ] Current views, links and the first view are unchanged
- [ ] Works live and static, with filters, time window and timers, empty and full, light and dark

## Implementation Summary

**Files changed:**
- `docs/product-requirements/kanban-board.md` (modified)
- `skills/do-work-board/docs/board-guide.md` (modified)
- `skills/do-work-board/tools/queue-kanban/generate.go` (modified)
- `skills/do-work-board/tools/queue-kanban/generate_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modified)
- `skills/do-work-board/tools/queue-kanban/split_pane_view_test.go` (new)
- `skills/do-work-board/tools/queue-kanban/triage_view_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-controls.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-detail.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-filters.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-split-pane.js` (new)
- `skills/do-work-board/tools/queue-kanban/web/board-triage.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board.css` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/template.html` (modified)

**What was done:** The Board page has a new lens, Split pane, at `#board/split-pane`: counts, statuses and URs on the left, one line per card in the middle, and the details of the selected card on the right. The drawer takes the place of the pane when the full record is open. The review points from the Triage view are fixed too. A repair round after the first review keeps the list in view beside the open drawer on small windows, and keeps the selected line and the drawer on the same card.

## Decisions

- D-01: A card that waits for another request gets no command.
  - Value: the user does not start work before the work it needs.
  - Risk: a user who wants to start it anyway has to type the command. `do-work run REQ-NNN` does not wait for dependencies.
- D-02: An earmarked card (kept for another session) offers `do-work run REQ-NNN` with the words "To take it over here".
  - Value: the user can take the card over with one copy.
  - Risk: two sessions could want the same card. The words and the "Kept for" line say so.
- D-03: A blocked card without a recorded check offers `do-work clarify`. With a recorded check it offers nothing, because the run repeats that check itself.
- D-04: Failed and finished cards offer no command. The page data has no commit hash, so `git show` is not possible.
  - Value: no command that does not fit.
  - Risk: a failed card shows its reason but not the next step.
- D-05: A number in the status or UR list is the number of lines a click gives. The tiles count the whole reading.
- D-06: All items resets the status and the UR. When a filter hides the selected card while the drawer shows it, the drawer moves to the new selected card and does not take the focus.
- D-07: Below 1320px the lens and time buttons have less side padding and the word "Lens" is hidden.
  - Value: the top bar is never higher than before, also with the next button (UR tracks).
  - Risk: the buttons stand closer together on small screens.
- D-08: The sync to the drawer runs in `showDrawer` and `closeDrawer`, not in `setDetailTarget` as the brief proposed. The control that had the focus must be remembered before the pane is hidden.
- D-09: The Estimate row is only in the pane. The drawer has no such row, and it had to stay as it was.
- D-10: The rule for the Clear button stays in one place, `hasActiveVisibleFilters` in `web/board-filters.js`. The builder asked for this file and had put the condition into `web/board-controls.js` meanwhile. The orchestrator allowed the file and moved the rule (`5894c1770`, no behaviour change).
- D-11: The compact choice is not stored, so it resets on a reload.
- D-12: Where the drawer leaves 640px or less, the left part is hidden, not made smaller.
  - Value: about seven cards stay in view beside the record on a laptop.
  - Risk: to choose another status or UR there, the user closes the record first. Clear works without that.
- D-13: Opening the drawer moves the selected line to the middle of the list when it would stand at the edge. Arrow keys and clicks scroll only as much as needed.
- D-14: When a link opens the record of another visible card, that card becomes the selected one. Closing the drawer then shows it in the pane, not the card from before. This changes a detail of the first brief ("brings the pane back with the same selected card") and follows F2.
- D-15: In the narrowest list (330px or less) a line leaves out the route bars. The open record shows the route.

## Discovered Tasks

- At 420px the page buttons and the Verify strip run past the right edge. The strip does so on every board narrower than its text, for example at 1024px with the drawer open, and then the board scrolls sideways. It is in the base too (`impact-user-visible`). → report only
- In the drawer, the status in the Depends on row breaks inside the word ("claim" / "ed"). It is in the base too. The pane does not have this. `white-space: nowrap` on the status fixes it (`impact-user-visible`). → report only

## Qualification

- **Files:** 16 files changed in `860489667..f94994d19`, all inside the declared scope. `web/board-filters.js` joined the scope during the build, at the builder's request.
- **Substance:** the orchestrator read the diff of the scripts and of the repair. Groups come from `boardData.columns`, and the facts in the pane come from the drawer's own row builder, so two places cannot disagree about a card.
- **Requirements:** each acceptance line has a test or a looked-at picture in the hand-back. The orchestrator looked at the real queue in light and dark, with and without the drawer.
- **Judged deviation:** the drawer sync runs in `showDrawer` and `closeDrawer` and not in `setDetailTarget` (D-08), because the focus must be remembered before the pane is hidden.

## Remediation

**First attempt** (`1c635a9f2`): the view was complete, but with the full record open on a window up to 1280 px wide the list was off the screen (F1). The review also named five smaller points (F2 to F6).

**Repair** (`f94994d19`, builder commits `fa03b655e` failing tests, `e175e0cb6`): with the drawer open on a small board, the counts and the two filter lists make room and the list stays. The line and the drawer show the same card, each hold reason on a queued card shows, the checklist says "ticked", and the false reason in the rules is corrected.

**Fix check:** F1 to F6 are fixed. One new blocking finding, N1, remains after the one allowed round, so this request ends `completed-with-issues`. The REQ-913 builder works in the same files next and gets N1, N3, N4 and N5 in its brief.

## Testing

**Tests run:**
- Repository gate on the merged tree after the repair: `bash _dev/tests/maintainer-verify.sh` (exit 0, 133 s, 451 board tests, 1,255 CLI tests). It also passed on the first merge.
- Focused: `go -C skills/do-work-board/tools/queue-kanban test ./...` (exit 0)
- On the builder branch: Node lane (86 tests) and browser lane with Chrome (44 tests), both exit 0

**Result:** ✓ All passing

**Red-green validation:** (failing tests are commits `33ae679fa` and `fa03b655e`, before the code)
- `TestBrowserBehaviorSplitPaneKeepsListAndDetailsTogether`: ✗ the view did not exist → ✓ after. This is the captured RED/GREEN case: the click fills the pane, and after a filter the first visible card is selected.
- `TestJavaScriptBehaviorSplitPaneCommandFitsTheCard`: ✗ "anchor not found" → ✓ after
- `TestBrowserBehaviorSplitPaneListStaysInStepWithTheDrawer`: ✗ on the first build → ✓ after the repair
- `TestGenerateOffersEveryBoardReading`, `TestBrowserBehaviorTriageViewPutsWaitingWorkFirst`, `TestBrowserBehaviorSplitPaneTextKeepsReadableContrast`: ✗ before → ✓ after

**New tests added:** `split_pane_view_test.go`

**Existing tests updated:** `generate_test.go`, `javascript_behavior_d_test.go` and `triage_view_test.go` for the new entry, the open card and the height. Expectations about the older views did not change.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

**Overall: 82%** (92.5% less 10 points for Partial acceptance) | second review after the repair

| Dimension | Score |
|-----------|-------|
| Requirements | 94% |
| Code Quality | 88% |
| Test Adequacy | 88% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Partial |

**First review:** Request changes for F1. F1 to F6 are fixed, see `## Remediation`.

**Important findings (blocking, open after the one repair round):**
- N1 `web/board-split-pane.js:68`: with the drawer open, a filter that is typed and cleared leaves the list at its top, so the selected line is out of view. It breaks the rule "stay in view beside the drawer". The reader can scroll back. `impact-user-visible` → report only (passed to the REQ-913 builder)

**Minor findings:**
- N2 `web/board-split-pane.js:300`: with about 400 px of warnings above the list, the selected line can stand at the lower window edge. The real queue is fine. `impact-user-visible` → report only
- N3 `web/board-triage.js:211`: a card in Needs you that also waits or is kept for another session does not show these reasons. `impact-user-visible` → report only (passed to the REQ-913 builder)
- N4 `skills/do-work-board/docs/board-guide.md:49`: "always show the same card" is not true when the drawer shows a UR or a card without a line. `impact-user-visible` → report only (passed to the REQ-913 builder)
- N5 `web/board-split-pane.js:487`: a record closed on the Activity page can leave the selected line out of view. `impact-negligible` → report only (passed to the REQ-913 builder)

**Acceptance:** Partial because of N1. Both reviewers drove the built page with real mouse and keyboard input, on the real queue and on awkward made-up records. Older views and the drawer are unchanged.
**Restatement sweep:** the list of lenses, the links and the rules for a redraw were redefined. Rules, guide and prime agree, except for N4.
**Suggested testing:** a saved testing record while Split pane is open, a screen reader, another browser.
**Follow-ups created:** None (report only)

*Reviewed by review-work action*

## Lessons Learned

**What worked:** The frame of the view is static HTML, so the focus and the scroll place belong to a node that no redraw replaces. The pane takes its facts from the drawer's row builder, so both say the same.
**What didn't:** The first build was looked at with the drawer open at 1440 px only. At 1280 px the drawer leaves 650 px for the board, and the phone layout started there. A look at one width missed it.
**Worth knowing:** A view of the Board page has to be checked with the drawer open at 1024, 1280 and 1440 px. An unnamed `@container` rule matches the nearest container, so a new inner container can take over an outer rule. A list that was short for a moment has lost its scroll place, so restore the selected line and not the old offset.

## Orientation

The Board page has a new lens, Split pane (`#board/split-pane`): a list in the middle with the details of the selected card beside it. It lives in the queue-kanban tool. [MAP CHANGED] `web/board-detail.js` now builds the fact rows for the drawer and for the pane, and `syncBoardReadingsToDrawer` tells the Board readings which record is open. `prime-do-kanban.md` describes both.

## Heavy Verification Plan

- Base revision: `86048966797a10c69e7ec2f2e816beb8dcdb7467`
- Target revision: `f94994d19648a57fbd6087a27757e58a2c44087c`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 14 changed paths, first: skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 14 changed paths, first: skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 15 changed paths, first: skills/do-work-board/docs/board-guide.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `f94994d19648a57fbd6087a27757e58a2c44087c`
- **Execution revision:** `b6fc1e4cddb17b0b22c7ee5be7b9b5928c932c6c`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed` (reason `fingerprint_uncertain`).
- `queue-kanban-browser` — exit 0, not skipped, 62 s, 48 tests in Chrome, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 45 s, disposition `executed` (reason `fingerprint_uncertain`).

One run covers REQ-911 to REQ-914, because all four were merged before it.
