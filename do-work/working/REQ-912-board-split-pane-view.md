---
id: REQ-912
title: 'Board: add a Split pane view with a list and an always-open detail pane'
status: claimed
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

**What was done:** The Board page has a new lens, Split pane, at `#board/split-pane`: counts, statuses and URs on the left, one line per card in the middle, and the details of the selected card on the right. The drawer takes the place of the pane when the full record is open. The review points from the Triage view are fixed too.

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

## Discovered Tasks

- At 420px the page buttons and the Verify strip run past the right edge. It is in the base too (`impact-user-visible`). → report only
- In the drawer, the status in the Depends on row breaks inside the word ("claim" / "ed"). It is in the base too. The pane does not have this. `white-space: nowrap` on the status fixes it (`impact-user-visible`). → report only
