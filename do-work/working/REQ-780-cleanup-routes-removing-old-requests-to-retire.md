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
dispatch_at: 2026-12-04T02:05:40Z
builder_handback_at: 2026-12-04T02:08:02Z
route: A
estimate:
  p50_active_minutes: 10
  confidence: high
  basis:
  - Route A
  - 2-file write set
  - 3 acceptance criteria
  calculated_at: 2026-12-04T02:04:28Z
integration_at: 2026-12-04T02:09:03Z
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

## Plan

**Planning not required** - Route A: Direct implementation

*Skipped by work action*

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` — matches "changing action routing".

## Pre-Dispatch Notes

Pre-dispatch (Route A, no pre-flight). The REQ's line numbers are stale; find every edit by its text.

**Lessons consult.** `_dev/primes/lessons-action-files.md` (dropped for budget at claim) was matched by the family `alternate-writer-contract-drift`: adding a route is a reader-side change, so every other place that restates "cleanup never deletes work items" must be swept. The sweep is recorded under D-02 and D-03. The builder reads only the bullets tagged `[family: alternate-writer-contract-drift]` in that file.

**Edits (three hunks, two files):**

1. `skills/do-work/actions/cleanup.md`, When to Use, the **Do NOT use when** bullet that starts "User wants to *delete* or discard work". Keep REQ-781's wording (the `--sweep-stale-runs` exception) exactly. Append one sentence at the end of the bullet, after "...which is why it asks first.": `To remove old finished work items from the working tree, route to `actions/retire.md`; it is the one action that removes work items.` Use the repo's own citation form `actions/retire.md` (the same form the line above uses for `actions/forensics.md`).
2. `skills/do-work/actions/cleanup.md`, What This Action Does NOT Do, the first bullet "Delete work items — only run scratch is deleted outright ...". Keep its text; append at its end: ` Removing old finished work items is the separate `actions/retire.md` action.` (D-02.)
3. `skills/do-work/SKILL.md`, the existing routing row for `retire` (the row that ends `./actions/retire.md`): add the trigger words `delete old requests` and `remove old requests` between `retire old requests` and `show a retired REQ`. Do not add a second row. Do not touch the `cleanup` row or the argument hint (already names `retire [--older-than Nd]`).

**Left as is on purpose:** the Pass 4 sentence "URs, REQs, and every other `do-work/` artifact are still only ever moved, never deleted" (about 137 at HEAD; it describes Pass 4 only) and the help menu line `do-work retire [--older-than Nd]` in `skills/do-work/actions/help.md` (already shipped by REQ-776). `skills/do-work/docs/cleanup-guide.md` never says cleanup does not delete work items, so it needs no edit.

**Facts verified at HEAD cffe6c07 (0.335.14):** `skills/do-work/SKILL.md:4` argument hint names `retire [--older-than Nd]`; `skills/do-work/SKILL.md:45` is the retire row; `skills/do-work/actions/help.md:25` lists `do-work retire [--older-than Nd]`; `skills/do-work/actions/retire.md` exists (Use when: "retire", "retire old requests", "show a retired REQ").

### Pre-dispatch decisions

- **D-01 (DECIDE & STATE):** the retire sentence goes at the end of the line-16 bullet, as the REQ says, not after its first sentence. The exceptions list is one thought and a pointer in its middle would split it.
- **D-02 (DECIDE & STATE):** the REQ says its `:128` and `:288` stay as they are; at HEAD these are the Pass 4 sentence (about 137) and the "What This Action Does NOT Do" first bullet (about 296). Their claims stay true, and the coordinator asked to add the retire route beside the 296 bullet, so hunk 2 appends a pointer there and changes no claim. The Pass 4 sentence stays untouched. If the integrator disagrees, hunk 2 is the only one to drop.
- **D-03 (DECIDE & STATE):** `skills/do-work/actions/retire.md` "When to Use" is not edited (outside this REQ's write set). The router row in `SKILL.md` carries the new trigger words.
- **D-04 (DECIDE & STATE):** the trigger words added are `delete old requests` and `remove old requests`. `delete old finished requests` (the REQ's RED prompt) contains the first as a phrase and routes by intent, so it is not listed separately.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Read CLAUDE.md, the crew-member rules (general, coding-guardrails, communication-style), `_dev/primes/prime-action-files.md`, `skills/do-work/actions/retire.md`, the `[family: alternate-writer-contract-drift]` bullets in `_dev/primes/lessons-action-files.md`, decisions D-01 to D-04, the builder brief and `REQ-780-probe.sh`. Confirmed the base probe fails and found the three target lines by text. (from the builder hand-back)
- [x] **[APPLY]:** Made only the three planned one-line edits: `skills/do-work/actions/cleanup.md` (Do NOT use when delete bullet; What This Action Does NOT Do first bullet) and `skills/do-work/SKILL.md` (the retire routing row). (from the builder hand-back)
- [x] **[UNIFY]:** Reviewed `git diff`, `git diff --stat` and `git diff --check`. REQ-781's `--sweep-stale-runs` text and the Pass 4 sentence are unchanged; the `cleanup` row and the argument hint are unchanged; the reference, reading-volume and contract scripts passed. No other files changed. (from the builder hand-back)

## Triage

**Route: A** - Simple

**Reasoning:** Two prose edits in two files (`skills/do-work/actions/cleanup.md`, `skills/do-work/SKILL.md`), each located by text. No code, no tests, no discovery needed; the dependency `skills/do-work/actions/retire.md` already shipped in 0.335.14.

**Planning:** Not required

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C7 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*

## Decisions

Builder: none (from the builder hand-back; D-01 to D-04 in Pre-Dispatch Notes covered every choice, and `actions/retire.md` passed `shipped-package-reference-contract.sh`).

Integrator:
- **D-05 (DECIDE & STATE):** the `builder-work` timing event is not recorded. The builder handed back at 02:08:02Z, before the integrator started, and `record-timing-event` ends a span at the moment it is called, so a late call would record a wrong end.

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/cleanup.md` (modified)
- `skills/do-work/SKILL.md` (modified)

**What was done:** `cleanup.md`'s **Do NOT use when** delete bullet now ends with a pointer to `actions/retire.md` as the one action that removes work items, and its first "What This Action Does NOT Do" bullet names `actions/retire.md` as the separate action for removing old finished work items. REQ-781's `--sweep-stale-runs` wording on both lines is kept byte for byte. The `SKILL.md` retire routing row gained the trigger phrases `delete old requests` and `remove old requests`; no second row, and the `cleanup` row and argument hint are unchanged.

Builder: Gemini 4 Neon (high), T3 delegate. One commit `083de298`, merged as `f496786a` (pre `5ca6a69a`). 2 files, +3/-3.

## Discovered Tasks

none (from the builder hand-back)
