# Builder brief for REQ-914 (the colour setting)

Read the common brief first and follow it: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/common-brief.md`

- Worktree: `/Users/t2/2code/skill-do-work2-worktrees/worktree-agent-REQ-914-colour-setting-for-new-board-views`
- Branch, already checked out there: `worktree-agent-REQ-914-colour-setting-for-new-board-views`. Base: `e06796767`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/REQ-914-handback.md`
- Scratch folder: `/private/tmp/claude-501/-Users-t2-2code-skill-do-work2/6c2cc0b8-65b5-47a3-9559-af96dda6bbc9/scratchpad/req-914` (create it)
- Concept pages with their colours: `design/prototypes/kanban/option-a-editorial-v01.html` (Triage, warm light), `option-b-command-v01.html` (Split pane, dark), `option-c-ur-tracks-v01.html` (UR tracks, cool light)
- Hand-back of the last view: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/REQ-913-handback.md`

## The user's words
"experiment with colors use what you think it makes more sense, have it configurable". So the choice is yours. Do not ask, and do not hand back a list of options without a decision.

## Decided by the orchestrator
- **Sets.** Offer the board's own colours (they follow the computer) and the three concept sets: the warm paper, the dark one and the cool light one. Give them short plain names that say how they look. A concept set works in every new view, not only in the view it was drawn for. Add another set only when the experiment shows that it is better than these.
- **One choice for all three views** is the simple form. Offer "each view in its own concept colours" only as one more entry in the same list, and only when the pictures show that it is good. Do not build a separate setting for each view.
- **A set is one block of values** for the `--view-*` variables. No second copy of a layout rule for a set. A colour that still bypasses the variables inside a new view goes behind one.
- **A fixed set looks the same on a light and on a dark computer.** It paints its own ground, so no text of the view stands on the ground of the page. Name `color-scheme` for scrollbars and native controls. Look closely at the edge between the view and the parts around it (top bar, Verify strip, drawer, which keep the board's colours): it must look intended, not like a hole in the page.
- **The control** is small, has a text label, works from the keyboard, says which set is active, and shows only in the three new views. It must not make the top bar higher at 1040, 1100, 1160, 1280, 1440, 1512, 1680 and 1920 px, and it must not move a control of an older view. Everybody should find it without help.
- **No flash.** A stored choice is active on the first paint of the view.
- **Storage** follows the pattern in `web/board-detail.js`. An unknown stored value falls back to the default.
- **The default.** Judge the real queue in all sets on all three views, on a light and on a dark computer, with 30 cards and with one. Ask: what is read first, are the status groups easy to tell apart, does it fit the rest of the board, does it tire the eye. Write the decision with its reason, what was tried and what lost, as D-01 with `Value:` and `Risk:` lines and the paths of the pictures.
- **Contrast.** Run the existing contrast check for each set, on each of the three views, on a light and on a dark computer. Keep the added test time low: change the set in one browser session instead of opening one for each.

## Also fix here (open review points of UR tracks, same files, test first for N1)
1. **N1.** `makeHoldReasonLines` in `web/board-triage.js` shows "Blocked by" in Split pane on a cancelled, claimed or finished card whose record still holds `blocked_by`. Such a card holds for nothing. Show the reasons only for cards that wait, so that Split pane, Triage and UR tracks agree. Keep every reason on cards that do wait.
2. **N2.** The Copy button of the open detail line in UR tracks can get the keyboard focus partly under the sticky stage line. Add it to the list with the scroll margin in `web/board.css`.

---

# The request (copy of the working file)

---
id: REQ-914
title: 'Board: add a colour setting for the three new views'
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
related: [REQ-911, REQ-912, REQ-913]
batch: kanban-concept-views
depends_on: [REQ-911, REQ-912, REQ-913]
claimed_at: 2026-12-26T13:00:06Z
route: B
write_set: [docs/product-requirements/kanban-board.md, skills/do-work-board/docs/board-guide.md, skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/generate_test.go, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, skills/do-work-board/tools/queue-kanban/split_pane_view_test.go, skills/do-work-board/tools/queue-kanban/triage_view_test.go, skills/do-work-board/tools/queue-kanban/ur_tracks_view_test.go, skills/do-work-board/tools/queue-kanban/view_colours_test.go, skills/do-work-board/tools/queue-kanban/web/board-controls.js, skills/do-work-board/tools/queue-kanban/web/board-detail.js, skills/do-work-board/tools/queue-kanban/web/board-split-pane.js, skills/do-work-board/tools/queue-kanban/web/board-triage.js, skills/do-work-board/tools/queue-kanban/web/board-ur-tracks.js, skills/do-work-board/tools/queue-kanban/web/board-view-colours.js, skills/do-work-board/tools/queue-kanban/web/board.css, skills/do-work-board/tools/queue-kanban/web/board.js, skills/do-work-board/tools/queue-kanban/web/template.html]
estimate:
  p50_active_minutes: 60
  confidence: medium
  calculated_at: 2026-12-26T13:00:51Z
  basis:
    - Route B
    - 18-file write set
    - 2 new files
    - 10 acceptance criteria
    - browser evidence
    - cross-route regression gates
    - full-suite verification
dispatch_at: 2026-12-26T13:00:53Z
---
# Board: add a colour setting for the three new views
## What
Add a colour setting for the three new views (Triage, Split pane and UR tracks). The builder tries colour sets on the finished views, picks the default that works best, and lets the user change it on the board.

## Why
Each concept has its own colours: warm light, dark, and cool light. Today's board follows the light or dark setting of the computer. The user does not want one fixed answer: "experiment with colors use what you think it makes more sense, have it configurable".

## Detailed Requirements
- Try at least two sets on each new view with the real queue: the board's own colours, and the colours of its concept.
- Choose the default yourself. Write the reason and what was tried in `## Decisions`, with screenshots.
- A small control on the board changes the colours at once, without a reload. It shows only in the new views.
- Offer at least the board's own colours and the colours of the concepts.
- The browser remembers the choice, as it does for the drawer width. The board still works when the browser refuses to store it.
- The control works on the live board and in the static snapshot.

