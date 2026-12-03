---
id: REQ-770
title: 'Queue-mode advance: a targeted run reaches done, a folded repair outside the targeted UR joins, a repair is claimed first, and estimate totals follow the selected list'
status: claimed
created_at: 2026-12-03T16:30:00Z
user_request: UR-199
related: [REQ-769]
batch: external-review-0-335-1
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-03T16:31:09Z
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_targets.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/explicit_continuation_test.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go, skills/do-work/actions/work-selection-reference.md, skills/do-work/actions/work-reference.md]
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-03T16:34:37Z
  basis:
    - Route B
    - 8-file write set
    - 7 acceptance criteria
dispatch_at: 2026-12-03T16:39:36Z
builder_handback_at: 2026-12-03T16:52:37Z
---
# Queue-Mode Advance: Four Fixes From the External Review of 0.335.1

## What

Fix four accepted review findings in queue-mode `advance`. A targeted run without `--fan-out` keeps its continuation until a replay can say `done`. A gate repair that belongs to another UR joins a run targeted at a UR when a member of the run depends on it. A repair admitted on a replay is claimed before an ordinary member. The estimate totals of a result match its selected list.

## Why

The triage of 2026-12-03 reproduced all four findings with a scratch build of the CLI at `6fa86cf8` (release 0.335.1). In F4 the written run rules give the caller no command that ends the run. In F5 a run reports `done` while runnable work that unblocks its member waits in the queue. In F6 an ordinary request is sent to a repository gate that is known to be red.

## Review Evidence

The codes are the ones the triage used. The review comments cite `/Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/tools/do-work-cli/...`; that file is byte-identical to `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` here. Source of every finding: pasted text, triaged by `do-work validate-feedback` on 2026-12-03.

### F4 · P2 · Accept

Verbatim claim:

> ```
> [P2] Keep targeted runs replayable through their final integration — /Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:320-322
>
> serialLastClaim also matches a targeted run without --fan-out. For example, when advance UR-123 claims its last queued member, it returns neither a continuation nor stop_reason: done. After integration the caller has no command that can produce the required done result: Step 10 permits fresh selection only in the untargeted serial loop. Preserve the continuation for targeted runs so they can end without admitting a newly captured UR member.
> ```

- **Evidence:** `queue_commands.go:320`, `serialLastClaim := options.activeCeiling == 0 && !options.continuous && len(queueResult.Claimed) > 0`. Reproduced: a UR with two pending members; `advance UR-001` claimed the first and returned a continuation; the replay claimed the second and returned an empty continuation and no stop reason. `skills/do-work/actions/work-finalization-reference.md` Step 10 says only a `done` pass ends the run and allows a fresh selection only in the serial loop.
- **Surface-cost:** N/A. A direct fix.
- **Remedy:** Add "the run has no target token" to the `serialLastClaim` condition. `TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue` in `explicit_continuation_test.go` asserts the empty continuation after the last claim and changes with it.

### F5 · P2 · Accept

Verbatim claim:

> ```
> [P2] Admit a folded gate repair outside the targeted UR — /Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:508-511
>
> If a deferred parent’s repair folds into an existing repair owned by another UR, the targeted selector returns neither a selected nor an excluded record for that repair. The selectable[dependencyID] check therefore drops it, and replay reports done with the parent still blocked even though its repair is runnable. Resolve and evaluate that repair independently of the original UR filter; it is the explicit cross-UR repair exception.
> ```

- **Evidence:** `queue_commands.go:508-511`, function `gateRepairsForMembers`. Reproduced: REQ-021 in UR-020, and a pending repair REQ-028 (`repository_gate_repair: true`) in UR-099. `advance UR-020 --fan-out 1` claimed REQ-021. REQ-021 went back to the queue with `gate_deferred: true` and `depends_on: [REQ-028]`. The replay claimed nothing, reported `DEPENDENCIES-UNMET` for REQ-021 and `stop_reason: done`, with members `[REQ-021]`. `skills/do-work/actions/work-reference.md` (the paragraph on suppressed parents and repair closure) says: "Every returned repair id enters the closure even when its `user_request` is outside a targeted UR; this is the only cross-UR widening allowed."
- **Surface-cost:** N/A. A direct fix of a stated contract.
- **Remedy:** Evaluate the repair on its own, outside the UR filter of the selection, then admit it.

### F6 · P2 · Accept

Verbatim claim:

