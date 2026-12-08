---
id: REQ-857
title: '[impact-rule-change] Restart and remediation never mistake an earlier merge for an empty hand-back'
status: completed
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
write_set: [skills/do-work/actions/work-implementation-reference.md, skills/do-work/actions/work-review-reference.md]
route: B
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-08T10:13:56Z
  basis:
    - Route B
    - 2-file write set
    - 3 acceptance criteria
    - full-suite verification
claimed_at: 2026-12-08T10:13:26Z
dispatch_at: 2026-12-08T10:14:06Z
builder_handback_at: 2026-12-08T10:16:53Z
integration_at: 2026-12-08T10:17:11Z
review_at: 2026-12-08T10:22:48Z
commit: e6808492f41d1181f23b05fff4c6618cd346b860
heavy_verified_at: 2026-12-08T10:29:13Z
heavy_verified_revision: e6808492f41d1181f23b05fff4c6618cd346b860
completed_at: 2026-12-08T10:29:58Z
release_at: 2026-12-08T10:29:58Z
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
- [x] **[PLAN]:**
- [x] **[APPLY]:**
- [x] **[UNIFY]:**

## Full Context

See `do-work/user-requests/UR-236/input.md` for complete verbatim input.

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is fully specified (an already-merged branch must never read as an empty hand-back), and capture named both edit sites. What needed discovery is whether an existing rule already solves the same problem; the AI-evaluation loop does, so the ordinary path borrows it. No separate plan agent is needed.

**Planning:** Not required

## Decisions

- **D-01** (DECIDE & STATE): Late discovery compares the newest merge commit's second parent with the branch tip, instead of `git merge-base --is-ancestor` plus "a merge commit exists". A fix that commits nothing on a branch cut from the merged tip passes the ancestor check and would be skipped as already merged, when it is really an empty hand-back.
- **D-02** (DECIDE & STATE): A failed ordinary review renames the first hand-back to `REQ-NNN-handback-1.md` instead of writing a new path into the run-manifest row. `run_status.go`, `status.md`, Step 0 and Step 8 read the fixed name `REQ-NNN-handback.md`, so a new path would hide the fix's hand-back from them.
- **D-03** (DECIDE & STATE): The new remediation sentence is a continuation line under step 2, so the preservation replay in `instruction-reading-volume.py` still finds the original line unchanged.
- **D-04** (DECIDE & STATE): `worktree-isolation-reference.md` is unchanged. After these two edits, `Already up to date.` in the merge sequence can only mean a truly empty hand-back.
- **D-05** (DECIDE & STATE, orchestrator): P2 is covered by the shared fix, so both P1 and P2 are fixed here. A crash during a remediation re-merge resumes at Step 6.25 and may leave `remediation_at` unstamped; that is outside this request and left as a report-only note.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

- `skills/do-work/actions/ai-evaluation-loop-reference.md` lines 51 and 53 already handle both cases for the selected AI-evaluation loop: a fix attempt gets "a unique, initially absent handback path" before dispatch, and recovery whose source commit "is already an ancestor of the integration tip" proceeds "without merging again". The ordinary review path has neither rule.
- `skills/do-work/actions/work-implementation-reference.md:27` (**Late discovery of a hand-back**) is the one place both cases enter. `skills/do-work/actions/work-review-reference.md:25` is where a failed ordinary review returns to Step 6.
- `skills/do-work/actions/worktree-isolation-reference.md:78` forbids recovering `<pre>` as `HEAD^1` or live `HEAD`; a resume rule must name a fixed commit instead.

## Scope

**Files I will touch:**
- `skills/do-work/actions/work-implementation-reference.md` (modify) — Late discovery checks whether this REQ's merge already landed before merging
- `skills/do-work/actions/work-review-reference.md` (modify) — a failed review moves the first hand-back aside before the fix build

**Files I will NOT touch:** `skills/do-work/actions/ai-evaluation-loop-reference.md`, any Go code, anything under `do-work/`.

**Acceptance criteria (restated from REQ):**
- [x] A REQ whose ordinary review failed dispatches a fix build and merges its new hand-back.
- [x] A session that crashed after the merge commit resumes at Step 6.25 with the existing range and no second merge.
- [x] A restart after a builder finished but before any merge still merges once with no second build; the two contract tests pass.

## Pre-Flight

