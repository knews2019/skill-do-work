# REQ-771 hand-back: queue-mode advance uses one scope rule, claims a repair first, folds repairs one way

Branch `worktree-agent-REQ-771-queue-advance-one-scope-rule-repair-first-fold-simplify`, worktree `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-771-queue-advance-one-scope-rule-repair-first-fold-simplify`, base `c2ec56ec`. The worktree is clean. Nothing was pushed or merged.

## Commits

- RED `4afd785f` — `[REQ-771] RED: queue-mode advance repair-first, fresh fold, simple/wave scope, explicit deferred parent`
- GREEN `671b3fd1` — `[REQ-771] GREEN: queue-mode advance uses one scope rule, claims a repair first, folds repairs one way`

## Files

Paths under `internal/` are relative to `skills/do-work/tools/do-work-cli/`.

- `internal/lifecycleadvance/queue_commands.go` (modify)
  - Adds one `fixedScope` value, set in `parseQueueAdvanceOptions`. It is true for members, `--continuous`, a ceiling, targets, `--wave` or `--simple`, and false only for the plain serial loop.
  - `fixedScope` is used for the selector choice, the refusal guard and the end of the continuation.
  - `freezeQueueMembers` now owns a set-aside record only in a targeted run, or when this pass holds the record (D-02, D-03).
  - `dispatchOrder` ranks repository-gate repairs first.
  - `gateRepairsForMembers` now requires a `gate_deferred` parent.
  - Deleted: `holdDeferredParents`, `gateRepairsByDeferredParent`, the `--dispatch-bound` and `--frozen-member` parsing and constants, the `dispatchBound` and `continuation` fields, the rebuilt options struct, the dead `continuationArgv` guard and `appendQueueFailure`.
  - `claimBound` and the JSON `dispatch_bound` come from the ceiling, or 1 with no ceiling.
- `internal/lifecycleadvance/advance_commands.go` (modify, scope change)
  - A continuation is routed by `len(options.members) > 0` instead of the deleted `continuation` field.
- `internal/nextselection/next_selection.go` (modify)
  - `dependenciesBinding := !explicit || gate_deferred` holds an explicitly named deferred parent behind its `depends_on`.
  - Updated the `SelectUnbounded` comment.
- `internal/nextselection/next_targets.go` (modify)
  - `appendFoldedGateRepairs` reads each deferred parent's `depends_on` from the snapshot. It requires `gate_deferred: true` on the parent and `repository_gate_repair: true` on the repair.
- `internal/nextselection/next_types.go` (modify)
  - Deleted `FoldedGateRepairs`.
- `internal/lifecycleadvance/run_scope_capacity_test.go` (modify)
  - Four new RED tests.
  - `TestContinuationFromOlderReleaseFailsWithUsage` replaces `TestLegacyFanOutContinuationKeepsCeiling` and `TestSavedContinuationFromOlderReleaseStillReplays`.
  - Two tests are retargeted by UR (D-04).
- `skills/do-work/actions/work-reference.md` (modify)
  - *Session state and baseline* now says that a deferral needs no session state. The two hand-kept sets are gone.
  - The branch-table row drops "suppress the parent, extend repair closure".
  - *Continuation and reporting* drops the "`--fan-out` or targeted" enumeration.
- `skills/do-work/actions/work-exploration-reference.md` (modify)
  - The ordinary-parent bullet now says: consume the result, select again by the run's scope, and continue.
- `skills/do-work/actions/work-selection-reference.md` (modify)
  - *Run scope* is trimmed to what the agent does: follow the continuation, replay it until it is empty, read `stop_reason`, and report `outside_scope`. The command decides which requests and repairs the run covers.
  - "Every run except the serial loop" replaces the "`--fan-out` or targeted" enumeration, in *Run scope* and in the `--continuous` input line.
  - The `QUEUE-UNFINISHED-CLAIMS-FIRST` sentence now names `--wave`.
