---
id: REQ-767
title: '[impact-rule-change] Simplify the fan-out run code: member ids only, two stop values, fewer tests'
status: completed
created_at: 2026-12-02T14:03:28Z
user_request: UR-197
related: [REQ-765, REQ-766]
domain: backend
suggested_spec: refactor
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go, skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go, skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go, skills/do-work/actions/work-selection-reference.md, skills/do-work/actions/work-finalization-reference.md, skills/do-work/actions/fan-out-reference.md, skills/do-work/actions/work-reference.md]
impact: impact-rule-change
effort_estimate: effort-substantive
tdd: true
maintenance: false
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-02T14:15:53Z
  basis:
    - Route B
    - 9-file write set
    - 2 subsystems involved
    - 6 acceptance criteria
claimed_at: 2026-12-02T14:11:46Z
route: B
dispatch_at: 2026-12-02T14:16:10Z
builder_handback_at: 2026-12-02T14:29:55Z
integration_at: 2026-12-02T14:30:30Z
review_at: 2026-12-02T15:30:02Z
commit: 68631cf7b46ef5855a3551656719fb4604b43bb8
heavy_verified_at: 2026-12-02T15:34:34Z
heavy_verified_revision: 68631cf7b46ef5855a3551656719fb4604b43bb8
kb_status: pending
completed_at: 2026-12-02T15:35:11Z
release_at: 2026-12-02T15:35:11Z
---

# Simplify the Fan-Out Run Code

## What

Make the fan-out run code in queue-mode `advance` simpler without changing what a run does for a user. The continuation carries member ids only and state is read from the folders. `stop_reason` has two values, `wait` and `done`, instead of six. The two tests that pin no failure are deleted, exit-summary row 11 becomes a pointer to the handoff action, and the `unfinished-claims` refusal is kept or removed by a decision made in this REQ.

## Why

The retrospective of 2026-12-02 looked at releases 0.334.0 to 0.334.2. Each release repaired edge cases of the release before it: 0.334.0 had four defects, 0.334.1 left three open findings, and 0.334.2 needed three review rounds for twelve lines of text. The cause was not the ceiling. It was the named states and the copied state built around it. The user's words: "being too pedantic builds a brittle system".

## Retrospective Evidence

The codes are the ones the retrospective used.

- **O1, six stop reasons.** The original brief asked for one distinction: a capacity pause versus an empty queue. An agent has two actions, wait or exit. Three of the six reasons mean "wait" (`capacity-paused`, `members-in-flight`, `unfinished-claims`) and three mean "exit" (`scope-complete`, `nothing-selected`, `no-claimable-member`). The names are kept by hand in four instruction files.
- **O2, the member ledger.** The continuation carries four values per member: id, path, provenance and a `consumed` flag. The flag means "claimed", not "finished". All four defects fixed in 0.334.1 were this flag disagreeing with the folders, and seven helper functions now reconcile it with them.
- **O3, the `unfinished-claims` refusal.** It costs one stop reason, one finding code and text in two instruction files. See Open Questions.
- **O4, exit-summary row 11.** It renders only when a session stops while a run still waits, and the handoff action already writes the resume line for that case. Most of the three review rounds of REQ-766 went into this row and the headline rules beside it.
- **O6, two tests.** The reviewer of REQ-766 showed that an older test fails every time `TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild` fails. `TestReplayDuringBuildWaitsInContinuousAndSerialRuns` was green before and after the change it came with.

## Prior Implementation

This REQ replaces parts of two archived requests. The user asked for that after reading the retrospective, so it is not a conflict to resolve.

