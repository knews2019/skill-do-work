---
id: REQ-869
title: 'Green repair gate must check the cause before closing with no change'
status: completed
created_at: 2026-12-21T09:17:00Z
user_request: UR-244
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/actions/work-reference.md, skills/do-work/actions/work-exploration-reference.md]
claimed_at: 2026-12-21T09:21:08Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-21T09:21:52Z
  basis:
    - trivial short-circuit
dispatch_at: 2026-12-21T09:23:05Z
builder_handback_at: 2026-12-21T09:35:14Z
integration_at: 2026-12-21T09:35:42Z
review_at: 2026-12-21T10:25:52Z
kb_status: pending
commit: 4851e2cff8632b9799562ca2f68f0682b2e82e1e
heavy_verified_at: 2026-12-21T10:28:19Z
heavy_verified_revision: 4851e2cff8632b9799562ca2f68f0682b2e82e1e
completed_at: 2026-12-21T10:28:27Z
release_at: 2026-12-21T10:28:27Z
---
# Green Repair Gate Must Check the Cause Before Closing With No Change

## What

A repository-gate repair whose pre-build gate exits 0 must first decide whether the cause of its recorded failure is still in the code. Today the branch table sends every such repair to the no-change path and states "the defect was repaired elsewhere" as a fact. Correct the prose at every shipped site that states this rule, and change no Go code.

## Why

One green run proves nothing for a failure that appears by chance. In a consumer repo on 2026-12-20 a repair's gate went green twice while the cause was still in the code: a test fixture made a live network call under a 10-second step timeout. Following the table would have closed the repair with no change, and the parent's final gate would have failed again about half the time.

The maintainer chose this prose-only remedy over the suggestion's typed `Intermittent` label and validator check. The label is a guess made when the gate is deferred. A flaky test usually fails on every classification attempt before it is deferred, so the label would read `no` and the gap would stay open. The cause check needs no guess, so it needs no later tuning.

## Context

**The rule to state.** A repair whose pre-build gate is green reads its intake's recorded failure and settles on one of three outcomes:

1. The cause is found and still in the code. Implement under the ordinary TDD rules, with a test that fails every time without the fix and does not depend on timing, load or the network.
2. The cause is found and a later commit removed it. Take the no-change path as today. The REQ's `## Testing` section names that commit.
3. The cause is not found. Take the no-change path as today. The REQ's `## Testing` section says the cause was not found and the failure may return.

Who performs the cause check, the orchestrator or exploration, is the builder's choice.

**Sites today.** The condition is the rule: every shipped sentence that sends a green repair gate straight to the no-change path. At v0.347.0 a search found three:

- `skills/do-work/actions/work-reference.md:354`, the branch-table row "Repair, exit 0".
- `skills/do-work/actions/work-reference.md:386`, the first sentence of **Already-green repair no-op completion**.
- `skills/do-work/actions/work-exploration-reference.md:47`, the **Repository-gate repair** bullet.

**Limits the maintainer set.**

- No `Intermittent` label, no new `defer-gate` manifest field, no validator change and no new reason code.
- No change to the shape of the `## Repository Gate Repair No-Op` block, or to the pinned `## Implementation Summary` and `## Qualification` text. The validator compares those exactly (`skills/do-work/tools/do-work-cli/internal/repairvalidation/already_green.go:203-207`). The cause note goes in `## Testing`, which the validator does not pin.
- No retry count and no "green N times" rule.
- Outcome 3 never fails or blocks the repair, so its parents can resume.
- The other branch-table rows stay as they are. A matching red still authorizes implementation. A different red or a launch failure still fails the repair.

**Finding provenance.** Finding 1, source: `do-work/inbox/2026-12-21_do-work-upstream-suggestion-flaky-repair-not-already-green.md`. The input gave no severity. Verbatim claim:

> ```
> Today a repository-gate repair whose pre-build gate exits 0 always takes the already-green no-op path. The
> rule assumes the defect "was repaired elsewhere". That holds when a red gate turns green because another
> commit fixed it. It is wrong when the recorded failure is intermittent (a timeout, a race, a network-timed
> step): one green run then proves only that the dice landed well once. The repair closes with no change, the
> parent resumes, and its final gate goes red again on the same fingerprint. In one consumer repo the user
> had to step in by hand to stop exactly that, in their words: "do-work treats 'green before any edit' as
> 'already fixed', which is wrong for flaky tests."
> ```

- **Evidence:** `skills/do-work/actions/work-reference.md:354` sends "Repair, exit 0" to the no-change path with no other condition. Line `:332` of the same file retries a gate only after a failure, so a first green run is never repeated. `skills/do-work/crew-members/testing.md:40` already says "Fix the flakiness before proceeding. Don't re-run and hope."
- **Surface-cost:** N/A. The remedy corrects a wrong branch rule. It adds no guard, label, validator check or code.
- **Remedy:** the three outcomes above.

## Red-Green Proof

**RED prompt/case:** Follow `skills/do-work/actions/work-reference.md` for this replay. A claimed `repository_gate_repair: true` REQ has an intake that records a step which "timed out after 10 seconds". Its pre-build gate exits 0 on code identical to the failing revision. The cause, an unconditional network call in a test fixture, is still in the code.
**Why RED now:** The branch table leaves one action for that repair, the no-change path. `grep -cF 'Complete through the reviewed no-change path; the defect was repaired elsewhere and parents may resume.' skills/do-work/actions/work-reference.md` prints `1`.
**GREEN when:** The same replay ends at outcome 1, implementation against a test that fails every time without the fix. The deletion surface is that unconditional row, so the same `grep -cF` prints `0`. The three sites each state the cause check. The REQ's diff names no path under `skills/do-work/tools/`.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

The candidate below costs 10,000 tokens. The index marks it as partially tagged, so a targeted entry is unavailable and it exceeds the 2,000-token budget.

- `_dev/primes/lessons-action-files.md` — changes to status contracts and pipeline rules in action files.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Finding 1 of the `validate-feedback` triage, source: `do-work/inbox/2026-12-21_do-work-upstream-suggestion-flaky-repair-not-already-green.md`, narrowed by the maintainer's choice "Prose-only fix"*

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/work-exploration-reference.md` (modified)
- `skills/do-work/docs/command-line-guide.md` (modified, outside write_set: builder D-02)
- `docs/product-requirements/work-pipeline.md` (modified, outside write_set: rule baseline, builder D-03)

**What was done:** The branch-table row "Repair, exit 0" now tells a repair whose pre-build gate is green to look for the cause of its recorded failure first. It implements when the cause is still in the code. Otherwise it takes the no-change path and notes in `## Testing` the commit that removed the cause, or that the cause was not found. The no-op subsection, the exploration bullet, the command-line guide and the rule baseline point to that row. Builder: `claude-fable-5-2` subagent, merge range `94f12583..4851e2cf`.

## Decisions

Builder decisions, copied from the builder's hand-back. The builder ran in the foreground and returned the hand-back as its final message, so there is no hand-back file.