## Red-Green Proof
**RED prompt/case:** Open the Triage view, look for a way to change its colours, choose the concept colours, and reload the page.

**Why RED now:** There is no colour setting. The board only follows the light or dark setting of the computer.

**GREEN when:** The choice changes the colours of the new views at once and is still active after the reload. Columns looks the same before and after.

**Validation:** Inferred during capture

## Constraints
- Each set must be readable with the computer in light and in dark mode. Text has a contrast of at least 4.5:1.
- A status keeps its meaning in every set, and colour is never the only sign for it.
- The current views and pages keep today's colours, whatever the setting says.
- The setting lives in the browser, not in a project file, because the board may not write one.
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
- REQ-911, REQ-912 and REQ-913 (the three new views) first: the experiment needs the finished views.

## Builder Guidance
The user gave the choice of colours to the builder, so do not ask about it again. Firm: it can be changed on the board. Free: the number of sets, their names, the default, and whether one choice covers all three views or each view has its own.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-kanban-board.md` (10,000 tokens): its area matches (views, scroll and sticky layout), but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it for `mockup-every-state-before-build`, `hidden-panel-listener-guard`, `wrapping-flex-item-base-width` and `measure-the-css-you-reason-about`.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches (UI and browser behaviour), but for the same reason it does not fit. Search it for `paired-predicate-drift`.

## Assets
- `do-work/user-requests/UR-256/assets/REQ-911-screenshot-1-three-kanban-concepts.png`: The Tinka board "Kanban UI — Round 1 alternatives" with three clickable layouts side by side. Left, "Calm Editorial Triage": cream page, "Needs you" column with a question and a Resolve button, "Active & Up Next" with step pills, "Shipped today". Gains: blockers pinned left, calm reading. Cost: the slide-over drawer covers the right rail. Middle, "Command Center Split-Pane": dark page, four count tiles, status and UR lists, dense list, open details with a Copy button. Gains: no horizontal scroll, compact mode. Cost: denser, less room for long previews. Right, "UR Story-Track Swimlanes": cool light page, one track per UR with a progress bar and four stages, "depends on" tags. Gains: URs stay first-class, dependencies highlighted. Cost: grows long with more than 4 to 5 active URs.
- `design/prototypes/kanban/`: the three clickable concepts, with their colour variables at the top of each file.

## Full Context
See `do-work/user-requests/UR-256/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "given the concept can you add it to the dashboard?", "do not replace the current view, just add new views", "experiment with colors use what you think it makes more sense, have it configurable"*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear and the user left the choice of colours to the builder. The three views already take every colour from one block of variables. The open part is the experiment itself, so exploration ran and a separate plan did not.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- **Where the colours are.** `.reading-palette` in `web/board.css` (line 1686) maps 32 `--view-*` variables to the board's own colours, with a second block for a light computer. The three hosts in `web/template.html` carry this class. A colour set is one more block of values.
- **The ground behind a view.** Triage and UR tracks put text straight on the ground of the board, which belongs to the page and not to the palette. A light set on a dark computer would put dark text on a dark ground. `--view-ground` exists, so the set has to paint the ground of the view too.
- **Other values inside the views.** `.reading-palette` also holds the heading font. Native parts such as scrollbars follow `color-scheme`, so a fixed light or dark set has to name it on its host.
- **Parts that the views borrow.** Links to other requests, the "invalid" mark and the status words come from the drawer's styles (`.ticket-link-title`, `.detail-dep-status`, `.status-invalid-flag`) and use the board's colours directly.
- **What stays outside.** The top bar, the Verify strip, the notes and the drawer belong to the whole board and keep today's colours.
- **Storing a choice.** `web/board-detail.js:829` and `web/board-cards.js:876` show the pattern: `localStorage` in a try block, and a refusal loses only the memory.
- **Where a control can stand.** The top bar must not get higher, and older views must not change. The three views have different frames, so the control needs one owner that all three show.
- **Contrast.** `assertReadableContrast` in the view tests measures the text of a host at 4.5:1 and can run once for each set.
- **Review points from REQ-913 that belong here.** N1: `makeHoldReasonLines` in `web/board-triage.js:281` shows "Blocked by" on a cancelled card with a left-over `blocked_by`. N2: the Copy button is missing in the scroll margin list at `web/board.css:3285`.

