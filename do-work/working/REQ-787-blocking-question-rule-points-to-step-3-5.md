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
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-04T09:39:11Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
dispatch_at: 2026-12-04T09:42:31Z
builder_handback_at: 2026-12-04T10:05:12Z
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

## Triage

**Route: A** - Simple

**Reasoning:** The REQ names the three action files, the exact sentences and the remedy. It is a wording change with no code, so exploration and planning add nothing.

**Planning:** Not required

## Decisions

Pre-dispatch decisions (coordinator run `work-2026-12-04-091316`, unattended). The builder continues from D-07.

- **D-01 — DECIDE & STATE.** Route A, `tdd: false`. The proof is the GREEN grep probe `do-work/runs/work-2026-12-04-091316/REQ-787-probe.sh`, which fails 11 of its 15 checks at base `ca059dfd` and passes all 15 on a scratch copy with the D-02 to D-04 text applied.
- **D-02 — DECIDE & STATE.** Step 3.5 does not yet cover the case that caused the incident. It is worded around capture's `## Open Questions`. Build-time questions reach Step 8 through Step 6's ESCALATE D-XX entries, but a question met by an integrator or coordinator after the build is covered nowhere, and no text says "never hold a claim". So the builder widens Step 3.5 itself (one home): one short paragraph right after the heading. It covers any question only the user can answer, from capture, the build or the integration. It says that when a defensible default exists, the REQ finishes on that default, recorded as an ESCALATE D-XX with Value and Risk, Step 8 opens the Confirm follow-up (`actions/work-reference.md` → **Builder-Decided Follow-up Template (Step 8)**), and no claim is ever held to wait for a person. Only when no defensible choice exists does the REQ fail as Intent (`actions/work-reference.md` → **Failure Classification (Step 8)**). The heading text stays unchanged because it is the anchor other text cites.
  Exact paragraph (the probe pins its phrases; wording may only change where the probe's fixed strings survive):

  > **Any question only the user can answer follows this step**, whether it comes from capture's Open Questions or arises during the build or the integration. When the question has a defensible default, the REQ finishes on that default: record it as an ESCALATE D-XX with Value and Risk, and Step 8 opens the Confirm follow-up (`actions/work-reference.md` → **Builder-Decided Follow-up Template (Step 8)**). A REQ never holds a claim while it waits for a person. Only when no defensible choice exists does the REQ fail as Intent (`actions/work-reference.md` → **Failure Classification (Step 8)**).
- **D-03 — DECIDE & STATE.** In `skills/do-work/actions/fan-out-reference.md`, the coordinator-shape paragraph (the one that starts "Under `--coordinate` this shape is mandatory.") replaces "A blocking question becomes a `pending-answers` follow-up, never a wait." with one pointer sentence: "A question only the user can answer never holds a claim: `actions/work-selection-reference.md` Step 3.5." The words "never a wait" leave the file.
- **D-04 — DECIDE & STATE.** In `skills/do-work/actions/work-reference.md`, the Failure Classification row that starts `| **Intent** |` changes only its Symptoms cell to: "Requirements are ambiguous or contradictory and no defensible choice exists, so the builder couldn't determine what to build. A question with a defensible default is not an Intent failure (`actions/work-selection-reference.md` Step 3.5)." The Recovery cell stays byte for byte. Find the row by its text: REQ-784 edits the same file, so its line number (705 at base `ca059dfd`) can move.
- **D-05 — DECIDE & STATE.** The three-attempt stop in `work-reference.md` ("use `pending-answers` only when progress genuinely requires a user decision") stays unchanged. It already means the no-defensible-choice case, which the new Intent condition makes explicit. Editing it would restate the rule a third time.
- **D-06 — DECIDE & STATE.** `_dev/primes/lessons-action-files.md` stays dropped from `required_lessons`: 9024 tokens against a 2000-token budget, and a `slugged: partial` satellite cannot use the targeted form. The brief points the builder at the two bullets that apply by family name (`restated-mechanism-unchecked` for REQ-689, the source of the line-136 sentence, and `condition-preserving-prose-extraction` for REQ-653). This is guidance, not a listed lesson.

## Plan

**Planning not required** - Route A: Direct implementation

*Skipped by work action*
