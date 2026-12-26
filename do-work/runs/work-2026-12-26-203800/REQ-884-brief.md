# Builder brief for REQ-884

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-884-no-text-asks-for-the-request-size`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-884-handback.md`
- Subject prefix of every commit: `[REQ-884] `
- Extra crew files to read: `maintenance.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-253/input.md`

---

# The request (copy of the working file)

---
id: REQ-884
title: '[impact-rule-change] Addendum: no text tells the agent to ask for the size of a request'
status: claimed
created_at: 2026-12-25T18:12:41Z
user_request: UR-253
addendum_to: REQ-877
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-mechanical
related: [REQ-883, REQ-885]
batch: fewer-stops-follow-ups
write_set: [skills/do-work/actions/review-work.md, skills/do-work/actions/capture.md]
claimed_at: 2026-12-26T18:34:23Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-26T18:36:01Z
  basis:
    - trivial short-circuit
---
# Addendum: No Text Tells the Agent to Ask for the Size of a Request
## What
Two leftover lines still say that the agent may ask the user how big a request is (`effort_estimate`). They no longer say that. The agent judges the size, or leaves the field out when the size is unclear.

## Prior Implementation
REQ-877 (Agents ask only what only the user can answer) is archived in `do-work/archive/UR-251/` and was released in 0.357.0 (`9b42680a7`). It removed this question from the rule text in `review-work.md` Step 10 and from Step 1 of `capture.md`. Its review reported the two lines below as F12 and left them in the report.

## Context
The exact text on 25 December 2026, commit `f67b80ca9`. Find it by its words, because line numbers move:
- `skills/do-work/actions/review-work.md:371`, in the template of a follow-up request: `omit only when neither judging nor asking was possible`.
- `skills/do-work/actions/capture.md:274`, in the Verification Checklist: `or the judgment was put to the user, or the field was left absent because neither was possible`. The user named line 268. Release 0.360.0 moved the line to 274.

Remove only the words about asking. The `effort_estimate` field stays in the template, and the check "never a copied default" stays in the list.

`capture.md:273` has the same words about `impact:`. The user named only the size, so leave that line and mention it in the report.

## Red-Green Proof
**RED prompt/case:** `grep -n 'judging nor asking' skills/do-work/actions/review-work.md` and `grep -n 'effort_estimate.*put to the user' skills/do-work/actions/capture.md`
**Why RED now:** Each command prints one line.
**GREEN when:** Both commands print nothing, and `effort_estimate` is still in the template and in the checklist.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers rules that are repeated in several action files.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: 1) code-review without a scope must not resume a review that is active in another session. 2) Remove the two leftover lines about asking for the request size: review-work.md:371 and capture.md:268. 3) Make run_scope_capacity_test.go faster and give the updater test more than 2 seconds for its web server.*
