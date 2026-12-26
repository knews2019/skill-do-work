# Builder brief for REQ-911 (the Triage view)

Read the common brief first and follow it: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/common-brief.md`

- Worktree: `/Users/t2/2code/skill-do-work2-worktrees/worktree-agent-REQ-911-board-triage-view`
- Branch, already checked out there: `worktree-agent-REQ-911-board-triage-view`. Base: `063ed312a`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-104136/REQ-911-handback.md`
- Scratch folder: `/private/tmp/claude-501/-Users-t2-2code-skill-do-work2/6c2cc0b8-65b5-47a3-9559-af96dda6bbc9/scratchpad/req-911`
- Concept page: `design/prototypes/kanban/option-a-editorial-v01.html`

## Decided by the orchestrator
- Triage is a lens of the Board page (a button in the Lens group), with the link `#board/triage`. The lens value is `triage`.
- Replace the four copies of "draw the By UR view again" (see Exploration) with one shared function and one small table of readings: name, host element, draw function. REQ-912 (Split pane) and REQ-913 (UR tracks) will each add one entry, one button, one host element and one script file. Nothing more should be needed for the switch, the link, the filters, the time window and a testing change. Keep the behaviour of the existing readings exactly.
- Put the new page fields in one place in Go, `request_brief.go`, because the next two views use them too: a short plain-text summary (first paragraph of `## What`, Markdown marks removed, cut at a word end) and the first open question (text and recommended answer). Leave them out of the payload when empty.
- The answer command is `do-work clarify`. It takes no request number. Show it with its Copy button on cards that wait for an answer. A card that is blocked by something else shows what blocks it instead.
- Steps on a claimed card: group the observed phases into the few steps a reader understands, and mark the current one from the record. A step without a stamp is not shown as done.
- This repository has about 30 pending cards. Queued next must stay readable with that many, and with a Waiting group that is bigger than Ready.
- The route filter belongs to the Triage view. When it hides cards, the counts say so as the columns do (`shown / total`).
- You own the structure that the other two views build on, so describe it in `prime-do-kanban.md` in one or two lines.

---

# The request (copy of the working file)

---
id: REQ-911
title: 'Board: add a Triage view that puts what waits on the user first'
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
related: [REQ-912, REQ-913, REQ-914]
batch: kanban-concept-views
claimed_at: 2026-12-26T10:39:39Z
route: B
write_set: [skills/do-work-board/tools/queue-kanban/web/board-triage.js, skills/do-work-board/tools/queue-kanban/web/board.js, skills/do-work-board/tools/queue-kanban/web/board-controls.js, skills/do-work-board/tools/queue-kanban/web/board-filters.js, skills/do-work-board/tools/queue-kanban/web/board-cards.js, skills/do-work-board/tools/queue-kanban/web/board-testing.js, skills/do-work-board/tools/queue-kanban/web/board-clipboard.js, skills/do-work-board/tools/queue-kanban/web/board.css, skills/do-work-board/tools/queue-kanban/web/template.html, skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/model.go, skills/do-work-board/tools/queue-kanban/request_brief.go, 'skills/do-work-board/tools/queue-kanban/*_test.go', skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, docs/product-requirements/kanban-board.md, skills/do-work-board/docs/board-guide.md, skills/do-work-board/actions/board.md]
estimate:
  p50_active_minutes: 65
  confidence: medium
  calculated_at: 2026-12-26T10:40:32Z
  basis:
    - Route B
    - 17-file write set
    - 3 new files
    - 2 subsystems involved
    - 11 acceptance criteria
    - browser evidence
    - cross-route regression gates
    - full-suite verification
---
# Board: add a Triage view that puts what waits on the user first
## What
Add a new reading of the Board page, called Triage. It follows the concept "Calm Editorial Triage". What waits on the user stands on the left, work in progress and next work in the middle, and finished work is quiet on the right. The current views stay as they are.

## Why
The user liked the concept and wants it on the real board, next to the current views. In Triage the first thing to see is the question or the blocked card that stops work.