- **REQ-765 (the four defects in the 0.334.0 fan-out run scope code), release 0.334.1, merge `80b3b13c`.** It added the stop reason `members-in-flight`, the helpers `claimsRunWaitsFor`, `holdDeferredParents` and `hasQueueRecord`, and six tests. Files: `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go`, `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go`, `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go`, and the stop-reason text in `skills/do-work/actions/work-selection-reference.md`, `skills/do-work/actions/work-finalization-reference.md` and `skills/do-work/actions/fan-out-reference.md`.
- **REQ-766 (exit-summary rows and the periodic-check test), release 0.334.2, merge `81200b68`.** It added rows 10 and 11 and the headline rules to the Composed Exit Summary in `skills/do-work/actions/work-reference.md`, and the test `TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild`. Its headline rule already reads the folders ("none of its members is left in `do-work/queue/` or `do-work/working/`") and not a stop reason.
- Release 0.334.0 (commits `5816077a` and `539af142`) added the ceiling, the fixed scope, `--continuous`, the refusal and `outside_scope`.
- Both archived files are in `do-work/archive/UR-196/`. The reviews, with their probes, are `do-work/runs/work-2026-12-02-123244/REQ-765-review.md` and `REQ-766-review.md`.

## Detailed Requirements

- **Member ids only.** The continuation that `advance` returns names the run's members by id. It does not carry state that the folders already hold. Each pass reads the state of a member from where its file is: in `do-work/queue/` it is a candidate, in `do-work/working/` it is in flight, anywhere else it is finished.
- **Two stop values.** `queue_advance.stop_reason` is `wait` or `done`. `wait` means the run has not ended and nothing can be claimed now. `done` means the run has ended. The details that the six names carried stay in the findings and fields that already carry them.
- **Instruction files follow.** Every shipped instruction file that reads a stop reason uses the two values.
- **Delete two tests.** `TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild` and `TestReplayDuringBuildWaitsInContinuousAndSerialRuns` in `run_scope_capacity_test.go`.
- **Row 11 becomes a pointer.** Row 11 of the Composed Exit Summary (the unfinished-claims section) is replaced with a pointer to the handoff action, `skills/do-work/actions/restart-with-parallel-handoff.md`. The sentences in that section that refer to row 11 are corrected with it.
- **Decide the refusal.** Decide whether the `unfinished-claims` refusal is still needed, and record the decision with its reason. See Open Questions.

## Constraints

- Behaviour a user relies on stays, with a test for each item that has one today:
  - `--fan-out N` is a ceiling on the unfinished claims this checkout holds, and claims left by an earlier session count.
  - A `--fan-out` or targeted run has a fixed scope. A request captured later stays queued and is reported in `outside_scope`.
  - `--continuous` admits later work.
  - Claims of another writer are not counted and not touched.
  - A pass during running builds never reports the end of the run, and a capacity pause is never reported as an empty queue.
  - A member behind a failed repair is reported and not claimed again. A damaged member file is reported and does not strand the members behind it.
  - A finished run returns an empty continuation.
  - The serial loop is unchanged.
- A continuation saved by 0.334.0 to 0.334.2, in a run manifest or a handoff, still replays.
- The change removes more code and text than it adds. The retrospective estimated 100 to 150 lines of Go; that number is an estimate, not a target.
- This changes shipped files, so it carries a version and a changelog entry.

## Dependencies

None.

## Builder Guidance

The four changes in Detailed Requirements are decided by the user. The shape of each is the builder's choice.

- `wait` and `done` are the user's words for the two values.
- Provenance is one of the four values per member today, and an explicitly named REQ bypasses `depends_on` through it. Capture did not check whether provenance can be read again from the continuation's target tokens. If it cannot, it stays in the continuation: the request is to drop state the folders hold, which is the path and the `consumed` flag.
- The archive-collision and dependency-cycle holds also set `consumed` today. Check that a held member is skipped by its status once the flag is gone.
- The two tests may stay as a safety net during the rewrite and be deleted last.
- Whether the finding codes shrink with the stop values is the builder's choice.
- The wait rule is written in four instruction files today. Keeping it in one file with pointers from the others is welcome and not required.
- The review of REQ-765 left three open findings (R1 to R3 in its `## Review`). They are not requirements here. If the simplification removes the cause of one, say so in the hand-back.

## Open Questions

