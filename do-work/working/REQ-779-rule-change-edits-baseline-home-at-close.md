---
id: REQ-779
title: '[impact-rule-change] A REQ that changes a rule edits its baseline home at close'
status: claimed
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

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
