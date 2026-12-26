---
id: REQ-927
title: 'A failed lane no longer lets run-heavy-verification report success'
status: claimed
created_at: 2026-12-26T21:31:09Z
user_request: UR-261
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-922, REQ-923, REQ-924, REQ-925, REQ-926]
batch: run-follow-ups-2026-12-26
claimed_at: 2026-12-26T23:44:22Z
---
# A Failed Lane No Longer Lets run-heavy-verification Report Success

## What

`run-heavy-verification` no longer ends with the outcome `success` and exit code 0 when one of its lanes failed. A lane is one group of slow tests.

## Why

In the queue run of 26 December 2026 three lanes were red while the command ended with exit code 0. The coordinator read that as green and reported it so. Only a look at the exit status of every lane showed the truth.

## Context

Read on 26 December 2026, version 0.385.1:
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_commands.go` returns `OutcomeSuccess` together with the lane results and the findings.
- A red lane is a finding `HEAVY-RUN-LANE-RED` with the severity `warning`. Its text says "a red heavy lane is a result to record, not a failure of this command". So the present behaviour is a choice and not a slip. This request reverses that choice.
- `skills/do-work/actions/work-heavy-testing-reference.md` tells the agent to read that finding. An agent or a script that reads only the exit code gets the wrong answer.

## Detailed Requirements

- When a selected lane ran and failed, the outcome is not `success` and the exit code is not 0.
- The result still holds every lane with its exit status. The lanes after a red lane still run.
- The steps in `work-heavy-testing-reference.md` still work. Green, interrupted, red and skipped lanes are handled as today.
- The sentence in the finding matches the new behaviour.

## Constraints

- The user asked for the capture only. Nothing is built by it.

## Dependencies

No prerequisite request. No queued candidate in any UR shares this root cause.

## Builder Guidance

The exit codes of the program have one owner, `ExitCode` in `resultmodel`. The outcome `findings` gives exit code 1. A skipped lane and an interrupted lane have the same shape as a red one. Decide whether they get the same outcome, and record the choice. The follow-up list called this a one-line repair. Check who reads the exit code before you trust that.

## Red-Green Proof

**RED prompt/case:** `run-heavy-verification` with a manifest that holds one green lane and one lane that exits with 3, as in `TestRunLanesRecordsExitStatusAndWallSeconds` in `internal/heavyverification/heavy_run_test.go`.
**Why RED now:** The outcome is `success` and the exit code is 0.
**GREEN when:** A test at the level of the command finds an outcome other than `success` and an exit code other than 0 for this manifest. With two green lanes it finds `success` and 0.
**Validation:** Inferred during capture

## Finding Provenance

- **Finding:** point 5 of `do-work/runs/work-2026-12-26-203800/follow-ups.md`, third repair.
- **Verbatim claim:** "`run-heavy-verification` exits 0 when a group is red."
- **Verdict:** Accept. The user asked to capture this point.
- **Evidence:** The return value in `heavy_commands.go` was read on 0.385.1. In the run of 26 December 2026 the command ended with exit code 0 while three lanes were red.
- **Queue check:** REQ-918 (Capture the chosen Tinka prototype and its exact version) was queued at capture. It does not share this root cause.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers a skip that is read as red and the single owner of exit codes.

## Full Context

See `do-work/user-requests/UR-261/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*