- [~] Is the `unfinished-claims` refusal still needed? Today a fresh `advance --fan-out` call with no REQ or UR token is refused while this checkout holds unfinished claims. → **D-01**: Builder chose: the Recommended option. The refusal stays and reports `wait` with its finding `QUEUE-UNFINISHED-CLAIMS-FIRST`. Reasoning: the ceiling stops new claims only when every slot is full. With a free slot, a fresh selection in the middle of a run freezes the whole current queue and claims work captured later. That was one of the two causes of the incident behind 0.334.0, and the original brief asked for the guard inside the command, not only in instruction text. Value: an agent that ignores the instruction text still cannot widen a run. Risk: one special case stays in the code (about 20 lines and one test); a user who wants the whole queue while claims are open must pass `--continuous` or name targets. Reversible: deleting the function later is a small change.
  Recommended: keep the refusal and report it as `wait` with its finding. The ceiling stops new claims only when the slots are full. With a free slot, a fresh selection in the middle of a run takes the whole current queue as members and claims work that was captured later. That was the second cause of the incident behind 0.334.0, and the refusal is the only guard for it inside the command. The retrospective leaned toward deleting it; this point was not weighed there.
  Also: remove it and rely on the ceiling plus the instruction text, which is simpler and leaves that case to the agent; or replace the refusal with an info finding that names the unfinished claims and still claims.

<!-- D-XX counter: last used D-10. Next decision: D-11. -->

## Red-Green Proof

**RED prompt/case:** (1) `advance --fan-out 2` over three ready requests, then replay the continuation while both builds are running, and read `stop_reason`. (2) Read one member entry of the returned continuation. (3) Search the shipped instruction files for the six stop-reason names.
**Why RED now:** (1) The pass reports `capacity-paused`; no pass reports `wait` or `done`. (2) Each member entry carries four values, among them the path and the `consumed` flag. (3) Four action files name the six reasons.
**GREEN when:** Tests in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` assert `wait` or `done` for the states the six reasons covered, and they pass. A test replays a continuation in the 0.334.2 shape. The deletion surface is gone: the `consumed` flag in the continuation with the helpers that only reconcile it (candidates: `reopenReturnedMembers`, `returnedToQueue`, `hasQueueRecord`), the stop-reason constants beyond the two values, the two named tests, and row 11. No shipped instruction file names a removed stop reason. `go test ./...` in `skills/do-work/tools/do-work-cli` passes.
**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 26056 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes frozen membership and fan-out bounds in `do-work-cli`; its two newest bullets, families `run-end-read-from-claim-ledger` and `per-call-counter-for-a-standing-limit`, record the changes this REQ simplifies.
- `_dev/primes/lessons-action-files.md` — 8851 tokens, over the budget, and the satellite is `slugged: partial`. It matches because the request changes a status contract that several instruction files read (families `alternate-writer-contract-drift`, `restated-mechanism-unchecked`).

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** tests first for the new contract, then the ids-only member list and the two stop values, then the four instruction files.
- [x] **[APPLY]:** nine files, as scoped; RED commit bf7b3917, GREEN commit 121222eb.
- [x] **[UNIFY]:** the merge range shows the nine scoped files; gofmt, go vet and git diff --check are clean; no debug output; the temporary probe test was removed before each commit.

## Full Context

See `do-work/user-requests/UR-197/input.md` for complete verbatim input.

*Source: do-work capture-request: simplify the fan-out run code: continuation carries member ids only and state is read from the folders, two stop values (wait, done) instead of six, delete the two tests that pin no failure, replace exit-summary row 11 with a pointer to the handoff action, and decide whether the unfinished-claims refusal is still needed*

## Triage

**Route: B** - Medium

**Reasoning:** The place of the change is known: queue-mode `advance` in one Go file, its result type, three test files, and the sentences in four instruction files that read the stop reason. The direction is set by the request. What the builder needs before coding is the existing behaviour to keep: who reads the member list, how a held member is recognised, and what an old continuation looks like. No architecture decision is open.

**Planning:** Not required

## Plan

**Planning not required** - Route B: exploration-guided implementation.

*Skipped by work action*

## Exploration

**Required lessons.** Both matching satellites are over the budget and `slugged: partial`, so none is a required read (see the dropped-candidates section). I read the two newest bullets of `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` in the earlier run of this session; they describe the code this REQ simplifies.

**Who reads the member list.** Only `handleQueueAdvance` and its helpers in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go`, the result type in `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go`, and tests. No other Go package, no shell script and no instruction file reads `frozen_members`, a member's path, its provenance or the `consumed` flag. The instruction files read `queue_advance.claimed`, `outside_scope`, `capacity`, `stop_reason` and `continuation_argv`.

