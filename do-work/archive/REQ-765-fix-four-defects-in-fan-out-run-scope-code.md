---
id: REQ-765
title: 'Fix: four defects in the 0.334.0 fan-out run scope code'
status: completed
created_at: 2026-12-02T12:29:01Z
user_request: UR-196
related: [REQ-766]
batch: fan-out-run-scope-repair
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go, skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go, skills/do-work/actions/work-selection-reference.md, skills/do-work/actions/work-finalization-reference.md, skills/do-work/actions/fan-out-reference.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-02T12:33:23Z
  basis:
    - Route B
    - 9-file write set
    - 2 subsystems involved
    - 6 acceptance criteria
claimed_at: 2026-12-02T12:32:45Z
route: B
dispatch_at: 2026-12-02T12:38:33Z
builder_handback_at: 2026-12-02T12:44:16Z
integration_at: 2026-12-02T12:45:10Z
review_at: 2026-12-02T13:15:05Z
commit: 80b3b13cdccbd562c265738397df5f39e0ba9ac0
heavy_verified_at: 2026-12-02T13:15:33Z
heavy_verified_revision: 80b3b13cdccbd562c265738397df5f39e0ba9ac0
kb_status: pending
completed_at: 2026-12-02T13:16:19Z
release_at: 2026-12-02T13:16:19Z
---

# Fix: four defects in the 0.334.0 fan-out run scope code

## What

Fix the four defects (F1 to F4) that the code review of release 0.334.0 found in queue-mode `advance`, with one regression test for each. All four are in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go`.

## Review Evidence

Source: the session code review of commits `5816077a` and `539af142` on 2026-12-02. Each finding was confirmed by a throwaway test before capture. Surface-cost: N/A, these are direct bug fixes. Line numbers are as of `539af142`.

- **F1 (important).** `queue_commands.go:233` reports `stop_reason: scope-complete` when every frozen member is claimed, not when every member is finished. Observed: `advance --fan-out 2` claims two requests; a replay of the continuation before either finishes returns `scope-complete` with both ids in `capacity.owned_unfinished`. `skills/do-work/actions/work-finalization-reference.md` Step 10 tells the agent to write the session checkpoint and clean up on `scope-complete`, and the coordinator's periodic check replays the continuation while builds run, so a run can be ended mid-build.
- **F2 (important).** `dependencyStillOpen` at `queue_commands.go:405` only checks that a dependency has left `do-work/queue/` and `do-work/working/`. Observed: `advance REQ-711 REQ-712 --fan-out 1`; REQ-711 returns to the queue behind a gate repair; the repair is archived with status `failed`; the replay claims REQ-711 again. `skills/do-work/actions/work-reference.md` says a parent stays pending behind a failed repair. An explicitly named REQ bypasses `depends_on` at selection, so nothing else stops it.
- **F3 (medium).** At `queue_commands.go:375`, an unconsumed member that `queuePathForID` cannot find is marked consumed. Observed: a frozen member's queue file loses its `id` line mid-run; the replay reports `scope-complete` and no finding. Before 0.334.0 the member stayed in the run and `INVALID-REQUEST` was reported.
- **F4 (minor).** A run whose members are all finished reports `scope-complete` but still returns a non-empty `continuation_argv` when the checkout holds any other unfinished claim. Observed: a leftover claim REQ-739 plus a finished `UR-730 --fan-out 3` run.

## Detailed Requirements

- F1: a pass that claims nothing while a member of this run is still claimed reports a stop reason of its own, distinct from `scope-complete`. `scope-complete` is reported only when no member of the run is unfinished. Update every instruction file that reads `stop_reason` so the new reason means "wait for the builds", never "exit".
- F2: a member that returned to the queue is reopened only when its dependencies are satisfied in the sense selection already uses. A failed or cancelled dependency keeps it out.
- F3: a member whose queue file still exists but no longer parses stays in the run, and its exclusion is reported as it was before 0.334.0.
- F4: `stop_reason` and `continuation_argv` agree. A finished scope returns an empty continuation.
- One regression test per finding in `run_scope_capacity_test.go`, each failing before its fix.
- Keep the 12 existing tests in that file passing, and the rest of the CLI suite.

## Constraints

- Do not build this REQ with `do-work run --coordinate --fan-out`: F1 is a defect in that mode. Use the serial run.
- Keep the behaviour 0.334.0 shipped and tested: the ceiling, fixed scope, `--continuous`, the refusal over unfinished claims, and the unchanged serial loop.
- Follow the repository's release rules: this changes shipped files, so it carries a version and a changelog entry.

## Dependencies

None. REQ-766 depends on this REQ.

## Builder Guidance

The findings are certain; the shape of each fix is the builder's choice. For F1 the example name `members-in-flight` was suggested in review and is not binding. Prefer deleting code over adding it where a finding comes from logic that 0.334.0 added (the reopen and gate-repair admission paths), if a smaller rule meets the requirement.

## Red-Green Proof

**RED prompt/case:** Four cases, one per finding, as described under Review Evidence: replay with all members claimed and none finished (F1); explicit parent with a failed repair (F2); member file without its `id` line (F3); finished targeted run beside a leftover claim (F4).
**Why RED now:** At `539af142` the four cases return `scope-complete` mid-build, a second claim of REQ-711, a silent `scope-complete`, and a non-empty continuation.
**GREEN when:** Four new named tests in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` pass, each asserting the corrected result for its case, and `go test ./...` in `skills/do-work/tools/do-work-cli` passes.
**Validation:** Inferred during capture, from the probes run in the review.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 25701 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes `do-work-cli` queue code; its newest bullet, family `per-call-counter-for-a-standing-limit`, records the 0.334.0 change this REQ repairs.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** One member-based value for F1 and F4, the dependency graph for F2, the id index for F3; tests first.
- [x] **[APPLY]:** Six files changed, all inside the declared scope.
- [x] **[UNIFY]:** Checked the six files with git diff --stat on the merge range; gofmt -l empty, go vet clean, git diff --check clean, no debug output and no leftover probe file.

