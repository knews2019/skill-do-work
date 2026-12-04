---
id: REQ-779
title: '[impact-rule-change] A REQ that changes a rule edits its baseline home at close'
status: completed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-777, REQ-778, REQ-780, REQ-781]
batch: retire-behind-baseline
depends_on: [REQ-775]
domain: general
prime_files: [_dev/primes/prime-action-files.md]
impact: impact-rule-change
effort_estimate: effort-mechanical
tdd: false
maintenance: false
claimed_at: 2026-12-03T23:08:47Z
dispatch_at: 2026-12-03T23:15:00Z
builder_handback_at: 2026-12-03T23:15:35Z
route: A
estimate:
  p50_active_minutes: 10
  confidence: high
  basis:
  - Route A
  - 1-file write set
  - 2 acceptance criteria
  calculated_at: 2026-12-03T23:11:00Z
integration_at: 2026-12-04T01:04:51Z
review_at: 2026-12-04T01:12:56Z
heavy_verified_at: 2026-12-04T01:12:56Z
heavy_verified_revision: 34ee5bd7118dd5c0e3ab403254c832aa239d74e6
kb_status: pending
commit: 34ee5bd7118dd5c0e3ab403254c832aa239d74e6
completed_at: 2026-12-04T01:13:17Z
release_at: 2026-12-04T01:13:17Z
---
# A REQ That Changes a Rule Edits Its Baseline Home at Close

## What

Add a step to work.md's Lessons-Capture Phase: when a REQ changed a rule in force, the builder edits that rule in its one home under `docs/product-requirements/` in the same commit.

## Why

The Lessons-Capture Phase (`skills/do-work/actions/work-review-reference.md:42-76`) writes lessons and offers the knowledge-base handoff (`skills/do-work/actions/kb-lessons-handoff.md`). Rules get no equivalent step, so the only record of a changed rule is the REQ that changed it. Without this step the baseline REQ-775 (baseline action) writes goes stale, and REQ-776 (retire command) would retire REQs whose rule changes the baseline never recorded.

## Detailed Requirements

Add to the Lessons-Capture Phase, in substance:

> If this REQ changed a rule in force, edit that rule in its one home under `docs/product-requirements/` in the same commit. If the REQ's feature area has no requirements file yet, say so in the hand-back. Lessons files carry debugging and implementation experience only, never a rule in force.

- A project with no `docs/product-requirements/` folder skips the step silently; the step applies only where a baseline exists.

## Constraints

- One more check on every REQ close; keep it to the condition above, with no new apparatus.
- Callers reference the phase by name, not by step number.

## Dependencies

- REQ-775 (baseline action): defines `docs/product-requirements/` and the one-home rule.

## Red-Green Proof

**RED prompt/case:** A project with `docs/product-requirements/auth.md` holding "Sessions expire after 30 minutes"; a REQ changes the timeout to 60 minutes.
**Why RED now:** Nothing at close tells the builder to edit the requirements file; the rule stays at 30.
**GREEN when:** The Lessons-Capture Phase text names the edit, and following it, the REQ's commit changes `auth.md` to 60 minutes. A project without the folder sees no new step.
**Validation:** Inferred during capture

## Finding Provenance

Finding 5, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C5, close-time fold-in** (`actions/work.md` Lessons-Capture Phase, next to `actions/kb-lessons-handoff.md`): a REQ that changes a rule edits that rule's one home in the same commit."
- **Original severity:** none given.
- **Evidence:** `skills/do-work/actions/work-review-reference.md:66-76` writes lessons and the KB handoff only.
- **Surface-cost:** one check on every REQ close; earned only where a baseline exists, which is why the step is conditional on the folder.
- **Verdict:** Discuss (useful only with C1); user answered Accept on 2026-12-03.
- **Remedy:** when a REQ changed a rule and a baseline exists, the rule's one home is edited in the same commit.

## Open Questions

- [x] In a project with no `docs/product-requirements/` folder, should the close step stay silent or note "no requirements file" in every hand-back? → Stay silent; the step applies only after a baseline exists (user, verify-requests UR-202)
  Recommended: Stay silent; the step applies only after a baseline exists, so projects without one see no noise.
  Also: Note it in every hand-back (the literal reading of the input).