> ```
> [P2] Dispatch newly admitted repairs in selector priority order — /Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:188-189
>
> A repair admitted on replay is appended to options.members, but the claim loop walks that list rather than the selector’s freshly ranked records. With one free slot and an ordinary sibling still queued, the sibling is claimed first and can hit the same broken repository gate. Keep membership fixed, but dispatch its eligible members in the selector’s order so ordinary work does not outrank a repository-gate repair.
> ```

- **Evidence:** `queue_commands.go:189`, the claim loop over `options.members`, and `admitQueueMembers`, which appends. Reproduced: REQ-011 and REQ-012 in one UR; `advance --fan-out 1` claimed REQ-011; REQ-011 went back with `gate_deferred: true` and `depends_on: [REQ-018]`, and the repair REQ-018 was added. The replay returned `selected` in the order `[REQ-018, REQ-012]` and claimed REQ-012.
- **Surface-cost:** N/A. A direct fix.
- **Remedy:** In the claim loop, walk the members in the order the selector ranked them.

### F9 · P3 · Accept

Verbatim claim:

> ```
> [P3] Update selection estimates when excluding a deferred parent — /Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:469-469
>
> nextselection.selectQueue totals estimated minutes and unknown estimates over Selected. When replay moves an explicitly targeted gate-deferred parent into Excluded, those totals remain unchanged. The JSON can therefore report estimated work even with an empty selected list. Recompute the two estimate fields from the retained records.
> ```

- **Evidence:** `queue_commands.go:469`, the end of `holdDeferredParents`, and the totals loop in `internal/nextselection/next_selection.go:94-100`. Reproduced: REQ-031 with a 30-minute estimate, named explicitly, claimed, then returned with `gate_deferred: true` and `depends_on: [REQ-038]`. The replay returned an empty `selected` list and `selection_summary.total_estimated_minutes: 30`.
- **Surface-cost:** N/A. A direct fix.
- **Remedy:** In `holdDeferredParents`, recompute `TotalEstimatedMinutes` and `UnknownEstimateCount` from the records it keeps.

## Detailed Requirements

- **F4, a targeted run keeps its continuation.** A run started with a `REQ-` or `UR-` token and no `--fan-out` returns a continuation on the pass that claims its last queued member. A replay while that member is unfinished says `wait`. A replay after it is finished says `done` and returns an empty continuation.
- **F4, the untargeted serial loop is unchanged.** A run with no `--fan-out` and no token still returns an empty continuation on the pass that claims its member, and still selects afresh at its next boundary.
- **F4, the run rules name this case.** If *Run scope* in `skills/do-work/actions/work-selection-reference.md` or Step 10 in `work-finalization-reference.md` says something that is false after the change, correct that sentence.
- **F5, a repair outside the targeted UR joins.** In a run targeted at a UR, when a member that went back to the queue depends on a pending request with `repository_gate_repair: true`, that repair joins the run even when its `user_request` is another UR. It is claimed when it is ready and reported with its blocker when it is not.
- **F5, the run does not end `done` while that repair is runnable.**
- **F6, selector order inside the fixed scope.** The claim loop claims the run's eligible members in the order the fresh selection ranked them. Membership does not change. A member that selection excluded still gets its blocker finding.
- **F9, totals follow the selected list.** After `holdDeferredParents` moves a record to the excluded list, `total_estimated_minutes` and `unknown_estimate_count` count only the records still selected.

## Constraints

- No lock or lease is added, and the capacity check stays where it is (finding F2 of the same review was pushed back; see UR-199).
- A continuation without `--active-ceiling` and with `--dispatch-bound 1` keeps its current reading: no ceiling (finding F7 was pushed back; see UR-199). After the F4 change `TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue` still requires the replay to claim REQ-802 while REQ-801 is unfinished; only its assertion on the empty continuation changes.
- A run started with `REQ-` tokens keeps the rule written in *Run scope*: it does not admit the repair, the parent is reported as waiting, and the run ends with both in the queue. F5 is about a run targeted at a UR. The sentence in `work-reference.md` about repair closure reads wider than that rule; do not widen the code to match it in this request.
- No new stop value and no new finding code.
- The other run-scope and queue-advance tests keep passing without a change to what they assert.
- This changes shipped files, so it carries a version and a changelog entry.

## Dependencies

None. REQ-769 (three fixes in cleanup Pass 5 from the same review) is related only by its source; the two share no file.