## Detailed Requirements
- Offer Triage beside Columns, By UR and URs only, with its own link such as `#board/triage`. Build the switch so that REQ-912 and REQ-913 (Split pane and UR tracks) only add their own entry.
- A summary line shows four counts: waiting on you, building now, queued next, and done in the chosen window.
- Left, "Needs you": every card of the Needs input · Blocked column. A card with an open question shows the question on the card.
- Middle, "Active & Up Next": first Building now (claimed), then Queued next (pending). Ready, Waiting and Earmarked stay recognisable inside Queued next.
- Right: the cards of the Recently done window, without the summary text. The heading names the window. "Shipped today" in the concept is only right for 24h.
- A card shows its id, UR, route, status, title, a short summary when the record has one, its domain and its time.
- A claimed card shows the steps of the work and marks where it is now. The concept shows Plan, Build, Test and Review. Use the phases that the record really has.
- A route filter: all routes, A, B, C.
- Clicking a card opens the existing docked drawer, so the right column stays usable.

## Red-Green Proof
**RED prompt/case:** Open the board of a queue with one `pending-answers`, one claimed, one pending and one finished REQ at `#board/triage`.

**Why RED now:** The board does not know that link and shows Columns. No view puts the waiting question first.

**GREEN when:** The Triage view opens. The `pending-answers` card is on the left with its question, the claimed and the pending card are in the middle in that order, and the finished one is on the right. The four counts match. `#board`, `#board/by-ur` and `#board/urs-only` still open the same views as before.

**Validation:** Inferred during capture

## Constraints
- The concept has an answer box with a Resolve button. The board may not write answers. Show the question with its recommended answer, and a Copy button for the command that answers it (`do-work clarify`).
- The concept's "Group by UR" switch is already the By UR view, so do not build it twice.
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
None. REQ-912, REQ-913 and REQ-914 build on the view switch from this REQ.

## Builder Guidance
Firm: a new view beside the current ones, with the layout of the concept. Free: the exact name, where the view switch sits, spacing, and how the real data is shortened. Use the board's colour variables, because REQ-914 (colour setting) adds the choice of colours later.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-kanban-board.md` (10,000 tokens): its area matches (views, scroll and sticky layout), but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it for `mockup-every-state-before-build`, `hidden-panel-listener-guard`, `wrapping-flex-item-base-width` and `measure-the-css-you-reason-about`.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches (UI and browser behaviour), but for the same reason it does not fit. Search it for `paired-predicate-drift`.

## Assets
- `do-work/user-requests/UR-256/assets/REQ-911-screenshot-1-three-kanban-concepts.png`: The Tinka board "Kanban UI — Round 1 alternatives" with three clickable layouts side by side. Left, "Calm Editorial Triage": cream page, "Needs you" column with a question and a Resolve button, "Active & Up Next" with step pills, "Shipped today". Gains: blockers pinned left, calm reading. Cost: the slide-over drawer covers the right rail. Middle, "Command Center Split-Pane": dark page, four count tiles, status and UR lists, dense list, open details with a Copy button. Gains: no horizontal scroll, compact mode. Cost: denser, less room for long previews. Right, "UR Story-Track Swimlanes": cool light page, one track per UR with a progress bar and four stages, "depends on" tags. Gains: URs stay first-class, dependencies highlighted. Cost: grows long with more than 4 to 5 active URs.
- `design/prototypes/kanban/option-a-editorial-v01.html`: the clickable concept for this REQ (on the left in the picture). It is the guide for layout and controls. Its data is invented.

