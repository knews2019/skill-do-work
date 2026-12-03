# REQ-770 hand-back (queue-mode replay, repair order, and estimate totals)

Branch `worktree-agent-REQ-770-queue-advance-replay-repair-order`, dispatch base `0bbe5683`, tip `34b21c13`. All four findings are fixed and all four named tests pass. The REQ-770 probe prints `REQ-770 probe PASS (4 named tests)`.

## Commits

- `2ae8f44e` `[REQ-770] RED: targeted replay to done, folded cross-UR repair, repair claim order, estimate totals`. Tests only.
- `34b21c13` `[REQ-770] GREEN: targeted runs replay to done, folded cross-UR repairs join, repairs claim first, estimates follow selection`. Code, action rules, and two guard rows (D-07, D-08).

## Files

All Go paths are under `skills/do-work/tools/do-work-cli/`.

- `internal/lifecycleadvance/queue_commands.go`
  - **F4:** `serialLastClaim` now also requires `len(options.selection.TargetTokens) == 0`.
  - **F5:** a replay sets `options.selection.FoldedGateRepairs` from the new `gateRepairsByDeferredParent`.
  - **F6:** the claim loop walks the new `dispatchOrder(options.members, openPaths, selectionResult.Selected)`.
  - **F9:** `holdDeferredParents` recounts `TotalEstimatedMinutes` and `UnknownEstimateCount` from the records it keeps.
- `internal/nextselection/next_types.go`: new `SelectionOptions.FoldedGateRepairs map[string][]string`. It is internal only, with no flag and no parse path.
- `internal/nextselection/next_targets.go`: new `appendFoldedGateRepairs`. It is called inside each UR expansion before the existing sort.
- `internal/lifecycleadvance/run_scope_capacity_test.go`
  - Adds `Selected` and a pointer `SelectionSummary` to `runScopeResult`.
  - Adds the helpers `runScopeReturnToQueue` and `runScopeFindingNames`.
  - Adds the four D-04 tests.
- `internal/lifecycleadvance/explicit_continuation_test.go`: the last explicit claim of REQ-802, made while REQ-801 is unfinished, now requires a non-empty continuation (D-03).
- `internal/lifecycleadvance/queue_commands_test.go`: `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation` replays the last-claim continuation and expects `wait`. It then finishes REQ-833 and expects `done` with an empty continuation. The claim and provenance assertions are unchanged (D-03).
- `skills/do-work/actions/work-selection-reference.md`: *Run scope* now covers four points.
  1. Both `--fan-out` and targeted runs keep their continuation past the pass that claims the last member.
  2. The returned member's repair is claimed before an ordinary member.
  3. In a `UR-` run a folded repair that another UR owns joins, and nothing else of that UR joins.
  4. A parent named by a `REQ-` token keeps the repair boundary.
- `skills/do-work/actions/work-reference.md`: the repair-closure sentence now points to *Run scope* for admission. The closure sentence itself is unchanged (Constraints).

## Scope changes

none. Only the eight Scope files changed. Step 10 in `work-finalization-reference.md` stays true as written, so it was not edited.

## Red-green evidence

RED came from the run on commit `2ae8f44e` before any code change. Every failure is at the intended assertion and none is at setup.

| Test | RED (old code) | GREEN |
|---|---|---|
| `TestTargetedSerialContinuationReachesDone` (REQ tokens, UR token) | Both rows: the pass that claims REQ-602 returned an empty continuation. | PASS |
| `TestTargetedURReplayAdmitsFoldedGateRepair` (ready, blocked) | Both rows: `frozen_members` was `[REQ-621]`, with only `DEPENDENCIES-UNMET`. The repair never joined. | PASS, plus the D-07 guard row |
| `TestReplayClaimsGateRepairBeforeOrdinaryMember` | `selected` was already `[REQ-638, REQ-632]`, but the pass claimed REQ-632. | PASS |
| `TestDeferredParentsDoNotCountInSelectionEstimates` | Known row: total 30. Unknown row: unknown 1. | PASS, plus the D-08 row |
| `TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue` (updated) | Both subtests: empty continuation after the REQ-802 claim. | PASS |
| `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation` (updated) | Empty continuation after the REQ-833 claim. | PASS |

