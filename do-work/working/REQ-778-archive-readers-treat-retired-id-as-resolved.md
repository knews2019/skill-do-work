---
id: REQ-778
title: '[impact-rule-change] Archive readers treat a retired id as resolved'
status: claimed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-777, REQ-779, REQ-780, REQ-781]
batch: retire-behind-baseline
depends_on: [REQ-777]
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
impact: impact-rule-change
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-03T23:37:28Z
---
# Archive Readers Treat a Retired Id as Resolved

## What

Every reader of the archive treats an id listed in `do-work/archive/retired.md` as terminally resolved, never as missing. That covers `depends_on`, `related` and `addendum_to` references, next-selection, the board, cleanup Pass 1 and the doctor.

## Why

`skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go:128-131` marks a `depends_on` that names an absent id as a missing target, so the dependent REQ is never ready. `skills/do-work/actions/cleanup.md:72` warns when a UR's `requests:` array names an id found nowhere. Once REQ-776 (retire command) removes archived files, every REQ that depends on a retired id would be stuck, and cleanup and the doctor would warn about ids that were removed on purpose.

## Detailed Requirements

- A `depends_on`, `related` or `addendum_to` that names a retired id counts as terminally resolved (dependency satisfied).
- Next-selection selects a pending REQ whose only dependency is a retired id.
- Cleanup Pass 1's "listed in `requests:` array but found nowhere" warning (`skills/do-work/actions/cleanup.md:72`) stays silent for a retired id.
- The doctor stays silent for a retired id.
- The board renders with retired ids absent and shows no warning for a reference to one. Its Durations, Calendar and Timeline views cover the retention window only; state that limit in the board help text.
- Use REQ-777's shared `retired.md` parser.

## Constraints

- Ships before REQ-776, so no retired id is ever read as missing.
- The terminal-resolved status set itself is unchanged; a retired id is a separate source of "resolved", not a new status.

## Dependencies

- REQ-777 (id allocators): defines the `retired.md` grammar and parser.
- REQ-776 (retire command) depends on this REQ.

## Builder Guidance

Find every reader by the condition "code that resolves a REQ or UR id to a file or status", not by the list above; the list is illustrative. A reader that resolves ids but is missed is the failure this REQ exists to prevent.

## Red-Green Proof

**RED prompt/case:** A fixture with `retired.md` listing REQ-010, and a pending REQ-020 with `depends_on: [REQ-010]` and no REQ-010 file. Run next-selection, the board, cleanup `--dry-run` and the doctor.
**Why RED now:** The dependency graph reports "REQ-020 depends on missing target REQ-010", and REQ-020 is not ready.
**GREEN when:** REQ-020 is selectable, the board shows no warning for it, and cleanup and the doctor report nothing about REQ-010. Proven by Go tests in `internal/dependencygraph` and the board (names chosen by the builder).
**Validation:** User confirmed (acceptance check in the input)

## Finding Provenance

Finding 4, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C4, every reader of the archive** (board, next-selection, cleanup Pass 1, doctor): treat a retired id as terminally resolved, never as missing."
- **Original severity:** none given.
- **Evidence:** `skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go:128-131`; `skills/do-work/actions/cleanup.md:72`.
- **Surface-cost:** N/A (direct fix of the gap REQ-776 opens).
- **Verdict:** Discuss (useful only with C2); user answered Accept on 2026-12-03.
- **Remedy:** when an id is listed in `retired.md`, every reader resolves it as terminal and raises no missing-id warning.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27233 tokens, `slugged: partial` — matches "condition-based classifiers, dependency readers".
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — 9045 tokens, `slugged: partial` — matches "board model and timeline".
- `_dev/primes/lessons-kanban-board.md` — 7493 tokens, `slugged: partial` — matches "queue-kanban views and timeline behavior".

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C4 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*
