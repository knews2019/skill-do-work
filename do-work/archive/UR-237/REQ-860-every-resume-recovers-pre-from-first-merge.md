---
id: REQ-860
title: '[impact-rule-change] Addendum: every resume recovers the starting commit from the REQ''s first merge'
status: completed
created_at: 2026-12-08T10:52:39Z
user_request: UR-237
domain: general
prime_files: [_dev/primes/prime-action-files.md]
impact: impact-rule-change
effort_estimate: effort-mechanical
tdd: false
maintenance: false
addendum_to: REQ-857
related: [REQ-858, REQ-859]
batch: retro-fixes-2026-12-08
claimed_at: 2026-12-08T11:58:57Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-08T11:59:28Z
  basis:
    - trivial short-circuit
dispatch_at: 2026-12-08T12:01:26Z
builder_handback_at: 2026-12-08T12:03:01Z
integration_at: 2026-12-08T12:03:13Z
review_at: 2026-12-08T12:16:44Z
commit: 6ea17c7b37507099a0d741fdc09ff4a5d5429b62
heavy_verified_at: 2026-12-08T12:51:37Z
heavy_verified_revision: aeea6e8402b05ce1ba0505e1b91150463bbb173c
completed_at: 2026-12-08T12:51:54Z
release_at: 2026-12-08T12:51:54Z
---
# Addendum: Every Resume Recovers the Starting Commit From the REQ's First Merge

## What

When a session resumes a REQ that already has a merge commit, it must take the range's lower bound (`<pre>`) from that REQ's first merge, not from live `HEAD`, whichever path it then follows.

## Prior Implementation

REQ-857 (restarts and review fixes never mistake an earlier merge for an empty hand-back) was released as 0.342.6, merge `e6808492`. Its **Late discovery of a hand-back** paragraph in `skills/do-work/actions/work-implementation-reference.md` recovers `<pre>` as "the first parent of the oldest" `[REQ-NNN] merge builder branch` commit, but only on the already-merged path. Read the current text, not this summary.

## Detailed Requirements

The user chose this from the UR-236 run retrospective on 2026-12-08 (option "F3 restart starting commit"):

> F3 restart starting commit

REQ-857's review, finding F3 (pre-existing, report-only there): after a failed review, the fix builder's hand-back lands, then the session crashes before the re-merge. The new session follows Late discovery to **Hand-back merge**, and `skills/do-work/actions/worktree-isolation-reference.md` step 1 ("Capture `<pre>` … once per REQ") has no held value, so it captures `HEAD`. The range then covers only the fix, and qualification and review miss the first build's changes.

### Capturer's notes, not the user's words

- The reviewer's fix: set `<pre>` to the first parent of the oldest merge whenever any merge exists, then branch. That likely makes the Late-discovery paragraph shorter, since the already-merged branch no longer needs its own `<pre>` clause.
- Delete before adding: reword the existing sentences; no new paragraph.

## Red-Green Proof

**RED prompt/case:** A walkthrough: a REQ whose ordinary review failed, whose fix hand-back has landed, resumes in a new session before the re-merge.
**Why RED now:** Late discovery sends it to **Hand-back merge** with no `<pre>` rule, so step 1 captures live `HEAD`.
**GREEN when:** Following the new text, that session uses the first parent of the REQ's oldest merge as `<pre>`; the REQ-857 cases (failed review, crash after merge, restart before any merge) still hold; `_dev/tests/shipped-package-reference-contract.sh` and `_dev/tests/instruction-reading-volume.py` pass.
**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches a changed restart rule in action files. It exceeds the 2,000-token budget, and a partial satellite cannot be selected by family.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-237/input.md` for complete verbatim input.

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/work-implementation-reference.md` (modified)
- `skills/do-work/actions/worktree-isolation-reference.md` (modified)

