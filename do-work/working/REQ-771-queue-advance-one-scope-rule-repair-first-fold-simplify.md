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
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_targets.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go, skills/do-work/actions/work-reference.md, skills/do-work/actions/work-exploration-reference.md, skills/do-work/actions/work-selection-reference.md, skills/do-work/actions/fan-out-reference.md, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go, skills/do-work/docs/command-line-guide.md, skills/do-work/docs/work-guide.md, _dev/tests/instruction-reading-volume.py]
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-03T20:41:06Z
  basis:
    - Route B
    - 9-file write set
    - 2 subsystems involved
    - 7 acceptance criteria
claimed_at: 2026-12-03T20:40:34Z
route: B
dispatch_at: 2026-12-03T20:46:30Z
builder_handback_at: 2026-12-03T21:15:27Z
integration_at: 2026-12-03T21:16:25Z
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
- [x] **[PLAN]:** Confirmed Q1 to Q6 against the code at c2ec56ec before deleting anything; one fixedScope value, repair-first ranking in dispatchOrder, the fold reads depends_on, selection holds an explicitly named gate-deferred parent (builder hand-back, P-A-U).
- [x] **[APPLY]:** RED 4afd785f (four tests), GREEN 671b3fd1 (deletions, the scope value, repair-first, fold rule, selection hold, prose trim); test expectations changed only per D-04 and D-05; scope changes listed in D-13.
- [x] **[UNIFY]:** Builder read the whole branch diff c2ec56ec..671b3fd1: vet clean, gofmt clean, no debug output, every deleted symbol has no caller, prose cross-references resolve (reference contract PASS), contract-regressions exit 0, git diff --check clean; 13 of 13 mutations killed.

## Full Context

See `do-work/user-requests/UR-200/input.md` for complete verbatim input.

*Source: REQ A of the UR-200 input (Q1, F1, Q2, Q3, Q4, Q5, Q6).*

## Triage

**Route: B** - Medium

The REQ names the files, lines and outcomes, but it changes several entry points of one queue flow (scope, admission, claim order, parsing). The builder must trace each branch it deletes to every caller before removing it, so exploration comes first. No separate planning phase: the requirements already fix the approach.

**Planning:** Skip the separate planning phase.

## Plan

**Planning not required** - Route B: Exploration-guided implementation.

*Skipped by work action*

## Exploration

The starting revision is `c2ec56ec` (the claim commit on top of `2953d7d3`). The REQ has no `required_lessons` list. Both lessons-index matches are over the budget with partial family coverage, so the captured `## Required Lessons — Dropped for Budget` section still holds at claim time. The builder reads the archived REQ-770 (`do-work/archive/UR-199/REQ-770-queue-advance-targeted-done-cross-ur-repair-claim-order-estimate-totals.md`), its Decisions D-01 to D-11 in particular.

Every line reference in the REQ matches the code at this revision:

- **Five scope checks (Q1).** `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:65` (`unboundedObservation`), `:324` (`serialLastClaim`), `:426` (refusal guard in `refuseFreshSelectionOverUnfinishedClaims`), `:702` (`includeExcluded` in `freezeQueueMembers`) and `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go:84` (the default limit of one). Each uses its own subset of continuation, `--continuous`, target tokens, `--wave`, `--fan-out` and `--simple`.
- **Repair first (F1).** `dispatchOrder` (`queue_commands.go:511`) copies `selectionResult.Selected` order. `next_selection.go:67` sorts by priority class only when `TargetTokens` is empty; `nextselection/next_targets.go` sorts inside each UR expansion only.
- **Deferred-parent hold (Q2).** `holdDeferredParents` (`queue_commands.go:455`) runs only on a continuation. The explicit-REQ `depends_on` bypass lives in selection (`next_selection.go`, the provenance check REQ-770 cites near line 277).
- **Fold (Q3).** `gateRepairsByDeferredParent` (`:489`) feeds `SelectionOptions.FoldedGateRepairs` (`next_types.go:38-43`) into `appendFoldedGateRepairs` (`next_targets.go:77`, `:126`). `gateRepairsForMembers` (`:552`) does not check `gate_deferred`.
- **Parsing (Q4).** `parseQueueAdvanceOptions` (`:613`) still reads `--dispatch-bound` and the legacy `--frozen-member` token, and `:673` reads a bound above one as the ceiling. `continuationArgv` (`:727`) still writes `--dispatch-bound`. The JSON result field `dispatch_bound` (`internal/resultmodel/result_model.go:514`) is output, not input, and stays.
- **Dead code (Q5).** The empty-members guard in `continuationArgv` (`:728`) cannot run because `:117` returns first; the options struct rebuilt at `:312` only adds `continuation: true`; `appendQueueFailure` (`:772`) wraps `appendQueuePhase`.
- **Prose (Q6).** `skills/do-work/actions/work-reference.md` *Session state and baseline* holds the two hand-kept sets; `skills/do-work/actions/work-exploration-reference.md` (ordinary-parent deferral bullet) restates them; `skills/do-work/actions/work-selection-reference.md` *Run scope* holds the continuation-lifetime sentences. One more restatement: `skills/do-work/actions/fan-out-reference.md:124` ("it stays replayable until the run's last member is finished").
- **Tests.** Old continuation shapes appear in `run_scope_capacity_test.go:425` and `:685-698` (the `--frozen-member` upgrade test) and `queue_commands_test.go:93`. `internal/resultmodel/result_model_test.go:220` only formats a given argv string and needs no change. The fixtures and the CLI driver in `run_scope_capacity_test.go` cover all four RED cases.

