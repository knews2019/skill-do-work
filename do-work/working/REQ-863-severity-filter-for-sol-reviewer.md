---
id: REQ-863
title: 'Severity filter so the Sol reviewer blocks only on real defects'
status: claimed
created_at: 2026-12-09T13:34:17Z
user_request: UR-238
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
claimed_at: 2026-12-10T15:06:22Z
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: gpt 6.2 sol needs a severity filter, otherwise its just being too pedantic and blocking everything*