**What the four values per member are used for today.**
- The id is the identity.
- The path is used to find the queue file again. The snapshot can find it by id (`queuePathForID`). No test pins path identity.
- The provenance is passed to the claim. The pass runs the selection again with the same target tokens, and a member is claimed only when that selection selects it, so the selection record carries the same provenance. It does not need to travel in the continuation.
- The `consumed` flag is set by a claim, by an archive-collision or dependency-cycle hold, and by `reopenReturnedMembers` when a member has no queue record. The folders say the same: a claimed member is in `do-work/working/`, a held member is in the queue with status `blocked-archive-collision` or `blocked-dependency-cycle`, a finished one is in the archive.

**The simpler rule.** A member is open when it has a record in `do-work/queue/` whose status is not one of the two hold statuses. Everything the flag decided follows from that: which members the hold loop and the claim loop look at, whether a member is left to claim, and whether the continuation stays. `reopenReturnedMembers` and `returnedToQueue` are then dead. `hasQueueRecord` turns into the one lookup. A queue file that lost its id line is still indexed by its filename id, so it stays open and is reported, as today.

**Stop values.** The switch has five arms and the refusal sets a sixth value. Three mean wait (`capacity-paused`, `members-in-flight`, `unfinished-claims`) and three mean the run has ended (`scope-complete`, `nothing-selected`, `no-claimable-member`). The findings `QUEUE-CAPACITY-PAUSED`, `QUEUE-MEMBERS-IN-FLIGHT` and `QUEUE-UNFINISHED-CLAIMS-FIRST` already carry the ids and the next step, and a member left behind is reported by its exclusion finding. So two values lose no information.

**Readers of the stop reason in instruction text.** `skills/do-work/actions/work-selection-reference.md` line 98 defines all six. `skills/do-work/actions/work-finalization-reference.md` line 23 (Step 10) names five. `skills/do-work/actions/fan-out-reference.md` lines 122 and 165 name two. `skills/do-work/actions/work-reference.md` names one in the headline rule (line 416) and three in row 11 (line 433). The human text output of the command prints the value as it is.

**Old continuations.** A continuation of 0.334.0 to 0.334.2 holds `--frozen-member <id> <path> <provenance> <true|false>` per member. The parser keeps reading that shape and takes the id from it. New continuations write `--run-member <id>`.

**Patterns to follow.** The tests drive the built command through `runScopeJSON` and `runScopeContinuation` in `run_scope_capacity_test.go` and through `runAdvanceQueueJSON` in `queue_commands_test.go`. `TestLegacyFanOutContinuationKeepsCeiling` is the model for a test that replays a hand-written old continuation.

**Concerns.**
- The serial loop empties its continuation on the pass that claims its last member. That rule stays as it is.
- A pass that claims nothing while open members remain keeps its continuation, as today, so a later replay can pick them up. Only the name of the stop value changes there.
- The claim loop stops at the ceiling before it reports why a later member is not claimable (review finding R3 of REQ-765). This REQ does not change the loop order, so R3 stays.
- An explicit parent that a gate deferral sent back is held on a replay by `holdDeferredParents`. That function reads the queue, not the flag, and stays.

