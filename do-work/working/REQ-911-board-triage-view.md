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
