---
id: REQ-869
title: 'Green repair gate must check the cause before closing with no change'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Finding 1 of the `validate-feedback` triage, source: `do-work/inbox/2026-12-21_do-work-upstream-suggestion-flaky-repair-not-already-green.md`, narrowed by the maintainer's choice "Prose-only fix"*
