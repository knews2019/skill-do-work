---
id: REQ-803
title: '[impact-rule-change] A restated rule found in review is deleted to a pointer, never reworded'
status: completed
created_at: 2026-12-04T18:07:51Z
user_request: UR-215
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: false
impact: impact-rule-change
effort_estimate: effort-mechanical
route: A
related: [REQ-801, REQ-802]
batch: run-5-prose-reduction
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-04T18:11:32Z
  basis:
    - Route A
    - 3-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-04T18:09:23Z
dispatch_at: 2026-12-04T18:09:40Z
builder_handback_at: 2026-12-04T18:17:08Z
integration_at: 2026-12-04T18:17:23Z
commit: a0116a9d7f49c773a243adbda32858cc52d2104d
review_at: 2026-12-04T18:29:11Z
kb_status: pending
heavy_verified_at: 2026-12-04T18:29:22Z
heavy_verified_revision: a0116a9d7f49c773a243adbda32858cc52d2104d
completed_at: 2026-12-04T18:29:37Z
release_at: 2026-12-04T18:29:37Z
---
# A Restated Rule Found in Review Is Deleted to a Pointer, Never Reworded
## What
When a review finds a stale restatement of a rule, the fix deletes the restatement and leaves a pointer to the rule's one home. It never rewords the copy. State this once, by extending the existing rule, not by adding a second one.
## Capture Decisions
Verified on 2026-12-04:
- **Home:** `skills/do-work/actions/review-work.md` Step 6, **Restatement Sweep**, item 3 ("Every stale restatement is a finding"). It says what a stale restatement is, but not how to fix it. Add the remedy there. It ships, so builders and integrators read it; `_dev/primes/prime-action-files.md` cannot be cited by shipped files.
- **Existing rule to extend, not duplicate:** the `restated-mechanism-unchecked` lesson for REQ-787 in `_dev/primes/lessons-action-files.md` already says "replace a restatement with a pointer to the rule's one home, and widen the home when the pointer's case is not covered there". The review-work sentence carries that rule, including the "widen the home" case. The prime's Cross-Referencing section covers path spelling only, so it needs no change.
- **Pointers, not copies, in the callers:** `actions/work-review-reference.md` (Restatement sweep (MUST)) and `actions/fan-out-reference.md` (Restatement sweep and wave-end set-aside) each re-describe the sweep trigger. The builder cuts them to pointers where they restate Step 6, which also gives net deletion.
- **Where the retrospective was wrong:** REQ-800 (qualify path rule) deleted its two stale guide sentences (its D-07), it did not reword them. REQ-794 review F1 annotated a stale lesson bullet; lesson bullets are history, so annotation fits there and the rule does not apply to them. Only REQ-793's case was not checked in detail.
## Red-Green Proof
**RED prompt/case:** A reviewer finds a sentence in `actions/work.md` that restates a rule from `actions/work-reference.md` with an old meaning.
**Why RED now:** Step 6 makes it a finding but gives no remedy, so fixes reword the copy, and the copy can drift again.
**GREEN when:** `review-work.md` Step 6 item 3 states the remedy (delete the restatement to a pointer; widen the home if the pointer's case is missing there; never reword), `git grep -n -i 'never reword' -- skills` finds it in one place, and the two caller files point to Step 6 rather than restate it. The diff deletes more lines than it adds.
**Validation:** Inferred during capture
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Route A, no plan section. Put the remedy in review-work.md Step 6 item 3 (D-01, D-02) and cut the two caller paragraphs to pointers (D-03, D-04); grep-only GREEN probe (D-05); write set is the three action files (D-06).
- [x] **[APPLY]:** Commit 5dad4f78 changes the three planned files only, one line each: 169 words removed, 62 added.
- [x] **[UNIFY]:** Probe RED at base a67a3d44 (found 0), GREEN at 5dad4f78; shipped-package-reference-contract.sh PASS; contract-regressions.sh PASS (28 s); diff numstat 1/1 per file, no debug artifacts.
*Source: (A3) a restated rule found in review is deleted to a pointer, never reworded*
## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial` so the targeted `#restated-mechanism-unchecked` form is not allowed — matched on that family by name. The REQ-787 bullet it needs is quoted in Capture Decisions above.
## Full Context
See `do-work/user-requests/UR-215/input.md`.
## Triage
**Route: A** - Simple

**Reasoning:** Prose only. One rule home, `skills/do-work/actions/review-work.md` Step 6 item 3, gets the remedy, and two caller paragraphs (`actions/work-review-reference.md` line 15, `actions/fan-out-reference.md` line 210) shrink to pointers. No code, no test, no new section. The parent rule's REQ-787 and the similar REQ-795 took Route A for the same kind of change.

**Planning:** Not required

**Restatement sweep:** `git grep -n -i 'never reword'` over `skills` (outside `CHANGELOG.md`) finds nothing today. `git grep -F` for the sentences to cut (`Every stale restatement`, `including ones in files outside`, `routes through Step 10's Fold-First`, `how the orchestrator knows the second condition`, `no queue or prose-backlog destination is mutated`) finds only the three planned lines; no test, prime or tool pins them (main `a67a3d44`). `actions/work.md` and `actions/work-reference.md` do not describe the sweep at all; `work.md` Step 7 only links `work-review-reference.md`. The `restated-mechanism-unchecked` lesson for REQ-787 (`_dev/primes/lessons-action-files.md:65`) is history and stays as it is.

## Decisions
The REQ has no open questions. The choices the capturer left open are fixed here so the GREEN probe can check exact text.

- **D-01 (DECIDE & STATE, plan)** — The one home is `review-work.md` Step 6 item 3. Its bold label becomes `**Every stale restatement is a finding, and its fix deletes it to a pointer.**` and it gains two sentences: `The pointer names the rule's one home, widening the home when the pointer's case is not covered there; never reword the copy. A lesson bullet is history: annotate it instead.` Value: the remedy sits where every reviewer already reads, with the REQ-787 "widen the home" case. Risk: none; prose, reversible.
- **D-02 (DECIDE & STATE, plan)** — Item 3 stays the same length or shorter: the undeclared-file sentence becomes `A file the REQ never declared still counts, and is not the builder's scope drift.`, and the routing sentence becomes `It routes like any other finding (Step 10).` Step 10 (**Create Follow-up REQs**, its paragraph **The impact judgment routes; it never re-scores**) already owns "only `impact-critical` auto-queues, every other line ends `→ report only`", so item 3's copy of it was itself a restatement. Value: net deletion. Risk: a reader of item 3 must open Step 10 for routing; it is the same file.
- **D-03 (DECIDE & STATE, plan)** — `work-review-reference.md` **Restatement sweep (MUST)** becomes a pointer: `**Restatement sweep (MUST).** The review runs `actions/review-work.md` Step 6 (**Restatement Sweep**) whenever its trigger holds.` The wave-end hand-off stays only in the next paragraph (**How to run it:**), which already says to pass that fact. The example list, the "every stale restatement ... outside Scope" clause and the Fold-First routing sentence go: Step 6 and Step 10 own them. Value: no second definition of the trigger. Risk: an orchestrator no longer sees the trigger examples here; Step 6 item 1 holds them.
- **D-04 (DECIDE & STATE, plan)** — `fan-out-reference.md` line 210 becomes one sentence: `This section is how the orchestrator knows the wave-end trigger of `actions/review-work.md` Step 6 (**Restatement Sweep**) and passes it on.` This also drops the citation `actions/work.md` Step 7's **Restatement sweep (MUST)**, which lives in `work-review-reference.md`, not `work.md`. Value: one pointer, one fewer wrong citation. Risk: none.
- **D-05 (DECIDE & STATE, plan)** — The GREEN probe `RUN/REQ-803-probe.sh` is grep-only (under 1 s). It checks: `never reword` appears exactly once under `skills` outside `CHANGELOG.md` files, in `review-work.md`; item 3 carries `pointer` and `widening the home`; the work-review-reference line names Step 6 and no longer carries `contract token`; the fan-out line no longer carries `Restatement sweep (MUST)`. It excludes `CHANGELOG.md` because the integrator's release entry may quote the phrase. Net deletion is shown by `git diff --numstat` in the hand-back, not by the probe, because the probe runs on any tree and has no fixed base.
- **D-06 (DECIDE & STATE, plan)** — Write set: the three action files only. No `_dev/primes/prime-action-files.md` change: its Cross-Referencing section covers path spelling, not this remedy (capture decision).

<!-- D-XX counter: last used D-06. Next decision: D-07. -->

## Plan
**Planning not required** - Route A: Direct implementation

*Skipped by work action*

**Required-Lessons consult:** the one required family, `restated-mechanism-unchecked` in `_dev/primes/lessons-action-files.md`, was read in full (lines 62-65). REQ-787's bullet is the rule this REQ extends (D-01); REQ-639's "read the command before restating it" is met by citing Step 10 instead of restating it (D-02). Also read `alternate-writer-contract-drift` REQ-640/641 (grep the restated phrase, not only the cited line): the Triage sweep greps each cut sentence.

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/review-work.md` (modified) — Step 6 Restatement Sweep item 3 now names the remedy: delete the stale restatement to a pointer to the rule's one home, widen the home when needed, never reword the copy; lesson bullets are annotated instead; routing points to Step 10.
- `skills/do-work/actions/work-review-reference.md` (modified) — **Restatement sweep (MUST)** cut to a one-sentence pointer to review-work.md Step 6.
- `skills/do-work/actions/fan-out-reference.md` (modified) — **Restatement sweep and wave-end set-aside** opening cut to one pointer sentence, which also drops the wrong citation of work.md Step 7.

**What was done:** The fix rule for a stale restatement now lives once, in review-work.md Step 6 item 3, extending the REQ-787 lesson's "pointer plus widen the home" rule; the two caller files point to Step 6 instead of restating its trigger and routing (169 words removed, 62 added).

## Discovered Tasks

None (from the builder hand-back).

## Qualification

Passed. `advance REQ-803 --diff-range 4ad829a2..a0116a9d` returned `success` with no findings (one earlier `QUALIFY-CLAIMED-PATH-MISSING` came from my own summary naming `actions/work.md` in backticks; I reworded that bullet, no code change).

Requirement trace against `git diff 4ad829a2..a0116a9d` (3 files, 1 line each) and the merged files:
- **Remedy stated in the one home:** `skills/do-work/actions/review-work.md:139` (Step 6 item 3) now says the fix deletes the restatement to a pointer to the rule's one home, widens the home when needed, never rewords the copy, and annotates lesson bullets instead. This extends the existing item and the REQ-787 lesson rule; no second rule or new section was added.
- **Stated once:** `git grep -n -i 'never reword' -- skills ':!**/CHANGELOG.md'` finds only `review-work.md:139`.
- **Callers point, not restate:** `work-review-reference.md` **Restatement sweep (MUST)** is one pointer sentence to Step 6; `fan-out-reference.md` **Restatement sweep and wave-end set-aside** opens with one pointer sentence. `actions/work.md` has no "Restatement sweep" text, so the dropped Step 7 citation was wrong (D-04 holds).
- **Routing not lost:** item 3's removed "report only" sentence is owned by review-work.md Step 10 (**The impact judgment routes; it never re-scores**, line 347), which item 3 now cites.
- **Net deletion:** 169 words removed, 62 added (hand-back numstat, matched by `git diff --numstat`).
- GREEN probe `RUN/REQ-803-probe.sh` passes at the merge.

Scope: declared write set = the three action files; touched = the same three. No scope drift, no debug artifacts, no `CHANGELOG.md` or `VERSION` hunks.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` (repository gate, run by the coordinated-run helper in the run's detached checkout at merge `a0116a9d7f49c773a243adbda32858cc52d2104d`); GREEN probe `bash do-work/runs/work-2026-12-04-180923/REQ-803-probe.sh` (run by `advance`).
**Result:** ✓ Gate exit 0 in 165 s on the first run (load 4.75 at start). Probe exit 0: `PASS: REQ-803 remedy stated once; callers point to Step 6`.

**Red-green validation:**
- `REQ-803-probe.sh`: ✗ at base `a67a3d44` (`'never reword' must appear exactly once ... found 0`, exit 1) → ✓ at builder tip `5dad4f78` and at merge `a0116a9d` (exit 0). Prose-only REQ (`tdd: false`), so no RED commit; the probe is the red-green check.

**New/updated tests:** None. The probe is a run artifact, not a shipped test.

**Heavy verification plan:** range `4ad829a26062ea70b22c2a3074680936ab5a7465..a0116a9d7f49c773a243adbda32858cc52d2104d`; one lane selected: `staged-skills` — argv `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reason: the three changed action files match subtree `skills`.

## Review

**Overall: 100%** | 2026-12-04T18:29:11Z

Reviewer: Gemini 4 Neon (thought level high), started through `delegate_task` as a different model family from the Claude builder; full report in `do-work/runs/work-2026-12-04-180923/REQ-803-review.md`. Route A quick scan plus the brief's checks (a) to (e), an entry-path sweep (10 callers of review-work.md Step 6) and an anti-bloat count (0).

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | N/A |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:** None
**Acceptance:** Pass — `REQ-803-probe.sh` and `shipped-package-reference-contract.sh` exit 0 at `a0116a9d`; base had 0 hits for `never reword`.
**Restatement sweep:** redefined the stale-restatement fix remedy (`review-work.md` Step 6 item 3); swept `skills/` for `reword` and `restatement`: 0 stale restatements.
**Integrator check:** I verified the reviewer's key claims against the files: `work.md` has no "Restatement sweep" text (D-04 holds), Step 10 line 347 owns the report-only routing, and `never reword` occurs once under `skills/` outside `CHANGELOG.md`. One wording slip in the report (it glosses REQ-787 as a "blocking-question pointer rule") is not a finding on the change.
**Suggested testing:** 1 item (live acceptance on the next real stale-restatement review) — unassessed.
**Follow-ups created:** None (0 findings report only)

## Heavy Verification Plan

Base `4ad829a26062ea70b22c2a3074680936ab5a7465`, target `a0116a9d7f49c773a243adbda32858cc52d2104d` (`plan-heavy-verification`, not forced, not uncertain, no uncovered paths).
- `staged-skills` — argv `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: the three changed action files match subtree `skills`.

## Heavy Verification Result

Target `a0116a9d7f49c773a243adbda32858cc52d2104d`, execution revision `a0116a9d7f49c773a243adbda32858cc52d2104d` (run's detached checkout).
- `staged-skills` — executed, exit 0, 43 s wall.

## Lessons Learned

None beyond the hand-back. What worked: a grep-only probe that counts the one phrase (`never reword`) proved "stated once" in under a second. Worth knowing: the qualifier reads every backticked path in an Implementation Summary bullet, including paths named only in its description, so name unchanged files without backticks there.

## Orientation

Review prose: the Restatement Sweep (review-work.md Step 6) now owns both the trigger and the fix for a stale restatement; work-review-reference.md and fan-out-reference.md only point to it.

## Timing

Observed 2026-12-04T18:09:40Z to 2026-12-04T18:29:12Z: 19m 32s total, 18m 11s attributed across 7 events, 1m 21s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 8m 49s | 2 |
| review | 4m 01s | 1 |
| verification-gate | 3m 42s | 2 |
| planning | 1m 29s | 1 |
| handback-merge | 10s | 1 |

Slowest stage: builder-work / builder worktree build, 7m 30s, outcome success.