*Exploration by the orchestrator (the REQ already cites every site; each was checked with grep and read at this revision)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modify) — one fixedScope value, repair-first order, delete the hold, the fold map, the old flags and the dead code.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modify) — the default limit reads the one scope value; a gate_deferred parent with an unmet depends_on is held even when a REQ- token names it.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_targets.go` (modify) — appendFoldedGateRepairs reads each parent's depends_on from the snapshot.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go` (modify) — delete FoldedGateRepairs; carry the scope value if selection needs it.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modify) — the four RED cases; old-continuation tests updated.
- `skills/do-work/actions/work-reference.md` (modify) — trim the hand-kept sets.
- `skills/do-work/actions/work-exploration-reference.md` (modify) — trim the restatement.
- `skills/do-work/actions/work-selection-reference.md` (modify) — trim the continuation-lifetime sentences in *Run scope*.
- `skills/do-work/actions/fan-out-reference.md` (modify) — trim the restated continuation lifetime.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go` (modify, added at hand-back: D-13) — route a continuation by its member list.
- `skills/do-work/docs/command-line-guide.md` (modify, added at hand-back: D-13) — drop the restated parent suppression.
- `skills/do-work/docs/work-guide.md` (modify, added at hand-back: D-13) — drop the stale run-kind list.
- `_dev/tests/instruction-reading-volume.py` (modify, added at hand-back: D-13) — allow the reworded deferral line.

**Acceptance criteria (restated from REQ):**
- [ ] One `fixedScope` value, computed at parse time, decides all five places; a `--simple` or `--wave` run freezes only what its filter selects and reaches `done`.
- [ ] A ready repository-gate repair is claimed before an ordinary ready member in every run shape, including several target tokens and mixed `REQ-`/`UR-` tokens; blocked members keep their places and blocker findings.
- [ ] `holdDeferredParents` is gone; selection holds a `gate_deferred` parent with unmet `depends_on` even when a `REQ-` token names it; estimate totals count only selected records.
- [ ] `FoldedGateRepairs` and `gateRepairsByDeferredParent` are gone; a fresh `UR-` run and a replay fold another UR's repair by one rule; `gateRepairsForMembers` requires a `gate_deferred` parent; D-07 and D-10 of REQ-770 still hold.
- [ ] `--frozen-member` and `--dispatch-bound` parsing are gone; an old continuation fails with `ADVANCE-USAGE`.
- [ ] The dead `continuationArgv` guard, the rebuilt options struct, the `continuation` field and `appendQueueFailure` are gone.
- [ ] The action prose keeps only what the agent must do: replay until the continuation is empty and read `stop_reason`; no restatement of the removed rules is left.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `c2ec56ec`; only the claimed working file, `baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-204029/REQ-771-preflight-probe.sh`, 19 existing queue-advance and selection tests by name, 14s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 in 198s at `c2ec56ec`, from the detached checkout `.git/work-run-2026-12-03-204029/drain-head` (stage reuse off, load about 4)
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*

## Decisions

- **D-01** (from the builder hand-back) (DECIDE & STATE) `fixedScope = members || --continuous || ceiling || targets || --wave || --simple`. Only the plain serial loop is outside it.
  - `--wave` and `--simple` count as fixed scope (they keep a member list and return a continuation), not as serial.
  - Reason: their selection was already unbounded. RED case 3 needs a replay that reaches `done`. As serial runs they would claim one request out of an unbounded selection and still keep a continuation, which is the bug.
- **D-02** (from the builder hand-back) (DECIDE & STATE) `freezeQueueMembers` decides ownership of a set-aside record by targeting, not by `fixedScope`.
  - Reason: the reviewer's note in Q1 says a targeting token names its requests whether they are ready or not.
  - This is the accepted change: an untargeted `--fan-out` (or `--wave`/`--simple`) run no longer freezes requests that wait on a dependency, are blocked, or are assigned elsewhere. They appear in `outside_scope` once ready.
- **D-03** (from the builder hand-back) (DECIDE & STATE, review it) Any run owns an open record it holds this pass: a `DEPENDENCY-CYCLE` exclusion, or an open queue record with an archive collision. This is a record condition, not a mode check.
  - Reason: D-02 alone dropped the archive-collision hold from untargeted `--fan-out` runs. `TestRunWithHeldMemberReplaysAndEnds` and `TestRefusedPassReportsNoStopReason`/hold refused failed; mutation M12 pins the rule.
  - Side effect: the plain serial loop now also commits a `blocked-archive-collision` hold. Before, it left a colliding REQ unheld in `excluded` as `DEPENDENCY-AMBIGUOUS`. This is reversible and matches the documented meaning of the status.
- **D-04** (from the builder hand-back) (DECIDE & STATE) Two tests were retargeted because D-02 changed the untargeted shape. Their subject and assertions are unchanged.
  - `TestMembersInFlightIsAWaitNotTheEnd` now runs `UR-700 --fan-out 3`.
  - `TestRunWithOnlyBlockedMembersLeftIsDone` now runs `UR-990 --fan-out 2`.
- **D-05** (from the builder hand-back) (DECIDE & STATE) Q4, maintainer decision D2: `TestLegacyFanOutContinuationKeepsCeiling` and `TestSavedContinuationFromOlderReleaseStillReplays` are replaced by `TestContinuationFromOlderReleaseFailsWithUsage`. It expects `ADVANCE-USAGE`, no commit and no claim.
- **D-06** (from the builder hand-back) (DECIDE & STATE) The refusal `refuseFreshSelectionOverUnfinishedClaims` now uses `fixedScope`.
  - Effect: a fresh untargeted `--wave` or `--simple` selection over this checkout's unfinished claims is refused with `QUEUE-UNFINISHED-CLAIMS-FIRST`, as `--fan-out` already was.
  - This is pinned in the wave subtest and by mutation M8. The `work-selection-reference.md` sentence names `--wave`, and the finding text no longer says "--fan-out".
- **D-07** (from the builder hand-back) (DECIDE & STATE) `next_selection.go`'s default-limit rule is unchanged, and `SelectionOptions` gets no scope field.
  - Advance uses `fixedScope` at that place by choosing `SelectUnbounded` or `Select`. For advance the old rule then equals `!fixedScope`.
  - The rule's other terms serve `next`, whose `--simple` and `--wave` listings feed `run-simple-reqs` and must list every match.
- **D-08** (from the builder hand-back) (DECIDE & STATE) Q2 is `dependenciesBinding := !explicit || gate_deferred`. The whole dependency switch (unknown, ambiguous, cycle, missing, unmet) applies to an explicitly named deferred parent. This is the smallest form, and no dependency problem is grounds to claim a parent against a red gate.
- **D-09** (from the builder hand-back) (DECIDE & STATE) An old continuation whose first token is a `REQ-` that has already left the queue is refused with `ADVANCE-GATE-USAGE`, not `ADVANCE-USAGE`.
  - Example: `advance REQ-781 REQ-782 --dispatch-bound 1 --run-member …` with `REQ-781` claimed or archived. It goes to the per-REQ route; I checked it by hand.
  - Neither path changes anything. I did not add a routing case: `handleAdvance` routes by parsing on purpose, so gate argv can never select queue mode.
  - All other old shapes fail with `ADVANCE-USAGE`. The changelog wording below says so.
- **D-10** (from the builder hand-back) (DECIDE & STATE) The fold now runs on every UR expansion. On a replay it can therefore evaluate the repair of a gate-deferred queue record of that UR that is not a run member. Such a repair is not admitted, because `gateRepairsForMembers` needs a member parent. When ready, it is reported in `outside_scope`, which is true.
- **D-11** (from the builder hand-back) (DECIDE & STATE) `TestExplicitMemberWithUnmetDependencyIsClaimedOnReplay` and `TestReturnedExplicitMemberWaitsForItsDependency` pass unchanged. The first has no gate deferral, so the explicit bypass still applies. The second already expected the hold, which selection now applies.
- **D-12** (from the builder hand-back) (DECIDE & STATE) REQ-770 D-07 and D-10 still hold.
  - D-07: the `parent named by its own REQ token` row of `TestTargetedURReplayAdmitsFoldedGateRepair` passes.
  - D-10: `TestTargetedURReplayIgnoresForeignRepairOfUndeferredMember` passes, and a fresh-run guard row and an untargeted-replay row are new in `TestFreshURRunFoldsGateRepairOfDeferredMember`.

- **D-13** (orchestrator, DECIDE & STATE) Scope grows by three builder files and one orchestrator file, all now in `## Scope` and `write_set`: `advance_commands.go` (it read the deleted `continuation` field; the package does not compile otherwise), `skills/do-work/docs/command-line-guide.md` and `skills/do-work/docs/work-guide.md` (the Q6 sweep found restatements of the removed rules there), and `_dev/tests/instruction-reading-volume.py`. That check failed at base `c2ec56ec` because it pins the pre-split ordinary-parent bullet that REQ-770 reworded; this REQ removes the rule the line stated, so one `allowed` entry (commit `f2dea356` on the builder branch, before the merge) is the fix, not a separate REQ.
- **D-14** (orchestrator, DECIDE & STATE) The serial-loop collision hold of D-03 is accepted: it makes `advance` write `blocked-archive-collision` as `work-selection-reference.md` already documents for every run, instead of leaving the colliding REQ unheld as `DEPENDENCY-AMBIGUOUS`.
- **D-15** (orchestrator, DECIDE & STATE) This run's own saved continuation carries `--dispatch-bound 1`, which this REQ deletes. After the merge the run replays `advance UR-200 --run-member REQ-771 --run-member REQ-772`, the same members without that token; the run manifest records it.