- **D-01 (DECIDE & STATE):** The orchestrator performs the cause check, and no sentence was added to say so. Reasoning: the row sits in the section that calls itself the action-owned judgment, and Route A has no exploration phase, so exploration could not own the check for every repair.
- **D-02 (DECIDE & STATE):** Changed `skills/do-work/docs/command-line-guide.md`, a file outside `write_set`. Reasoning: its sentence sent every green repair gate to the no-change path, so it meets the request's condition. The capture search missed it.
- **D-03 (DECIDE & STATE):** Updated the rule in `docs/product-requirements/work-pipeline.md` in the same commit. Reasoning: the Rule baseline step in `actions/work-review-reference.md` asks for a changed rule in force to be edited in its one home, in the same commit as the change.
- **D-04 (DECIDE & STATE, reclassified by the orchestrator from the builder's ESCALATE):** Left `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:297` unchanged. Reasoning: the request's GREEN condition allows no path under `skills/do-work/tools/` in the diff, so leaving the line follows the request and is not a judgment call. The line is recorded under Discovered Tasks.
- **D-05 (DECIDE & STATE):** Added no allow entry to `_dev/tests/instruction-reading-volume.py`. Reasoning: no gate runs that script and it already exits 1 on `main`, so one more entry would not make it pass.
- **D-06 (DECIDE & STATE):** The full rule lives once, in the branch-table row, and the other sites point to it. Reasoning: the row was the wrong sentence, and the table says it is exhaustive.
- **D-07 (DECIDE & STATE):** Added seven words to the `## Testing` sentence of the no-op subsection, so it says that section always carries the cause note. Reasoning: that sentence defines what the no-op's `## Testing` section holds.
- **D-08 (DECIDE & STATE):** Left the fixed no-op strings ("repair already satisfied", "no implementation changes were necessary") unchanged, although they overstate outcome 3. Reasoning: the validator compares them byte for byte and the request forbids changing them. The cause note in `## Testing` carries the true state.

## Discovered Tasks

- **impact-negligible** `python3 _dev/tests/instruction-reading-volume.py` exits 1 on `main`: 12 baseline lines are missing, and this change makes it 13. No gate runs the script. → report only
- **impact-negligible** `skills/do-work/actions/work-finalization-reference.md:14` says "An already-green repair carries no release." A repair that is green before the build and then implements a fix does carry a release. `skills/do-work/actions/work-reference.md` → **Changelog Entry Procedure (Step 9)** already says "already-green repair no-op". → report only
- **impact-negligible** `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:297` says "an already-green pre-build repair completes only through the durable reviewed no-op path". A green repair whose cause is still in the code now implements instead. The line is a maintainer lesson, and no step routes a repair from it. → report only

## Qualification

Passed — qualify record satisfied for merge range `94f12583..4851e2cf`, with no finding. Route A: no Scope comparison. Two files outside `write_set` are accepted: `skills/do-work/docs/command-line-guide.md` (builder D-02, a fourth site that stated the old rule) and `docs/product-requirements/work-pipeline.md` (builder D-03, the rule baseline). The orchestrator read the diff against each requirement: the three outcomes are in the branch-table row, the other rows are unchanged, the no-op block and its fixed summary and qualification text are unchanged, and the range names no path under `skills/do-work/tools/`.

## Testing

**Tests run:** the canonical gate `bash _dev/tests/maintainer-verify.sh`, and a focused probe that runs `bash _dev/tests/shipped-package-reference-contract.sh` plus this request's GREEN check.
**Result:** ✓ Focused probe green (exit 0, saved baseline green). ✓ Gate green on the deciding run at `4851e2cf`. The green-gate record holds `recorded_revision` `4851e2cff8632b9799562ca2f68f0682b2e82e1e`.

**Repository gate retry:**
- Run 1, full: `bash _dev/tests/maintainer-verify.sh` at `4851e2cf`, exit 1, 147 s. One failure: `internal/gittransaction/exact_commit_test.go accumulated 30.19s; each test file must finish under 30s`. This request changes no Go file.
- Isolated: `bash _dev/tests/run-go-tests-with-budget.sh skills/do-work/tools/do-work-cli ./internal/gittransaction/ -count=1`, exit 0 twice. The file took 17.07 s and 20.89 s, at a machine load of 12 to 14.
- Run 2, the one full rerun: the same argv at `4851e2cf`, exit 0, 130 s. It started at load 2.56, after a wait for load from other projects to fall. The file took 27.59 s. This is the deciding run.

**Regression evidence:** `grep -cF 'Complete through the reviewed no-change path; the defect was repaired elsewhere and parents may resume.' skills/do-work/actions/work-reference.md` printed `1` before the change and prints `0` on the merged tree. The replay in `## Red-Green Proof` was traced by reading the exploration bullet and the branch-table row, and it ends at implementation. No agent replay on a fixture repair was run.

**Heavy verification plan:**
- Range: `94f125835344da727575db361fdeb435e2f323f3..4851e2cff8632b9799562ca2f68f0682b2e82e1e`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: the three changed files under `skills/` matched subtree `skills`

*Verified by work action*

## Review

**Overall: 95%** | 2026-12-21T10:25:52Z

Reviewer, blind: a `claude-fable-5-2` subagent that did not build the change. Verdict: approve. It read the merge range `94f12583..4851e2cf` and wrote nothing.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 90% |
| Test Adequacy | N/A |
| Scope | 95% |
| Risk | Low |
| Acceptance | Pass |

**Parent decision under the Blocking bar:** nothing blocks. No finding shows wrong behavior, an unmet requirement, data loss or a broken entry path. All three stay report only with the reviewer's ratings kept. F1 and F2 repeat lines already under Discovered Tasks.

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1: `skills/do-work/actions/work-finalization-reference.md:14` says "An already-green repair carries no release." A repair that is green before the build and then implements a fix does carry a release. The home at `actions/work-reference.md` → **Changelog Entry Procedure (Step 9)** already says "already-green repair no-op". — impact-negligible → report only
- F2: `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:297` says "an already-green pre-build repair completes only through the durable reviewed no-op path". A green repair whose cause is still in the code now implements instead. It is a lesson line, so the fix is an annotation. — impact-negligible → report only
- F3: `skills/do-work/actions/work-implementation-reference.md:75` says "The exception proves that implementation was unnecessary". When the cause is not found, the no-op proves no such thing. The validator does not pin this sentence. — impact-negligible → report only

**Acceptance:** Pass — the three GREEN conditions hold on the merged tree, every added anchor resolves, and the replay read through the exploration bullet and the branch-table row ends at implementation. No live replay on a fixture repair was run.
**Restatement sweep:** redefined what a repository-gate repair does when its pre-build gate exits 0, and what "already-green repair" covers; three stale restatements found (F1, F2, F3), all other sites agree
**Suggested testing:** 1 item — on the next real repair whose pre-build gate is green, confirm that the run does the cause check and that `## Testing` carries the note.
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action (claude-fable-5-2 subagent), Blocking bar applied by the orchestrator*

## Lessons Learned

**What worked:** The request named the wrong sentence and the three outcomes, so the build was eight changed lines. The builder searched by condition, not by the three listed lines, and found a fourth site in `skills/do-work/docs/command-line-guide.md`.
**What didn't:** The capture search looked only in `skills/do-work/actions/`. It missed the command-line guide and the rule baseline in `docs/product-requirements/work-pipeline.md`, so the captured `write_set` was two files short.
**Worth knowing:** "Already-green repair" used to mean the same as "no-op repair". It no longer does: a repair can be green before the build and still implement a fix. Three older sentences still use the old meaning and are listed under Review as report only.

## Heavy Verification Plan

- **Base revision:** `94f125835344da727575db361fdeb435e2f323f3`
- **Target revision:** `4851e2cff8632b9799562ca2f68f0682b2e82e1e`
- **Lanes:**
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `skills/do-work/actions/work-exploration-reference.md`, `skills/do-work/actions/work-reference.md` and `skills/do-work/docs/command-line-guide.md` matched subtree `skills`

## Heavy Verification Result

- **Target revision:** `4851e2cff8632b9799562ca2f68f0682b2e82e1e`
- **Execution revision:** `4851e2cff8632b9799562ca2f68f0682b2e82e1e`
- `staged-skills` — exit 0, not skipped, 33 s, disposition `executed` (reason `fingerprint_uncertain`), so this run measured it.

## Timing

Observed 2026-12-21T09:23:05Z to 2026-12-21T10:24:51Z: 1h 01m 46s total, 16m 46s attributed across 3 events, 45m 00s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 12m 09s | 1 |
| verification-gate | 4m 37s | 2 |

Slowest stage: builder-work / builder worktree build, 12m 09s, outcome success.
Slowest command: verification-gate / maintainer verification, 2m 27s, exit 1, bash (2 argv tokens).
