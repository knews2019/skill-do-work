---
id: REQ-845
title: 'A stopped test command leaves no child process behind and is not reported as a code failure'
status: claimed
created_at: 2026-12-07T19:12:00Z
user_request: UR-232
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
related: [REQ-843, REQ-844, REQ-846, REQ-847, REQ-848]
batch: test-gate-cost
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycletiming/lifecycle_timing.go, skills/do-work/tools/do-work-cli/internal/lifecycletiming/timing_interrupt_unix_test.go, skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go, skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go, skills/do-work/actions/fan-out-reference.md, skills/do-work/actions/restart-with-parallel-handoff.md, skills/do-work/actions/work-heavy-testing-reference.md, docs/product-requirements/work-pipeline.md]
estimate:
  p50_active_minutes: 35
  confidence: low
  calculated_at: 2026-12-07T19:36:27Z
  basis:
    - Route C
    - 8-file write set
    - 3 subsystems involved
    - 3 acceptance criteria
claimed_at: 2026-12-07T19:35:36Z
route: C
planning_at: 2026-12-07T19:36:27Z
dispatch_at: 2026-12-07T19:36:55Z
builder_handback_at: 2026-12-07T19:38:59Z
---
# A Stopped Test Command Leaves No Child Process Behind and Is Not Reported as a Code Failure

## What

When the recommended gate wrapper is stopped, it ends the whole test process group and reports the run as not successful. A heavy lane stopped by a signal is reported as incomplete, not as red code. The stall loop keeps the full-gate lock until no test process from that run's own checkouts is still running.

## Why

The feedback sentences this answers, verbatim: "Fix process supervision and recovery so cancellation cannot silently leave owned test descendants running outside the lock." and "After interruption, preserve partial results and mark the attempt incomplete." and "Verify process ownership using more than a reusable numeric PID. Never kill unrelated processes."

## Detailed Requirements

From the user's feedback, verbatim:

> Fix process supervision and recovery so cancellation cannot silently leave owned test descendants running outside the lock.

> After interruption, preserve partial results and mark the attempt incomplete.

> Verify process ownership using more than a reusable numeric PID. Never kill unrelated processes.

### Capturer's notes, not the user's words

Copied from the committed capture prompt `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`, request 3, which the user approved for capture.

- **Problem and evidence, three places:**
  1. `run-timed-command` is the wrapper the suite recommends for the full gate (`skills/do-work/actions/work-reference.md` → **One retry before classification**, and `work-testing-reference.md`). It starts the child with a plain `exec.Command` and handles no signal (`skills/do-work/tools/do-work-cli/internal/lifecycletiming/lifecycle_timing.go`, `RunTimedCommand`). When the wrapper is stopped, the test command and its children keep running. This is the shape of the incident in the feedback: the recorder stopped, its lock was released, and a test child ran on under the next run.
  2. `run-heavy-verification` already stops a lane's whole process group on a signal. But it reports the stopped lane with the code `HEAVY-RUN-LANE-RED` (`internal/heavyverification/heavy_run.go`, `RunLanes` and `runOneLane`). `skills/do-work/actions/work-heavy-testing-reference.md` then treats it as **Red**: withdraw the `commit:` pointer and start remediation. A lane that was only stopped is handled as broken code.
  3. The stall loop removes `full-gate.lock` after the coordinator stops a silent integrator (`skills/do-work/actions/fan-out-reference.md` → **Stall loop**, repeated in `restart-with-parallel-handoff.md`). It does not look for test processes that integrator left running.