*Generated by the orchestrator from a direct read of the code (no Explore agent: the same session wrote and reviewed this code in 0.334.0 to 0.334.2)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go` (modify)
- `skills/do-work/actions/work-selection-reference.md` (modify)
- `skills/do-work/actions/work-finalization-reference.md` (modify)
- `skills/do-work/actions/fan-out-reference.md` (modify)
- `skills/do-work/actions/work-reference.md` (modify)

**Files I will NOT touch:** the selection, dependency and request-state packages (their rules are reused, not changed), the handoff action (row 11 points to it as it is), and anything under do-work/. The release metadata (VERSION, both changelogs, version.md) and the lesson satellite with its index row belong to finalization.

**Acceptance criteria (restated from REQ):**
- [x] The continuation names members by id only, and each pass reads a member's state from the folders.
- [x] The stop reason is `wait` or `done`, and every shipped instruction file that reads it uses the two values.
- [x] The two named tests are deleted.
- [x] Row 11 of the Composed Exit Summary is a pointer to the handoff action, and the sentences that referred to it are corrected.
- [x] The decision about the refusal is recorded with its reason (D-01).
- [x] The kept behaviour in Constraints still holds with its tests, a continuation in the 0.334.2 shape still replays, and the change removes more code and text than it adds.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at ec8f4fdd; only this REQ's working file, `baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-02-141517/REQ-767-focused-test.sh`, the run-scope and queue-advance tests plus the result-model package); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 in 146s at ec8f4fdd, first run, from a detached checkout
**Dependencies:** ✓ None added

*Checked by work action*

## Decisions

- D-01: see Open Questions. The refusal of a fresh untargeted `--fan-out` selection over unfinished claims stays, and it reports `wait`.
- D-02 DECIDE & STATE: provenance is not carried in the continuation. The continuation keeps its target tokens, so the replayed selection gives each member the same provenance, and a member is claimed only when it is selected. A test now checks the provenance of a claim made on a replay.
- D-03 DECIDE & STATE: a member is open when it has a record in `do-work/queue/` whose status is not an archive-collision or dependency-cycle hold. That status replaces the consumed flag. One visible consequence: a member that is already held when a run starts is skipped by `advance` (outcome success, `done`), where 0.334.2 tried to hold it again and refused with `REQUEST-SNAPSHOT-STALE`. The hold is still in `excluded` and in exit-summary rows 4 and 5.
- D-04 DECIDE & STATE: the new continuation token is `--run-member <id>`. The old token `--frozen-member` takes four values, so one name for both shapes would need a guess about what follows it. The old shape still parses and only its id is read. The JSON field keeps its name `frozen_members`.
- D-05 DECIDE & STATE: the three finding codes stay (`QUEUE-CAPACITY-PAUSED`, `QUEUE-MEMBERS-IN-FLIGHT`, `QUEUE-UNFINISHED-CLAIMS-FIRST`). With two stop values they are what tells a capacity pause from a wait for builds.
- D-06 DECIDE & STATE: exit-summary row 11 is removed from the table and replaced by one sentence under it. A pointer is not a section with a heading, fields and a remedy.
- D-07 DECIDE & STATE: the wait rule is written once, in Step 1 of the work-selection reference. The other three instruction files name `wait` or `done` and point there.
- D-08 DECIDE & STATE: the change to `result_model_test.go` is in the GREEN commit. The type change forces it, and in the RED commit it would stop the package from compiling.
- D-09 DECIDE & STATE: the review fixes (commit `15bcb957`) went in without a second review round. They are the reviewer's own smallest fixes: test assertions and two sentences. No Go code outside the tests changed after the review, and the repository gate ran once, at the final merge.
- D-10 DECIDE & STATE: the reviewer's check for an older serial continuation went into `queue_commands_test.go`, one of the two places the reviewer offered, because the other file is outside this request's write set.

## Discovered Tasks

- The JSON field `frozen_members` and the continuation token `--run-member` use two words for one thing. Renaming the field changes the result contract for every reader. impact-negligible → report only
- The three open findings from the review of REQ-765 (the four fan-out run scope fixes) are unchanged by this request: a parent that is gate-deferred before a run starts is claimed on the first pass, a waiting pass can exit 1, and a pass at a full ceiling can end with a blocked member and no finding for it. impact-negligible → report only

## Implementation Summary

**What was done:** A run's continuation now names its members by id only (`--run-member <id>`), and `queue_advance.frozen_members` is a list of ids. Each pass reads where a member is from the queue folders: a member is open when it has a queue record that no hold has set aside, and a hold or a claim closes it. The path, provenance and consumed flag are no longer carried, and the code that kept them true is deleted. A continuation saved up to 0.334.2 still replays. `queue_advance.stop_reason` has two values: `wait` (claims this checkout holds come first) and `done` (no claim here can change the answer). The refusal of a fresh untargeted `--fan-out` selection over unfinished claims stays and reports `wait`. The four instruction files use the two values, the wait rule is written in one of them, and exit-summary row 11 is replaced by a pointer to the handoff action. Two tests that pinned no failure are deleted. One test for an older continuation and one for a replay beside a held member are added. After the review fixes the diff adds 297 lines and removes 409.

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified)
- `skills/do-work/actions/work-finalization-reference.md` (modified)
- `skills/do-work/actions/fan-out-reference.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)

