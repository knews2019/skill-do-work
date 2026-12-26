# Builder brief for REQ-913 (the UR tracks view)

Read the common brief first and follow it: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/common-brief.md`

- Worktree: `/Users/t2/2code/skill-do-work2-worktrees/worktree-agent-REQ-913-board-ur-tracks-view`
- Branch, already checked out there: `worktree-agent-REQ-913-board-ur-tracks-view`. Base: `f300f223f`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/REQ-913-handback.md`
- Scratch folder: `/private/tmp/claude-501/-Users-t2-2code-skill-do-work2/6c2cc0b8-65b5-47a3-9559-af96dda6bbc9/scratchpad/req-913` (create it)
- Concept page: `design/prototypes/kanban/option-c-ur-tracks-v01.html`
- The hand-back of the Split pane view shows how the last view was built and tested: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/REQ-912-handback.md`

## Decided by the orchestrator
- UR tracks is a lens of the Board page, with the link `#board/ur-tracks` and the lens value `ur-tracks`. Add it as `prime-do-kanban.md` describes. If the switch needs more than one entry, button, host and script file, stop and say why.
- **Which tracks.** "All active URs" uses `userRequestHasOpenOrRecentWork` and `boardData.userRequestOrder`, as By UR does. "With blockers only" keeps the tracks that have a card in Needs attention. A shared filter hides tracks without a matching card, as By UR does.
- **Progress.** The bar and done / total come from `summarizeUserRequestProgress`. Use the same figure as By UR's "Successful", and say so in words when a cancelled card makes it differ from "Resolved". No second counting rule.
- **Stages.** Queued is Ready, Waiting and Earmarked together. A waiting card says what it waits for. Needs attention is the Needs input / Blocked column. Done is every finished card of the user request, because the progress counts them all.
- **Long tracks.** This repository has a user request with 20 pending cards, and older ones with 40. Finished cards are folded into "N done", which opens on a click. The other stages must stay readable with 20 cards: look at the real queue and find the best form (for example more columns inside a full stage while the empty ones are narrow). Many tracks must stay quick to scan.
- **Goal line.** Read it in `request_brief.go` from `## Summary` of `input.md`, with the same limits as a card summary and from the one parse that also renders the body. Leave it out of the page data when it is empty.
- **Detail line.** A click on a card opens it inside the track, with the summary, what it depends on, a Copy button for the command that fits (use the Split pane code for commands, do not write a second table) and a "Full record" button for the drawer. The mark for the card whose record is open works as in Triage.
- **Dependencies.** Highlight with an outline and a word or sign, never with colour alone. A dependency in another user request is named on the card, and the matching card is highlighted there too when its track is on screen.
- **State.** The folded tracks, the open detail and the three controls survive a redraw. Clear in the top bar resets "with blockers only" through the one rule in `web/board-filters.js`.
- **Top bar.** It must not get higher than on the base at 1040, 1100, 1160, 1280, 1440, 1512, 1680 and 1920 px. The last builder measured that a button with this label fits.
- **Drawer.** Look at the view with the drawer open at 1024, 1280 and 1440 px and 800 px height. The last review found a view that had no room left there.
- **Header click.** The header folds the track. A way to the UR's full record needs its own button. Never put a button inside a button.

## Also fix here (open review points of Split pane, same files, test first for N1 and N3)
1. **N1.** In Split pane with the full record open, type a search that keeps only the open card, then clear it. The drawer still shows the card, but the list is at its top and the selected line is out of view. Seen on the real queue at 1280x800 with REQ-903, and at 1440 px through the Clear button. Cause: `renderSplitPaneView` in `web/board-split-pane.js` restores an old scroll offset that is 0 after a short list. Wanted: whenever a redraw would leave the selected line out of view beside the drawer, it is brought back into view. A list that the reader scrolled away himself stays where it is while the timers tick.
2. **N3.** `makeWaitReasonBox` in `web/board-triage.js` names only one reason. A blocked card that is also kept for another session, or a `pending-answers` card that also waits for a request, must show each reason that the record has, in Triage and in the pane. Bring the two rules in `docs/product-requirements/kanban-board.md` into line.
3. **N4.** `skills/do-work-board/docs/board-guide.md:49` says "The list and the record always show the same card." That is false when the drawer shows a UR or a card that has no line. Correct the sentence.
4. **N5.** A record opened and closed on the Activity page can leave the selected line out of view when the reader comes back to Split pane. Fix it if the repair of N1 covers it with little code, else report it.

---

# The request (copy of the working file)

---
id: REQ-913
title: 'Board: add a UR tracks view with one progress row per user request'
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