- **Wanted:**
  1. `run-timed-command` starts the child through the existing `internal/ownedprocess` package, the same way `runOneLane` does. On an interrupt or terminate signal it ends the whole group, waits until the group is gone, records the timing event as not successful, and exits with 128 plus the signal number.
  2. A lane that a signal stopped gets its own finding code, not `HEAVY-RUN-LANE-RED`. `work-heavy-testing-reference.md` gains one outcome: an interrupted lane is incomplete, so run that lane again. It never starts remediation and never counts as green. Lanes that finished before the signal keep their results, as they do today.
  3. The stall loop keeps `full-gate.lock` until no test process is still running inside that run's own checkouts (its worktrees and its detached gate checkout). The coordinator may stop only processes whose working directory is inside those checkouts. It reports anything else and leaves it alone. `restart-with-parallel-handoff.md` points to this rule instead of repeating it.

## Constraints

- Not wanted:
  - A process id or a start time inside `full-gate.lock`. The lock holds a writer label and a UTC start by rule, and REQ-073 forbids lock-liveness machinery. Go code that checks whether a lock owner's process is dead was cancelled in the 2026-10-10 queue triage.
  - A watcher for a wrapper that dies from `SIGKILL`. No such case was seen in the suite, and `skills/do-work/crew-members/testing.md` already makes a background test worker bound its own lifetime.
  - A new command that runs the gate and records it in one step.
- No stored record changes format, so no migration is needed.
- Batch-wide, not wanted in any request of this batch: a test scheduler, a machine-wide lock or a lock daemon; a receipt for every tested commit; a separate integration branch or batch merges; a rule that every commit under `do-work/` is safe for tests.

## Dependencies

None. No queued request shares this root cause.

## Builder Guidance

Reuse `internal/ownedprocess`; the tests in that package show the pattern. Part 3 is prose.

## Red-Green Proof

**RED prompt/case:** a Go test where a fake command starts a long-running child and `run-timed-command` receives `SIGTERM`.
**Why RED now:** `RunTimedCommand` uses a plain `exec.Command` and handles no signal, so the child keeps running.
**GREEN when:** the test asserts that the child is gone, the exit status is 143 and the timing event is not a success. The existing heavy-lane interrupt test asserts the new interrupted-lane code instead of `HEAVY-RUN-LANE-RED`. Part 3 is prose and is checked in review.
**Validation:** Inferred during capture (from the approved capture prompt's Proof line)

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens, over the 2,000 budget; `slugged: partial`, so no targeted entry is allowed. Matched because this request changes process supervision in do-work-cli (families such as `background-worker-self-bound`, `reaped-by-its-own-parent`, `interruptible-blocking-io`, `single-exit-owner`).

## Full Context

See `do-work/user-requests/UR-232/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: follow-up request 3 of `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md` ("A stopped test command leaves no child process behind and is not reported as a code failure"), captured on the user's answer "Capture all five follow-ups plus the tag fix".*

## Triage

Route C. Cancellation spans two process owners and coordinated recovery. Exercise an actual signal and preserve completed evidence.

## Plan

Use the existing process-group cleanup in the timing wrapper. Give an interrupted heavy lane a dedicated finding and update the recovery instructions. Test the wrapper through its command handler and send real signals only to test processes.

## Exploration

The timed wrapper launches through exec.Command. The heavy runner already observes signals, revokes old evidence and stops iterating, but routes the nonzero status to its red finding. The stall and handoff instructions release the lock after stopping only the integrator. The existing slow-lane regression covers a timeout rather than an operator signal.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/lifecycletiming/lifecycle_timing.go`
- `skills/do-work/tools/do-work-cli/internal/lifecycletiming/timing_interrupt_unix_test.go`
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go`
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go`
- `skills/do-work/actions/fan-out-reference.md`
- `skills/do-work/actions/restart-with-parallel-handoff.md`
- `skills/do-work/actions/work-heavy-testing-reference.md`
- `docs/product-requirements/work-pipeline.md`

**Acceptance criteria:** An interrupted timed command reaps its group and records failure and signal status. An interrupted heavy lane remains pending with earlier results retained. Recovery verifies checkout ownership before stopping children and releasing the lock.

## Pre-Flight

Git has no existing source edits. Existing timing status and heavy group timeout tests pass. No dependencies are required. No full repository check was run before building.