- `skills/do-work/actions/fan-out-reference.md` (modify)
  - The continuation-lifetime sentence becomes "replay it until it comes back empty".
- `skills/do-work/docs/command-line-guide.md` (modify, scope change)
  - "suppress the parent" becomes "`advance` then claims the repair first and holds the parent behind it".
- `skills/do-work/docs/work-guide.md` (modify, scope change)
  - The Loop step says "every run but the serial loop" instead of "a `--fan-out` or targeted run".

## Scope changes

- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go` — it read the `continuation` field that Q5 deletes. That one line must change, or the package does not compile.
- `skills/do-work/docs/command-line-guide.md` — the Q6 sweep found "consumes the typed result to schedule the repair and suppress the parent". This sentence restates the removed session-suppression rule, so the brief's sweep instruction applied.
- `skills/do-work/docs/work-guide.md` — the Q6 sweep found "(a `--fan-out` or targeted run)". After Q1 a `--wave` run also keeps a continuation, so this list is stale.

## Red-green evidence

RED was run at `4afd785f` against the base code. Each failure is an assertion on typed JSON. None is a compile error or a setup refusal.

| Test | RED at base (`c2ec56ec` code) | GREEN at `671b3fd1` |
|---|---|---|
| `TestTargetedRunClaimsGateRepairBeforeEarlierTokenMember` (rows: `UR-300 UR-400 --fan-out 1`; `REQ-301 UR-400 --fan-out 1`) | Both rows claimed `REQ-301` (the ordinary member) instead of the repair `REQ-402` | PASS |
| `TestFreshURRunFoldsGateRepairOfDeferredMember` / ready foreign repair of a deferred member | Fresh `advance UR-310` froze `[REQ-311]`, claimed nothing and reported `stop_reason: done` | PASS: frozen `[REQ-511 REQ-311]`, claims `REQ-511`, then `REQ-311` after the repair is integrated |
| … / undeferred member on a fresh run (guard row for REQ-770 D-10) | Passed at base, by design | PASS |
| … / undeferred member on an untargeted replay | The replay admitted and claimed `REQ-328` (repair of a member with no gate deferral) | PASS: frozen `[REQ-321]`, `outside_scope [REQ-328]` |
| `TestSimpleAndWaveRunsFreezeOnlySelectedRequests` / simple | Froze `[REQ-201 REQ-202 REQ-203]` (not-mechanical and assigned-elsewhere included) | PASS: frozen `[REQ-201]`; the replay says `wait`, then `done` with an empty continuation |
| … / wave | `--wave 0` froze `[REQ-211 REQ-212]` (wave-1 included) | PASS: frozen `[REQ-211]`; a fresh `--wave 0` over the claim is refused `QUEUE-UNFINISHED-CLAIMS-FIRST`; the replay says `done` with `outside_scope [REQ-212]` |
| `TestFreshExplicitDeferredParentWaitsForItsRepair` | Fresh `advance REQ-341` claimed the deferred parent | PASS: no claim, `DEPENDENCIES-UNMET` names `REQ-341` and its evidence names `REQ-348` |
| `TestContinuationFromOlderReleaseFailsWithUsage` (GREEN commit; rows: 0.335.3 `--dispatch-bound` shape, 0.334.2 `--frozen-member` shape) | n/a (replaces two tests that pinned the old reading) | PASS: `ADVANCE-USAGE`, no `queue_advance`, no commit, `REQ-783` still queued |

**Mutation check.** I broke one rule at a time in the GREEN tree and ran `go test ./internal/lifecycleadvance/ ./internal/nextselection/`, then restored the code. All 13 mutations were killed.

- M1: repair-first ranking removed from `dispatchOrder`. Fails `TestTargetedRunClaimsGateRepairBeforeEarlierTokenMember`.
- M2: the fold does not read `depends_on`. Fails `TestFreshURRunFoldsGateRepairOfDeferredMember` and `TestTargetedURReplayAdmitsFoldedGateRepair`.
- M3: the fold ignores `gate_deferred`. Fails `TestFreshURRunFoldsGateRepairOfDeferredMember` and `TestTargetedURReplayIgnoresForeignRepairOfUndeferredMember`.
- M4: `gateRepairsForMembers` ignores `gate_deferred`. Fails `TestFreshURRunFoldsGateRepairOfDeferredMember` (the untargeted-replay row).
- M5: the selection hold of an explicit deferred parent is removed. Fails `TestFreshExplicitDeferredParentWaitsForItsRepair`, `TestReturnedExplicitMemberWaitsForItsDependency`, `TestReturnedExplicitMemberStaysOutBehindFailedDependency`, `TestDeferredParentsDoNotCountInSelectionEstimates` and `TestTargetedURReplayAdmitsFoldedGateRepair`.
- M6: scope at selection (always `Select`). Fails 7 tests, among them `TestFanOutCeilingCountsUnfinishedClaimsAcrossReplays`, `TestFixedScopeRunLeavesNewlyCapturedRequestQueued`, `TestReplayClaimsGateRepairBeforeOrdinaryMember` and `TestTargetedRunClaimsGateRepairBeforeEarlierTokenMember`.
- M7: scope at the continuation end (term dropped). Fails `TestAdvanceQueueModeClaimsDefaultAndExplicitTargets` and `TestTargetedSerialContinuationReachesDone`.
- M8: the refusal keys on the ceiling again (old form). Fails `TestSimpleAndWaveRunsFreezeOnlySelectedRequests`.
- M9: the refusal ignores scope. Fails `TestSerialDefaultHasNoCeiling`.
- M10: freeze owns exclusions in every run (`targeted := true`). Fails `TestAdvanceQueueModeClaimsDefaultAndExplicitTargets`, `TestSimpleAndWaveRunsFreezeOnlySelectedRequests` and `TestTargetedSerialContinuationReachesDone`.
- M11: freeze owns exclusions in no run (`targeted := false`). Fails 9 tests, among them `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation`, `TestMembersInFlightIsAWaitNotTheEnd`, `TestFreshExplicitDeferredParentWaitsForItsRepair` and `TestFreshURRunFoldsGateRepairOfDeferredMember`.
- M12: freeze does not own archive collisions. Fails `TestRunWithHeldMemberReplaysAndEnds` and `TestRefusedPassReportsNoStopReason` (hold refused).
- M13: `--wave` and `--simple` are not fixed scope. Fails `TestSimpleAndWaveRunsFreezeOnlySelectedRequests`.

Two notes on the mutation run:

- The first M10 and M11 forms deleted the only use of `targeted`, so the build failed and they looked like survivors. I reran them in a compiling form. The script now reports a build failure as an invalid mutation instead of "survived".
- The first background mutation run was cut off while M2 was applied. The leftover change (`range []string{}` in `next_targets.go`) was found and restored before the GREEN commit. Every intended GREEN line was then checked with grep, and the probe and tests were run again.

## Verification

All commands ran in the worktree. Paths are relative to `skills/do-work/tools/do-work-cli` for `go`, and to the worktree root otherwise.

- `go test -count=1 ./internal/lifecycleadvance/... ./internal/nextselection/... ./internal/resultmodel/...`: ok (lifecycleadvance 49.5s, nextselection 4.3s, resultmodel 3.9s), final run after the commit-ready tree.
- `go test -count=1 ./...` (whole CLI module, 33 packages): exit 0 in 1m58s. It ran after the Go and test edits; only prose changed afterwards.
- `go vet` on the three packages: clean. `gofmt -l` on the changed packages: empty.
- GREEN probe `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-204029/REQ-771-probe.sh`: `REQ-771 probe PASS (21 named tests)`, 17s, run from the worktree.
  - It names the 4 new tests, `TestContinuationFromOlderReleaseFailsWithUsage`, the 10 REQ-770 and explicit-REQ tests that still apply, and 6 scope-rule neighbours.
  - It runs `./internal/lifecycleadvance/` and `./internal/nextselection/` with `-timeout 25s` and requires a PASS line for each test.
- `bash _dev/tests/shipped-package-reference-contract.sh`: PASS, 1s.
- `bash _dev/tests/contract-regressions.sh`: exit 0, 29s. No per-file budget failure, so no retry was needed.
- `git diff --check`: clean.
- `python3 _dev/tests/instruction-reading-volume.py`: **exit 1, and it fails the same way at base.**
  - I ran it with the four base action files restored, and it failed with the same `missing` line.
  - The missing line is the ordinary-parent bullet as `work.md` had it before the split ("… add its `parent_id` to session-local suppression even when explicitly targeted, recompute selection, and continue."). REQ-770 (D-11) reworded that line, and it is not in the script's `allowed` set.
  - Not fixed here: `_dev/tests/` is outside the Scope. See Discovered Tasks.
- Deletion proof:
  - `grep -rnw -e holdDeferredParents -e FoldedGateRepairs -e gateRepairsByDeferredParent -e appendQueueFailure --include='*.go' . | grep -v _test.go` finds nothing.
  - `grep -rn -e '--frozen-member' -e '--dispatch-bound' --include='*.go' . | grep -v _test.go` finds nothing.
  - `FoldedGateRepairs` matched as a whole word; the kept function `appendFoldedGateRepairs` contains it only as a substring.
- Net Go line count, `git diff --numstat c2ec56ec` (RED plus GREEN):
  - Non-test Go: +88 −187, **net −99**. The REQ expected about −120 to −130. The difference is the new repair-first sort, the record-hold condition (D-03) and the comments that state the one rule.
  - Test Go: +223 −55, **net +168**. This covers four new tests and the usage test, minus the two old-continuation tests.
  - `git diff --stat` for GREEN alone: 12 files, +147 −252.

## P-A-U

- **PLAN:** I confirmed Q1 to Q6 against the code at `c2ec56ec` before deleting anything.
  - Q1: the five places used five flag sets. For advance, the `next_selection.go` default limit equals `!fixedScope` once `fixedScope` includes targets, `--wave` and `--simple` (D-07).
  - Q2: `holdDeferredParents` existed only because selection let explicit REQs bypass `depends_on`.
  - Q3: the selection side could read `depends_on` from the snapshot.
  - Q4: `--dispatch-bound` always equals the ceiling, or 1.
  - Q5: the guard, the rebuilt struct and the wrapper were all dead.
  - Q6: the prose sites were listed in Exploration, plus three more found by the sweep.
- **APPLY:** RED (four tests) was committed first. GREEN then made the deletions, the one scope value, repair-first ranking, the fold rule and the selection hold. Test expectations changed only where a requirement changed them (D-04, D-05), and the prose was trimmed.
- **UNIFY:** I read the whole branch diff (`git diff c2ec56ec..671b3fd1`).
  - Go: no debug output and no unused symbols (vet is clean). Every deleted symbol has no caller left, and the comments match the new rules.
  - Prose: each edit keeps the agent's actions (replay until empty, read `stop_reason`, report `outside_scope`). Each sentence that restated the removed rules is gone, and the cross-references still resolve (reference contract PASS).
  - Tests: every REQ-770 test passes unchanged. Only the four tests named in D-04 and D-05 changed.

## Decisions

- **D-01** (DECIDE & STATE) `fixedScope = members || --continuous || ceiling || targets || --wave || --simple`. Only the plain serial loop is outside it.
  - `--wave` and `--simple` count as fixed scope (they keep a member list and return a continuation), not as serial.
  - Reason: their selection was already unbounded. RED case 3 needs a replay that reaches `done`. As serial runs they would claim one request out of an unbounded selection and still keep a continuation, which is the bug.
- **D-02** (DECIDE & STATE) `freezeQueueMembers` decides ownership of a set-aside record by targeting, not by `fixedScope`.
  - Reason: the reviewer's note in Q1 says a targeting token names its requests whether they are ready or not.
  - This is the accepted change: an untargeted `--fan-out` (or `--wave`/`--simple`) run no longer freezes requests that wait on a dependency, are blocked, or are assigned elsewhere. They appear in `outside_scope` once ready.
- **D-03** (DECIDE & STATE, review it) Any run owns an open record it holds this pass: a `DEPENDENCY-CYCLE` exclusion, or an open queue record with an archive collision. This is a record condition, not a mode check.
  - Reason: D-02 alone dropped the archive-collision hold from untargeted `--fan-out` runs. `TestRunWithHeldMemberReplaysAndEnds` and `TestRefusedPassReportsNoStopReason`/hold refused failed; mutation M12 pins the rule.
  - Side effect: the plain serial loop now also commits a `blocked-archive-collision` hold. Before, it left a colliding REQ unheld in `excluded` as `DEPENDENCY-AMBIGUOUS`. This is reversible and matches the documented meaning of the status.
- **D-04** (DECIDE & STATE) Two tests were retargeted because D-02 changed the untargeted shape. Their subject and assertions are unchanged.
  - `TestMembersInFlightIsAWaitNotTheEnd` now runs `UR-700 --fan-out 3`.
  - `TestRunWithOnlyBlockedMembersLeftIsDone` now runs `UR-990 --fan-out 2`.
- **D-05** (DECIDE & STATE) Q4, maintainer decision D2: `TestLegacyFanOutContinuationKeepsCeiling` and `TestSavedContinuationFromOlderReleaseStillReplays` are replaced by `TestContinuationFromOlderReleaseFailsWithUsage`. It expects `ADVANCE-USAGE`, no commit and no claim.
- **D-06** (DECIDE & STATE) The refusal `refuseFreshSelectionOverUnfinishedClaims` now uses `fixedScope`.
  - Effect: a fresh untargeted `--wave` or `--simple` selection over this checkout's unfinished claims is refused with `QUEUE-UNFINISHED-CLAIMS-FIRST`, as `--fan-out` already was.
  - This is pinned in the wave subtest and by mutation M8. The `work-selection-reference.md` sentence names `--wave`, and the finding text no longer says "--fan-out".
- **D-07** (DECIDE & STATE) `next_selection.go`'s default-limit rule is unchanged, and `SelectionOptions` gets no scope field.
  - Advance uses `fixedScope` at that place by choosing `SelectUnbounded` or `Select`. For advance the old rule then equals `!fixedScope`.
  - The rule's other terms serve `next`, whose `--simple` and `--wave` listings feed `run-simple-reqs` and must list every match.
- **D-08** (DECIDE & STATE) Q2 is `dependenciesBinding := !explicit || gate_deferred`. The whole dependency switch (unknown, ambiguous, cycle, missing, unmet) applies to an explicitly named deferred parent. This is the smallest form, and no dependency problem is grounds to claim a parent against a red gate.
- **D-09** (DECIDE & STATE) An old continuation whose first token is a `REQ-` that has already left the queue is refused with `ADVANCE-GATE-USAGE`, not `ADVANCE-USAGE`.
  - Example: `advance REQ-781 REQ-782 --dispatch-bound 1 --run-member …` with `REQ-781` claimed or archived. It goes to the per-REQ route; I checked it by hand.
  - Neither path changes anything. I did not add a routing case: `handleAdvance` routes by parsing on purpose, so gate argv can never select queue mode.
  - All other old shapes fail with `ADVANCE-USAGE`. The changelog wording below says so.
- **D-10** (DECIDE & STATE) The fold now runs on every UR expansion. On a replay it can therefore evaluate the repair of a gate-deferred queue record of that UR that is not a run member. Such a repair is not admitted, because `gateRepairsForMembers` needs a member parent. When ready, it is reported in `outside_scope`, which is true.
- **D-11** (DECIDE & STATE) `TestExplicitMemberWithUnmetDependencyIsClaimedOnReplay` and `TestReturnedExplicitMemberWaitsForItsDependency` pass unchanged. The first has no gate deferral, so the explicit bypass still applies. The second already expected the hold, which selection now applies.
- **D-12** (DECIDE & STATE) REQ-770 D-07 and D-10 still hold.
  - D-07: the `parent named by its own REQ token` row of `TestTargetedURReplayAdmitsFoldedGateRepair` passes.
  - D-10: `TestTargetedURReplayIgnoresForeignRepairOfUndeferredMember` passes, and a fresh-run guard row and an untargeted-replay row are new in `TestFreshURRunFoldsGateRepairOfDeferredMember`.

<!-- D-XX counter: last used D-12. Next decision: D-13. -->

## Discovered Tasks

- `impact-user-visible` The `claim` CLI command (`internal/requeststate/state_plan.go`, `TransitionClaim`) still lets `--provenance explicit-req` bypass `depends_on` for a `gate_deferred` parent. Selection now holds such a parent; this standalone command does not (family `guard-on-one-entry-path`). The one-line fix mirrors D-08. → report only
- `impact-negligible` `_dev/tests/instruction-reading-volume.py` fails at base `c2ec56ec` and after this REQ with the same `missing` line: the pre-split ordinary-parent bullet that REQ-770 D-11 reworded. Fix: add that original line to the script's `allowed` set. → report only

## Proposed CHANGELOG entry

**Queue-Mode Advance Uses One Scope Rule and Claims a Repair First**

What changes for an installed copy:

- Every run except the plain serial loop keeps a fixed member list and ends on a replay that says `done`. This includes `--wave` and `--simple` runs, which now freeze only what their own filter selected.
- A repository-gate repair takes a free slot before an ordinary member in every run shape, including several `UR-` tokens and mixed `REQ-`/`UR-` tokens.
- A fresh `UR-` run folds in another UR's repair that its gate-deferred member depends on, the same way a replay does.
- `advance REQ-NNN` or `next REQ-NNN` on a gate-deferred parent now waits for its repair.
- An untargeted `--fan-out` run no longer keeps requests that wait on a dependency as members; they wait for the next run.
- A fresh untargeted `--wave` selection over unfinished claims is refused, as `--fan-out` already was.
- The plain serial loop now holds an archive-collision request.
- A continuation saved by 0.335.3 or older (`--dispatch-bound` or `--frozen-member`) now fails with `ADVANCE-USAGE`. If its first token is a `REQ-` that already left the queue, it fails with `ADVANCE-GATE-USAGE`. Either way nothing changes. Start the run again with its original targets.

## Proposed lesson

- [family: closed-enumeration-for-a-condition] 0.335.4 (REQ-771): **five places each listed their own flags for "this run keeps a member list", and each review round fixed one more combination.** The fix is one value set at parse time and read at every place. Two traps:
  - Narrowing one place, such as which set-aside records a run owns, can silently drop a behavior another flag set carried. The archive-collision hold rode on "untargeted `--fan-out` owns every exclusion". State that behavior as its own record condition.
  - A mutation that deletes the only use of a variable fails to compile and reads as a survivor. Check the build before you trust a "survived".

## Lessons read

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`: only the bullets tagged `[family: run-end-read-from-claim-ledger]`, `[family: closed-enumeration-for-a-condition]` and `[family: guard-on-one-entry-path]`.
- The archived REQ-770: Decisions D-01 to D-11 and Lessons Learned.
- Whole files: `CLAUDE.md`, the crew members `general.md`, `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, `testing.md` and `backend.md`, `prime-do-work-cli.md`, `_dev/primes/prime-action-files.md` and `specs/bug-fix.md`.

## Integration seam

REQ-772 overlap: none. This REQ touched no file in `internal/cleanup/` or `internal/corehelpers/`.

The run manifest's saved continuation (`advance UR-200 --dispatch-bound 1 --run-member REQ-771 --run-member REQ-772`) stops parsing once this merges. Replay it without `--dispatch-bound`: `do-work-cli --format json advance UR-200 --run-member REQ-771 --run-member REQ-772`.