## Full Context

See `do-work/user-requests/UR-196/input.md` for complete verbatim input.

*Source: do-work capture-request: fix F1 to F4 from the 0.334.0 code review of queue_commands.go as one REQ, and add exit-summary rows for outside_scope and capacity pause plus a coordinator periodic-check test as a second REQ*

## Triage

**Route: B** - Medium

**Reasoning:** The four findings sit in one Go file with a clear test file beside it, so the place of the change is known. The fix for F1 adds a stop reason that four instruction files read, and F2 must reuse the dependency rule that selection already applies, so the builder needs the existing patterns before coding. No architecture decision is open.

**Planning:** Not required

## Plan

**Planning not required** - Route B: exploration-guided implementation.

*Skipped by work action*

## Exploration

**Where the four findings live.** All four are in `handleQueueAdvance` and `reopenReturnedMembers` of `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go`.

- F1 and F4 share one cause. The stop-reason switch (lines 230-250) and the rule that empties the continuation (line 269) both ask "does this checkout hold any unfinished claim", through `ownedUnfinished`. Neither asks "is a member of this run still claimed". So a pass with every member claimed reports `scope-complete`, and a leftover claim outside the run keeps a finished run's continuation alive. One member-based value answers both: the frozen members whose id is in `ownedUnfinished`.
- F2. `dependencyStillOpen` (line 405) is a private dependency rule. The rule selection uses is `dependencygraph.BuildGraph(snapshot).NodesByID[id].DependenciesSatisfied`, which reads `schemanormalization.DependencySourceReady` and so treats a `failed` or `cancelled` dependency as unmet. Using the graph deletes the private rule.
- F3. Line 375 looks the member up with `queuePathForID`, which matches the frontmatter id only. A queue file that lost its `id` line still carries its `FilenameID`, and selection reports it under that id as `INVALID-REQUEST` (`nextselection.evaluateCandidate`). The consume rule must look at the filename id as well, then the existing skip-and-report path in the claim loop reports the exclusion.

