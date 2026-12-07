---
id: REQ-847
title: '[impact-rule-change] The testing guide says what a good test is and what must survive a cut'
status: completed
created_at: 2026-12-07T19:12:00Z
user_request: UR-232
domain: testing
prime_files: [_dev/primes/prime-action-files.md]
impact: impact-rule-change
effort_estimate: effort-mechanical
tdd: false
maintenance: false
related: [REQ-843, REQ-844, REQ-845, REQ-846, REQ-848]
batch: test-gate-cost
write_set: [skills/do-work/crew-members/testing.md, skills/do-work-toolbox/crew-members/testing.md, skills/do-work-toolbox/actions/maintainability-audit.md]
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-07T19:46:41Z
  basis:
    - Route A
    - 4-file write set
    - 2 subsystems involved
    - 3 acceptance criteria
claimed_at: 2026-12-07T19:46:40Z
route: A
review_at: 2026-12-07T19:49:19Z
kb_status: pending
commit: 778af7abc11502334301468e81e2e599f09a022e
heavy_verified_at: 2026-12-07T19:58:34Z
heavy_verified_revision: d17ff7f0245aa34b2a7c199d954fa332f6c14a2b
completed_at: 2026-12-07T19:58:49Z
release_at: 2026-12-07T19:58:49Z
---
# The Testing Guide Says What a Good Test Is and What Must Survive a Cut

## What

Add about eight short lines to the core testing guide: what a good test catches, waiting on conditions instead of fixed sleeps, no deletion quota, and what must still be proven before a slow test is cut. The toolbox copy points to them, and the maintainability audit gains the feedback's list of weak-test signals.

## Why

The feedback sentences this answers, verbatim: "The skill should encourage tests that detect concrete product defects, not test-count growth." and "Do not impose a percentage deletion quota or delete tests solely because they are slow. Preserve unique evidence for data integrity, recovery, authorization, concurrency, and important user behavior." and "Prefer deterministic synchronization over sleeps."

## Detailed Requirements

From the user's feedback, verbatim:

> The skill should encourage tests that detect concrete product defects, not test-count growth.

> Do not impose a percentage deletion quota or delete tests solely because they are slow. Preserve unique evidence for data integrity, recovery, authorization, concurrency, and important user behavior.

> Prefer deterministic synchronization over sleeps.

The feedback's list of weak-test candidates, verbatim:

> - source-text, formatting, or layout assertions duplicating stronger checks;
> - assertions that merely verify mock wiring;
> - tests of framework or language behavior;
> - checks already enforced by types or static analysis;
> - duplicate scenarios with no distinct failure signal;
> - arbitrary sleep and wall-clock assertions;
> - expensive process fixtures where a smaller test proves the same contract.

### Capturer's notes, not the user's words

Copied from the committed capture prompt `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`, request 5, which the user approved for capture.

- **Problem:** `skills/do-work/crew-members/testing.md` has a core principle and a list of anti-patterns. It says nothing about fixed sleeps, about test count, or about what to check before a slow test is removed. `skills/do-work/actions/work-testing-reference.md` demands that every test-file invocation stays under 30 seconds, and an agent can meet that by deleting the slow test. `skills/do-work-toolbox/actions/maintainability-audit.md` Step 5, item 4 names three signals of a weak test and misses the rest of the feedback's list.
- **Wanted:**
  1. About eight short lines in `skills/do-work/crew-members/testing.md`: a new test names the product defect it would catch; a test waits for a condition, not for a fixed time; there is no deletion quota; slow is never a reason by itself; before a test is deleted or shrunk, another test must still prove the same thing for data integrity, recovery, authorization, concurrency and important user behavior.
  2. `skills/do-work-toolbox/crew-members/testing.md` is a near copy that already points to the core file for one section. Give it a pointer for the new lines, not a second copy.
  3. Item 4 of the audit's Step 5 gains the feedback's candidates as illustrative signals, with the same no-quota guard.

## Constraints

- Read `_dev/primes/prime-action-files.md` first. Key each rule on its condition and mark the list as illustrative.
- Batch-wide, not wanted in any request of this batch: a test scheduler, a machine-wide lock or a lock daemon; a receipt for every tested commit; a separate integration branch or batch merges; a rule that every commit under `do-work/` is safe for tests.

## Dependencies

None.

## Red-Green Proof

**RED prompt/case:** read `skills/do-work/crew-members/testing.md` for guidance on fixed sleeps, test count, or what must survive before a slow test is deleted.
**Why RED now:** none of these is stated.
**GREEN when:** the three files carry the new lines and pointer as described, checked in review. No program can run this proof; do not add a lock-in test for it.
**Validation:** Inferred during capture (from the approved capture prompt's Proof line)

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — cost 10,000 tokens, over the 2,000 budget; `slugged: partial`, so no targeted entry is allowed. Matched because the request edits crew-member and action prose.

## Full Context

See `do-work/user-requests/UR-232/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Put the condition for removing a test in the core testing guide. Link the toolbox guide to it and apply it when the audit reviews a test.
- [x] **[APPLY]:** Added guidance for selecting, synchronizing and trimming tests. Updated the toolbox pointer and the audit question.
- [x] **[UNIFY]:** Reviewed the three documents for retained coverage, the requested audit examples and the relative link between packages.

*Source: follow-up request 5 of `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md` ("The testing guide says what a good test is and what must survive a cut"), captured on the user's answer "Capture all five follow-ups plus the tag fix".*

## Implementation Summary

The testing guide now asks which product failure a test catches and what evidence will remain if it is removed. The audit uses examples to find candidates for review.

- `docs/product-requirements/maintainability-audit.md` (modified)
- `skills/do-work-toolbox/actions/maintainability-audit.md` (modified)
- `skills/do-work-toolbox/crew-members/testing.md` (modified)
- `skills/do-work/crew-members/testing.md` (modified)

## Decisions

D-01. Kept the replacement-coverage rule in the core guide and linked to it from the toolbox so editors can find the rule in one place.

## Qualification

The merged change covers all five protected behavior areas and all seven audit examples. Both toolbox references resolve to the core guidance. The requirements record reflects the audit rule. The package link check passed.

## Testing

Reviewed the new guidance against the seven examples and five protected areas. The focused check validates links in the installed package layout. The repository check and the focused check passed on `778af7abc11502334301468e81e2e599f09a022e`. GATE-EXIT=0 WALL=118s REV=778af7abc11502334301468e81e2e599f09a022e

## Heavy Verification Plan

Base `caeddb2d3142d436743629f7b2918ca07d51a514`, target `778af7abc11502334301468e81e2e599f09a022e`.
- staged-skills — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — skills/do-work-toolbox/actions/maintainability-audit.md matched subtree skills, skills/do-work-toolbox/crew-members/testing.md matched subtree skills, skills/do-work/crew-members/testing.md matched subtree skills

## Heavy Verification Result

Target `778af7abc11502334301468e81e2e599f09a022e` was included in the tested commit `d17ff7f0245aa34b2a7c199d954fa332f6c14a2b`.
- staged-skills executed, exit 0, 38 seconds.
