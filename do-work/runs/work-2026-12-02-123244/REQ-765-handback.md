# REQ-765 hand-back: fix the four defects in the fan-out run scope code

Builder: the orchestrator session, on the worktree rung. Branch `worktree-agent-REQ-765-fix-four-defects-in-fan-out-run-scope-code`, two commits: `9d15b1b7` (RED tests) and `b9d67f88` (GREEN fixes and prose).

## File manifest

- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified, four tests added)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified)
- `skills/do-work/actions/work-finalization-reference.md` (modified)
- `skills/do-work/actions/fan-out-reference.md` (modified)

## What changed

- F1 and F4. One value, the frozen members that this checkout still holds as unfinished claims, now drives both the stop reason and the continuation. A pass that claims nothing while that value is not empty reports `members-in-flight` and an info finding `QUEUE-MEMBERS-IN-FLIGHT` that names the members. `scope-complete` is reported only when it is empty. The continuation is empty exactly when the run has ended, so a claim outside the run no longer keeps a finished run replayable.
- F2. `reopenReturnedMembers` asks the dependency graph (`DependenciesSatisfied`), the rule selection uses. The private `dependencyStillOpen` function is deleted.
- F3. An unconsumed member is counted as gone only when no record of its id is left in the queue. The snapshot indexes a file without a frontmatter id by its filename id, so a damaged file stays in the run.
- Prose. The three files that read the stop reason say that `members-in-flight` means wait, and the exit rule in Step 10 no longer needs a condition on `owned_unfinished`.

## Red-green evidence

RED at `9d15b1b7` (tests only): `go test ./internal/lifecycleadvance/ -run 'MembersInFlight|ReturnedExplicitMemberStaysOut|UnparseableMember|FinishedScopeEnds'` failed all four: `waiting member behind a build in flight` got `no-claimable-member`; `parent behind a failed repair was claimed again` (REQ-711); `stop="scope-complete" findings=[]` for the damaged member; `stop="scope-complete"` with a 17-token continuation beside the unrelated claim. After the F3 test was widened to two damaged shapes, the final tests were run again without the fix (fix patch removed, then re-applied): all four failed, both subtests included.

GREEN at `b9d67f88`: the focused pattern passes (16 tests), and `go vet ./...` plus `go test ./... -count=1` in `skills/do-work/tools/do-work-cli` pass (33 packages, exit 0).

## Decisions

- D-01 DECIDE & STATE: the new stop reason is `members-in-flight`, with an info finding `QUEUE-MEMBERS-IN-FLIGHT` that lists the members. It follows the `QUEUE-CAPACITY-PAUSED` pattern, so an agent gets the ids and a plain sentence, and the pass outcome stays `success`.
- D-02 DECIDE & STATE: "in flight" means a frozen member that is among this checkout's unfinished claims. A claim held for heavy lanes and a claim of another writer do not count, the same rule as the ceiling. A held claim is merged, and the heavy drain at exit owns it.
- D-03 DECIDE & STATE: `members-in-flight` is checked before `no-claimable-member`. A pass with a waiting member and a build in flight used to report `no-claimable-member`, and Step 10 needed a second condition on `capacity.owned_unfinished` to avoid exiting. Now the three exit reasons (`scope-complete`, `nothing-selected`, `no-claimable-member`) are unconditional.
- D-04 DECIDE & STATE: the serial loop keeps its contract. The pass that claims its last member returns an empty continuation, as before. A stale serial replay with the last member still claimed now reports `members-in-flight` with a continuation, and `scope-complete` after it finishes.
- D-05 DECIDE & STATE: with F2, a returned member whose dependency failed stays consumed. The run ends as `scope-complete` and the parent stays pending in the queue, which is what the work reference says about a failed repair. The next run reports it as `DEPENDENCIES-UNMET`.
- D-06 DECIDE & STATE: the REQ says a member file without its `id` line was reported as `INVALID-REQUEST` before 0.334.0. A probe at `5816077a^` shows two codes: `REQUEST-SNAPSHOT-STALE` (refused at the claim) for a file that lost only its id line, and `INVALID-REQUEST` for a file with no frontmatter. The test pins both codes as they were. The requirement "stays in the run and is reported as before" holds for both.
- D-07 DECIDE & STATE: a claim that recovery set aside still looks in flight to `advance`, which does not run the recovery pass. The exception lives in the selection reference as judgment: exit when recovery set aside every claim the finding names.

## Discovered Tasks

- A queue file that lost only its `id` line is selected by its filename id and then refused at the claim as `REQUEST-SNAPSHOT-STALE` with error severity. `INVALID-REQUEST` with its `do-work doctor` hint would say more. This was so before 0.334.0. impact-negligible → report only
- A member that waits on a sibling still being built adds a `DEPENDENCIES-UNMET` warning, so the waiting pass exits 1 with outcome `findings`, also under a periodic check. The state is normal, the exit status is noisy. This was so before 0.334.0. impact-negligible → report only

## Lesson evidence

`skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` was dropped for budget in the REQ. The builder read its newest bullet (family `per-call-counter-for-a-standing-limit`, the 0.334.0 change this REQ repairs) and the prime `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`. No required entry was missing.

## P-A-U

- PLAN: one member-based value for F1 and F4, the dependency graph for F2, the id index for F3; tests first.
- APPLY: six files, all inside the declared scope.
- UNIFY: `git diff --stat main..HEAD` shows the six files; `gofmt -l` is empty, `go vet ./...` is clean, `git diff --check` is clean; no debug output and no leftover probe file (a temporary `zz_probe_test.go` was removed before the commit).

## Addendum (review fixes, commit on the same branch)

The independent review (`REQ-765-review.md`) returned eight findings, called "review F1" to "review F8" here so they do not mix with the REQ's four defects. Six were fixed before the gate result was used:

- Review F2 (a member behind a failed repair ended the run as a silent `scope-complete`): a returned member is now always reopened. On a replay, a gate-deferred parent with an unmet dependency is moved from selected to excluded (`holdDeferredParents`), so it is reported as `DEPENDENCIES-UNMET` under every targeting mode. The run then ends as `no-claimable-member` with the parent named and a continuation.
- Review F3 (`no-claimable-member` while a claim outside the run could still free a member): the in-flight set also holds any unfinished claim of this checkout that an unclaimed member depends on (`claimsRunWaitsFor`).
- Review F4 (a member that lost its `id` line stranded the members behind it): a member whose queue record cannot be resolved is reported and skipped.
- Review F1, F5, F6, F8 (prose): Step 10 and the stall loop point at the set-aside exception instead of contradicting it; the sentence before the stop-reason paragraph reads `stop_reason` before it renders the exit summary; "empty exactly when the run has ended" is replaced by the exact rule; the finding text and the ceiling paragraph match the code.
- Review F7 (tests): the failed-repair test asserts the last pass; the damaged-member test has a member behind the damaged one; two new tests cover a claim outside the run that a member depends on, and the replay during a build in a continuous and in a serial run.

Not changed: review F2 parts (c) and (d) and the second sentence of review F5 (see Discovered Tasks and the REQ's Decisions).

Evidence: with the first-merge `queue_commands.go` restored, `TestReturnedExplicitMemberStaysOutBehindFailedDependency`, `TestUnparseableMemberStaysInRunAndIsReported/lost_id_line` and `TestRunWaitsForClaimItsMemberDependsOn` fail; with the fixes all 18 run-scope tests pass, `go vet ./...` is clean, and the packages `lifecycleadvance`, `resultmodel`, `nextselection` and `dependencygraph` pass in full.