- **D-16** (orchestrator, DECIDE & STATE) Three test files declared in Scope as possible edits were not needed: `explicit_continuation_test.go` and `queue_commands_test.go` pass unchanged, and the selection hold is proven through the CLI in `run_scope_capacity_test.go` instead of `next_selection_test.go`. They are removed from `## Scope` and `write_set`.

<!-- D-XX counter: last used D-16. Next decision: D-17. -->

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_targets.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/work-exploration-reference.md` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified)
- `skills/do-work/actions/fan-out-reference.md` (modified)
- `skills/do-work/docs/command-line-guide.md` (modified)
- `skills/do-work/docs/work-guide.md` (modified)
- `_dev/tests/instruction-reading-volume.py` (modified)

**What was done:** Queue-mode `advance` sets one `fixedScope` value at parse time (true for every run but the plain serial loop) and reads it for the selector choice, the fresh-selection refusal and the end of the continuation; a run owns requests its selection set aside only when it is targeted, plus records it holds this pass (D-01 to D-03). `dispatchOrder` ranks repository-gate repairs first among ready members. Selection holds an explicitly named `gate_deferred` parent behind its `depends_on`, so `holdDeferredParents` is gone. `appendFoldedGateRepairs` reads each deferred parent's `depends_on` from the snapshot, so a fresh `UR-` run and a replay fold repairs by one rule; `FoldedGateRepairs` and `gateRepairsByDeferredParent` are gone and `gateRepairsForMembers` requires a `gate_deferred` parent. `--dispatch-bound` and `--frozen-member` parsing, the `continuation` and `dispatchBound` fields, the rebuilt options struct, the dead `continuationArgv` guard and `appendQueueFailure` are deleted; an old continuation fails with `ADVANCE-USAGE`. The action prose drops the hand-kept suppression and closure sets and the continuation-lifetime restatements. Non-test Go: +88 −187 (net −99); test Go net +168.
