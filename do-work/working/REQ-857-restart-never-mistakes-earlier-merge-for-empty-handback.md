---
id: REQ-857
title: '[impact-rule-change] Restart and remediation never mistake an earlier merge for an empty hand-back'
status: claimed
created_at: 2026-12-08T09:57:41Z
user_request: UR-236
domain: general
prime_files: [_dev/primes/prime-action-files.md]
impact: impact-rule-change
effort_estimate: effort-substantive
tdd: false
maintenance: false
related: [REQ-855, REQ-856]
batch: review-fixes-2026-12-08
claimed_at: 2026-12-08T10:13:26Z
---
# Restart and Remediation Never Mistake an Earlier Merge for an Empty Hand-Back

## What

Close two older gaps in the work instructions where a run merges a builder branch that is already merged, gets `Already up to date.`, and reads that as an empty hand-back. In the first case a failed review's fix build is skipped. In the second a restart after a crash stops on a false empty hand-back.

## Detailed Requirements

The user chose this from a code review on 2026-12-08 (option "Restart skips fix build"):

> Fix the older gap where a re-merge after a failed review is read as an empty hand-back, so the fix build is skipped.

Review findings behind it (REQ-850's review, P1 and P2, pre-existing: REQ-850 (removing the parallel run instructions) rewrote the paragraph but kept the gap word for word):

- **P1, remediation skips the fix build.** `skills/do-work/actions/work-implementation-reference.md:27` (**Late discovery of a hand-back**) sends Step 6 straight to **Hand-back merge** when the hand-back file at the run-manifest row's path exists. A failed review sends the REQ back to Step 6 (`work.md:143`, `work-review-reference.md:25`), and the first attempt's `REQ-NNN-handback.md` still sits at that path. So the fix is never dispatched, the merge answers `Already up to date.`, and `skills/do-work/actions/worktree-isolation-reference.md:79` says to "stop and treat the hand-back as empty".
- **P2, crash after the merge commit.** A crash between the merge commit and Step 6.25 leaves `advance REQ-NNN` in the implementation phase (`advance_commands.go:228-229` keys on `## Implementation Summary`). The restart re-enters Step 6, Late discovery merges again, and the same false empty hand-back follows. The only sentence that covered this ("never redoes a merge already on the integration branch") was in the deleted coordinator text.

### Capturer's notes, not the user's words

- The user's words name P1. I include P2 because both have one root cause (a branch already merged is read as an empty hand-back) and one fix place. If the builder judges P2 needs more than the shared fix, record that in `## Decisions` and fix P1 only.
- The reviewer's smallest fixes: for P1, a remediation pass writes a new hand-back path into the manifest row before dispatch (the AI-evaluation loop already allocates a new path per fix attempt, `ai-evaluation-loop-reference.md`). For P2, Late discovery first checks whether the operative branch is already an ancestor of HEAD (`git merge-base --is-ancestor`), and if so goes to Step 6.25 with the existing `<pre>..<merge_hash>` range. The builder may find one condition that covers both.
- Restore "and says so" in Late discovery if the builder touches that sentence: the old text reported a skipped builder timing event, the new one is silent (review nit N2).
- This is a prose change to shipped action files. Follow `_dev/primes/prime-action-files.md` and delete before adding: prefer a reworded condition over a new paragraph.

## Red-Green Proof

**RED prompt/case:** A walkthrough of two cases against the current text. One: a REQ whose review failed returns to Step 6 with its first `REQ-NNN-handback.md` still at the manifest row's path. Two: a session crashed after `[REQ-NNN] merge builder branch …` and before Step 6.25, and the next session resumes.
**Why RED now:** In both, the text leads to a second merge, `Already up to date.`, and "treat the hand-back as empty"; in case one no fix build is dispatched.
**GREEN when:** Following the new text, case one dispatches a fix build and merges its new hand-back, and case two goes to Step 6.25 with the existing range and no second merge. A normal restart after a builder finished but before any merge still merges once without a second build (REQ-850's restart rule). `_dev/tests/shipped-package-reference-contract.sh` and `_dev/tests/instruction-reading-volume.py` pass.
**Validation:** Inferred during capture.

## Finding Provenance

Code review of REQ-850 on 2026-12-08, findings P1 and P2 (pre-existing). Full report at `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/70a564d3-aa4a-40be-8192-53666202fc66/scratchpad/review-req-850.md` (scratchpad, may be gone). No queued REQ shares this root cause.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches changed restart and merge rules in action files. It exceeds the 2,000-token budget, and a partial satellite cannot be selected by family.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-236/input.md` for complete verbatim input.