## Plan

**Planning not required** - Route A: Direct implementation

*Skipped by work action*

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` (a partial satellite is read bare or not at all, and the 2000-token budget cannot hold it) — matches "changing pipeline steps and downstream readers". Its two matching families were read by targeted grep at pre-dispatch: `condition-preserving-prose-extraction` (REQ-509: keep the source condition in the moved sentence; REQ-653: search for restatements of the rule before compressing) and `budgeted-context-routing`.

## Pre-Dispatch Notes

**Restatement sweep (the phase's steps are restated nowhere else).** `skills/do-work/actions/work.md:108` is a one-line pointer to the phase, no steps. `skills/do-work/actions/kb-lessons-handoff.md`, `skills/do-work/actions/work-reference.md:217,252` and `skills/do-work/docs/standing-preferences.md:11` describe the KB handoff or `kb_status` only. `skills/do-work/actions/review-work.md:317-334` is the standalone review of an already archived REQ (its lessons step defers to this phase in orchestrated mode). No prime names the phase. Result: one file changes, `skills/do-work/actions/work-review-reference.md`.

**Where.** A new paragraph, `**Rule baseline.**`, between the prime-lesson-satellite paragraphs and `**Knowledge-base handoff.**` in `### Step 7.5: Lessons-Capture Phase` (`skills/do-work/actions/work-review-reference.md:42`). Add it after the paragraph ending "...clear the pending list." and before the KB handoff paragraph, so the "lessons carry no rules" sentence precedes the handoff that promotes lessons.

**Text to insert (builder may tighten wording but must keep every condition):**

