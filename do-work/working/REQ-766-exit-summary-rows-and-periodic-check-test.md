---
id: REQ-766
title: 'Exit summary rows for outside-scope and capacity pause, and a periodic-check test'
status: claimed
created_at: 2026-12-02T12:29:01Z
user_request: UR-196
depends_on: [REQ-765]
related: [REQ-765]
batch: fan-out-run-scope-repair
domain: general
prime_files: [_dev/primes/prime-action-files.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: false
maintenance: false
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-02T13:17:29Z
  basis:
    - Route A
    - 2-file write set
    - 2 subsystems involved
    - 3 acceptance criteria
claimed_at: 2026-12-02T13:16:28Z
route: A
dispatch_at: 2026-12-02T13:17:31Z
builder_handback_at: 2026-12-02T13:19:32Z
integration_at: 2026-12-02T13:22:09Z
---

# Exit summary rows for outside-scope and capacity pause, and a periodic-check test

## What

Add rows to the composed exit summary for requests left outside a run's scope and for a capacity pause, and add a test for the coordinator's periodic check.

## Detailed Requirements

- The Composed Exit Summary (Step 1) in `skills/do-work/actions/work-reference.md` gains a row that lists `queue_advance.outside_scope` (requests that are ready but were not members of the run), and a row for a run that stopped on `stop_reason: capacity-paused`, naming the unfinished claims.
- The rows cover every stop reason that exists after REQ-765, including the one REQ-765 adds for members still in flight.
- A test covers the coordinator's periodic check: it replays the run's continuation in the states the check can meet (builds still running, a freed slot, a request captured mid-run) and asserts that nothing outside the run is claimed and that a run with builds in flight is not reported as finished.

## Constraints

- Runs after REQ-765.
- Do not build with `do-work run --coordinate --fan-out`; use the serial run.

## Dependencies

Depends on REQ-765: the rows and the test use the stop reason that REQ-765 introduces.

## Builder Guidance

The exit-summary rows are instruction text; the periodic check itself is instruction text in `skills/do-work/actions/fan-out-reference.md`, not code. Where the test lives is the builder's choice.

## Open Questions

- [~] The coordinator's periodic check is a rule for the agent, not a command. What should "a coordinator periodic-check test" exercise? → **D-01**: Builder chose: the Recommended option, one Go test in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/` that replays the continuation through the states a periodic check can meet. Reasoning: the replay is the only part of the check a program can run, and the two real failures it pins both happened there (a check that widened the run in 0.334.0, and a check that would have ended it during the builds). No contract check on the wording of the fan-out reference: a grep on prose fails on any honest rewording and passes on a wrong rule that keeps the words. Value: the test fails if a later change lets a periodic replay claim outside the run or report the end during a build. Risk: if the prose in the fan-out reference is later changed to tell the agent to run a fresh selection at a check, no test notices; the command still refuses that call while claims are unfinished. Reversible: a contract check can be added later.
  Recommended: a Go test in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/` that replays the continuation in each state the check can meet, because that is the only part a program can run.
  Also: add a contract check in `_dev/tests/` that `fan-out-reference.md` still says the check replays the continuation and never runs a fresh selection; or both.

<!-- D-XX counter: last used D-09. Next decision: D-10. -->

## Red-Green Proof

**RED prompt/case:** Read the Composed Exit Summary rows in `skills/do-work/actions/work-reference.md` and search them for `outside_scope` and `capacity-paused`.
**Why RED now:** Neither term appears in that table at `539af142`, so a run that leaves requests outside its scope, or stops on a full ceiling, has no prescribed line in its exit summary.
**GREEN when:** Both rows exist and name the result fields they read, and the periodic-check test passes.
**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 25701 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes `do-work-cli` queue code; its newest bullet, family `per-call-counter-for-a-standing-limit`, records the 0.334.0 change this REQ repairs.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Two rows, one headline and two corrected sentences in the exit summary; one sequence test with the existing helpers.
- [x] **[APPLY]:** Two files changed, as planned.
- [x] **[UNIFY]:** Checked the two files with git diff --stat on the merge range; the table keeps one header and rows 10 and 11 have five cells each; gofmt -l empty, go vet clean, git diff --check clean, no debug output.

## Addendum (2026-12-02)

The independent review of REQ-765 (the four fan-out run scope fixes) added one item for this REQ, because it sits in the section this REQ already edits:

- `skills/do-work/actions/work-reference.md`, Composed Exit Summary (Step 1), says "the only path that continues is one whose typed queue result contains a committed claim". That is no longer true: a pass that reports `capacity-paused` or `members-in-flight` claims nothing and the run continues. Correct that sentence together with the new rows.
- The stop reason REQ-765 added is `members-in-flight`, with the finding `QUEUE-MEMBERS-IN-FLIGHT`. It names the claims the run waits for: its own members still being built, and any claim of this checkout that an unclaimed member depends on.

Source: `do-work/runs/work-2026-12-02-123244/REQ-765-review.md`, finding F5.

## Full Context

See `do-work/user-requests/UR-196/input.md` for complete verbatim input.

*Source: do-work capture-request: fix F1 to F4 from the 0.334.0 code review of queue_commands.go as one REQ, and add exit-summary rows for outside_scope and capacity pause plus a coordinator periodic-check test as a second REQ*

## Triage

**Route: A** - Simple

**Reasoning:** Two known places: the Composed Exit Summary table in the work reference gets rows and one corrected sentence, and the run-scope test file gets one test that uses its existing helpers. No pattern has to be found and no production code changes. The capture-time estimate of substantive effort came from the open question, which is now decided.

**Planning:** Not required

## Plan

**Planning not required** - Route A: direct implementation.

*Skipped by work action*

## Decisions

- D-01: see Open Questions. The periodic-check test is one Go test that replays the continuation, with no contract check on the prose.
- D-02 DECIDE & STATE: one row (row 11) covers the three stop reasons that name unfinished claims: `capacity-paused`, `members-in-flight` and `unfinished-claims`. The reader's action is the same for all three: continue a claim, then replay the continuation. The trigger cell says where each reason keeps its ids.
- D-03 DECIDE & STATE: row 11 renders only when the session stops before the run has ended. A pass with one of these stop reasons is a wait in the loop, so in a normal run the row never appears.
- D-04 DECIDE & STATE: a finished run gets a headline of its own, `This run's requests are finished.`. The existing headlines all describe an empty or blocked queue, and a finished fixed-scope run can leave ready work in the queue (row 10). The first version keyed it on `scope-complete`; D-06 replaced that key.
- D-05 DECIDE & STATE: the test lives in `run_scope_capacity_test.go` beside the tests whose helpers it uses. It repeats single states that other tests cover, on purpose: its subject is the sequence a periodic check walks.
- D-06 DECIDE & STATE (after the review): the finished headline is keyed on where the run's members are, not on a stop reason or a run type. A run that returned a continuation leads with it when none of its members is left in `do-work/queue/` or `do-work/working/`. The review showed that a stop-reason key is false for a targeted run without `--fan-out` (it ends with no stop reason) and that a last-pass key is true before the last build is done. The section now routes every stop reason by three conditions: the finished rule, the wait rule of row 11, and "every other exit" with a neutral fallback headline, `This run has nothing more it can claim.`.
- D-07 DECIDE & STATE (after the review): a claim that recovery set aside belongs to row 9 alone. Row 11 does not render for it, so one request never gets two remedies.
- D-08 DECIDE & STATE (after the review): one phrase in `skills/do-work/actions/work-selection-reference.md` changed too, outside the two files of the plan. The `--continuous` bullet said "work that becomes ready after the run's first selection"; the code admits work that enters the queue after it. Row 10 states the same fact, so both were corrected together.
- D-09 DECIDE & STATE: no follow-up REQ for D-01. The choice is where a test lives, it changes nothing a user sees, and it is reversible. It is reported in the run's hand-back.

## Discovered Tasks

- A member that `no-claimable-member` leaves behind because its queue file is damaged (`INVALID-REQUEST`, `REQUEST-SNAPSHOT-STALE`) has no row in the Composed Exit Summary. Rows 2 to 5 cover the other reasons a request stays behind. impact-negligible → report only

## Implementation Summary

**What was done:** The Composed Exit Summary (Step 1 of the work reference) now reads the stop reason of a run that has a continuation. Row 10 lists the ready requests that were not members of the run (`queue_advance.outside_scope`). Row 11 is for a session that stops while the run still waits on unfinished claims: it covers `capacity-paused`, `members-in-flight` and `unfinished-claims`, lists the claims, and gives the saved continuation as the way back in. A run whose members are all finished gets its own headline, and an exit that no queue-state headline describes gets a neutral one. The sentence that said only a committed claim continues the loop is corrected. The `--continuous` bullet in the selection reference says which later work joins a run: work that enters the queue, not work that becomes ready. One new test walks a coordinator's periodic replay through its states and asserts that the replay never claims outside the run and never reports the end while a build is running.

**Files changed:**
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified, one phrase)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified)