## Full Context
See `do-work/user-requests/UR-256/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "given the concept can you add it to the dashboard?", "do not replace the current view, just add new views", "experiment with colors use what you think it makes more sense, have it configurable"*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear and has a clickable concept. The places to change had to be found in the board code, so exploration ran and a separate plan did not.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- **View switch.** The Lens group in `web/template.html` (line 118 on) and `web/board-controls.js` (`applyLensSelection`, `applyLens`, `boardStateFromFragment`, `boardFragmentFromState`, `applyBoardStateSelection`) know two values: `flat` and `user-request`. URs only is `user-request` plus a fold.
- **Copies of one rule.** Four places each decide by themselves whether the By UR view must be drawn again: `board-cards.js:559` (time window), `board-filters.js:175` and `:195` (filters), `board-testing.js:344` (testing change), `board-controls.js:376` (Active / All). Three more views would multiply these copies. One shared "draw the active reading again" function, fed by a small table of readings, is the simple form.
- **Script order.** `boardJavaScriptFragmentPaths` in `generate.go` is the only manifest. Each new `web/*.js` file goes there. Function declarations are hoisted inside the one closure, so the order matters only for top-level code.
- **Columns.** `boardData.columns` already has `needsInputOrBlocked`, `claimed`, `pendingReady`, `pendingWaiting`, `pendingEarmarked`. `recentlyDoneIds(windowHours)` gives the finished cards. Triage reuses these and never sorts statuses itself.
- **Missing data.** The page has `bodyHtml` for the drawer, but no short summary and no open question as fields. Go must read them from the Markdown body: the first paragraph of `## What`, and the first open `- [ ]` item of `## Open Questions` with its `Recommended:` line. `render.go:31` documents this question format. A fenced or quoted example in a body is not a question.
- **Phases.** `phaseBreakdown` holds the observed phases in pipeline order: claim, planning, dispatch, builder handback, integration, review, remediation, re-review, completion, release. There is no "test" stamp.
- **Drawer.** Any element with `data-detail-kind` and `data-detail-id` opens the docked drawer. Nothing new is needed for the click.
- **Timers.** `refreshTickingSurfaces` in `board-core.js` updates every node that the shared time helpers made.
- **Copy.** `board-clipboard.js` owns the clipboard and its feedback.
- **Tests that pin the current state.** `TestGenerateOffersThreeLensButtons` (generate_test.go), the fragment tests in `javascript_behavior_d_test.go` from line 1448, `TestBrowserBehaviorTopBarStaysInsideTheViewport`, `TestBoardJavaScriptAssemblyStructure`.
- **Rules to extend.** `docs/product-requirements/kanban-board.md`: "Three readings of the board" and "Each page and lens has a link". `board-guide.md:25-29`.
- **Size.** `index.html` is 587 KB now. The limit is 1 MiB.

*Explored by the orchestrator*

## Scope

**Files I will touch** (under `skills/do-work-board/tools/queue-kanban/` unless a longer path is given):
- `web/board-triage.js` (new): draws the Triage view
- `web/board.js`, `web/board-controls.js`, `web/board-filters.js`, `web/board-cards.js`, `web/board-testing.js` (modify): one table of readings and one shared redraw
- `web/board-clipboard.js` (modify): copy a command, when the existing helper needs it
- `web/template.html`, `web/board.css` (modify): the button, the panel and its styles
- `request_brief.go` (new), `generate.go`, `model.go` (modify): the short summary and the open question for the page
- `*_test.go` (new and modify): tests for the new fields, the view, its link and its layout
- `prime-do-kanban.md` (modify), `docs/product-requirements/kanban-board.md`, `skills/do-work-board/docs/board-guide.md`, `skills/do-work-board/actions/board.md` (modify): rules and guide

**Files I will NOT touch:** `VERSION`, both changelogs and other release files (the orchestrator writes the release), `web/board-detail.js`, the Timeline, Durations, Activity, Calendar and Testing pages, and the concept pages.

**Acceptance criteria (restated from REQ):**
- [ ] Triage is offered beside Columns, By UR and URs only, and `#board/triage` opens it
- [ ] Four counts: waiting on you, building now, queued next, done in the window
- [ ] Left: every Needs input · Blocked card, with its open question, the recommended answer and a Copy button for the answer command
- [ ] Middle: Building now, then Queued next with Ready, Waiting and Earmarked still visible as groups
- [ ] Right: the Recently done window, quiet, and named after the window
- [ ] Cards show id, UR, route, status, title, a short summary when there is one, domain and time
- [ ] Claimed cards show observed steps and where the work is now
- [ ] Route filter: all, A, B, C
- [ ] A click opens the existing drawer, and the right column stays usable
- [ ] Current views, links and the first view are unchanged
- [ ] Works live and static, with filters, time window and timers, empty and full, light and dark, wide and narrow