The guard rows added in GREEN behave differently on the base code:

- **D-08 `retained sibling`:** fails on base-equivalent code. With the recount removed, the total is 40 instead of 10.
- **D-07 `parent named by its own REQ token`:** passes on the base code by design. It guards a rule the base code already met.

**Mutations.** Each mutation broke one rule. The focused set (the six tests above plus `TestFixedScopeReclaimsReturnedMemberAndItsGateRepair` and `TestReturnedExplicitMemberWaitsForItsDependency`) then ran, and the file was restored afterwards.

| Mutation | Failed tests |
|---|---|
| M1 F4: drop the target-token condition | `TestTargetedSerialContinuationReachesDone` (both rows), `TestExplicitQueueContinuation…` (both), `TestAdvanceQueueClaimsURChainAndFork…` |
| M2 F5: selector ignores `FoldedGateRepairs` | `TestTargetedURReplayAdmitsFoldedGateRepair` ready and blocked rows |
| M3 F5: drop explicit-parent precedence | `TestTargetedURReplayAdmitsFoldedGateRepair/parent_named_by_its_own_REQ_token` |
| M4 F6: walk saved membership order | `TestReplayClaimsGateRepairBeforeOrdinaryMember` |
| M5 F9: zero the totals without recounting | `TestDeferredParentsDoNotCountInSelectionEstimates/retained_sibling`. This mutation survived until D-08 added that row. |
| M6 F9: recount without zeroing | `TestDeferredParentsDoNotCountInSelectionEstimates`, all three rows |
| M7: drop the `gate_deferred` filter in `gateRepairsByDeferredParent` | **None.** See D-09. |

After the mutations, `git status` showed a clean tree at `34b21c13`.

## Verification

Each command ran in the worktree. Start and end lines are in `REQ-770-progress.log`.

Two log entries are launcher errors: nothing ran, and each has a `note` line after it.

- The first four `verify` lines exit 127 because zsh did not split the command string.
- The first `vet` and `gotest` lines are a setup failure because they ran from the wrong directory.

| Command | Result |
|---|---|
| `go vet ./internal/lifecycleadvance/... ./internal/nextselection/...` | exit 0 |
| `go test -count=1 ./internal/lifecycleadvance/... ./internal/nextselection/...` | ok, 42.5 s and 3.1 s (43 s wall). The earlier run before the guard rows was 37 s. |
| `gofmt -l` on both packages | no output |
| `_dev/tests/run-go-tests-with-budget.sh skills/do-work/tools/do-work-cli -count=1 ./internal/lifecycleadvance/ ./internal/nextselection/` | exit 0, 105 tests. Slowest file `run_scope_capacity_test.go` at 15.32 s, limit 30 s. No budget failure, so no retry. |
| `bash _dev/tests/shipped-package-reference-contract.sh` | PASS, 1 s |
| `python3 _dev/tests/instruction-reading-volume.py` | exit 0, 2 s |
| `bash _dev/tests/contract-regressions.sh` | "Contract regression checks passed.", 23 s |
| `bash …/REQ-770-probe.sh` | `REQ-770 probe PASS (4 named tests)`. 6 s before the guard rows, 8 s after. |
| `git diff --check` | clean |

A scratch test was run and deleted, so it is not in any commit. It covered the Builder Guidance case: a targeted run with no `--fan-out` whose only member is deferred behind a repair that another UR owns.

- **`UR-650`:** the replay claims the repair, with `frozen_members` `[REQ-651, REQ-658]`.
- **`REQ-651`:** the replay claims nothing and reports `DEPENDENCIES-UNMET` for the parent. It ends `done` with the continuation kept.

I did not run `_dev/tests/maintainer-verify.sh`, because it belongs to the integrator.

## P-A-U

