---
id: REQ-927
title: 'A failed lane no longer lets run-heavy-verification report success'
status: completed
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
route: B
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-26T23:44:23Z
  basis:
    - Route B
    - 5-file write set
    - 4 acceptance criteria
    - full-suite verification
write_set: [skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_commands.go, skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go, skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go, skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go, skills/do-work/actions/work-heavy-testing-reference.md, docs/product-requirements/work-pipeline.md]
exploration_at: 2026-12-26T23:45:53Z
dispatch_at: 2026-12-26T23:46:13Z
builder_handback_at: 2026-12-26T23:47:18Z
integration_at: 2026-12-26T23:47:18Z
implementation_at: 2026-12-26T23:47:18Z
qualification_at: 2026-12-26T23:47:19Z
kb_status: pending
testing_at: 2026-12-27T00:11:56Z
review_at: 2026-12-27T00:11:56Z
commit: f2853cd0b84c017394c3a0bb0a7d4740dbecf5f1
heavy_verified_at: 2026-12-27T00:15:20Z
heavy_verified_revision: 8706bd79899a811e4539f141e4169c94f786cf1c
completed_at: 2026-12-27T00:15:41Z
release_at: 2026-12-27T00:15:41Z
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
- [x] **[PLAN]:** Only the heavy testing action consumes the runner. Derive the outcome from final lane records so skipped and interrupted runs remain distinct and a storage warning alone cannot fail passing tests.
- [x] **[APPLY]:** The command returns findings for any nonzero or skipped lane after collecting results. The drain still decides each request from its own lanes.
- [x] **[UNIFY]:** Checked the diff and focused tests for the files listed below. Reviewed result rendering, command logic, tests and both descriptions of the drain. gofmt and go vet passed.
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*

## Triage

**Route: B** - Medium

**Reasoning:** The lane result is explicit. Check command consumers and the drain before changing the exit status.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Only the heavy testing action consumes the runner. Derive the outcome from final lane records so skipped and interrupted runs remain distinct and a storage warning alone cannot fail passing tests.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_commands.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modify)
- `skills/do-work/actions/work-heavy-testing-reference.md` (modify)
- `docs/product-requirements/work-pipeline.md` (modify)

**Acceptance criteria (restated from REQ):**
- [x] Return findings and a nonzero exit for any failed lane and preserve later results.
- [x] Return success and zero for two green lanes.
- [x] Keep skip, retry and remediation routing distinct.

## Implementation Summary

**Files changed:**
- `docs/product-requirements/work-pipeline.md` (modified)
- `skills/do-work/actions/work-heavy-testing-reference.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_run_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modified)

**What was done:** The command returns findings for any nonzero or skipped lane after collecting results. The drain still decides each request from its own lanes.

## Decisions

- D-01: Treat interruptions and skips as incomplete. Exit zero now means all selected lanes passed. A warning about saving evidence alone still allows success.

## Qualification

Passed on `dc7ab6688548d163f9b915f039c205588f9d79f1..f2853cd0b84c017394c3a0bb0a7d4740dbecf5f1`. The runner still collects all available results before assigning the outcome. A failed lane does not stop the next one.

## Testing

**Tests run:** Go tests for heavyverification and resultmodel, go vet and two invocations of the real CLI against a disposable Git repository.

**Result:** Passed. The shared gate `bash _dev/tests/maintainer-verify.sh` exited 0 at `8706bd79899a811e4539f141e4169c94f786cf1c`.

**Red-green validation:** TestHeavyRunExitReflectsAllLanesAfterFailure and TestRunLanesRecordsExitStatusAndWallSeconds failed before the handler changed and passed afterward. The binary returned 1 for [3, 0] and 0 for [0, 0].

**Existing tests updated:** REQ-566 runner and rendering, REQ-593 skip precedence and nested output, REQ-845 interruption. The aggregate outcome intentionally changed. Per-lane assertions remain intact.

**Earlier attempts:** Shared gate at add9551c6 exited 1 on four time limits. All four isolated runs exited 0. At fb616a86d the hook-retry test exited 1 both in the suite and alone. After the repair the test and the full run at d2c2726ff exited 0. The final gate used GOFLAGS=-p=3 with the same limits. REQ-922 has the test names.

**Heavy verification plan:** See the selected lanes and commands below.

## Review

**Approve.** Independent review confirmed the exit code, later execution and separate skip, interruption and retry behavior. The test provenance requested in F1 is recorded above.

## Lessons Learned

A failure can occur before a later passing group. Check the overall exit and all results in manifest order. A warning about saving evidence alone does not invalidate a passing run.

## Orientation

A script can now use exit zero to tell whether every selected group passed.

## Heavy Verification Plan

- Base revision: `dc7ab6688548d163f9b915f039c205588f9d79f1`
- Target revision: `f2853cd0b84c017394c3a0bb0a7d4740dbecf5f1`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 4 matching paths. skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_commands.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 5 matching paths. skills/do-work/actions/work-heavy-testing-reference.md matched subtree skills
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 4 matching paths. skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_commands.go matched subtree skills/do-work/tools/do-work-cli
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 4 matching paths. skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_commands.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

- **Target revision:** `f2853cd0b84c017394c3a0bb0a7d4740dbecf5f1`
- **Execution revision:** `8706bd79899a811e4539f141e4169c94f786cf1c`
- `do-work-cli-integrations` — exit 0, not skipped, 109 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 35 s, disposition `executed`.
- `updater` — exit 0, not skipped, 25 s, disposition `executed`.
- `installer` — exit 0, not skipped, 40 s, disposition `executed`.

## Timing

Observed 2026-12-26T23:46:13Z to 2026-12-27T00:10:39Z: 24m 26s total, 15m 19s attributed across 5 events, 9m 07s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 14m 14s | 4 |
| builder-work | 1m 05s | 1 |

Slowest stage: builder-work / builder worktree build, 1m 05s, outcome success.
Slowest command: verification-gate / UR-261 full verification, 3m 59s, exit 1, bash (2 argv tokens).