**Who reads `stop_reason`.** Three instruction files: `skills/do-work/actions/work-selection-reference.md` (Step 1, the paragraph that defines each reason), `skills/do-work/actions/work-finalization-reference.md` (Step 10, the exit rule) and `skills/do-work/actions/fan-out-reference.md` (the stall loop tick replays the continuation). `skills/do-work/actions/work-reference.md` Composed Exit Summary belongs to REQ-766. The constants and the text renderer are in `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go`. No shell or Python test reads a stop reason.

**Patterns to follow.** `QUEUE-CAPACITY-PAUSED` is the model for a waiting state: a stop reason plus one info finding that lists the ids and says what to do. The test file `run_scope_capacity_test.go` has the helpers `runScopeJSON`, `runScopeContinuation`, `runScopeFinish` and `runScopeHasFinding`; `TestReturnedExplicitMemberWaitsForItsDependency` is the model for F2 and `TestRunWithOnlyBlockedMembersLeftReportsNoClaimableMember` for the exit case.

**Concerns.** The serial loop returns an empty continuation when it claims its last member, and Step 10 relies on that, so the continuation rule keeps that one case. Claims held for heavy lanes stay out of the count: they are merged, and the heavy drain at exit owns them. `_dev/tests/instruction-reading-volume.py` checks only lines from before the action split, so rewording the 0.334.0 lines needs no change there.

*Generated by the orchestrator from a direct read of the code (no Explore agent: the same session wrote and reviewed this code in 0.334.0)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modify)
- `skills/do-work/actions/work-selection-reference.md` (modify)
- `skills/do-work/actions/work-finalization-reference.md` (modify)
- `skills/do-work/actions/fan-out-reference.md` (modify)

**Files I will NOT touch:** the Composed Exit Summary in the work reference (REQ-766 owns it), the selection and dependency packages (their rules are reused, not changed), and anything under do-work/. The release metadata (VERSION, both changelogs, version.md) and the lesson satellite with its index row belong to finalization.

**Acceptance criteria (restated from REQ):**
- [ ] F1: a pass that claims nothing while a member of this run is still claimed reports its own stop reason, and `scope-complete` appears only when no member is unfinished. Every instruction file that reads the stop reason says the new reason means wait for the builds.
- [ ] F2: a returned member is reopened only when its dependencies are satisfied by the rule selection uses, so a failed or cancelled dependency keeps it out.
- [ ] F3: a member whose queue file exists but no longer parses stays in the run and its exclusion is reported.
- [ ] F4: the stop reason and the continuation agree, and a finished scope returns an empty continuation.
- [ ] One regression test per finding in the run-scope test file, each failing before its fix.
- [ ] The 12 existing tests in that file and the rest of the CLI suite pass.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at 6bfdb3a7; only this REQ's working file, `baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-02-123244/REQ-765-focused-test.sh`, the 12 run-scope tests plus the result-model package); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 in 149s at 6bfdb3a7, first run, from a detached checkout
**Dependencies:** ✓ None added

*Checked by work action*

## Decisions

