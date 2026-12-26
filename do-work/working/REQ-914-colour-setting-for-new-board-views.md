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