## Builder Guidance

- The code is in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go`: `handleQueueAdvance` (the claim loop and the continuation block at its end), `holdDeferredParents` and `gateRepairsForMembers`. The tests are in `run_scope_capacity_test.go`, `queue_commands_test.go` and `explicit_continuation_test.go` in the same package.
- F4 and F9 are a few lines each. F6 is an ordering change in one loop. F5 is the one that needs a decision on shape: the targeted selector never returns a record for a request outside the UR, so the repair needs its own evaluation. Naming the repair as an explicit `REQ-` token would bypass its `depends_on`, which is wrong for a repair that is itself waiting.
- After F4, a targeted run whose last member is deferred behind a repair is seen by a replay. Check that this replay follows the rules above for both token kinds.
- Run a few mutation checks on the changed rules before the review: break the rule, run the package, and see that a test fails.

## Red-Green Proof

**RED prompt/case:** (1) A UR with two pending members; `advance UR-NNN`, then replay the continuation; read `continuation_argv` and `stop_reason` of the second pass. (2) The F5 state above; replay the continuation of the `UR-`targeted `--fan-out 1` run. (3) The F6 state above; replay with one free slot. (4) The F9 state above; read `selection_summary` of the replay.

**Why RED now:** (1) The continuation is empty and there is no stop reason, so no command returns `done`. (2) The pass says `done` and the repair is not a member. (3) The ordinary sibling is claimed and the repair is not. (4) The selected list is empty and the total is 30 minutes.

**GREEN when:** Go tests in `internal/lifecycleadvance/` assert: (1) the pass that claims the last member of a targeted run returns a continuation, a replay during the build says `wait`, and a replay after the finish says `done` with an empty continuation; (2) the repair owned by another UR is in `frozen_members` and is claimed; (3) the repair is the claimed member; (4) both estimate fields are zero when nothing is selected. Each test fails on the code at `6fa86cf8`.

**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 26545 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes frozen target projection and the continuation of queue-mode `advance`; families `run-end-read-from-claim-ledger`, `state-carried-beside-its-source` and `default-answer-after-a-refusal` record the last three changes to this function.
- `_dev/primes/lessons-action-files.md` — 8851 tokens, over the budget, and the satellite is `slugged: partial`. It matches the Run scope and gate-deferral rules (families `restated-mechanism-unchecked` and `cross-action-exception-closure`).

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-199/input.md` for complete verbatim input.

*Source: do-work capture-request: accepted findings F1, F3, F4, F5, F6, F8, F9 from this triage, each with its verbatim claim, severity, evidence, surface-cost and remedy (Findings 4, 5, 6 and 9, source: pasted text)*


## Triage

**Route: B** - Medium

The four fixes belong to one queue flow. The builder needs to trace how a folded repair can enter selection with normal dependency checks and how claim order can change while blocker reporting still works.

**Planning:** Skip the separate planning phase.

## Plan

**Planning not required** - Route B: Exploration-guided implementation.

*Skipped by work action*


## Exploration

The starting revision is `0bbe5683`. There is no `required_lessons` list in the captured REQ. Both matches in the lessons index exceed the budget and have partial family coverage. The dropped entries above record why. The archived REQ-767 (member IDs and replay) and REQ-768 (refused passes and blocker reports) give two rules to keep. Read member state from the queue and working folders on each pass. At a positive claim bound, stop the walk when it fills. At a full ceiling, report blockers even though no slot is free.

