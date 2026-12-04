---
id: REQ-780
title: 'Cleanup routes removing old requests to retire'
status: claimed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-777, REQ-778, REQ-779, REQ-781]
batch: retire-behind-baseline
depends_on: [REQ-776]
domain: general
prime_files: [_dev/primes/prime-action-files.md]
write_set: [skills/do-work/actions/cleanup.md, skills/do-work/SKILL.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: false
maintenance: false
claimed_at: 2026-12-04T02:01:49Z
---
# Cleanup Routes Removing Old Requests to Retire

## What

`cleanup`'s When to Use names `retire` as the one action that removes work items, and a request to "delete old requests" routes to `actions/retire.md`.

## Why

`skills/do-work/actions/cleanup.md:16` tells a user who wants to delete work that cleanup never deletes work items, and points nowhere. Once REQ-776 (retire command) ships, that user should find it.

## Detailed Requirements

- Append to `skills/do-work/actions/cleanup.md:16`: "To remove old finished work items from the working tree, route to `actions/retire.md`."
- Route "delete old requests" (and similar intent) to `actions/retire.md` in `skills/do-work/SKILL.md`.
- `cleanup.md:128` and `:288` stay as they are; they remain true for `cleanup` itself.

## Dependencies

- REQ-776 (retire command): `actions/retire.md` must exist.

## Red-Green Proof

**RED prompt/case:** Ask `do-work` to "delete old finished requests".
**Why RED now:** Routing reaches cleanup, which says it never deletes work items and names no alternative.
**GREEN when:** Routing reaches `actions/retire.md`, and cleanup's When to Use names it.
**Validation:** Inferred during capture

## Finding Provenance

Finding 7, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C7, `cleanup` wording** (`actions/cleanup.md:16`, `:128`, `:288`): name `retire` as the one action that removes work items, and route \"delete old requests\" to it."
- **Original severity:** none given.
- **Evidence:** `skills/do-work/actions/cleanup.md:16` confirmed.
- **Surface-cost:** N/A (one-line routing pointer).
- **Verdict:** Discuss (useful only with C2); user answered Accept on 2026-12-03.
- **Remedy:** when a user asks to remove old finished work, routing and cleanup's text lead to `retire`.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` — matches "changing action routing".

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C7 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*
