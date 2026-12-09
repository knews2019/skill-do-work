---
id: REQ-863
title: 'Severity filter so the Sol reviewer blocks only on real defects'
status: pending
created_at: 2026-12-09T13:34:17Z
user_request: UR-238
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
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
- [ ] Should the filter apply only to Sol, or to every reviewer seat (council members, ordinary review subagents)?
  Recommended: every reviewer, with one blocking bar defined once; Sol is the reviewer that exposed the gap, and a model-specific rule goes stale when the model changes.
  Also: Sol only, as the user's words name it.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: gpt 6.2 sol needs a severity filter, otherwise its just being too pedantic and blocking everything*