**Merge range:** `12c05bd6..68631cf7` (builder commits `bf7b3917` RED, `121222eb` GREEN and `15bcb957` review fixes; first merge `c2fab5a4`)

*Written by the orchestrator from the builder hand-back (`do-work/runs/work-2026-12-02-141517/REQ-767-handback.md`)*

## Qualification

**Range:** `12c05bd6..68631cf7` (two merges of the REQ branch: `c2fab5a4` with builder commits `bf7b3917` and `121222eb`, then `68631cf7` with the review fixes `15bcb957`)
**Mechanical gates:** qualify ✓ satisfied, scope-drift ✓ satisfied. The diff touches the nine files in Scope and no other.

**Requirement trace (orchestrator, read against the diff):**
- Member ids only: `continuationArgv` writes `--run-member <id>` per member, and `handleQueueAdvance` builds the open-member map from `openQueueRecord` on each pass. `reopenReturnedMembers` and the consumed flag are gone.
- Two stop values: `QueueStopWait` and `QueueStopDone` are the only constants in `result_model.go`. The capacity pause, the wait for builds and the refusal set `wait`; every other pass that claims nothing sets `done`.
- Instruction files follow: a grep over `skills/do-work` finds none of the six old names outside the changelog and the dated lesson bullets.
- Two tests deleted: neither name is left in `run_scope_capacity_test.go`.
- Row 11 is a pointer: the table ends at row 10, and one sentence under it names `actions/restart-with-parallel-handoff.md`. The lead paragraph and the closing sentence no longer cite row 11.
- The refusal: kept, D-01, and `TestFreshFanOutSelectionRefusesOverUnfinishedClaims` checks it with `wait`.
- Kept behaviour: each item in Constraints that had a test still has it, and the tests pass (ceiling across replays, fixed scope and `outside_scope`, `--continuous`, foreign claims, no end during builds, the member behind a failed repair, the damaged member file, the empty continuation of a finished run, the serial loop).
- Older continuation: `TestSavedContinuationFromOlderReleaseStillReplays` replays the four-value shape at a full ceiling and after a slot frees.
- Removes more than it adds: 297 lines added, 409 removed, and each non-test file is smaller in bytes.

**Live flow:** the tests drive the built CLI binary through `advance` and its continuation, the same call the work loop and a coordinator make.

**Judgment on the qualification warnings:** none reported.

*Qualified by work action*

## Testing

**Tests run:** `bash do-work/runs/work-2026-12-02-141517/REQ-767-focused-test.sh` (the run-scope and queue-advance tests in `internal/lifecycleadvance`, plus the `internal/resultmodel` package), run by `advance` as the focused probe; `go test ./... -count=1`, `go vet ./...` and `gofmt -l` in `skills/do-work/tools/do-work-cli` on the builder branch before the first merge; `bash _dev/tests/shipped-package-reference-contract.sh` and `python3 _dev/tests/instruction-reading-volume.py` after the prose change; `bash _dev/tests/maintainer-verify.sh` from a detached checkout at the final merge.
**Result:** ✓ Focused probe green. Repository gate exit 0 at the final merge `68631cf7` in 180s, on its fourth run. The first three runs exited 1 on timing alone while another project's agents loaded the machine (load average 9 to 26): two per-file time budgets in `internal/finalization` and `internal/publication` (runs 1 and 3) and one 29-second test timeout in the board tool (run 2). None of those files is in this change. Timed back to back, the two packages take the same time before the change and after it (finalization 81s and 83s). Both Go stages reported EXECUTING, not REUSED.