- **PLAN:** follow D-01 to D-05.
  - F4 is one more condition on `serialLastClaim`.
  - F5 uses a parent-keyed internal selector option, so the UR expansion evaluates and sorts the repair. No REQ token is added, because a token would bypass the repair's own `depends_on`.
  - F6 refills the ready positions of the saved walk in selector rank order.
  - F9 recounts the totals in `holdDeferredParents`.
  - The prose goes in *Run scope*, with a pointer from the closure paragraph.
- **APPLY:** as planned. No new flag, finding code, stop value, or continuation token. The capacity check, the hold loop, refusal handling, and the zero-bound walk are unchanged.
- **UNIFY:** I read the whole `0bbe5683..HEAD` diff: 8 files, +388 and −17.
  - **Go code:** the comments match the code. There is no debug output, no file outside Scope, and nothing in `internal/cleanup/`, `VERSION`, `CHANGELOG`, or `do-work/`.
  - **Prose:** I searched the shipped `.md` and `.go` files for sentences the change makes false ("last member", "has no continuation", "cross-UR", and similar). The only related line is `fan-out-reference.md:124`. It speaks of `--fan-out` runs and stays true. Step 10 also stays true.

## Decisions

- **D-06:** F5 passes the selector only repairs that are linked through `depends_on` to members marked `gate_deferred: true`, as the brief says. The existing `gateRepairsForMembers`, which decides admission and does not check `gate_deferred`, is unchanged. Changing it would narrow existing behaviour that no finding asked about.
- **D-07:** I added a guard row in GREEN for a mixed `UR-620 REQ-621` target. It covers the explicit-precedence rule in D-01, which no RED row reached (mutation M3). The row passes on the base code by design.
- **D-08:** I added a `retained sibling` row to the F9 test. The brief's rows all end with an empty `selected` list, so "set to zero" passed as well as "recount" (mutation M5). The new row expects 10 minutes, where the base code reports 40.
- **D-09:** no test pins the `gate_deferred` filter in `gateRepairsByDeferredParent` (mutation M7 survives). Without the filter, a member of a `UR-` run that depends on a repair owned by another UR, with no gate deferral, would pull that repair in. No acceptance criterion states this, so I did not add a test. The reviewer may want one.

## Discovered Tasks

none

## Integration seams

There is no overlap with REQ-769 (cleanup keeps worktrees with hidden edits or unavailable locked paths): this branch changes nothing in `internal/cleanup/` and no shared fixture. `SelectionOptions` gained a field, and only `lifecycleadvance` sets it. The `next` command and `ParseOptions` never set it, so `next` output is unchanged.

## Proposed CHANGELOG entry

**Queue-mode advance: targeted runs end on done, folded cross-UR gate repairs join, repairs are claimed first, and estimate totals follow the selected list**

What changes for an installed copy:

- A run started with `REQ-` or `UR-` tokens and no `--fan-out` keeps its continuation on the pass that claims its last member, and a later replay can say `done`.
- On a replay of a `UR-` run, a gate repair that another UR owns joins when a returned member depends on it. Nothing else from that UR joins.
- An admitted repair takes a free slot before an ordinary member.
- `total_estimated_minutes` and `unknown_estimate_count` no longer count a gate-deferred parent that the replay held back.

## Proposed lesson

- Mutation-check each rule against the RED rows, not only the code. An all-empty fixture made "zero the totals" pass as well as "recount them", and only a row that keeps one selected record showed the difference.

## Lessons read

- The `## Lessons Learned` sections of REQ-767 (member IDs and replay) and REQ-768 (refused passes and blockers). I applied REQ-768's grep for sibling statements in prose and its mutation checks before review.
- The REQ's dropped-lesson reasons. `lessons-do-work-cli.md` and `lessons-action-files.md` were over budget and were not read.
- The REQ Exploration summary of both archives.
- The crew files and primes were not reread in full this session. I followed the brief, `CLAUDE.md`, and `communication-style.md`, which are loaded in context.