- **F4.** `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:291` decides whether a no-claim pass waits or ends. Line 320 wrongly lets the last claim erase a targeted run's continuation. `explicit_continuation_test.go:28` and `queue_commands_test.go:135` both pin that old result. The untargeted default assertion at `queue_commands_test.go:47` remains valid.
- **F5.** `queue_commands.go:62` runs selection before `gateRepairsForMembers` at line 494 intersects repair IDs with selected and excluded IDs. `skills/do-work/tools/do-work-cli/internal/nextselection/next_targets.go:62` builds each targeted UR expansion from its own queued files. Its existing sort puts repair-class records first. `next_selection.go:163` evaluates readiness, and line 277 makes the dependency bypass depend on explicit provenance. Feed the folded repair into that existing evaluation and sort. Keep unrelated records from the repair's UR out of the expansion.
- **F6.** `queue_commands.go:76` appends repair IDs to membership. The claim loop at line 189 walks those IDs, so it can spend the slot on an ordinary sibling even when the selector ranks the repair first. Keep the saved membership order and the blocker positions. Reorder the claimable IDs into the claimable positions using the current selected order. The hold loop at line 142 and the stop and outcome rules stay in force.
- **F9.** `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go:94` counts known and unknown estimates from the selected records. `queue_commands.go:451` moves a deferred parent to exclusions but leaves the old counts. Recount from the retained list using `EstimateKnown` and `EstimateMinutes`.
- **Action rules.** `skills/do-work/actions/work-selection-reference.md:96` owns Run scope. State that targeted runs can replay their last claim and that a folded repair can enter a targeted UR run. Keep the explicit-REQ rule. Point the deferral prose at `skills/do-work/actions/work-reference.md:334` to Run scope for admission. Step 10 at `skills/do-work/actions/work-finalization-reference.md:23` already says to replay until `done`.
- **Test path.** `run_scope_capacity_test.go:34` drives the real CLI and decodes the JSON. The repair fixture starts at line 358, the explicit-parent fixture at line 441, and the full-ceiling blocker fixture at line 757. `queue_commands_test.go:355` also checks that a blocked member is reported when an eligible sibling is claimed. Reuse these fixtures and helpers.


## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modify) — replay, repair admission, claim order, and estimate totals.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go` (modify) — pass the folded repair candidates to the selector.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_targets.go` (modify) — evaluate those candidates inside the targeted UR expansion.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modify) — add four focused regression tests.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/explicit_continuation_test.go` (modify) — expect a continuation on the last explicit claim.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go` (modify) — move the empty-continuation assertion to the done pass of the targeted UR fork test.
- `skills/do-work/actions/work-selection-reference.md` (modify) — state the continuation and repair rules in Run scope.
- `skills/do-work/actions/work-reference.md` (modify) — point the repair closure rule to Run scope.

**Acceptance criteria (restated from REQ):**
- [ ] The last serial claim of a run targeted at a REQ or UR returns a continuation. Replay waits during the build and ends with an empty continuation after integration, within the original scope.
- [ ] The untargeted serial loop still returns an empty continuation on its one claim and selects afresh after integration.
- [ ] Run scope explains how targeted runs reach `done`. Step 10 still applies as written.
- [ ] On replay, a folded repair from another UR joins a targeted UR run through a deferred member. A ready repair is claimed, and a blocked repair is reported with its blocker. Explicit REQ targets retain their repair boundary.
- [ ] Replay does not report `done` while the admitted repair is runnable.
- [ ] Claims follow the selector's order inside fixed membership. Existing blocker, capacity, and refusal behavior still holds.
- [ ] The estimated minutes and unknown estimate count match the selected records after a deferred parent is excluded.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at 0bbe5683; only the two claimed working files, `baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-163126/REQ-770-preflight-probe.sh`, 14 existing queue-advance and next-selection tests by name); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 in 149s at 0bbe5683, from a detached checkout (the first run at that revision went red only because the Go build cache was cleared outside this run while it ran; the rerun was green)
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Decisions

- **D-01** Use the existing UR candidate evaluator and ranking for the cross-UR exception. On replay, link each folded repair to the frozen, gate-deferred member that depends on it. Extend only the UR expansion that includes that parent. In a mixed target list, explicit REQ provenance takes precedence for a parent named separately. This keeps the normal dependency and assignment checks and limits cross-UR admission to linked repair IDs.
- **D-02** Change the order of ready claims by filling the ready positions in the member walk with the selector's ranked ready IDs. Preserve saved membership and the positions of excluded members. This keeps the blocker and claim-bound behavior covered by REQ-768.
- **D-03** Update both last-claim assertions that contradict F4. The REQ names the explicit REQ test. The targeted UR fork test has the same old assertion. Keep its claim and wait assertions and move the empty-continuation check to its final `done` pass.
- **D-04** The GREEN probe checks four new tests in `run_scope_capacity_test.go`: `TestTargetedSerialContinuationReachesDone`, `TestTargetedURReplayAdmitsFoldedGateRepair`, `TestReplayClaimsGateRepairBeforeOrdinaryMember`, and `TestDeferredParentsDoNotCountInSelectionEstimates`.
- **D-05** Put the run rule in Run scope and link to it from the deferral paragraph. The integrator chooses the patch version at finalization.

<!-- D-XX counter: last used D-05. Next decision: D-06. -->
