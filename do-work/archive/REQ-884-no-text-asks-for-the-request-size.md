---
id: REQ-884
title: '[impact-rule-change] Addendum: no text tells the agent to ask for the size of a request'
status: completed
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
dispatch_at: 2026-12-26T18:36:58Z
builder_handback_at: 2026-12-26T18:37:28Z
integration_at: 2026-12-26T18:37:49Z
review_at: 2026-12-26T18:40:02Z
commit: e1701021613f2286ccd9d0a92cd3ced5283b84be
heavy_verified_at: 2026-12-26T19:52:41Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:10Z
release_at: 2026-12-26T19:53:10Z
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
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: 1) code-review without a scope must not resume a review that is active in another session. 2) Remove the two leftover lines about asking for the request size: review-work.md:371 and capture.md:268. 3) Make run_scope_capacity_test.go faster and give the updater test more than 2 seconds for its web server.*

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/capture.md` (modified)
- `skills/do-work/actions/review-work.md` (modified)

**What was done:** The follow-up template in `review-work.md` and the checklist in `capture.md` now say that the size is left out only when judging was not possible. The words about asking the user are gone.

## Decisions

D-01: Say judging was not possible when the field is omitted. This preserves the existing omission condition without asking the user.

## Qualification

Passed. The typed check is satisfied on `d039019f3..e17010216`. Two lines changed, both named by the request. The `effort_estimate` field and the check "never a copied default" are still there, and the line about `impact:` is unchanged.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).


**Result:** ✓ All passing

**Red-green validation:** `grep -n 'judging nor asking' skills/do-work/actions/review-work.md` and `grep -n 'effort_estimate.*put to the user' skills/do-work/actions/capture.md`: ✗ one line each → ✓ no output.

**New tests added:** none, the change is text.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

NOT BLOCKING: `capture.md:273` still says the same about `impact:`, which the request says to leave and mention. The new lines say "judging was not possible", the rule text says "size is genuinely unclear" and "evidence is insufficient": the same instruction in other words.
All requirements met. RED at `d039019f3` printed lines 371 and 274, GREEN at `e17010216` prints nothing. RISK: Low. ACCEPTANCE: Pass.
The reviewer opened the hand-back by accident before it read that it should not, so this review was not fully blind.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `d039019f3c2de5b2b790097dc56c4fda7e34d466`
- Target revision: `e1701021613f2286ccd9d0a92cd3ced5283b84be`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 2 changed paths, first: skills/do-work/actions/capture.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `e1701021613f2286ccd9d0a92cd3ced5283b84be`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:36:58Z to 2026-12-26T18:37:49Z: 51s total, 51s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 51s | 1 |
| handback-merge | 0s | 1 |

Slowest stage: builder-work / builder worktree build, 51s, outcome success.
