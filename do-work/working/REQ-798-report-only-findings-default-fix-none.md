---
id: REQ-798
title: '[impact-rule-change] Report-only findings default to "fix none"; offer "remove the rule" when one rule keeps spreading'
status: claimed
created_at: 2026-12-04T15:22:53Z
user_request: UR-214
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-rule-change
effort_estimate: effort-mechanical
route: A
write_set: [skills/do-work/actions/review-work.md]
related: [REQ-799, REQ-800]
batch: retrospective-yagni-fixes
claimed_at: 2026-12-04T15:25:07Z
dispatch_at: 2026-12-04T15:25:27Z
builder_handback_at: 2026-12-04T15:29:12Z
estimate:
  p50_active_minutes: 10
  confidence: high
  calculated_at: 2026-12-04T15:26:31Z
  basis:
    - Route A
    - 1-file write set
    - 2 acceptance criteria
---
# Report-Only Findings Default to "Fix None"; Offer "Remove the Rule" When One Rule Keeps Spreading
## What
When report-only findings are offered to the maintainer as a choice, the recommended option is "fix none". When one small rule has already spread into a third caller, also offer "remove the rule that causes it". State this once, as one or two sentences, in the shipped place that already tells the agent how to talk to the maintainer about report-only findings.

## Why
The 2026-12-04 retrospective found fixes queued for findings nobody needed fixed, and one small rule growing a new caller with each fix. Example (coordinator context, verified at capture): the rule that exact lessons-index token counts stay in sync spread from REQ-785 (closing a UR rewrites links to moved records; its requirement kept a rewritten satellite's `tokens` at `ceil(bytes / 4)`) to REQ-792 (retire refreshes lessons-index tokens), and REQ-794 (lessons-index tokens become rough estimates) then deleted the exact counts. Removing the rule at its second spread would have saved the third REQ.

## Detailed Requirements
- One statement, in one place: report-only findings offered to the maintainer default to "fix none" (the recommended option); when the same small rule has already spread into a third caller, add the option "remove the rule that causes it".
- Home (verified at capture): `skills/do-work/actions/review-work.md` Step 10, the paragraph at line 349 ("If a maintainer later decides a report-only finding deserves queue work, tell them to invoke `do-work capture`…"). It is the only shipped text that tells the agent what to say to the maintainer about report-only findings, and Step 10 is the canonical home of the report-only rule: `skills/do-work-toolbox/actions/code-review.md:212` and `actions/work-finalization-reference.md:12` defer to it.
- No other file restates it. Callers inherit it through Step 10, as they already do for the report-only rule.

## Constraints
- Net smaller elsewhere, one or two sentences here. Do not add a new step, section, finding code, or checklist row.
- Report-only stays report-only: this changes the recommended answer when findings are offered, never the routing (`impact-critical` still auto-queues; noncritical findings still end `→ report only` and mint nothing).

## Dependencies
None.

## Builder Guidance
- Places checked at capture that do NOT offer report-only findings as a choice, so they need no edit: the **Decision Brief (hand-back format)** (`actions/work-reference.md:766-790`, which renders decisions and DECIDE & STATE entries, not report-only findings), `actions/work.md`, `actions/fan-out-reference.md`, and `crew-members/clear-questions.md` (the general question contract; it has no findings rule). If the builder judges `clear-questions.md` a better single home than `review-work.md` Step 10, it may move the sentence there instead, and records why; never both.
- "A third caller" is the coordinator's threshold for "when one repeats" in the maintainer's words. Keep the condition stated as a condition, with the REQ-785 to REQ-794 chain at most as an illustrative example (`_dev/primes/prime-shell-commands.md` § Closed Enumerations Go Stale).
- Shipped prose change, so a normal suite version bump and changelog entry per `_dev/primes/prime-releases.md`.

## Capture Decisions
- **Item 1 has a home:** `review-work.md` Step 10 (line 349), as above. The coordinator's context allowed "not stating it" if no such place existed; one exists.
- **Classification:** `domain: general` (action prose). `tdd: false`: a prose rule with no runnable assertion. `impact-rule-change`: it changes the recommended answer wherever report-only findings are offered. `effort-mechanical`: one or two sentences in one known paragraph. `maintenance: false`: it adds a sentence rather than removing or narrowing one. No `priority:`: the input ranks no timing.

## Red-Green Proof
**RED prompt/case:** `grep -n -i 'fix none' skills/do-work/actions/review-work.md skills/do-work/crew-members/clear-questions.md`
**Why RED now:** prints nothing; no shipped text names a default for offering report-only findings.
**GREEN when:** the grep prints exactly one line, in the chosen home, and that sentence also names the "remove the rule" option and its third-caller condition.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "Changing … downstream readers"; relevant family `cross-action-exception-closure` (Step 10's readers inherit the rule).

## Full Context
See `do-work/user-requests/UR-214/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: (1) report-only findings default to "fix none" and offer "remove the rule" when one repeats*

## Triage

**Route: A** - Simple

**Reasoning:** The REQ names one file and one paragraph (`skills/do-work/actions/review-work.md` Step 10, the report-only capture paragraph) and asks for one or two sentences of prose. Nothing needs discovering.

**Planning:** Not required

## Plan

**Planning not required** - Route A: Direct implementation

*Skipped by work action*

## Decisions

- **D-01 — home stays `review-work.md` Step 10 (DECIDE & STATE):** the two sentences open the existing report-only capture paragraph (line 349), so the file keeps 513 lines. `skills/do-work/crew-members/clear-questions.md` was not chosen: it is the general question contract and has no findings rule, and Step 10 is the place `skills/do-work-toolbox/actions/code-review.md` and `skills/do-work/actions/work-finalization-reference.md` already defer to.
- **D-02 — no other file edited (DECIDE & STATE):** a sweep of every shipped "report only" / "promote" line found no restated default for offering findings. `skills/do-work/docs/review-work-guide.md` (Follow-ups) and `skills/do-work/actions/work-reference.md` (Discovered Tasks, the promotion-command sentence) describe routing and the capture command only, so they do not conflict and inherit the rule through Step 10, as the REQ asks.
- **D-03 — wording:** "third caller" stays as a condition with no example chain, so no closed list can go stale. The existing sentence's "If a maintainer later decides" became "If the maintainer still decides", so it reads after the new default.
- **D-04 — no RED commit:** `tdd: false` and the rule has no repository test; the RED evidence is the GREEN probe `do-work/runs/work-2026-12-04-145905/REQ-798-probe.sh` failing at base (0 matches) and passing after the edit.
