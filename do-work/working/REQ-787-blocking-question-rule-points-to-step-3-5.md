---
id: REQ-787
title: '[impact-rule-change] Blocking-question rule points to Step 3.5 so a claim never waits on a person'
status: claimed
created_at: 2026-12-04T09:30:05Z
user_request: UR-206
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-mechanical
claimed_at: 2026-12-04T09:36:41Z
---
# Blocking-Question Rule Points to Step 3.5 So a Claim Never Waits on a Person
## What
Make the suite say one thing about a question only the user can answer: when the question has a defensible default, the REQ finishes on that default and Step 8 opens the Confirm follow-up, so a claim never waits on a person. Replace the coordinator-shape sentence in `skills/do-work/actions/fan-out-reference.md:136` with a pointer to Step 3.5 instead of a second copy, and state that the Intent failure row applies only when no defensible choice exists.

## Why
In a consumer project, the coordinator kept REQ-2930 and REQ-2942 claimed for about 10 hours waiting on the maintainer. It read "A blocking question becomes a `pending-answers` follow-up, never a wait" as "fail the REQ and recapture", saw that failing would cut the link to 9 built commits, and held the claim instead. A held claim shows as in progress, so no board column, clarify run or notification surfaced the question.

## Context
- Finding F2 of a validate-feedback triage (source: pasted text, consumer run report). Surface-cost: N/A (wording only, no new state or mechanism).
- The rule already exists: `skills/do-work/actions/work-selection-reference.md:112-134` (Step 3.5, "Best Judgment, Not a Gate", including "Why not block?" at line 134), with the Confirm follow-up template at `skills/do-work/actions/work-reference.md:577`.
- The Intent row is at `skills/do-work/actions/work-reference.md:705`. Its "builder couldn't determine what to build" is the only case for failing and recapturing.
- Step 3.5 is worded around Open Questions from capture. The builder checks that the pointer target also covers a question that arises during the build or the integration. If it does not, widen the condition in Step 3.5 itself (one home), never restate the rule at line 136.
- The line-136 sentence came from REQ-689 (adding `do-work run --coordinate`), commit `71c1ee5b`.
- No queued REQ shares this root cause (the queue was empty at capture).

## Red-Green Proof
**RED prompt/case:** A coordinator holds a REQ whose builder branch has landed commits and meets a question only the maintainer can answer. It reads `fan-out-reference.md:136` and the Intent row at `work-reference.md:705`.
**Why RED now:** Line 136 says the question "becomes a `pending-answers` follow-up, never a wait" but not what happens to the original REQ. The Intent row says "fail and recapture" without a no-defensible-choice condition, so failing (and losing the branch link) or holding the claim both look allowed.
**GREEN when:** `grep -n 'never a wait' skills/do-work/actions/fan-out-reference.md` no longer finds a restated rule; line 136's place holds a pointer to `work-selection-reference.md` Step 3.5. Following that pointer reaches "finish on the default; Step 8 opens the Confirm follow-up; never hold a claim", and that text covers questions raised during build and integration. The Intent row names "no defensible choice exists" as its condition.
**Validation:** User confirmed (remedy given in the capture request).

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md`: cost 9024 tokens, over the 2000-token budget and `slugged: partial`, so no targeted form. Matched because the change edits a status contract in action prose.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-206/input.md` (F2, source: pasted text, consumer run report)*