**Git:** ✓ Main checkout clean outside `do-work/` at `1be0edd1` (the REQ-857 claim commit)
**Tests baseline:** ✓ The repository gate passed at `92ca2496` minutes earlier (REQ-856's gate); this REQ changes only prose
**Dependencies:** ✓ None added

*Checked by work action*

## Implementation Summary

**Files changed**

- `skills/do-work/actions/work-implementation-reference.md` (modified). **Late discovery of a hand-back** now checks whether this REQ's merge already landed: if the newest `[REQ-NNN] merge builder branch` commit's second parent is the branch tip, it goes to Step 6.25 with `<pre>` = the oldest merge's first parent and `<merge_hash>` = the newest merge. Otherwise it goes to **Hand-back merge** as before. It again says it skipped the builder timing event.
- `skills/do-work/actions/work-review-reference.md` (modified). A failed ordinary review renames the first hand-back (to the name with a -1 suffix) before the fix build, so Late discovery cannot reread it and skip the fix.

**What was done**

Closed both cases where an already-merged builder branch was read as an empty hand-back. Builder commit `37f44794`, merged in `e6808492` (range `e3cb30b2..e6808492`).

## Qualification

- **Mechanical gate:** `advance --diff-range e3cb30b2..e6808492` returned `qualify` satisfied after one rewording: the first run flagged the backticked placeholder hand-back name in the Implementation Summary as a missing path, which it is not.
- **Judgment:** The diff changes two paragraphs of prose and nothing else. I walked the three cases against the new text. A failed review moves the old hand-back aside, so Late discovery does not fire and the fix is dispatched; the fix branch tip then differs from the old merge's second parent, so it merges once. A crash after the merge commit finds the newest merge's second parent equal to the branch tip and resumes at Step 6.25 with the fixed range. A restart before any merge finds no matching merge and goes to **Hand-back merge** with no second build. I also checked the git commands on the real REQ-856 merge `92ca2496`: its second parent is `af06b4ea`, the branch tip, and its first parent is `abd05f5f`.
- **Requirement trace:** P1 is fixed by the review-reference rename; P2 by the Late-discovery check; "and says so" is restored.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` in the main checkout at `e6808492`. `advance REQ-857` ran `do-work/runs/work-2026-12-08-review-fixes/REQ-857-probe.sh` (`_dev/tests/shipped-package-reference-contract.sh` and `_dev/tests/instruction-reading-volume.py`) against the merge.

**Result:** The full gate exited 0 in 117s (448 board Go tests and 1,174 CLI Go tests). The focused probe passed. `advance` returned satisfied scope-drift, probe and green-gate records.

**Regression evidence:** This is a prose rule change with no harness test, so the RED/GREEN pair is the walkthrough in `## Qualification`. The git commands the new Late-discovery text prescribes were run on the real REQ-856 merge `92ca2496` and returned the expected parents.

**Heavy verification plan:**

- Range: `e3cb30b2..e6808492`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` (changed paths matched subtree skills).

*Verified by work action*

## Review

**Overall: 92%** | 2026-12-08T10:22:48Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 85% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 `work-implementation-reference.md:27`: fix builds reuse the same branch, so a fix builder that commits nothing and then crashes after its hand-back lands resumes at Step 6.25 and re-reviews the old code instead of reporting an empty hand-back; the REQ still ends completed-with-issues — impact-negligible → report only
- F2 `worktree-isolation-reference.md:73`: Step 0 names only the fixed hand-back name, so the renamed first hand-back is printed as another session's path on later merges — impact-negligible → report only
- F3 `work-implementation-reference.md:27`: `<pre>` is recovered only on the already-merged path; a crash after the fix hand-back lands but before the re-merge captures HEAD as `<pre>` in the new session, narrowing the range to the fix (pre-existing) — impact-rule-change → report only
- F4 `work-implementation-reference.md:27`: the resume path skips the optional `integration_at` stamp, as D-05 already notes for `remediation_at` — impact-negligible → report only

**Acceptance:** Pass — all three GREEN walkthroughs hold, checked on real history (`e6808492^2` = `37f44794`, `92ca2496^1` = `abd05f5f`), and both contract tests exit 0.
**Restatement sweep:** redefined the Late-discovery route and the failed-review return to Step 6; the AI-evaluation loop's own rules are unchanged and consistent
**Suggested testing:** 0 items
**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `e3cb30b24346d933900f3d058f35d45cf15c1333`
- Target: `e6808492f41d1181f23b05fff4c6618cd346b860`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` (changed paths matched subtree skills).

## Heavy Verification Result

- Target revision: `e6808492f41d1181f23b05fff4c6618cd346b860`
- Execution revision: `e6808492f41d1181f23b05fff4c6618cd346b860` (one drain at the integration tip for all three UR-236 requests, from a detached checkout)
- `staged-skills`: green, exit 0, 35s, executed (rerun after a fresh-checkout duration-log header fix)

## Lessons Learned

**What worked:** Borrowing the AI-evaluation loop's two rules (a fresh hand-back per fix attempt, no second merge when the work already landed) instead of inventing new ones. Checking the prescribed git commands on the real REQ-856 merge before trusting the walkthrough.
**What didn't:** The capture's suggested ancestor check (`git merge-base --is-ancestor`) would also pass for an empty fix on a branch cut from the merged tip; comparing the newest merge's second parent with the branch tip is tighter. A new hand-back path in the run-manifest row would have hidden the fix from readers that use the fixed name `REQ-NNN-handback.md`.
**Worth knowing:** The qualifier reads any backticked file-like name in the Implementation Summary as a claimed path, so placeholder names there must stay unbackticked. Review left report-only notes: Step 0 names only the fixed hand-back name (F2), and `<pre>` is recovered only on the already-merged path (F3, pre-existing).

## Orientation

Now a restart or a failed review never stops on a false empty hand-back; the rule lives in the work loop's Step 6 Late-discovery paragraph and Step 7's failed-review return (action files, `_dev/primes/prime-action-files.md`).

## Timing

Observed 2026-12-08T10:14:06Z to 2026-12-08T10:17:04Z: 2m 58s total, 2m 58s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 2m 58s | 1 |

Slowest stage: builder-work / builder worktree build, 2m 58s, outcome success.