- D-01 DECIDE & STATE: the new stop reason is `members-in-flight`, with an info finding `QUEUE-MEMBERS-IN-FLIGHT` that lists the claims to wait for. It follows the `QUEUE-CAPACITY-PAUSED` pattern, so an agent gets the ids and a plain sentence. The finding itself does not change the pass outcome; a waiting member's own warning still can (review R2).
- D-02 DECIDE & STATE: "in flight" means a frozen member that is among this checkout's unfinished claims. A claim held for heavy lanes and a claim of another writer do not count, the same rule as the ceiling. A held claim is merged, and the heavy drain at exit owns it.
- D-03 DECIDE & STATE: `members-in-flight` is checked before `no-claimable-member`. A pass with a waiting member and a build in flight used to report `no-claimable-member`, and Step 10 needed a second condition on `capacity.owned_unfinished` to avoid exiting. Now the three exit reasons (`scope-complete`, `nothing-selected`, `no-claimable-member`) are unconditional.
- D-04 DECIDE & STATE: the serial loop keeps its contract. The pass that claims its last member returns an empty continuation, as before. A stale serial replay with the last member still claimed now reports `members-in-flight` with a continuation, and `scope-complete` after it finishes.
- D-05 DECIDE & STATE: with F2, a returned member whose dependency failed stays consumed. The run ends as `scope-complete` and the parent stays pending in the queue, which is what the work reference says about a failed repair. The next run reports it as `DEPENDENCIES-UNMET`.
- D-06 DECIDE & STATE: the REQ says a member file without its `id` line was reported as `INVALID-REQUEST` before 0.334.0. A probe at `5816077a^` shows two codes: `REQUEST-SNAPSHOT-STALE` (refused at the claim) for a file that lost only its id line, and `INVALID-REQUEST` for a file with no frontmatter. The test pins both codes as they were. The requirement "stays in the run and is reported as before" holds for both.
- D-08 (DECIDE & STATE, orchestrator, review F2; replaces D-05): a returned member is always reopened. On a replay, `holdDeferredParents` moves a gate-deferred request with an unmet dependency from selected to excluded, so it waits and is reported as `DEPENDENCIES-UNMET` whatever the targeting. The rule is keyed on `gate_deferred: true` because that is the one dependency the system adds after an explicit choice. A fresh `advance REQ-NNN` and a takeover-reset member keep the explicit bypass: the user named them.
- D-09 (DECIDE & STATE, orchestrator, review F3): the in-flight set also holds any unfinished claim of this checkout that an unclaimed member depends on directly. This keeps D-03: the three exit reasons need no second condition. The stop reason keeps the name `members-in-flight`; the finding text says both groups.
- D-10 (DECIDE & STATE, orchestrator, review F4): a member whose queue record cannot be resolved (`REQUEST-SNAPSHOT-STALE`) is reported and skipped, like a member selection excluded. Any other failed claim still stops the pass, because it may be a failed commit.
- D-11 (DECIDE & STATE, orchestrator, review F5): the stale sentence in the Composed Exit Summary of the work reference is outside this REQ's scope. It went to REQ-766 (exit-summary rows) as a queued addendum, commit `9e152e7c`, because REQ-766 edits that section next.
- D-12 (DECIDE & STATE, orchestrator, review F2 parts c and d): not changed. A run started with REQ tokens still does not admit a gate repair (so before 0.334.0 too); it now reports the parent as waiting, and the selection reference says so. Members whose checkpoint entry names another writer are not this checkout's work (D-02).
- D-13 (DECIDE & STATE, orchestrator, re-check R1 to R3): the three new findings stay open and are reported. Each is stamped negligible, and a third round of code changes would need a third review and gate for no user-visible gain. They are listed in the hand-back for capture.
- D-07 DECIDE & STATE: a claim that recovery set aside still looks in flight to `advance`, which does not run the recovery pass. The exception lives in the selection reference as judgment: exit when recovery set aside every claim the finding names.

## Discovered Tasks

- A queue file that lost only its `id` line is selected by its filename id and then refused at the claim as `REQUEST-SNAPSHOT-STALE` with error severity. `INVALID-REQUEST` with its `do-work doctor` hint would say more. This was so before 0.334.0. impact-negligible → report only
- A run started with `REQ-` tokens does not admit the repair REQ that a member's gate deferral minted, because the repair is not a selection candidate of such a run. The run ends with parent and repair queued, now with the parent reported as waiting. Admitting the repair needs a provenance rule for it. impact-user-visible → report only
- A member that waits on a sibling still being built adds a `DEPENDENCIES-UNMET` warning, so the waiting pass exits 1 with outcome `findings`, also under a periodic check. The state is normal, the exit status is noisy. For a member that waits on a sibling this was so before 0.334.0. For a gate-deferred parent it is new with this REQ (review R2): the parent is now reported on every pass, where 0.334.0 kept it silent. impact-negligible → report only