*Explored by the orchestrator*

## Scope

**Files I will touch**:
- `skills/do-work-board/tools/queue-kanban/web/board-view-colours.js` (new): the control, the stored choice and how it reaches the three views
- `skills/do-work-board/tools/queue-kanban/web/board.css`, `skills/do-work-board/tools/queue-kanban/web/template.html` (modify): the colour sets and the control
- `skills/do-work-board/tools/queue-kanban/web/board.js`, `skills/do-work-board/tools/queue-kanban/web/board-controls.js`, `skills/do-work-board/tools/queue-kanban/generate.go` (modify): start of the setting, when the control shows, the script list
- `skills/do-work-board/tools/queue-kanban/web/board-triage.js`, `skills/do-work-board/tools/queue-kanban/web/board-split-pane.js`, `skills/do-work-board/tools/queue-kanban/web/board-ur-tracks.js`, `skills/do-work-board/tools/queue-kanban/web/board-detail.js` (modify): parts that still use a board colour directly, and the open review point N1
- `skills/do-work-board/tools/queue-kanban/view_colours_test.go`, `skills/do-work-board/tools/queue-kanban/generate_test.go`, `skills/do-work-board/tools/queue-kanban/triage_view_test.go`, `skills/do-work-board/tools/queue-kanban/split_pane_view_test.go`, `skills/do-work-board/tools/queue-kanban/ur_tracks_view_test.go` (new and modify): tests for the setting, contrast in every set, and N1
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modify), `docs/product-requirements/kanban-board.md`, `skills/do-work-board/docs/board-guide.md` (modify): rules and guide

**Files I will NOT touch:** `VERSION`, both changelogs and other release files (the orchestrator writes the release), the board's own colour tokens in `:root`, Columns, By UR, URs only, the Timeline, Durations, Activity, Calendar and Testing pages, and the concept pages.

**Acceptance criteria (restated from REQ):**
- [ ] At least two sets were tried on each new view with the real queue: the board's own colours and the colours of its concept
- [ ] The default is chosen by the builder, with the reason and screenshots in Decisions
- [ ] A small control changes the colours at once, without a reload, and shows only in the three new views
- [ ] At least the board's own colours and the colours of the concepts are offered
- [ ] The browser remembers the choice, and the board works when the browser refuses to store it
- [ ] The control works on the live board and in the static snapshot
- [ ] Each set is readable with the computer in light and in dark mode, with text contrast of at least 4.5:1
- [ ] A status keeps its meaning in every set, and colour is never the only sign
- [ ] The current views and pages keep today's colours, whatever the setting says
- [ ] The setting is stored in the browser only, never in a project file