**Red-green validation (traced to the Red-Green Proof):**
- Stop values: at `bf7b3917` (tests only) 27 tests of the focused probe fail ✗, among them the replay during two running builds, which got `capacity-paused` where the test expects `wait`. At `68631cf7` they pass ✓.
- Member entry: at `bf7b3917` the continuation carries `--frozen-member <id> <path> <provenance> <bool>` and `frozen_members` does not decode as a list of ids ✗. At `68631cf7` it carries `--run-member <id>` ✓.
- Instruction files: four action files named the six reasons at `ec8f4fdd` ✗. At `68631cf7` a grep over `skills/do-work` finds none outside the changelog and the dated lesson bullets ✓.
- The reviewer ran mutation checks on the merged code. Two of them passed the whole package (the hold-status rule removed, the empty continuation of a finished continuous run removed). Commit `15bcb957` added the tests that now fail under those mutations.

**New tests added:**
- `TestSavedContinuationFromOlderReleaseStillReplays` in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go`. It pins that a continuation in the 0.334.2 shape holds the ceiling and claims the queued member once a slot frees.
- `TestRunWithHeldMemberReplaysAndEnds` in the same file. It pins that a held member is read from its status on a replay: without that rule every replay after a hold refuses with `REQUEST-SNAPSHOT-STALE`.
- Added assertions, no new test: a finished continuous run returns no continuation (`TestContinuousRunAdmitsNewlyCapturedRequests`), and an older serial continuation replayed during the last build waits and stays replayable (`TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation`).
- Deleted, as the request names them: `TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild` and `TestReplayDuringBuildWaitsInContinuousAndSerialRuns`.

**Heavy verification plan:**
- Planned once per merge commit, because the range between the merges holds a run-artifact commit: `12c05bd6cbb06cdff23a0a0c2c14b574b04d2a9f..c2fab5a42cce9fa79b75f8cbc161d317d9f0f17e` and `e334c3e7fa466d08703f032fe6d5bf5412a6cad1..68631cf7b46ef5855a3551656719fb4604b43bb8` each select the same four lanes. No uncertain coverage.
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`

*Verified by work action*

## Review

**Overall: 88%** | 2026-12-02T15:30:02Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 93% |
| Test Adequacy | 75% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

Reviewed range: `12c05bd6..c2fab5a4`. One independent reviewer, one round, verdict Accept with no blocker. The overall score is the reviewer's. The reviewer gave no score per dimension, so the table is the orchestrator's reading of the review text: the code was found correct, and the weak point was two missing tests. The fixes in `15bcb957` (merged as `68631cf7`) are the reviewer's own smallest fixes and were not sent back for a second round (Decision D-09). The codes below are review findings. Full text and probe output: `do-work/runs/work-2026-12-02-141517/REQ-767-review.md`.

**Important findings:**
- F1 No test pinned the status rule that replaced the `consumed` flag. With the two hold statuses removed from `openQueueRecord`, the whole package still passed, and a replay after a hold refused with `REQUEST-SNAPSHOT-STALE`. FIXED: `TestRunWithHeldMemberReplaysAndEnds` — impact-rule-change → report only
- F2 Deleting `TestReplayDuringBuildWaitsInContinuousAndSerialRuns` removed the only check of two kept behaviours: a finished continuous run returns no continuation, and an older serial continuation replayed during the last build stays replayable. FIXED: assertions added to two existing tests; the deleted test was not restored — impact-rule-change → report only