## Implementation Summary

**What was done:** Queue-mode `advance` now decides the end of a run from the run's own members. A pass that claims nothing while a member is still claimed reports `members-in-flight` with a `QUEUE-MEMBERS-IN-FLIGHT` finding, and `scope-complete` is reported only when no member is left to claim and none is still claimed. The continuation is empty exactly when the run has ended, so an unrelated claim no longer keeps a finished run replayable. A member that returned to the queue is reopened, and on a replay a gate-deferred parent with an unmet dependency is held and reported as `DEPENDENCIES-UNMET` under every targeting mode, so a failed repair ends the run as `no-claimable-member` with the parent named. The run also waits for a claim of this checkout that an unclaimed member depends on. A member whose queue file is damaged stays in the run, is reported, and no longer strands the members behind it. The three instruction files that read the stop reason say that the new reason means wait, and they point at one place for the set-aside exception.

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified)
- `skills/do-work/actions/work-finalization-reference.md` (modified)
- `skills/do-work/actions/fan-out-reference.md` (modified)

**Merge range:** `45482108..80b3b13c`, two merges of one branch (builder commits `9d15b1b7` RED tests, `b9d67f88` fixes and prose, `d9098912` review fixes; first merge `93ad56fd`)

*Written by the orchestrator from the builder hand-back (`do-work/runs/work-2026-12-02-123244/REQ-765-handback.md`)*

## Qualification

**Range:** `45482108..80b3b13c` (two merges of the REQ branch: RED `9d15b1b7`, GREEN `b9d67f88`, review fixes `d9098912`; first merge `93ad56fd`)
**Mechanical gates:** qualify ✓ satisfied and scope-drift ✓ satisfied on the first merge and again on the cumulative range (6 declared paths, 6 touched).

**Requirement trace (orchestrator, read against the diff):**
- Defect F1: `handleQueueAdvance` in `queue_commands.go` computes one set, `claimsRunWaitsFor`, the unfinished claims of this checkout that are frozen members or that an unclaimed member depends on. A pass that claims nothing while the set is not empty reports `members-in-flight` plus the info finding `QUEUE-MEMBERS-IN-FLIGHT`; `scope-complete` is the last case of the switch, reached only with no unclaimed member and an empty set. The selection reference, Step 10 of the finalization reference, and the ceiling paragraph and stall loop of the fan-out reference say the reason means wait.
- Defect F2: the private `dependencyStillOpen` rule is deleted. A returned member is reopened, and `holdDeferredParents` moves a gate-deferred request with an unmet dependency out of the selected list on a replay, using the dependency graph that selection uses. A parent behind a failed repair is not claimed and the run ends as `no-claimable-member` with `DEPENDENCIES-UNMET` (the first merge ended it as a silent `scope-complete`; the review found that and the second merge fixed it).
- Defect F3: `hasQueueRecord` reads every record the snapshot indexes for the id, which includes a file indexed by its filename id. A damaged member stays unclaimed in the ledger and is reported, and the claim loop skips it instead of stopping.
- Defect F4: the continuation is emptied when no member is unclaimed and the in-flight set is empty, or on the serial loop's last claim. A claim outside the run no longer keeps it.
- Kept behaviour: the 12 tests of 0.334.0 pass unchanged (ceiling, fixed scope, `--continuous`, the refusal, the serial default).

**Live flow:** the tests drive the built CLI binary through `advance` and its continuation, the same call an agent makes. No shell or other program reads the stop reason; its readers are the three instruction files, checked by the reviewer's restatement sweep.

**Judgment on the qualification warnings:** none reported.

