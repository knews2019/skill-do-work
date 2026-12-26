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