**Minor findings (each with its recorded impact token):**
- F3 A held member has no finding and no phase on a replay, only an `excluded` entry, and the selection reference said the reason is in a phase finding. FIXED: one clause in `skills/do-work/actions/work-selection-reference.md` — impact-user-visible → report only
- F4 Three behaviour changes were missing from the hand-back, each harmless or better: a member held before the run starts no longer makes the first pass refuse, a claimed member that returns as `pending-answers` is reported and no longer closed silently, and a queue file that reuses a finished member's id is held. FIXED: each has a line in the changelog entry, and Decision D-03 names the first — impact-user-visible → report only
- F5 The sentence that replaced row 11 was circular and covered only a stop on a `wait` pass. FIXED: it now covers a user stop with builds running or on a `wait` pass — impact-user-visible → report only

**Acceptance:** Pass — stages covered: Implementation and Integration (the focused tests through the built CLI, mutation checks on the merged code, and replays of continuations written by the real 0.334.2 binary for a serial targeted run, a `--continuous` run and a UR fan-out run).
**Restatement sweep:** the wait rule has one home, Step 1 of `skills/do-work/actions/work-selection-reference.md`; the finalization, fan-out and work references point to it. No shipped instruction file names one of the six old stop values or row 11.
**Suggested testing:** 1 item — on the next real `--fan-out` run, replay the continuation during a build and check that the session reads `wait` and keeps waiting.
**Follow-ups created:** None (5 findings report only)

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: 12c05bd6cbb06cdff23a0a0c2c14b574b04d2a9f
- Target revision: 68631cf7b46ef5855a3551656719fb4604b43bb8
- Planned once per merge commit (`12c05bd6cbb06cdff23a0a0c2c14b574b04d2a9f..c2fab5a42cce9fa79b75f8cbc161d317d9f0f17e`, `e334c3e7fa466d08703f032fe6d5bf5412a6cad1..68631cf7b46ef5855a3551656719fb4604b43bb8`); both plans select the same four lanes
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — changed Go files under the do-work-cli subtree
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — nine changed files under skills
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the do-work-cli subtree
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the do-work-cli subtree

## Heavy Verification Result

- Target revision: 68631cf7b46ef5855a3551656719fb4604b43bb8
- Execution revision: 68631cf7b46ef5855a3551656719fb4604b43bb8 (detached checkout)
- do-work-cli-integrations: exit 0, 78s, executed
- staged-skills: exit 0, 39s, executed
- updater: exit 0, 71s, executed
- installer: exit 0, 36s, executed
- One drain, at the final merge. The first merge `c2fab5a42cce9fa79b75f8cbc161d317d9f0f17e` was not drained by itself: the final merge contains it.

## Lessons Learned

**What worked:** Reading member state from the folders on each pass. One map of open members replaced a flag in the continuation and the function that kept the flag true, and every kept behaviour still passed its test. Running the review before the gate meant one gate and one heavy drain for the whole request.
**What didn't:** The first build deleted a test the user named and with it the only check of two kept behaviours. It also replaced the flag with a status rule that no test pinned. The reviewer found both by changing one line and running the package: every test still passed.
**Worth knowing:** A member is open when it has a record in `do-work/queue/` whose status is not an archive-collision or dependency-cycle hold. That one rule decides the continuation, the stop value and the wait list. A held member has no finding on a replay, only an `excluded` entry. Provenance does not need to travel: the continuation keeps its target tokens, so the replayed selection gives the same answer.

## Orientation

Now queue-mode `advance` carries less: a run's continuation is a list of member ids, and a pass that claims nothing answers `wait` or `done`. It lives in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go`, with the result types in `internal/resultmodel/result_model.go` and the one written wait rule in Step 1 of `skills/do-work/actions/work-selection-reference.md`. The shape of the system did not change: selection, the request-state transitions and the handoff action are as they were.

Prime staleness check: `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` and `_dev/primes/prime-action-files.md` name no stop reason and no continuation token; their paths still exist.

## Timing

Observed 2026-12-02T14:16:10Z to 2026-12-02T15:34:35Z: 1h 18m 25s total, 2h 00m 37s attributed across 3 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 59m 17s | 1 |
| verification-gate | 47m 35s | 1 |
| builder-work | 13m 45s | 1 |

Slowest stage: review / independent review, one round, and its fixes, 59m 17s, outcome success.