**What was done:** The Late-discovery paragraph now sets the starting commit to the first parent of the request's oldest merge whenever any merge exists, before it chooses a path. Merge sequence step 1 takes the same commit when a merge exists and reads the live tip only when none does. Builder commit 9c766abb, merged in 6ea17c7b (range 63b61772..6ea17c7b). Built by gpt-6.1-terra.

## Qualification

- **Mechanical gate:** `advance --diff-range 63b61772..6ea17c7b` returned `qualify` satisfied with no findings.
- **Judgment:** The diff rewords two sentences in two action files and adds no paragraph. I read both hunks. Late discovery now sets the starting commit from the oldest merge before it branches, so both the already-merged path and the re-merge path hold it. Step 1 of the merge sequence names the same commit first and the live tip only when no merge exists.
- **Requirement trace:** the resume-before-re-merge case is covered by the new Late-discovery sentence and by step 1; the three REQ-857 cases (failed review in one session, crash after the merge, restart before any merge) keep their routes, per the builder's four-case walkthrough in the hand-back.

## Testing

- **Focused tests:** the probe `do-work/runs/work-2026-12-08-115857/REQ-860-probe.sh` (prose contracts (shipped-package reference contract, instruction reading volume)) exited 0 when `advance` ran it at the test gate.
- **Repository gate:** `bash _dev/tests/maintainer-verify.sh` exited 0 in 174 seconds at `70a6bb26`, a tip that contains this request's merge. It ran in the detached drain-head checkout and `record-green-gate` saved it; `advance` matched it as `tested_implementation_match`. Full log kept only in the session scratchpad.
- **Repository gate retry:** the first full run at the same tip exited 1 on time budgets only (five CLI test files over 30 seconds, board wall time 31 seconds) while the machine load was 35 from this run's own builders and reviewers. No assertion failed. The skill allows one retry before classification; the retry on a quieter machine (load 9) is the green run above. Gate passed on first try: no.

## Review

**Overall: 96%** | 2026-12-08T12:16:44Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 90% |
| Test Adequacy | 94% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 the worktree isolation reference, in its remediation re-merge paragraph and its sentence about the worktree merge command, still describes step 1 as a capture of the live tip that a re-merge must skip, and the merge command's comment says the same; the outcome they prescribe (keep the first starting commit) agrees with the new step 1, so only the wording is stale — impact-negligible → report only
- F2 (pre-existing) a session that resumes after the Implementation Summary exists skips Step 6, so it never loads the Late-discovery paragraph; the testing and review references name the saved merge range without pointing at the recovery rule — impact-rule-change → report only

**Acceptance:** Pass — the reviewer walked the four cases through the new text and ran them in a scratch git repository: the three cases with a merge all give the first parent of the oldest merge, and a restart before any merge gives the live tip. Both contract checks exit 0.
**Restatement sweep:** redefined the starting-commit recovery in the Late-discovery paragraph and in merge step 1; stale wording noted in F1
**Suggested testing:** 1 items (a live resume after a failed review)
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action (blind review by gemini-4-carbon, verdict APPROVE)*

## Heavy Verification Plan

- **Base revision:** `63b61772d5f4a56085692100d0c0cf53b24c2021`
- **Target revision:** `6ea17c7b37507099a0d741fdc09ff4a5d5429b62`
- **Lanes held for the drain at queue exhaustion:**
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: skills/do-work/actions/work-implementation-reference.md matched subtree skills; skills/do-work/actions/worktree-isolation-reference.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `6ea17c7b37507099a0d741fdc09ff4a5d5429b62`
- **Execution revision:** `aeea6e8402b05ce1ba0505e1b91150463bbb173c` (one drain for the whole run, in the detached drain-head checkout, 2026-12-08T12:51Z)
- `staged-skills`: exit 0, 46 s, executed, not skipped

## Timing

Observed 2026-12-08T12:01:26Z to 2026-12-08T12:03:14Z: 1m 48s total, 1m 48s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1m 48s | 1 |

Slowest stage: builder-work / builder worktree build, 1m 48s, outcome success.
