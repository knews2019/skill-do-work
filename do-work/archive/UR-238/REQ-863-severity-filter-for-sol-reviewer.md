---
id: REQ-863
title: 'Severity filter so the Sol reviewer blocks only on real defects'
status: completed
created_at: 2026-12-09T13:34:17Z
user_request: UR-238
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-10T15:06:49Z
  basis:
    - Route B
    - 6-file write set
    - 2 subsystems involved
    - 4 acceptance criteria
write_set: [skills/do-work/actions/ai-evaluation-loop-reference.md, skills/do-work/actions/review-work.md, skills/do-work/actions/work-review-reference.md, skills/do-work/actions/work.md, skills/do-work/actions/work-reference.md, skills/do-work/actions/kb-lessons-handoff.md, skills/do-work/actions/worktree-isolation-reference.md, skills/do-work/docs/work-guide.md, skills/do-work/docs/review-work-guide.md]
required_lessons: [_dev/primes/lessons-action-files.md#restated-mechanism-unchecked, _dev/primes/lessons-action-files.md#cross-action-exception-closure, _dev/primes/lessons-action-files.md#status-as-phase-marker]
claimed_at: 2026-12-10T15:06:22Z
route: B
review_at: 2026-12-10T15:28:43Z
remediation_at: 2026-12-10T15:34:28Z
re_review_at: 2026-12-10T15:34:28Z
kb_status: pending
commit: e89c477790121ecb0f289ee007a088016972f929
heavy_verified_at: 2026-12-10T15:33:20Z
heavy_verified_revision: e89c477790121ecb0f289ee007a088016972f929
completed_at: 2026-12-10T15:35:26Z
release_at: 2026-12-10T15:35:26Z
---
# Severity Filter So the Sol Reviewer Blocks Only on Real Defects
## What
Reviews by `gpt-6.2-sol` must pass through a severity filter, so that only findings above a blocking bar can stop approval. Today Sol is too pedantic and its change requests block everything.
## Why
The user: "otherwise its just being too pedantic and blocking everything".
## Context
- Evidence from the last run, `do-work/runs/work-2026-12-08-115857/model-report.md`: Sol found every real defect (about 17), but "it never ran out of new cases on one function: after three rounds its findings needed a hook plus exact timing. A coordinator must set a severity rule in the brief and decide where to stop."
- In that run the severity rule existed only in a hand-written brief (`do-work/runs/work-2026-12-08-115857/REQ-861-review-brief.md`: MUST-FIX = wrong, incomplete against the request, loses or damages data, or breaks an entry path; Minor/Nit = report only; request changes only with at least one MUST-FIX). Sol still rated a millisecond-window race plus a resetting pre-commit hook as must-fix and `impact-critical`, and the coordinator had to overrule it by hand (REQ-862 (commit helper binds its commit by reflog marker), section Review). That ended a chain of four review rounds on one function.
- The shipped rules that make a pedantic reviewer block: `skills/do-work/actions/ai-evaluation-loop-reference.md` Step 4 approves only when "every required reviewer explicitly approve[s]", so a request-changes verdict over non-material findings blocks approval and burns rounds until the stall limit. The caller-owned evidence-only review form in `skills/do-work/actions/review-work.md` carries no shipped severity bar for the reviewer's verdict.
## Capturer's notes
- The filter must be applied by the parent to the reviewer's findings, not only stated in the brief: the run above shows Sol does not obey a brief-only rule.
- Pushback recorded, builder decides: key the rule on finding severity and likelihood, not on the model name. Model names change (`gpt-6.2-sol` today), and a reviewer-neutral bar also covers Sol.
## Red-Green Proof
**RED prompt/case:** A sol-loop review of a candidate where Sol returns `REQUEST-CHANGES` and its only finding needs exact timing plus a specific hook, loses no data, and existed before the change.
**Why RED now:** The shipped approval rule needs an explicit approve from every required reviewer, so this verdict blocks approval and the loop spends rounds until it stops unresolved.
**GREEN when:** The shipped instructions make the parent classify that finding below the blocking bar, record it as report only with the reviewer's own rating kept, and treat the verdict as non-blocking; a finding that meets the bar (wrong behavior, unmet requirement, data loss or damage, broken entry path) still blocks.
**Validation:** Inferred during capture
## Open Questions
- [x] Should the filter apply only to Sol, or to every reviewer seat (council members, ordinary review subagents)? → Every reviewer: one blocking bar, defined once, applied by the orchestrating agent to all findings, including Round 1 reviews and fix checks.
  Recommended: every reviewer, with one blocking bar defined once; Sol is the reviewer that exposed the gap, and a model-specific rule goes stale when the model changes.
  Also: Sol only, as the user's words name it.
  Answered 2026-12-09 by the user at capture time (ask-user tool). Reason: the rule survives model changes, and builders meet the same bar in Round 1 and at the fix check.
## Addendum (2026-12-09)

User added context on a December 8 run in another project (full text in UR-239 (context on the December 8 run where the Sol fix check jammed the board), `do-work/user-requests/UR-239/input.md`). Summary:

- That run reviewed Round 1 with a softer model and used `gpt-6.2-sol` only for the fix check after the single fix round. The run's own rule archived a REQ as `failed` when the fix check still found a must-fix.
- Sol has no severity filter: it gave a one-sentence doc overstatement, a 5-line test-fixture flaw, or an edge case that cannot cause a wrong result the same `NEW-MUST-FIX` weight as a real bug. It returned `NEW-MUST-FIX` on 26 of 28 fix checks, and 24 REQs became `failed`.
- The board keeps every archived `failed` card under Needs input · Blocked until `do-work abandon`, so the run left 39 stalled cards.
- Sol also found real defects on complex builds, so the goal is a filter, not removing Sol.

Scope decided with the user (ask-user tool, 2026-12-09):

- **Added requirement:** review findings never mark a REQ `failed`. This covers the first review, a fix check, and any coordinator rule in a run prompt. When blocking findings remain after the allowed fix round, the REQ ends `completed-with-issues` and the findings stay in its Review section, routed by impact as today (`skills/do-work/actions/work-review-reference.md` already does this for ordinary review). The shipped skill must state it as a rule a coordinated run cannot override, so a run prompt cannot recreate the 24 failed cards.
- **Reach:** the severity filter applies to every reviewer, not only Sol (Open Questions above).
- **Out of scope:** the board's rule that shows `failed` cards under Needs input · Blocked stays as it is, because it is right for real failures. The Round 1 reviewer change the user already approved is tracked elsewhere and is not part of this REQ.

Extra RED/GREEN case: a coordinated run whose fix check returns a must-fix after the one fix round. RED today: nothing shipped stops the run's own rule from archiving it as `failed`. GREEN: the shipped instructions require `completed-with-issues` with the findings kept in the Review section, and a finding below the blocking bar (for example, a doc sentence that overstates working code) does not count as a must-fix.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Exploration-guided: one home for the bar in review-work.md, pointers from eight files (hand-back Decisions D-02).
- [x] **[APPLY]:** Nine instruction files changed in commit 676b9ed1, all inside the declared Scope.
- [x] **[UNIFY]:** git diff --stat main...HEAD reviewed; contract-regressions.sh and shipped-package-reference-contract.sh passed; git grep shows no file still states the old rule.
*Source: gpt 6.2 sol needs a severity filter, otherwise its just being too pedantic and blocking everything*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear (one blocking bar applied by the orchestrating agent, and review findings never mark a REQ failed), and the request names the two main files. The rule is restated in several review and finalization instruction files, so the builder must find every place first.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Paths are relative to the repo root. Line numbers are from the current checkout. Nothing was edited.

### A. Rules that decide whether a review blocks approval or starts a fix round

- `skills/do-work/actions/ai-evaluation-loop-reference.md:41` — Step 3 asks each reviewer for "an explicit approve/request-changes verdict". This is the input the filter must classify.
- `skills/do-work/actions/ai-evaluation-loop-reference.md:49` — "Material means an evidence-supported unmet requirement, correctness, security, data-integrity, or meaningful regression issue; a stylistic nit is not material." Closest existing bar, but it does not cover a timing or hook edge case or a doc overstatement.
- `skills/do-work/actions/ai-evaluation-loop-reference.md:59` — Approve needs "the parent and every required reviewer explicitly approve" and "zero supported material findings". One request-changes verdict therefore blocks approval.
- `skills/do-work/actions/ai-evaluation-loop-reference.md:60` — Stop unresolved after two rounds of disagreement, five total rounds, or two rounds without improvement. These are the stall and round limits.
- `skills/do-work/actions/ai-evaluation-loop-reference.md:37` — One round is one full pass; "Never dispatch a sixth round".
- `skills/do-work/actions/ai-evaluation-loop-reference.md:61` — Continue means make accepted in-scope fixes and return to Step 2.
- `skills/do-work/actions/ai-evaluation-loop-reference.md:69` — Unresolved selected evaluation becomes `completed-with-issues` via Step 8; remaining findings go through the Step 10 impact rule once.
- `skills/do-work/actions/review-work.md:35` — Caller-owned evidence-only form: "approve only with required acceptance evidence and no supported material unresolved finding".
- `skills/do-work/actions/review-work.md:224` — In caller-owned form, scores "do not grant approval or override a material finding".
- `skills/do-work/actions/review-work.md:226` — Score caps: "Risk = Critical caps the overall at 60%" and "Acceptance = Fail caps at 50%". A severity label therefore moves the score, which moves the route.
- `skills/do-work/actions/review-work.md:303` — Ordinary verdict mapping: "Request changes = Acceptance Fail or Overall < 50%". This turns a low score into a fix round.
- `skills/do-work/actions/review-work.md:473` — "Don't block on minor issues in ordinary review"; caller-owned form: "any supported material defect still prevents approval regardless of its severity label". Two bars for two forms.
- `skills/do-work/actions/work-review-reference.md:7` — Selected loop replaces the ordinary dispatch, score branches and one-remediation policy.
- `skills/do-work/actions/work-review-reference.md:21` and `:22` — Pass, or Partial, goes to `completed`. Only impact-critical findings auto-queue.
- `skills/do-work/actions/work-review-reference.md:23` — "Acceptance = Fail OR overall < 50%: Do NOT archive as completed." The trigger is the score or acceptance, not a blocking finding, and the outcome is left open.
- `skills/do-work/actions/work-review-reference.md:27` — "The builder gets ONE remediation attempt."
- `skills/do-work/actions/work-review-reference.md:29` — After failed remediation, set `status: completed-with-issues` and route findings through Step 10.
- `skills/do-work/actions/work.md:143` — Table row: Acceptance = Fail → one remediation, then `completed-with-issues`.
- `skills/do-work/actions/work.md:144` — Table row: a review agent that fails is skipped; the run continues.
- `skills/do-work/actions/work.md:145` — Table row: a selected loop that cannot approve persists "unresolved / not approved"; Step 8 selects `completed-with-issues`.
- `skills/do-work/actions/work-reference.md:17` — A selected evaluation can be unresolved while its lifecycle result is `completed-with-issues`, which satisfies dependencies.
- `skills/do-work/actions/review-work.md:138` — Restatement findings are judged Important or Minor.
- `skills/do-work/actions/review-work.md:310` — Self-validation issues are "Important findings" passed to Step 10. The filter must cover this path too.

### B. Where a review outcome can reach `failed`, or where failed vs completed-with-issues is chosen

- No shipped review rule names `failed`. Review outcomes go to `completed` or `completed-with-issues` only (`work-review-reference.md:21-29`, `work.md:143`, `ai-evaluation-loop-reference.md:69`). The Sol run's `failed` cards came from a run-prompt rule outside `skills/`.
- `skills/do-work/actions/work-reference.md:692` — Failure Classification. It covers implementation and plan failures, and says a review-generated failed REQ "does not suppress its failure follow-up". That lets a review-generated REQ reach `failed` without saying findings cannot cause it.
- `skills/do-work/actions/work-reference.md:708-716` — Symptom table (Intent, Spec, Code, Environment). No row names review findings. The "Code" row ("tests fail, runtime errors, logic errors") is the nearest route a fix-check finding could be read into.
- `skills/do-work/actions/work-reference.md:723` — Procedure: `status` and `error_type` are "authored as finalization intent". This is where a run prompt would have to be blocked.
- `skills/do-work/actions/work.md:55` and `:57` — The orchestrator judges "retry/failure classification". A coordinator run prompt could bend this judgment.
- `skills/do-work/actions/work.md:137` and `:141` — Plan or implementation failure → `failed`. Not review paths; listed as the existing failed routes.
- `skills/do-work/actions/worktree-isolation-reference.md:93` — "A failed review sends the REQ back to Step 6". Uses "failed" for a finding outcome, which conflicts with the new rule.

### C. Severity labels and existing thresholds

- `skills/do-work/actions/review-work.md:126` — Risk labels: Critical / Low / None.
- `skills/do-work/actions/review-work.md:197` — Acceptance labels: Pass / Partial / Fail / Untested.
- `skills/do-work/actions/review-work.md:229-233` — Score bands. Line 233: Nit "never block a recommendation of Approve".
- `skills/do-work/actions/review-work.md:258`, `:261`, `:264` — Template labels **Important:**, **Minor:**, **Nit:**, each with impact tokens.
- `skills/do-work/actions/review-work.md:344` — Impact tokens: impact-critical, impact-user-visible, impact-rule-change, impact-negligible.
- `skills/do-work/actions/review-work.md:346` — "The impact judgment routes; it never re-scores ... Do not downgrade a real issue." The filter must not look like a re-score, so this needs a stated carve-out.
- `skills/do-work/actions/work-reference.md:125` and `skills/do-work/docs/capture-guide.md:41` — The four `impact:` values.
- `skills/do-work/actions/kb-lessons-handoff.md:19` — "did not fail (no blocking `Important` findings)". The only existing "blocking" wording next to a severity label.
- No hit for "blocking bar", "severity threshold" or "severity filter" under `skills/`.

### D. Restatements that would need the same change

- `skills/do-work/docs/work-guide.md:55` — Discovered Tasks: "only impact-critical items auto-queue".
- `skills/do-work/docs/work-guide.md:65` and `:66` — Partial and Fail rows. Row 66 says "One remediation attempt, then archive with issues" and needs the never-failed rule.
- `skills/do-work/docs/work-guide.md:86` and `:90` — Five rounds, stall limits and loop result wording (restates A).
- `skills/do-work/docs/work-guide.md:127` — "Failures classify, archive, and queue follow-ups". Check it does not imply review failures archive as `failed`.
- `skills/do-work/docs/work-guide.md:186` — "Failed items ... if a REQ fails review, the system tries one remediation pass ... archives with issues". Mixes review outcomes and `failed` under one heading. The main doc to fix.
- `skills/do-work/docs/review-work-guide.md:57`, `:67` and `:73` — Impact rule and loop wording.
- `skills/do-work/actions/work-reference.md:17` — Restates the `completed-with-issues` result of a selected loop.
- `skills/do-work/actions/kb-lessons-handoff.md:19` — "did not fail (no blocking Important findings)".
- `skills/do-work/actions/worktree-isolation-reference.md:93` — "A failed review sends the REQ back".
- `skills/do-work/actions/abandon.md:16` — Restates the failed route. Change only if the failed-route wording moves.
- `skills/do-work/CHANGELOG.md` — 49 historical hits. Do not edit history; the changelog entry belongs to the release commit (`_dev/primes/prime-releases.md`).

### E. Prime rules

- `_dev/primes/prime-action-files.md:39` (`alternate-writer-contract-drift`): change every writer and downstream reader, and every prose sentence that restates the rule, before calling it shipped. This makes the section D sweep mandatory, including sibling packages listed in `suite/modules.tsv`.
- `_dev/primes/prime-action-files.md:21-25` (Cross-Referencing): any new pointer uses the literal relative path from the citing file's directory. Shipped `skills/` files must never cite `CLAUDE.md`.
- `_dev/primes/lessons-action-files.md:64` (REQ-639, `restated-mechanism-unchecked`): read the command before a shipped sentence says what it does. Check any new statement about what the CLI does with a review result against `tools/`, which I did not search.
- `_dev/primes/lessons-action-files.md:65` (REQ-688, `restated-mechanism-unchecked`): a doc example pinned by a test must get the real inputs. Any new blocking-bar example needs a test with the real finding shape.
- `_dev/primes/lessons-action-files.md:66` (REQ-689, `restated-mechanism-unchecked`): a section citation must match the heading's full text. Check every pointer added.
- `_dev/primes/lessons-action-files.md:67` (REQ-787, `restated-mechanism-unchecked`): replace a one-line restatement with a pointer to one home, and widen that home when the case is not covered. The run-prompt override and the no-`failed` ban belong in the one home.
- `_dev/primes/lessons-action-files.md:58` (REQ-492, `cross-action-exception-closure`): a lifecycle exception must be honoured by every downstream action (TDD, qualification, review, release, commit validation, result projection). Check the `completed-with-issues` rule through those readers, not only in the review file.

### Suggested write set

1. `skills/do-work/actions/ai-evaluation-loop-reference.md` — the one home for the blocking bar. Define it near `:49`, apply it at `:41`, `:59` and `:69`, and state that a run prompt cannot override the no-`failed` rule. The loop is where the parent classifies reviewer findings.
2. `skills/do-work/actions/review-work.md` — `:35`, `:224` (caller-owned form), `:303` (verdict mapping), `:310` (self-validation), `:346` (keep "never re-scores" with a carve-out for the filter), `:473` (name both bars). These are the rules the reviewer and verdict mapping use.
3. `skills/do-work/actions/work-review-reference.md` — `:21-29`. Rewrite the Fail branch so a blocking finding left after one fix round gives `completed-with-issues`, and state that review findings never set `failed`.
4. `skills/do-work/actions/work.md` — `:143`, `:144`, `:145`. The orchestrator's error table restates the same outcomes.
5. `skills/do-work/actions/work-reference.md` — Failure Classification `:692` and symptom table `:708-716`. Add that a review or fix-check finding is never a failure symptom. This is the only shipped path that can set `failed`.
6. `skills/do-work/docs/work-guide.md` — `:65`, `:66`, `:186` (split review outcomes from `failed` items), `:127`.
7. `skills/do-work/docs/review-work-guide.md` — `:57`, `:67`.
8. `skills/do-work/actions/kb-lessons-handoff.md:19` — use the new bar term instead of "blocking Important". It is the only existing "blocking" wording.
9. `skills/do-work/actions/worktree-isolation-reference.md:93` — change "A failed review" to "A review that blocks".

Not in the set: `skills/do-work/CHANGELOG.md` (release time only), the board rule that shows `failed` cards under Needs input (out of scope per the REQ), and the Go CLI under `tools/` (not searched; check it for any review-to-status path before calling the change shipped).

Decision for the builder: the score trigger `Acceptance = Fail OR overall < 50%` (`work-review-reference.md:23`, `review-work.md:303`) can start a fix round with no blocking finding. Recommended: blocking findings alone decide a fix round, and the score stays an observation. Value: the Sol case stops. Risk: a low-score review with no blocking finding is no longer remediated.

Coordinator check: the Go CLI under skills/do-work/tools/do-work-cli has no path from a review result to the failed status (grep for review plus "failed" in non-test Go files found none).

Coordinator decision D-01 (DECIDE & STATE): blocking findings alone decide a fix round; the score stays an observation. Reason: the request says only findings above the bar can stop approval, and a score trigger would bring the Sol case back through the number.

*Generated by Explore agent (claude-haiku-5-5)*

## Scope

**Files I will touch:**
- `skills/do-work/actions/ai-evaluation-loop-reference.md` (modify) — the one home of the blocking bar and the never-failed rule
- `skills/do-work/actions/review-work.md` (modify) — caller-owned form, verdict mapping and self-validation point to the bar
- `skills/do-work/actions/work-review-reference.md` (modify) — blocking findings decide the fix round; leftover blocking findings end `completed-with-issues`
- `skills/do-work/actions/work.md` (modify) — Error Handling rows point to the rule
- `skills/do-work/actions/work-reference.md` (modify) — Failure Classification: a review finding is never a failure symptom
- `skills/do-work/actions/kb-lessons-handoff.md` (modify) — use the bar term instead of blocking Important
- `skills/do-work/actions/worktree-isolation-reference.md` (modify) — a review that blocks, not a failed review
- `skills/do-work/docs/work-guide.md` (modify) — user guide restatements
- `skills/do-work/docs/review-work-guide.md` (modify) — user guide restatements

**Files I will NOT touch:** the changelogs and version files (coordinator release), the Go CLI (no review-to-status path), the board's rule for failed cards (out of scope per the request).

**Acceptance criteria (restated):**
1. One blocking bar (wrong behaviour, unmet requirement, data loss or damage, broken entry path) is defined once and applied by the orchestrating agent to every reviewer's findings, in the first review and in the fix check.
2. A finding below the bar is recorded report-only with the reviewer's own rating kept, and a request-changes verdict that rests only on such findings does not block approval.
3. A finding that meets the bar still blocks approval.
4. Review findings never mark a REQ `failed`: blocking findings left after the allowed fix round end the REQ `completed-with-issues`, with the findings in its Review section, and a coordinated run's prompt cannot override this.

## Decisions

- **D-01** (DECIDE & STATE, coordinator): blocking findings alone decide a fix round in the ordinary review; the score stays an observation. Reason: the request says only findings above the bar can stop approval, and a score trigger would bring the pedantic-reviewer case back through the number.
- **D-02** (DECIDE & STATE, builder): the bar lives in `skills/do-work/actions/review-work.md` under **Blocking bar**. Reason: both the ordinary review and a selected AI-Evaluation-Loop load that file, while the loop reference loads only for a selected loop.
- **D-03** (DECIDE & STATE, builder): in orchestrated review the reviewer returns proposed follow-up routing and the parent creates follow-ups only after it applies the bar. Reason: a reviewer's own critical rating is kept, but a finding below the bar stays report only.

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/review-work.md` (modified)
- `skills/do-work/actions/ai-evaluation-loop-reference.md` (modified)
- `skills/do-work/actions/work-review-reference.md` (modified)
- `skills/do-work/actions/work.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/kb-lessons-handoff.md` (modified)
- `skills/do-work/actions/worktree-isolation-reference.md` (modified)
- `skills/do-work/docs/work-guide.md` (modified)
- `skills/do-work/docs/review-work-guide.md` (modified)

**What was done:** A new **Blocking bar** section in `review-work.md` defines the one bar the parent applies to every reviewer's findings and states that review findings never mark a REQ `failed`. The ordinary review, the AI-Evaluation-Loop, failure classification, the error table and both guides now point to it, and the review score no longer starts a fix round by itself. Builder: `gpt-6.1-terra` (effort high), hand-back `do-work/runs/work-2026-12-10-150622/REQ-863-handback.md`, merge range `2b8aeb02..66e7f485`.

## Qualification

Passed — qualify and scope-drift records satisfied for merge range `2b8aeb02..66e7f485`. All nine changed files are declared in `## Scope`; no declared file was left untouched.

## Testing

**Focused checks:** `bash do-work/runs/work-2026-12-10-150622/REQ-863-probe.sh` (contract regressions and shipped package reference contract) passed at pre-flight, in the builder's worktree, and in the test-gate probe.

**Repository gate:** `bash _dev/tests/maintainer-verify.sh` at merge `66e7f485`, run from the detached drain-head checkout: exit 0, 127 s, first try. The green-gate record is satisfied for that revision.

**Repository gate after the fix round:** `bash _dev/tests/maintainer-verify.sh` at re-merge `e89c4777` from the drain-head checkout: exit 0, 135 s, first try.

## Review

**Overall: 78%** | 2026-12-10T15:28:43Z

Reviewer: `gemini-4-carbon` (effort high; provider reported `gemini-4-carbon-high`), blind, verdict REQUEST-CHANGES. Full report: `do-work/runs/work-2026-12-10-150622/REQ-863-review-carbon.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 88% |
| Code Quality | 84% |
| Test Adequacy | 80% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Partial |

**Parent decision under the Blocking bar:** F1 meets the bar (an unmet requirement on the ordinary review path), so it blocks and goes to one remediation round. F2 to F5 are below the bar and stay report only with the reviewer's ratings kept. F2 is still fixed by the coordinator at the rule-baseline step, because that step owns the product-requirements file.

**Important findings:**
- F1: `skills/do-work/actions/review-work.md:403` (Append to REQ File) still tells an ordinary orchestrated reviewer to append `## Review` itself, before the parent applies the Blocking bar; the parent's later append then conflicts — impact-critical (blocking, sent to remediation)

**Minor findings:**
- F2: `docs/product-requirements/work-pipeline.md:107,113` restate the retired score triggers and the unanimous-approval rule — impact-rule-change → report only (coordinator updates the rule baseline at Step 7.5)
- F3: `skills/do-work/actions/review-work.md` templates still equate report only with noncritical (lines 265, 306, 399, 420, 427, 518) — impact-negligible → report only
- F4: `skills/do-work/actions/work-reference.md:694` "before classifying review or fix-check findings" reads as if review findings still enter Failure Classification — impact-negligible → report only

**Nit findings:**
- F5: `skills/do-work/docs/work-guide.md:78` keeps "material defect" for `--jester`; `_dev/tests/instruction-reading-volume.py` (pre-existing failure, no gate runs it) flags reworded lines — impact-negligible → report only

**Acceptance:** Partial — contract regressions, shipped reference contract and audit lock-ins pass at `66e7f485`; the loop path and the no-failed rule hold; the ordinary orchestrated path has the double write in F1.
**Restatement sweep:** review approval and remediation gate, loop consensus rule, review-finding terminal status, auto-queue eligibility; F2 to F5 list what is left.
**Suggested testing:** one sol-loop pass with a below-bar critical-rated finding; one ordinary orchestrated review that writes `## Review` once.
**Follow-ups created:** None (F1 goes to remediation; 4 findings report only)

*Reviewed by review-work action (gemini-4-carbon), Blocking bar applied by the coordinator*

**Fix check (2026-12-10T15:34:28Z):** `gpt-6.2-sol` (effort high), blind, range `ce24043e..e89c4777`: VERDICT FIXED, no findings (`do-work/runs/work-2026-12-10-150622/REQ-863-recheck-sol.md`). F1 is closed; no blocking finding remains.

## Remediation

**Attempt 1 (first build):** `gpt-6.1-terra` (high), commit `676b9ed1`, merged `2b8aeb02..66e7f485`. Carbon review: REQUEST-CHANGES with one blocking finding (F1, ordinary orchestrated reviewer still wrote `## Review` itself).

**Attempt 2 (one fix round):** the same Terra builder thread in the same worktree, commit `da5b3eff`, re-merged `ce24043e..e89c4777` (cumulative range `2b8aeb02..e89c4777`). The orchestrated reviewer now returns its Review block to the parent; standalone review still writes its own. Sol fix check: FIXED. Result: no blocking finding remains, so the request completes as `completed`.

## Heavy Verification Plan

- **Base revision:** `2b8aeb02b410c2a3f1ec5edc53d6f616e21f1cf0`
- **Target revision:** `e89c477790121ecb0f289ee007a088016972f929`
- **Planned per merge commit and unioned:** the cumulative range also holds a sibling capture commit (`a3829141`, UR-240) whose reservation file leaves coverage uncertain, so each REQ-863 merge was planned on its own first-parent range: `2b8aeb02..66e7f485` and `ce24043e..e89c4777`. Both select only `staged-skills`.
- **Lanes:**
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: the nine changed instruction files match subtree skills

## Heavy Verification Result

- **Target revision:** `e89c477790121ecb0f289ee007a088016972f929`
- **Execution revision:** `e89c477790121ecb0f289ee007a088016972f929` (detached drain-head checkout, 2026-12-10)
- `staged-skills`: exit 0, 31 s, executed, not skipped (also exit 0, 31 s at the first merge `66e7f485`)

## Lessons Learned

**What worked:** A search helper listed every file that restates the review outcome rules before the build, so the builder changed nine files in one pass and the blind review found only one gap.
**What didn't:** The first build moved the decision about which findings block from the reviewer to the parent, but left the reviewer writing the `## Review` section. A decision and the record of it must move together.
**Worth knowing:** When a rule changes who decides, sweep every place where the old decider also writes, not only the sentences that state the rule. The rule baseline in `docs/product-requirements/work-pipeline.md` restated the same rules and was updated at this step.

## Orientation

The **Blocking bar** in `skills/do-work/actions/review-work.md` is the one home for which review findings block approval and for the rule that review findings never mark a request `failed`. The ordinary review, the AI-Evaluation-Loop, Failure Classification, the error table and both user guides point to it, and the orchestrating parent writes every orchestrated `## Review`.
