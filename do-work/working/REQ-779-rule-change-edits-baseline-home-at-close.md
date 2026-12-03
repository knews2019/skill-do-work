---
id: REQ-779
title: '[impact-rule-change] A REQ that changes a rule edits its baseline home at close'
status: claimed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-777, REQ-778, REQ-780, REQ-781]
batch: retire-behind-baseline
depends_on: [REQ-775]
domain: general
prime_files: [_dev/primes/prime-action-files.md]
impact: impact-rule-change
effort_estimate: effort-mechanical
tdd: false
maintenance: false
claimed_at: 2026-12-03T23:08:47Z
---
# A REQ That Changes a Rule Edits Its Baseline Home at Close

## What

Add a step to work.md's Lessons-Capture Phase: when a REQ changed a rule in force, the builder edits that rule in its one home under `docs/product-requirements/` in the same commit.

## Why

The Lessons-Capture Phase (`skills/do-work/actions/work-review-reference.md:42-76`) writes lessons and offers the knowledge-base handoff (`skills/do-work/actions/kb-lessons-handoff.md`). Rules get no equivalent step, so the only record of a changed rule is the REQ that changed it. Without this step the baseline REQ-775 (baseline action) writes goes stale, and REQ-776 (retire command) would retire REQs whose rule changes the baseline never recorded.

## Detailed Requirements

Add to the Lessons-Capture Phase, in substance:

> If this REQ changed a rule in force, edit that rule in its one home under `docs/product-requirements/` in the same commit. If the REQ's feature area has no requirements file yet, say so in the hand-back. Lessons files carry debugging and implementation experience only, never a rule in force.

- A project with no `docs/product-requirements/` folder skips the step silently; the step applies only where a baseline exists.

## Constraints

- One more check on every REQ close; keep it to the condition above, with no new apparatus.
- Callers reference the phase by name, not by step number.

## Dependencies

- REQ-775 (baseline action): defines `docs/product-requirements/` and the one-home rule.

## Red-Green Proof

**RED prompt/case:** A project with `docs/product-requirements/auth.md` holding "Sessions expire after 30 minutes"; a REQ changes the timeout to 60 minutes.
**Why RED now:** Nothing at close tells the builder to edit the requirements file; the rule stays at 30.
**GREEN when:** The Lessons-Capture Phase text names the edit, and following it, the REQ's commit changes `auth.md` to 60 minutes. A project without the folder sees no new step.
**Validation:** Inferred during capture

## Finding Provenance

Finding 5, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C5, close-time fold-in** (`actions/work.md` Lessons-Capture Phase, next to `actions/kb-lessons-handoff.md`): a REQ that changes a rule edits that rule's one home in the same commit."
- **Original severity:** none given.
- **Evidence:** `skills/do-work/actions/work-review-reference.md:66-76` writes lessons and the KB handoff only.
- **Surface-cost:** one check on every REQ close; earned only where a baseline exists, which is why the step is conditional on the folder.
- **Verdict:** Discuss (useful only with C1); user answered Accept on 2026-12-03.
- **Remedy:** when a REQ changed a rule and a baseline exists, the rule's one home is edited in the same commit.

## Open Questions

- [x] In a project with no `docs/product-requirements/` folder, should the close step stay silent or note "no requirements file" in every hand-back? → Stay silent; the step applies only after a baseline exists (user, verify-requests UR-202)
  Recommended: Stay silent; the step applies only after a baseline exists, so projects without one see no noise.
  Also: Note it in every hand-back (the literal reading of the input).

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` — matches "changing pipeline steps and downstream readers".

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C5 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*


## Answer Notes

- 2026-12-03 - [ ] In a project with no `docs/product-requirements/` folder, should the close step stay silent or note "no requirements file" in every hand-back?: Stay silent; the step applies only after a baseline exists (user, verify-requests UR-202)
