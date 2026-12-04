---
id: REQ-803
title: '[impact-rule-change] A restated rule found in review is deleted to a pointer, never reworded'
status: claimed
created_at: 2026-12-04T18:07:51Z
user_request: UR-215
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: false
impact: impact-rule-change
effort_estimate: effort-mechanical
related: [REQ-801, REQ-802]
batch: run-5-prose-reduction
claimed_at: 2026-12-04T18:09:23Z
dispatch_at: 2026-12-04T18:09:40Z
---
# A Restated Rule Found in Review Is Deleted to a Pointer, Never Reworded
## What
When a review finds a stale restatement of a rule, the fix deletes the restatement and leaves a pointer to the rule's one home. It never rewords the copy. State this once, by extending the existing rule, not by adding a second one.
## Capture Decisions
Verified on 2026-12-04:
- **Home:** `skills/do-work/actions/review-work.md` Step 6, **Restatement Sweep**, item 3 ("Every stale restatement is a finding"). It says what a stale restatement is, but not how to fix it. Add the remedy there. It ships, so builders and integrators read it; `_dev/primes/prime-action-files.md` cannot be cited by shipped files.
- **Existing rule to extend, not duplicate:** the `restated-mechanism-unchecked` lesson for REQ-787 in `_dev/primes/lessons-action-files.md` already says "replace a restatement with a pointer to the rule's one home, and widen the home when the pointer's case is not covered there". The review-work sentence carries that rule, including the "widen the home" case. The prime's Cross-Referencing section covers path spelling only, so it needs no change.
- **Pointers, not copies, in the callers:** `actions/work-review-reference.md` (Restatement sweep (MUST)) and `actions/fan-out-reference.md` (Restatement sweep and wave-end set-aside) each re-describe the sweep trigger. The builder cuts them to pointers where they restate Step 6, which also gives net deletion.
- **Where the retrospective was wrong:** REQ-800 (qualify path rule) deleted its two stale guide sentences (its D-07), it did not reword them. REQ-794 review F1 annotated a stale lesson bullet; lesson bullets are history, so annotation fits there and the rule does not apply to them. Only REQ-793's case was not checked in detail.
## Red-Green Proof
**RED prompt/case:** A reviewer finds a sentence in `actions/work.md` that restates a rule from `actions/work-reference.md` with an old meaning.
**Why RED now:** Step 6 makes it a finding but gives no remedy, so fixes reword the copy, and the copy can drift again.
**GREEN when:** `review-work.md` Step 6 item 3 states the remedy (delete the restatement to a pointer; widen the home if the pointer's case is missing there; never reword), `git grep -n -i 'never reword' -- skills` finds it in one place, and the two caller files point to Step 6 rather than restate it. The diff deletes more lines than it adds.
**Validation:** Inferred during capture
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: (A3) a restated rule found in review is deleted to a pointer, never reworded*
## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial` so the targeted `#restated-mechanism-unchecked` form is not allowed — matched on that family by name. The REQ-787 bullet it needs is quoted in Capture Decisions above.
## Full Context
See `do-work/user-requests/UR-215/input.md`.