**Merge range:** `de218d55..81200b68`, three merges of one branch (builder commits `7292f540` rows and test, `c548ccd4` review fixes, `99fbfa85` re-check fixes; merges `ab71d636`, `e8e53b1a`, `81200b68`)

*Written by the orchestrator from the builder hand-back (`do-work/runs/work-2026-12-02-123244/REQ-766-handback.md`)*

## Qualification

**Range:** `de218d55..81200b68` (three merges of the REQ branch: `ab71d636`, `e8e53b1a`, `81200b68`)
**Mechanical gates:** qualify ✓ satisfied on the first merge and again on the range through the second merge. Route A declares no write set, so there is no scope-drift check; the diff touches the two files the hand-back names and one phrase in the selection reference (Decision D-08).

**Requirement trace (orchestrator, read against the diff):**
- Row for `queue_advance.outside_scope`: row 10 of the Composed Exit Summary in `skills/do-work/actions/work-reference.md`, with the field as its trigger.
- Row for a run stopped on `capacity-paused`, naming the unfinished claims: row 11. Its trigger cell names `queue_advance.capacity.owned_unfinished` for `capacity-paused` and the place of the ids for the other two reasons.
- Every stop reason that exists after REQ-765 (the four fan-out run scope fixes): the opening paragraph routes all six by three conditions (Decision D-06). A run whose members have all left the queue and the working folder leads with the finished headline, which covers `scope-complete`. The three reasons that name unfinished claims (`capacity-paused`, `members-in-flight`, `unfinished-claims`) are a wait, and row 11 when the session stops anyway. Every other exit, which covers `nothing-selected`, `no-claimable-member` and a reason added later, leads with a queue-state headline or the neutral fallback.
- Periodic-check test: `TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild` replays the continuation with builds running, after a capture mid-run, after a freed slot and during the last build, and asserts each time that nothing outside the run was claimed and that the run was not reported as finished.
- Addendum: the sentence "the only path that continues is one whose typed queue result contains a committed claim" is replaced by one that names both continuing paths.

**Live flow:** the test drives the built CLI binary through `advance` and its continuation, the same call a coordinator makes at a check. The rows are instruction text; their reader is the agent that composes the exit summary.

**Judgment on the qualification warnings:** none reported.

*Qualified by work action*
