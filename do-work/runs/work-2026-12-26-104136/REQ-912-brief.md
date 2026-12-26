# Builder brief for REQ-912 (the Split pane view)

Read the common brief first and follow it: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/common-brief.md`

- Worktree: `/Users/t2/2code/skill-do-work2-worktrees/worktree-agent-REQ-912-board-split-pane-view`
- Branch, already checked out there: `worktree-agent-REQ-912-board-split-pane-view`. Base: `cf6e4bce5`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/REQ-912-handback.md`
- Scratch folder: `/private/tmp/claude-501/-Users-t2-2code-skill-do-work2/6c2cc0b8-65b5-47a3-9559-af96dda6bbc9/scratchpad/req-912` (create it)
- Concept page: `design/prototypes/kanban/option-b-command-v01.html`
- The hand-back of the Triage view shows how the last view was built and tested: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/REQ-911-handback.md`

## Decided by the orchestrator
- Split pane is a lens of the Board page, with the link `#board/split-pane` and the lens value `split-pane`. Add it as `prime-do-kanban.md` describes: one table entry, one button, one host, one script file. If the switch needs more than that, stop and say why.
- **Pane and drawer.** The pane is this view's detail place. A click on a list line selects the card in the pane and does not open the drawer. The pane has a "Full record" button that opens the existing drawer. While the drawer is open in this view, it takes the place of the pane, so the same card never stands there twice. Selecting another line then changes the drawer to that card. Closing the drawer brings the pane back with the same selected card. A link to a UR or to another REQ inside the pane opens the drawer the same way.
- **Same facts.** The status, domain, route, timing and declared files in the pane come from the code that builds the drawer's rows. Give that code a target node instead of writing it a second time. The drawer itself must look and act exactly as before.
- **Checklist.** Read it in the client from the boxes in `request.bodyHtml`, parsed without running or loading anything (for example a `<template>` element). Leave out Open Questions and the P-A-U section, which is the builder's own bookkeeping. Say how many are ticked, and show ticks exactly as the record has them. A long item may be cut to a few lines. No new page field for it.
- **Commands.** `pending-answers`: `do-work clarify`. `claimed`: `do-work catch-up REQ-NNN`. `pending` and ready: `do-work run REQ-NNN`. A pending card that waits for another request, or is kept for another session, says so, and offers no run command if that command would not run it. For other states offer a command only when it is right for that state. Check each command in `skills/do-work/SKILL.md` and its actions before you use it. A finished card may offer `git show <hash> --stat` when the record has a commit hash in the page data, else nothing.
- **Selected card.** Keep it over filter changes, live redraws and changes of the time window for as long as it is visible. The live board redraws on its own, so the keyboard focus and the scroll place of the list must survive a redraw.
- **Status list and UR list.** They narrow only this view. Their counts follow the shared filters. Show clearly which one is active, and let All items bring everything back. The Clear button in the top bar resets them too, like the route filter of Triage. This repository has many URs: the list must stay short and useful, so show only URs that have a card in one of the four groups now.
- **Keyboard.** The list is one tab stop. Up and Down move the selection, Home and End jump. Enter opens the full record. Use the ARIA pattern that fits, and do not take keys from other pages or from text fields (lesson `hidden-panel-listener-guard`).
- **Three panes at any height.** Each part scrolls by itself at wide widths, as in the concept.

## Also fix here (found in the review of REQ-911, same files)
1. `web/board.css` limits the sticky part of Triage with `calc(100vh - 170px)`. That is wrong when the top bar wraps to three rows. Use one height that follows the real space, for both views.
2. The top bar must not get higher because of the new lens buttons. Measure its height at 1040, 1100, 1160, 1280, 1440, 1512, 1680 and 1920 px, before and after. One more button (UR tracks) comes with the next request, so leave room for it. The four older pages and views must keep their controls. If a small change to spacing or labels in the bar is needed, make the smallest one and report it.
3. Two comments still count three lens buttons: `web/board-controls.js:105` and `generate_test.go:2782`. Say it without a number.
4. In Triage, mark the card whose record is open in the drawer. `setDetailTarget` in `web/board-detail.js` is the one place that knows it. Do not add this mark to the older views.

---

# The request (copy of the working file)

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
write_set: [docs/product-requirements/kanban-board.md, skills/do-work-board/docs/board-guide.md, skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/generate_test.go, skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, skills/do-work-board/tools/queue-kanban/split_pane_view_test.go, skills/do-work-board/tools/queue-kanban/triage_view_test.go, skills/do-work-board/tools/queue-kanban/web/board-controls.js, skills/do-work-board/tools/queue-kanban/web/board-detail.js, skills/do-work-board/tools/queue-kanban/web/board-split-pane.js, skills/do-work-board/tools/queue-kanban/web/board-triage.js, skills/do-work-board/tools/queue-kanban/web/board.css, skills/do-work-board/tools/queue-kanban/web/board.js, skills/do-work-board/tools/queue-kanban/web/template.html]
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
