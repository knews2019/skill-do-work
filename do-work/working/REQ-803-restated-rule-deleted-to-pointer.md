---
id: REQ-803
title: '[impact-rule-change] A restated rule found in review is deleted to a pointer, never reworded'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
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
