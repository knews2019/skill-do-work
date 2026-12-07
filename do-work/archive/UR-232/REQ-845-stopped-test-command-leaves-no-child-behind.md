---
id: REQ-845
title: 'A stopped test command leaves no child process behind and is not reported as a code failure'
status: completed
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
integration_at: 2026-12-07T19:39:00Z
review_at: 2026-12-07T19:41:48Z
kb_status: pending
commit: ed20712564cdb18fef52f38ecb1e6d58b7c420b0
heavy_verified_at: 2026-12-07T19:58:34Z
heavy_verified_revision: d17ff7f0245aa34b2a7c199d954fa332f6c14a2b
completed_at: 2026-12-07T19:58:44Z
release_at: 2026-12-07T19:58:44Z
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
- [x] **[PLAN]:** Use the existing process-group owner to stop the timed child and its descendants. Preserve partial heavy results and require visible checkout ownership before releasing the lock.
- [x] **[APPLY]:** Updated timed execution, heavy-result routing, cancellation instructions and focused regressions.
- [x] **[UNIFY]:** Reviewed the Go paths and public status projection, interruption and timeout branches, checkout lock checks, and product rules. Focused package tests, go vet and whitespace checks passed.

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

## Implementation Summary

Stopping a timed test now cleans up its process group before returning its signal status. Stopping a heavy lane retains results already completed and marks the interrupted lane incomplete. Coordinators keep the test lock until they verify that owned checkout processes have stopped.

- `docs/product-requirements/work-pipeline.md` (modified)
- `skills/do-work/actions/fan-out-reference.md` (modified)
- `skills/do-work/actions/restart-with-parallel-handoff.md` (modified)
- `skills/do-work/actions/work-heavy-testing-reference.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycletiming/lifecycle_timing.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycletiming/timing_interrupt_unix_test.go` (added)

## Decisions

D-01. Use the existing unsuccessful timing outcome and add a distinct finding for an operator-interrupted heavy lane. A child returning the integer 143 on its own continues to report its actual result. The existing heavy test exercised timeout, so a separate signal case proves earlier results survive interruption.

## Qualification

The merged file list matches the declared scope. The timed wrapper records the signal status after group cleanup. Heavy cancellation keeps the observed partial results, and the handoff now uses the same checkout ownership rule as stall recovery.

## Testing

The full repository check passed at `ed20712564cdb18fef52f38ecb1e6d58b7c420b0` in its detached checkout. A real TERM signal at RED `f8272903` left the timed child alive and classified an interrupted heavy lane as red. Both regressions passed at GREEN `36f71505` and through the merged test gate. The timing, heavy verification and owned process packages passed. Selected heavy checks: do-work-cli-integrations, staged-skills, updater, installer.

## Review

Acceptance passed. The CLI handler passes the received signal status through to the process exit. The timer waits for group cleanup before recording an unsuccessful event. The heavy loop preserves completed results and never publishes green evidence for the interrupted lane. The coordinated and restart paths use the same lock-release check. Timeout and ordinary nonzero paths still use their original outcomes.

## Lessons Learned

An ordinary exit code can equal a shell signal status. The heavy runner already knows when its own signal handler stopped the lane. Its verdict can use that observation directly.

## Orientation

An operator can stop a test, retain earlier results and resume its unfinished checks. The timing wrapper and heavy runner own runtime cleanup. The coordinator verifies the run’s own checkouts before releasing the full-gate lock.

## Heavy Verification Plan

Base `acb34885c22c68dd85cfa39c03b3c13e5cb5d132`, target `ed20712564cdb18fef52f38ecb1e6d58b7c420b0`.
- do-work-cli-integrations — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/lifecycletiming/lifecycle_timing.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/lifecycletiming/timing_interrupt_unix_test.go matched subtree skills/do-work/tools/do-work-cli
- staged-skills — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — skills/do-work/actions/fan-out-reference.md matched subtree skills, skills/do-work/actions/restart-with-parallel-handoff.md matched subtree skills, skills/do-work/actions/work-heavy-testing-reference.md matched subtree skills, skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go matched subtree skills, skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go matched subtree skills, skills/do-work/tools/do-work-cli/internal/lifecycletiming/lifecycle_timing.go matched subtree skills, skills/do-work/tools/do-work-cli/internal/lifecycletiming/timing_interrupt_unix_test.go matched subtree skills
- updater — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/lifecycletiming/lifecycle_timing.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/lifecycletiming/timing_interrupt_unix_test.go matched subtree skills/do-work/tools/do-work-cli
- installer — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/lifecycletiming/lifecycle_timing.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/lifecycletiming/timing_interrupt_unix_test.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

Target `ed20712564cdb18fef52f38ecb1e6d58b7c420b0` was included in the tested commit `d17ff7f0245aa34b2a7c199d954fa332f6c14a2b`.
- do-work-cli-integrations executed, exit 0, 106 seconds.
- staged-skills executed, exit 0, 38 seconds.
- updater executed, exit 0, 75 seconds.
- installer executed, exit 0, 43 seconds.
