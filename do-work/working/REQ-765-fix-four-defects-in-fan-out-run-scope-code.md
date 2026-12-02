---
id: REQ-765
title: 'Fix: four defects in the 0.334.0 fan-out run scope code'
status: claimed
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

## Implementation Summary

**What was done:** Queue-mode `advance` now decides the end of a run from the run's own members. A pass that claims nothing while a member is still claimed reports `members-in-flight` with a `QUEUE-MEMBERS-IN-FLIGHT` finding, and `scope-complete` is reported only when no member is left to claim and none is still claimed. The continuation is empty exactly when the run has ended, so an unrelated claim no longer keeps a finished run replayable. A member that returned to the queue is reopened by the dependency rule selection uses, so a failed repair keeps its parent out. A member whose queue file is damaged stays in the run and is reported. The three instruction files that read the stop reason say that the new reason means wait.

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified)
- `skills/do-work/actions/work-finalization-reference.md` (modified)
- `skills/do-work/actions/fan-out-reference.md` (modified)

**Merge range:** `45482108..93ad56fd` (builder commits `9d15b1b7` RED tests, `b9d67f88` fixes and prose)

*Written by the orchestrator from the builder hand-back (`do-work/runs/work-2026-12-02-123244/REQ-765-handback.md`)*
