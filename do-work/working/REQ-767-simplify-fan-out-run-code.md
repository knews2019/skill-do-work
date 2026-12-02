---
id: REQ-767
title: '[impact-rule-change] Simplify the fan-out run code: member ids only, two stop values, fewer tests'
status: claimed
created_at: 2026-12-02T14:03:28Z
user_request: UR-197
related: [REQ-765, REQ-766]
domain: backend
suggested_spec: refactor
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-rule-change
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-02T14:11:46Z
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

- [ ] Is the `unfinished-claims` refusal still needed? Today a fresh `advance --fan-out` call with no REQ or UR token is refused while this checkout holds unfinished claims.
  Recommended: keep the refusal and report it as `wait` with its finding. The ceiling stops new claims only when the slots are full. With a free slot, a fresh selection in the middle of a run takes the whole current queue as members and claims work that was captured later. That was the second cause of the incident behind 0.334.0, and the refusal is the only guard for it inside the command. The retrospective leaned toward deleting it; this point was not weighed there.
  Also: remove it and rely on the ceiling plus the instruction text, which is simpler and leaves that case to the agent; or replace the refusal with an info finding that names the unfinished claims and still claims.

## Red-Green Proof

**RED prompt/case:** (1) `advance --fan-out 2` over three ready requests, then replay the continuation while both builds are running, and read `stop_reason`. (2) Read one member entry of the returned continuation. (3) Search the shipped instruction files for the six stop-reason names.
**Why RED now:** (1) The pass reports `capacity-paused`; no pass reports `wait` or `done`. (2) Each member entry carries four values, among them the path and the `consumed` flag. (3) Four action files name the six reasons.
**GREEN when:** Tests in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` assert `wait` or `done` for the states the six reasons covered, and they pass. A test replays a continuation in the 0.334.2 shape. The deletion surface is gone: the `consumed` flag in the continuation with the helpers that only reconcile it (candidates: `reopenReturnedMembers`, `returnedToQueue`, `hasQueueRecord`), the stop-reason constants beyond the two values, the two named tests, and row 11. No shipped instruction file names a removed stop reason. `go test ./...` in `skills/do-work/tools/do-work-cli` passes.
**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 26056 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes frozen membership and fan-out bounds in `do-work-cli`; its two newest bullets, families `run-end-read-from-claim-ledger` and `per-call-counter-for-a-standing-limit`, record the changes this REQ simplifies.
- `_dev/primes/lessons-action-files.md` — 8851 tokens, over the budget, and the satellite is `slugged: partial`. It matches because the request changes a status contract that several instruction files read (families `alternate-writer-contract-drift`, `restated-mechanism-unchecked`).

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-197/input.md` for complete verbatim input.

*Source: do-work capture-request: simplify the fan-out run code: continuation carries member ids only and state is read from the folders, two stop values (wait, done) instead of six, delete the two tests that pin no failure, replace exit-summary row 11 with a pointer to the handoff action, and decide whether the unfinished-claims refusal is still needed*
