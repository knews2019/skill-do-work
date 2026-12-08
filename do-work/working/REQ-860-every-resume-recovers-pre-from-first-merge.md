---
id: REQ-860
title: '[impact-rule-change] Addendum: every resume recovers the starting commit from the REQ''s first merge'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-237/input.md` for complete verbatim input.