*Qualified by work action*

## Testing

**Tests run:** `bash do-work/runs/work-2026-12-02-123244/REQ-765-focused-test.sh` (the 18 run-scope tests in `internal/lifecycleadvance` and the `internal/resultmodel` package), run by `advance` as the focused probe; `go vet ./...` and `go test ./... -count=1` in `skills/do-work/tools/do-work-cli` on the builder branch before the first merge (33 packages, exit 0); `bash _dev/tests/maintainer-verify.sh` from a detached checkout at each merge revision.
**Result:** ✓ Focused probe green. Repository gate exit 0 at the first merge `93ad56fd` (174s) and exit 0 at the final merge `80b3b13c` (157s), each on its first run. Both Go stages reported EXECUTING, not REUSED.

**Red-green validation (traced to the Red-Green Proof):**
- F1, replay with members claimed and none finished: `TestMembersInFlightIsNotScopeComplete` ✗ at `9d15b1b7` (the waiting pass reported `no-claimable-member`, and the mid-build replay `scope-complete`) → ✓ at `b9d67f88`.
- F2, explicit parent with a failed repair: `TestReturnedExplicitMemberStaysOutBehindFailedDependency` ✗ at `9d15b1b7` (REQ-711 claimed again) → ✓ at `b9d67f88`. Its last-pass assertion (the run ends as `no-claimable-member` with `DEPENDENCIES-UNMET`, not a silent `scope-complete`) ✗ against the first-merge code → ✓ at `d9098912`.
- F3, member file damaged mid-run: `TestUnparseableMemberStaysInRunAndIsReported`, two subtests (lost id line, lost frontmatter), ✗ at `9d15b1b7` (`stop="scope-complete" findings=[]`) → ✓ at `b9d67f88`. The added check that the member behind a damaged one is still claimed ✗ against the first-merge code for the lost id line → ✓ at `d9098912`. The captured case named one code, `INVALID-REQUEST`; a probe at `5816077a^` showed two codes, so the test pins each shape with the code it had (Decision D-06).
- F4, finished targeted run beside a leftover claim: `TestFinishedScopeEndsDespiteUnrelatedClaim` ✗ at `9d15b1b7` (17-token continuation) → ✓ at `b9d67f88`.
- Review F3: `TestRunWaitsForClaimItsMemberDependsOn` ✗ against the first-merge code (`no-claimable-member`) → ✓ at `d9098912`.
- The independent reviewer repeated the red run at `9d15b1b7` and disabled each fix alone on a copy of the first merge: each time only that fix's test failed.

**New tests added:**
- `TestMembersInFlightIsNotScopeComplete`, `TestReturnedExplicitMemberStaysOutBehindFailedDependency`, `TestUnparseableMemberStaysInRunAndIsReported`, `TestFinishedScopeEndsDespiteUnrelatedClaim` (one per defect)
- `TestRunWaitsForClaimItsMemberDependsOn` and `TestReplayDuringBuildWaitsInContinuousAndSerialRuns` (review findings F3 and F7; the second is green before and after, it pins the wait in the two modes no other test replays)

