---
id: REQ-771
title: 'Addendum: queue-mode advance uses one scope rule, claims a repair first across tokens, folds repairs the same way on fresh runs and replays, and drops dead branches'
status: claimed
created_at: 2026-12-03T20:36:56Z
user_request: UR-200
addendum_to: REQ-770
related: [REQ-772]
batch: review-0-335-3-simplify
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/*_test.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_targets.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go, skills/do-work/tools/do-work-cli/internal/nextselection/*_test.go, skills/do-work/actions/work-reference.md, skills/do-work/actions/work-exploration-reference.md, skills/do-work/actions/work-selection-reference.md]
claimed_at: 2026-12-03T20:40:34Z
---
# Addendum: Queue-Mode Advance Uses One Scope Rule and Loses Its Dead Branches

## What

Fix two bugs that REQ-770 (a targeted run ends on `done`, a cross-UR repair joins, a repair is claimed first) left in queue-mode `advance`, and remove the branches that caused them. One `fixedScope` value replaces five different mode checks. A repository-gate repair is claimed first in every run shape. A fresh `UR-` run and a replay fold in another UR's repair by the same rule. Dead code and compatibility parsing go away.

This addendum **corrects and narrows** REQ-770: it keeps REQ-770's four outcomes and removes the replay-only and per-token branches that made two of them partial.

## Why

Three review rounds in a row (0.335.1, then 0.335.2 and 0.335.3) found bugs where run modes meet: targeted or untargeted, serial or `--fan-out`, fresh or replay, `--continuous`, `--wave`, `--simple`. Each fix added one more case. The maintainer asked to fix by deleting branches, so one rule covers every mode.

## Prior Implementation

REQ-770 shipped as 0.335.3 (merged at `2eb40df6`, finalized at `d63d46ad`; archived at `do-work/archive/UR-199/REQ-770-queue-advance-targeted-done-cross-ur-repair-claim-order-estimate-totals.md`).

- `serialLastClaim` in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` gained `len(options.selection.TargetTokens) == 0`, so a targeted run keeps its continuation until a replay says `done`.
- `gateRepairsByDeferredParent` (`queue_commands.go`) builds a map from each gate-deferred member to its queued repairs. It runs only when `options.continuation` is true (`queue_commands.go:63`). The map travels as `SelectionOptions.FoldedGateRepairs` (`nextselection/next_types.go:38`) into `appendFoldedGateRepairs` (`nextselection/next_targets.go:126`), which adds the repairs to one UR expansion before its sort.
- `dispatchOrder` (`queue_commands.go:511`) walks the saved members and fills the places of ready members in the order selection ranked them.
- `holdDeferredParents` (`queue_commands.go:455`) holds back a gate-deferred parent on a replay and recounts the estimate totals.
- Tests: `TestTargetedSerialContinuationReachesDone`, `TestTargetedURReplayAdmitsFoldedGateRepair`, `TestReplayClaimsGateRepairBeforeOrdinaryMember`, the estimate-totals test and `TestTargetedURReplayIgnoresForeignRepairOfUndeferredMember`, mostly in `run_scope_capacity_test.go`.
- Decisions to keep: D-07 (a parent named by its own `REQ-` token does not admit its repair) and D-10 (a member with no gate deferral does not bring in another UR's repair).

## Review Evidence

### F1 · code review · important

`dispatchOrder` copies the order of `selectionResult.Selected`. Selection sorts by priority class only when `TargetTokens` is empty (`nextselection/next_selection.go:67`); a targeted run sorts inside each UR expansion only (`nextselection/next_targets.go:78`), and the expansions stay in token order. So in `do-work run UR-3 UR-4`, a ready repair from UR-4 waits behind ordinary UR-3 members, which then meet the gate already known to be red. The 0.335.3 changelog says "a repair takes a free slot first". Verified in the code at `483159e7`.

### F2 · code review · gap

`FoldedGateRepairs` is set only on a replay (`queue_commands.go:63`), so the first selection of a fresh `UR-` run freezes its members without another UR's repair. A serial `UR-3` run whose only open member is a gate-deferred parent from an earlier run says `done` on its first pass while the repair is ready. REQ-770 scoped its fix to replays, so this is a remaining gap, not a false claim. Verified in the code.

### Q1 · simplification review · verified by a scratch build

Five places decide whether a run has a fixed member list, each with a different flag set: `unboundedObservation` (`queue_commands.go:65`), `serialLastClaim` (`:323`), the refusal in `refuseFreshSelectionOverUnfinishedClaims` (`:427`), `includeExcluded` in `freezeQueueMembers` (`:702`), and the default limit of one (`nextselection/next_selection.go:86`). `--wave` and `--simple` count as fixed scope in some and serial in others. The reviewer reproduced: `advance --simple` froze REQ-202 (not `effort-mechanical`) and REQ-203 (assigned elsewhere) as members, and the replay ended `refused` with a continuation that never empties; `advance --wave 0` froze a wave-1 REQ and returned a continuation. Not re-run at capture.

### Q2 to Q5 · simplification review

- Q2: `holdDeferredParents` (about 38 lines) exists because a `REQ-` token bypasses `depends_on`. `work-reference.md:334` already says suppression wins over explicit-REQ provenance.
- Q3: `appendFoldedGateRepairs` can read each parent's `depends_on` from the snapshot, so `FoldedGateRepairs` and `gateRepairsByDeferredParent` (about 30 lines) can go. `gateRepairsForMembers` (`queue_commands.go:552`) admits a mid-run repair without checking that the parent is `gate_deferred`, while the selection side checks it.
- Q4: `--frozen-member` parsing (`queue_commands.go:650`) and the rule that reads a bound above one as the ceiling (`:676`). `--dispatch-bound` always equals the ceiling, or 1 with no ceiling.
- Q5: the empty-members guard in `continuationArgv` never runs, because `:117` returns first. The options struct rebuilt near `:311` only adds `continuation: true`, which `continuationArgv` never reads. The `continuation` field always equals `len(members) > 0`. `appendQueueFailure` (`:772`) is a one-line wrapper around `appendQueuePhase`.

## Detailed Requirements

- **Q1, one scope rule.** Compute one `fixedScope` value at parse time and use it at all five places (`queue_commands.go:65`, `:323`, `:427`, `:702`, `nextselection/next_selection.go:86`). A `--simple` or `--wave` run must not freeze requests that its own filter excludes, and must reach `done`. The reviewer's note: freeze excluded requests only when the run is targeted, so an untargeted `--fan-out` run stops freezing requests that wait on a dependency (accepted behavior change).
- **F1, repair first.** `dispatchOrder` ranks repository-gate repairs first among the ready members before it fills slots, in every run shape, including several target tokens and mixed `REQ-` and `UR-` tokens. Blocked members keep their places, so each blocker finding is still reported where it was (the REQ-768 silent-pass guard).
- **Q2.** Delete `holdDeferredParents`. Selection holds a `gate_deferred` request whose `depends_on` is unmet even when a `REQ-` token names it. Accepted behavior change: a fresh `advance REQ-X` or `next REQ-X` on a deferred parent now waits for its repair, as a replay already does. Estimate totals still count only the selected records (the REQ-770 F9 outcome).
- **Q3.** Delete `FoldedGateRepairs` and `gateRepairsByDeferredParent`. `appendFoldedGateRepairs` reads each parent's `depends_on` from the snapshot, so a fresh `UR-` run and a replay fold repairs by one rule (closes F2). `gateRepairsForMembers` also requires the parent to be `gate_deferred`, so both admission paths follow one rule. D-07 and D-10 from REQ-770 still hold.
- **Q4.** Delete `--frozen-member` parsing and `--dispatch-bound` with its compatibility reading. A continuation saved by 0.335.3 or older fails with `ADVANCE-USAGE` (accepted, decision D2).
- **Q5.** Delete the dead `continuationArgv` guard, the rebuilt options struct, the `continuation` field (derive it from the member list) and `appendQueueFailure`.
- **Q6.** Trim the action prose to what the agent must do: the hand-kept "suppressed parents" and "repair closure" sets in `skills/do-work/actions/work-reference.md:334`, the matching restatement in `skills/do-work/actions/work-exploration-reference.md:47`, and the continuation-lifetime sentences of *Run scope* in `skills/do-work/actions/work-selection-reference.md:96` (the agent replays until the continuation is empty and reads `stop_reason`). Sweep every other sentence that restates these rules in other words.

## Constraints

- Fix by deleting branches, not by adding cases (batch constraint). A new mode check, flag or special case needs a written reason in `## Decisions`.
- Keep: slot filling in `dispatchOrder` (it keeps blocker findings), the difference between `openQueueRecord` and `queueRequestForID` (one tolerates a lost id line, the other refuses to write to it), and per-token order across `REQ-` and `UR-` tokens, which `TestMixedExplicitAndURTargetsKeepCallerAnchorsAndPriorityEachExpansion` pins. Do not add the UR graph-depth tiebreak to untargeted runs: graph depth counts archived dependencies and would reorder the queue.
- The behaviors that current tests pin for current continuation shapes stay, unless a requirement above names the change. In particular, a targeted serial replay still claims the next member while the first is in `do-work/working/` (`TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue`).
- **Resolved conflict (UR-199 batch constraint):** UR-199 said "the legacy one-slot continuation keeps its current reading (the F7 push-back)". Q4 replaces that: old continuations now fail with `ADVANCE-USAGE`. The maintainer chose this on 2026-12-03 (decision D2) with no run in flight.
- No lock, lease or other coordination state is added (the UR-199 F2 push-back still holds).
- Shipped files change, so the integrator writes a version and a changelog entry. The 0.335.3 changelog sentence "a repair takes a free slot first" becomes true; do not edit the old entry.

## Dependencies

None. REQ-772 (cleanup simplification) touches other packages and runs independently.

## Builder Guidance

- The simplification review rated Q1, Q2, Q4 and Q5 as verified and Q3 and Q6 as likely. Confirm each against the code before deleting; if one turns out to be needed, keep it and record why.
- The reviewer offered a bolder Q1 (treat the serial loop as a `--continuous` run with bound 1). The maintainer chose the smaller `fixedScope` value (D1). Do not take the bolder path.
- Expect a net deletion of roughly 120 to 130 lines of Go. Report the real count.

## Red-Green Proof

**RED prompt/case:** (1) `advance UR-3 UR-4 --fan-out 1` where a UR-4 member is gate-deferred behind a ready repair and UR-3 has an ordinary ready member. (2) A fresh serial `advance UR-3` whose only open member is a gate-deferred parent behind a ready repair owned by UR-5. (3) `advance --simple` over a queue holding a non-mechanical REQ and an assigned REQ, then a replay. (4) A fresh `advance REQ-X` on a gate-deferred parent with an unmet repair.
**Why RED now:** (1) claims the UR-3 member; (2) says `done` with the repair unclaimed; (3) freezes the excluded REQs and never empties its continuation; (4) claims the parent against the red gate.
**GREEN when:** Go tests in `internal/lifecycleadvance/` assert: (1) the repair is the claimed member; (2) the repair is in `frozen_members` on the first pass and is claimed; (3) the frozen members are only the selected REQs and a replay reaches `done`; (4) the parent is not claimed and is reported waiting on the repair. Each test fails at `483159e7`. The deletions are proven by `grep` finding no `holdDeferredParents`, `FoldedGateRepairs`, `gateRepairsByDeferredParent`, `--frozen-member`, `--dispatch-bound` or `appendQueueFailure` in non-test Go, and by the existing REQ-770 tests passing unchanged or with their changed expectations named in `## Decisions`.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 26970 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches frozen target projection and fan-out bounds in queue-mode `advance`; families `run-end-read-from-claim-ledger`, `closed-enumeration-for-a-condition` and `guard-on-one-entry-path` cover this function's recent changes.
- `_dev/primes/lessons-action-files.md` — 8851 tokens, over the budget, and `slugged: partial`. It matches the *Run scope* and gate-deferral prose (families `restated-mechanism-unchecked` and `cross-action-exception-closure`).

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-200/input.md` for complete verbatim input.

*Source: REQ A of the UR-200 input (Q1, F1, Q2, Q3, Q4, Q5, Q6).*
