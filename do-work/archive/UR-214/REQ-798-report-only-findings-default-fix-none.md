---
id: REQ-798
title: '[impact-rule-change] Report-only findings default to "fix none"; offer "remove the rule" when one rule keeps spreading'
status: completed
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
integration_at: 2026-12-04T15:29:26Z
review_at: 2026-12-04T15:36:36Z
kb_status: pending
heavy_verified_at: 2026-12-04T15:36:36Z
heavy_verified_revision: 682f64f0248657dbd09d6e5a0190f53237f5e9d6
commit: 682f64f0248657dbd09d6e5a0190f53237f5e9d6
completed_at: 2026-12-04T15:36:57Z
release_at: 2026-12-04T15:36:57Z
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
- [x] **[PLAN]:** Route A: open the existing report-only capture paragraph in review-work.md Step 10 (line 349) with two sentences that state the fix-none default and the third-caller condition; edit no other file. (from the builder hand-back)
- [x] **[APPLY]:** One commit 794cac66 changed one line in skills/do-work/actions/review-work.md (1 insertion, 1 deletion); the existing sentence's opening now reads "If the maintainer still decides". (from the builder hand-back)
- [x] **[UNIFY]:** git diff --stat e725151d..794cac66 shows one file, 1+/1-, no debug artifacts; the file stays 513 lines. audit-lockins.sh, shipped-package-reference-contract.sh and contract-regressions.sh exit 0 in the worktree; the GREEN probe fails at base (0 matches) and passes after the edit. (from the builder hand-back)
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

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/review-work.md` (modified)

**What was done:** Step 10's report-only capture paragraph now opens with two sentences. When report-only findings are offered to the maintainer as a choice, the recommended option is "fix none". When they come from one small rule that has already spread into a third caller, the option "remove the rule that causes it" is also offered. The next sentence now starts "If the maintainer still decides", so it reads after the new default. Routing is unchanged, and the file stays 513 lines (1 insertion, 1 deletion). Builder commit 794cac66, merged as 682f64f0.

## Discovered Tasks

*(from the builder hand-back)*

none

## Qualification

**Gate records:** `advance --diff-range 45a6c549..682f64f0` returned success: qualify satisfied (P-A-U ticked, no debug artifacts). Route A, so there is no declared Scope to compare.

**Requirement trace (diff 45a6c549..682f64f0, 1 file, 1 insertion, 1 deletion):**
- R1 one statement in one place: `git grep -n -i "fix none"` over `skills/` at the merge prints exactly one line, review-work.md line 349 inside Step 10. That line names the fix-none default, the "remove the rule that causes it" option and its third-caller condition. Met.
- R2 home is Step 10's report-only capture paragraph: the two sentences open that paragraph. Met.
- R3 no other file restates it: the range touches only review-work.md. Met.
- Constraints: no new step, section, finding code or checklist row; the file stays 513 lines. The routing sentences (impact-critical auto-queues, noncritical findings end with the report-only suffix and mint nothing) are unchanged. The condition is stated as a condition, with no example chain. Met.

**Scope comparison:** Route A, no Scope list. The write set is `skills/do-work/actions/review-work.md` only, and the range touches only that file. CHANGELOG and VERSION are untouched by the branch.

## Testing

**Tests run:** repository gate `bash _dev/tests/maintainer-verify.sh` at merge 682f64f0 in the detached run checkout (stage reuse off), exit 0, 181 s, first run, 1-minute load 3.62 at start. Slowest test file per Go module: do-work-cli run_scope_capacity_test.go 28.08 s, queue-kanban strict_behavior_regression_test.go 25.66 s; none over the 30 s budget. The REQ probe `do-work/runs/work-2026-12-04-145905/REQ-798-probe.sh` passed through `advance`, which recorded the green gate.
**Result:** pass.
**Red-green validation (tdd: false, prose REQ):** from the hand-back, the probe at base e725151d exited 1 (0 "fix none" lines under skills/); at the builder tip 794cac66 and at the merge it passes (one line, review-work.md line 349, inside Step 10).
**New/updated tests:** none (REQ D-04: the rule has no repository test).
**Heavy verification plan:** range 45a6c549caa456f04182b10c9c03186aa8945bca..682f64f0248657dbd09d6e5a0190f53237f5e9d6; one lane, staged-skills (`env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`; reason: skills/do-work/actions/review-work.md matched subtree skills).

## Review

**Overall: 100%** | 2026-12-04T15:36:36Z

Reviewer: Gemini 4 Neon (high thought level) through a T3 delegate, Route A quick scan, read-only; full report in `do-work/runs/work-2026-12-04-145905/REQ-798-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | N/A (prose only; grep probe) |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Named checks:** (a) the rule is stated once, at review-work.md line 349, as two conditions with no example list; the routing lines (impact-critical auto-queues, noncritical findings end with the report-only suffix and mint nothing) are untouched. (b) the grep for "report-only", "report only" and "fix none" over skills/ (76 hits) finds no other shipped default for offering findings; I re-ran the "fix none" and "remove the rule" greps and each prints only line 349. (c) two short plain sentences; 513 lines before and after. (d) entry-path sweep: work-review-reference.md, ai-evaluation-loop-reference.md, the toolbox code-review.md, work-finalization-reference.md and work-reference.md (Discovered Tasks) all defer to Step 10; the general.md Discovered-Tasks contracts, capture.md, capture-reference.md, the guides, next-steps.md and the toolbox scanners (stray-check, periodic-check, quick-wins, validate-feedback, ui-review) offer no conflicting default. clear-questions.md's rule to put the recommended option first agrees with it. (e) anti-bloat: 0 extra helpers, options, files, sections or tests.

**Important findings:** None
**Minor findings:** None
**Rejected findings:** None
**Acceptance:** Pass. Live acceptance (a later review that offers report-only findings and recommends "fix none") is unassessed.
**Follow-ups created:** None
**Verdict:** Approve

## Heavy Verification Plan

Base 45a6c549caa456f04182b10c9c03186aa8945bca, target 682f64f0248657dbd09d6e5a0190f53237f5e9d6.
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — skills/do-work/actions/review-work.md matched subtree skills

## Heavy Verification Result

Target 682f64f0248657dbd09d6e5a0190f53237f5e9d6, execution revision 682f64f0248657dbd09d6e5a0190f53237f5e9d6, no lane skipped.
- staged-skills: executed, exit 0, 40 s

## Lessons Learned

**What worked:** capture verified the single home (Step 10 line 349) and the GREEN probe up front, so the build was one line and the probe checked exact placement.
**What didn't:** nothing; none beyond the hand-back, which proposed no lesson.
**Worth knowing:** callers that defer to review-work.md Step 10 inherit a new default without edits, so a one-place rule needed no restatement sweep.

## Orientation

`skills/do-work/actions/review-work.md` Step 10 owns the report-only rule and now also the default answer when report-only findings are offered to the maintainer.

## Timing

Observed 2026-12-04T15:25:27Z to 2026-12-04T15:36:36Z: 11m 09s total, 13m 44s attributed across 6 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 4m 06s | 2 |
| builder-work | 3m 46s | 1 |
| review | 3m 44s | 1 |
| planning | 2m 04s | 1 |
| handback-merge | 4s | 1 |

Slowest stage: builder-work / builder worktree build, 3m 46s, outcome success.