**Heavy verification plan:**
- Planned once per merge commit, because the cumulative range also holds run-artifact commits: `45482108957c47202e5689150862187d27421170..93ad56fd8a7a04993096b1578af5d49e8869b86b` and `862db88762c46f3fbc9467fc3dff3b4063a11cc2..80b3b13cdccbd562c265738397df5f39e0ba9ac0`. Both plans select the same four lanes, with no uncertain coverage.
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`

*Verified by work action*

## Review

**Overall: 93%** | 2026-12-02T13:15:05Z

| Dimension | Score |
|-----------|-------|
| Requirements | 92% |
| Code Quality | 90% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

Reviewed range: `45482108..80b3b13c`. The first review covered `45482108..93ad56fd` and scored 78% with acceptance Partial. The re-check by the same independent reviewer covered `93ad56fd..80b3b13c` (one builder commit, the same six files) and scored 93% with acceptance Pass. The codes F1 to F8 and R1 to R3 below are review findings; they are not the four defects of this REQ, which the review calls defect 1 to defect 4. Full text and probe output: `do-work/runs/work-2026-12-02-123244/REQ-765-review.md`.

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1 A member that recovery set aside reports `members-in-flight` on every replay, and only one of the three instruction files carried the exit exception. FIXED in prose in the re-check: `skills/do-work/actions/work-finalization-reference.md` Step 10 and the stall loop in `skills/do-work/actions/fan-out-reference.md` now point at the exception in `skills/do-work/actions/work-selection-reference.md` Step 1. The command still cannot see a set-aside claim (Decision D-07), so the end of such a run stays an agent judgment. Not run end to end — impact-user-visible → report only
- F2 `scope-complete` was reported while a member waited in the queue behind a failed, cancelled or missing dependency, with no finding. FIXED for the cause in this diff: the last pass now reports `no-claimable-member` with `DEPENDENCIES-UNMET`, keeps the continuation, and leaves the parent queued, under explicit, UR and default targeting. An older continuation replayed during a repair build now reports `members-in-flight`. NOT CHANGED, by Decision D-12: a run started with REQ tokens does not admit the gate repair (now reported and documented), and members under another writer label end the run for this checkout — impact-user-visible → report only

**Minor findings:**
- F3 `no-claimable-member` was reported while a claim of this checkout, outside the run, could still free a member. FIXED in code: such a claim is in the in-flight set, so the pass reports `members-in-flight` and names it — impact-negligible → report only
- F4 A member that lost its `id` line stopped the claim loop and stranded the members behind it. FIXED: it is reported and skipped — impact-negligible → report only
- F5 Two unchanged sentences said a pass with no claim means "render the exit summary and stop". PARTLY FIXED: the sentence in the selection reference is corrected. The sentence in the Composed Exit Summary of the work reference is outside this REQ's scope and rides on REQ-766 (exit-summary rows) as a queued addendum, commit `9e152e7c` — impact-rule-change → report only
- F6 "The continuation is empty exactly when the run has ended" was false. FIXED in the selection reference and in the code comment — impact-negligible → report only
- F7 Three changed behaviours had no test. FIXED: the failed-repair test asserts the last pass, the damaged-member test has a member behind the damaged one, and two tests are new — impact-negligible → report only
- F8 (nit) Two texts were narrower than the code. FIXED — impact-negligible → report only
- R1 (new in the re-check) An explicitly named parent that was already gate-deferred when the run started is claimed on the first pass and held on every replay, so token order and ceiling decide whether it is claimed. `holdDeferredParents` runs only on a continuation (Decision D-08). No test covers it. STILL OPEN — impact-negligible → report only
- R2 (new) A normal wait in the gate-deferral flow now exits 1: the parent is reported on every pass, so a tick during the repair build returns outcome `findings` with `DEPENDENCIES-UNMET` beside `members-in-flight`. At 0.334.0 that tick was a success. The stop reason is correct, so an agent that reads it waits. STILL OPEN — impact-negligible → report only
- R3 (new) With a full ceiling, `no-claimable-member` can carry no finding, because the claim loop stops before it reports why a member is not claimable. The reason is then only in the top-level `excluded` list. The same shape existed at 0.334.0 for other waiting members. STILL OPEN — impact-negligible → report only

**Acceptance:** Pass — stages covered: Implementation and Integration (the final merge, focused Go tests and CLI probes through the built binary). The reviewer repeated the red run at `9d15b1b7`, disabled each fix alone (only that fix's test failed, in both rounds), and re-ran its probes on the final code. Deployment and Live acceptance: unassessed.
**Restatement sweep:** redefined `scope-complete` (also needs no member still claimed), `no-claimable-member` (no claim here can free a member; an exit without a condition), the new `members-in-flight` and `QUEUE-MEMBERS-IN-FLIGHT` (members in flight and any claim an unclaimed member depends on), the continuation lifetime, and a returned member (always reopened; a gate-deferred one is excluded as `DEPENDENCIES-UNMET` on replays). Swept `skills/`, `docs/` and `_dev/`. The three instruction files and the constants agree with the code. Open: the one sentence handed to REQ-766, and R3.
**Suggested testing:** 5 items — (1) Deployment: check that the changelog entry names `members-in-flight`; (2) Live acceptance: one real coordinated fan-out run on a small UR, reading each periodic tick's stop reason; (3) a fan-out run with one member set aside by recovery; (4) a fan-out run where a gate repair fails, reading the exit summary; (5) a restart from the saved continuation while a gate repair is claimed.
**Follow-ups created:** None (11 findings report only)

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: 45482108957c47202e5689150862187d27421170
- Target revision: 80b3b13cdccbd562c265738397df5f39e0ba9ac0
- Planned once per merge commit (`45482108957c47202e5689150862187d27421170..93ad56fd8a7a04993096b1578af5d49e8869b86b` and `862db88762c46f3fbc9467fc3dff3b4063a11cc2..80b3b13cdccbd562c265738397df5f39e0ba9ac0`); both plans select the same four lanes
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — three changed files under the do-work-cli subtree
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — six changed files under skills
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the do-work-cli subtree
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the do-work-cli subtree

## Heavy Verification Result

- Target revision: 80b3b13cdccbd562c265738397df5f39e0ba9ac0
- Execution revision: 80b3b13cdccbd562c265738397df5f39e0ba9ac0 (detached checkout)
- do-work-cli-integrations: exit 0, 80s, executed
- staged-skills: exit 0, 43s, executed
- updater: exit 0, 72s, executed
- installer: exit 0, 33s, executed

## Lessons Learned

**What worked:** Tests first, one per defect, each seen failing before its fix. One value for two readers: the stop reason and the continuation now come from the same set of claims the run waits for, so they cannot disagree again. An independent reviewer that ran its own probes through the built CLI, and a second pass by the same reviewer after the fixes, which found three more small issues and no new defect.
**What didn't:** The first fix for the failed-repair case kept the parent marked as consumed. The parent was not claimed, which the test checked, but the run then ended as a silent `scope-complete` with the parent still in the queue. Hiding a member from the ledger is never the fix for "must not be claimed"; the member has to stay and be reported. The first prose pass also made `no-claimable-member` an exit without a condition while the code could still report it with a claim in flight that frees the member; the code had to learn that case. The REQ's own evidence was partly wrong: a member file without its `id` line never gave `INVALID-REQUEST`.
**Worth knowing:** `consumed` in the frozen ledger means claimed, not finished. `advance` cannot see a claim that recovery set aside, so that one exit is an agent judgment, stated once in the selection reference Step 1. The hold for a gate-deferred parent runs only on a replay; a fresh explicit `advance REQ-NNN` still bypasses `depends_on` (review R1). A waiting pass can exit 1 because the waiting member's own warning is in the result (review R2), so callers must read `stop_reason`, not the exit status.

## Orientation

Now a `--fan-out`, targeted or `--continuous` run can be asked for more work at any moment and gets a true answer: claim this, wait for these claims (`members-in-flight`), the ceiling is full, or the run has ended. It lives in queue-mode `advance` of the do-work CLI (`internal/lifecycleadvance/queue_commands.go`) and in the three work instruction files that read its stop reason. The shape of the system did not change.

Prime staleness check: `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` names no stop reason and none of the changed functions; its paths still exist.

## Timing

Observed 2026-12-02T12:38:33Z to 2026-12-02T13:15:32Z: 36m 59s total, 36m 52s attributed across 2 events, 7s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 30m 32s | 1 |
| builder-work | 6m 20s | 1 |

Slowest stage: review / independent review, review fixes and re-check, 30m 32s, outcome success.