> **Rule baseline.** Skip this step silently when the project has no `<project-root>/docs/product-requirements/` folder. Otherwise, if this REQ changed a rule in force, edit that rule in its one home there (the area's requirements file, found through `areas.md`; `../../do-work-knowledge/actions/baseline.md` defines the one-home rule and the layout) in the same commit as the change. If the REQ's feature area has no requirements file yet, say so in the hand-back and write none. A rule edit made after the implementation commit goes into finalization with the lesson paths. Lessons files carry debugging and implementation experience only, never a rule in force.

**Decisions**

- D-01 (DECIDE & STATE): the clause "A rule edit made after the implementation commit goes into finalization with the lesson paths" is added, because Step 7.5 runs after the builder's commit and an unlisted edit would stay as uncommitted dirt (finalization lists its extra paths in the manifest, `skills/do-work/actions/work-finalization-reference.md:14`). One clause, no new apparatus. The integrator may drop it only if it finds the path is already carried another way.
- D-02 (DECIDE & STATE): standalone `review-work` is not changed. It reviews an archived REQ after the commit, so "same commit" cannot hold there; the step belongs to the orchestrated close only.
- D-03 (DECIDE & STATE): the REQ's open question is answered (silent when no folder). The rule edit is a plain-prose instruction to the closing agent; no CLI check, no frontmatter field, no test (`tdd: false`).
- D-05 (DECIDE & STATE): write the folder as `<project-root>/docs/product-requirements/` (the form `actions/kb-lessons-handoff.md` uses for `docs/kb/`). A bare backticked `docs/product-requirements/` fails `_dev/tests/shipped-package-reference-contract.sh` ("same-package citation does not resolve"), found by applying the sentence to a scratch copy at pre-dispatch.
- D-06 (DECIDE & STATE): `record-timing-event` returned success three times for this REQ but wrote no `RUN/REQ-779-timing.jsonl` (REQ-774's sibling file exists). Spans for the coordinator: planning 2026-12-03T23:09:10Z to 23:12:30Z (Route A triage, estimate, plan, decisions); exploration-preflight 23:10:00Z to 23:12:30Z (restatement sweep, scratch-copy contract check, probe, brief). Route A has no pre-flight.
- D-04 (DECIDE & STATE): callers reference the phase by name; the new paragraph adds no step number and no other file cites it.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Add the prescribed Rule baseline paragraph in the Lessons-Capture Phase before the knowledge-base handoff (from the builder hand-back).
- [x] **[APPLY]:** Copied the approved wording verbatim, including the finalization clause for late rule edits (from the builder hand-back).
- [x] **[UNIFY]:** Reviewed the one-file diff and its two added lines, checked the baseline citation, and walked the three close scenarios (from the builder hand-back).

---

## Triage

**Route: A** - Simple

**Reasoning:** One conditional sentence in one prose file (`skills/do-work/actions/work-review-reference.md`), the file and the sentence's content already named in the REQ; no code, no tests, no discovery needed.

**Planning:** Not required

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C5 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*


## Answer Notes

- 2026-12-03 - [ ] In a project with no `docs/product-requirements/` folder, should the close step stay silent or note "no requirements file" in every hand-back?: Stay silent; the step applies only after a baseline exists (user, verify-requests UR-202)

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/work-review-reference.md` (modified)

**What was done:** `### Step 7.5: Lessons-Capture Phase` gains one paragraph, `**Rule baseline.**`, between the prime-lesson-link paragraphs and `**Knowledge-base handoff.**` (`work-review-reference.md:76`). It is silent when the project has no `<project-root>/docs/product-requirements/` folder. Otherwise a REQ that changed a rule in force edits that rule in its one home (the area's requirements file, found through `areas.md`, defined by `../../do-work-knowledge/actions/baseline.md`) in the same commit. A missing area file is reported in the hand-back, not created. A rule edit made after the implementation commit rides finalization with the lesson paths (D-01). Lessons files never carry a rule in force. The text is the pre-dispatch wording, verbatim.

Builder: GPT-6.2 Sol (high), T3 delegate. One commit `6d19a735`, merged as `34ee5bd7` (pre `85f4fc8e`).

## Decisions

(from the builder hand-back) None beyond D-01 to D-06 in Pre-Dispatch Notes.

Integrator decisions:
- D-07 (DECIDE & STATE): the builder-work timing span is not recorded. The builder handed back at 2026-12-03T23:15:35Z, and `record-timing-event` ends a span when it is called, so a call at integration (2026-12-04T01:04Z) would log about two hours of wait as builder work.
- D-08 (DECIDE & STATE, corrects D-06): `record-timing-event` does write. Its stream lives under the Git common directory, `.git/do-work-timing/work-2026-12-03-222020/REQ-779.jsonl`, not in the run folder. The pre-dispatch planning span appears twice there (events 0001 and 0003); `fold-timing-summary` folds what the stream holds.
- D-09 (DECIDE & STATE): the gate span (`verification-gate`, 2026-12-04T01:06:36Z, 162 s) and the review span (Gemini, 01:06:36Z to about 01:09Z) are not recorded. Neither was recorded in the call that ended it, and a later call would stretch the span. The heavy drain and the hand-back merge are recorded.

## Discovered Tasks

none (from the builder hand-back)

## Qualification

**Gate records:** `advance --diff-range 85f4fc8e..34ee5bd7` → `qualify` satisfied, no findings (no debug artifacts; Route A has no declared `## Scope`). `git diff --stat 85f4fc8e..34ee5bd7`: the one write-set file, `skills/do-work/actions/work-review-reference.md`, +2/-0 (one paragraph and one blank line). No `do-work/`, `CHANGELOG.md` or `VERSION` hunks.

**Requirement trace (read against the merged file):**
- The Lessons-Capture Phase names the edit: when the REQ changed a rule in force, edit it in its one home under `<project-root>/docs/product-requirements/` in the same commit (`work-review-reference.md:76`).
- A missing area file is said in the hand-back and not written ("say so in the hand-back and write none").
- "Lessons files carry debugging and implementation experience only, never a rule in force" is present, word for word.
- A project with no `docs/product-requirements/` folder skips the step silently: the paragraph's first sentence (the user's answer to the open question).
- Constraints: no step number and no new apparatus (D-03, D-04). Callers keep naming the phase: `work.md:108` is a pointer line, `kb-lessons-handoff.md:3,55,159`, `review-work.md:317,332,334` and `work-reference.md:217,252` name the phase or `kb_status` and list none of its steps, so none misses the new one.
- D-01 holds: `work-finalization-reference.md` Step 8 item 4 tells the closing agent to finish deferred lesson content and links "and include their exact paths in the manifest", so a late rule edit rides finalization the same way. The relative link `../../do-work-knowledge/actions/baseline.md` resolves from `skills/do-work/actions/`, and that file defines the one-home rule (`baseline.md:5`) and `areas.md` (`:25`).

**Scope:** declared write set = touched set (1 file).

## Testing

**Tests run:**
- Repository gate at the merge `34ee5bd7118dd5c0e3ab403254c832aa239d74e6`: `bash _dev/tests/maintainer-verify.sh` through `helpers/gate.sh` in the shared detached checkout, exit 0, 162 s, 1-minute load 4.44 at start, first run.
- Green record and probe: `advance --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-03-222020/REQ-779-probe.sh` → `green-gate` and `run-blocked-check` satisfied, `BLOCKED-PROBE-SUCCEEDED` (about 29 s). The probe checks the five phrases of the new paragraph, its place before the knowledge-base handoff, the resolving `baseline.md` link, and runs `instruction-reading-volume.py`, `shipped-package-reference-contract.sh` and `contract-regressions.sh`.

**Result:** pass.

**Red-green validation (tdd: false; from the builder hand-back):** the probe failed at base `efddcc63` (exit 1, `FAIL: Lessons-Capture Phase lacks: **Rule baseline.**`) and passed after the edit (exit 0). The integrator's run at the merge passed again.

**New or updated tests:** none. The change is one prose paragraph; the run probe stays in the run folder.

**Heavy verification plan:** range `85f4fc8e03fff14c6dbe2872647ce402ed4c6b6f..34ee5bd7118dd5c0e3ab403254c832aa239d74e6`, one lane: `staged-skills` (`env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`), reason `skills/do-work/actions/work-review-reference.md matched subtree skills`. No uncovered paths.

## Review

**Overall: 100%** | 2026-12-04T01:12:49Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | N/A |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** None
**Acceptance:** Pass — Implementation and Integration verified (diff, shipped-package reference contract, reading-volume check, finalizer extra-path handling, restatement sweep)
**Restatement sweep:** nothing redefined
**Suggested testing:** 1 item
**Follow-ups created:** None

*Reviewed by review-work action (reviewer: Gemini 4 Neon, high, T3 delegate; report `do-work/runs/work-2026-12-03-222020/REQ-779-review.md`). Integrator check: D-01 extra-path claim confirmed in `finalization_auto_manifest.go:58-60,190`; no findings to reject.*

## Heavy Verification Plan

- Base: `85f4fc8e03fff14c6dbe2872647ce402ed4c6b6f`
- Target: `34ee5bd7118dd5c0e3ab403254c832aa239d74e6`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — `skills/do-work/actions/work-review-reference.md matched subtree skills`

## Heavy Verification Result

- Target: `34ee5bd7118dd5c0e3ab403254c832aa239d74e6`; execution revision `34ee5bd7118dd5c0e3ab403254c832aa239d74e6` (shared detached checkout, `helpers/heavy.sh`).
- `staged-skills`: executed, exit 0, 35 s. No `HEAVY-RUN-LANE-SKIPPED`.

## Lessons Learned

**What worked:** A pre-dispatch brief that fixed the exact wording, its place in the phase and the contract-safe path form (`<project-root>/docs/product-requirements/`, D-05) let a one-paragraph change land with no review findings.

**What didn't:** Nothing in the build. Pre-dispatch D-06 misread the timing stream as missing; it lives under the Git common directory (D-08).

**Worth knowing:** `record-timing-event` writes to `.git/do-work-timing/<run>/<REQ>.jsonl`, not to the run folder, so a missing `REQ-NNN-timing.jsonl` in the run folder is not evidence that nothing was recorded. The builder proposed no lesson bullet.

## Orientation

The Lessons-Capture Phase of the work close (`work-review-reference.md` Step 7.5) now also keeps the product-requirements baseline current: a REQ that changed a rule edits its one home, and projects without a baseline see nothing new.

## Timing

Observed 2026-12-03T23:09:10Z to 2026-12-04T01:12:23Z: 2h 03m 13s total, 9m 18s attributed across 5 events, 1h 53m 55s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| planning | 6m 15s | 2 |
| exploration-preflight | 2m 13s | 1 |
| verification-gate | 35s | 1 |
| handback-merge | 15s | 1 |

Slowest stage: planning / Route A triage, estimate, plan note, decisions, 3m 12s, outcome success.
