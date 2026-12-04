---
id: REQ-783
title: 'Test binaries remove the CLI temp folder they build into'
status: claimed
created_at: 2026-12-04T01:16:09Z
user_request: UR-204
domain: testing
prime_files: []
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_req499_test.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands_test.go]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: false
maintenance: false
claimed_at: 2026-12-04T02:02:00Z
dispatch_at: 2026-12-04T02:11:00Z
builder_handback_at: 2026-12-04T02:16:09Z
route: B
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-04T02:05:23Z
  basis:
    - Route B
    - 4-file write set
    - 4 acceptance criteria
    - async lifecycle behavior
---
# Test Binaries Remove the CLI Temp Folder They Build Into

## What

When a do-work-cli test binary builds the CLI into its own temp folder, it removes that folder when the test binary exits, pass or fail. This applies to the lifecycleadvance, nextselection and finalization packages.

## Why

Each leaking helper leaves a 19 MB folder in `$TMPDIR` per test run. On 2026-12-04 the maintainer's temp folder held 55 such folders (31 `advance-cli-test-*`, 24 `do-work-cli-test-*`), about 1.0 GB, all created within about three hours. Parallel builder worktrees and repeated gate runs multiply the leak.

## Context

- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go:382` (`advanceCLIBinary`) calls `os.MkdirTemp("", "advance-cli-test-*")`. The package has no `TestMain`. Its callers (lines 283, 303, 362) are not gated on `DO_WORK_HEAVY_TESTS`, so every ordinary `go test ./...` leaks one folder.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go:22` (`testCLIBinary`) calls `os.MkdirTemp("", "do-work-cli-test-*")`. The package has no `TestMain`. Callers are heavy-only.
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req499_test.go:30` (`testCLIBinary`) does the same. The package's `TestMain` in `finalization_commands_test.go:147-186` removes its three template folders after `m.Run()` but not this one.
- The pattern to copy already ships: `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go:618-631` records the folder in `builtTestCLIBinaryDir` and removes it in `TestMain` after `m.Run()` (REQ-607, build the test CLI once per test binary in suiteinstall). No `suiteinstall-cli-test-*` folders were found on disk.
- The binary is shared across tests through `sync.Once`, so `t.TempDir()` does not fit; removal belongs after `m.Run()`.
- Validate-feedback provenance: Finding 1, source: pasted text. Verbatim claim: "do-work-cli tests leak a 19 MB temp folder per run (advance-cli-test-*, do-work-cli-test-*)". Severity: none given. Surface-cost: N/A, direct fix. Remedy: when a test binary builds the CLI into its own temp folder, remove that folder when the test binary exits, pass or fail, in lifecycleadvance, nextselection and finalization.
- Fold-first scan: no pending or pending-answers REQ in any UR shares this root cause (the only queued candidate, REQ-780, routes old-request removal to retire).
- Out of scope: deleting the folders already leaked. That is a one-time operator cleanup, not code.

## Builder Guidance

Copy the suiteinstall shape: keep the folder path in a package variable and remove it after `m.Run()`. Adding the removal to finalization's existing `TestMain` is enough there. A shared helper package across the three is the builder's call, but only if it is smaller than three local copies.

## Red-Green Proof

**RED prompt/case:** From `skills/do-work/tools/do-work-cli`, run `T=$(mktemp -d); TMPDIR=$T go test ./internal/lifecycleadvance/; ls $T`.
**Why RED now:** `ls` lists an `advance-cli-test-*` folder holding a 19 MB `do-work-cli` binary after the test binary exits.
**GREEN when:** The same probe lists no `advance-cli-test-*` folder, and `T=$(mktemp -d); TMPDIR=$T DO_WORK_HEAVY_TESTS=1 go test ./internal/nextselection/ ./internal/finalization/; ls $T` lists no `do-work-cli-test-*` folder. Both hold whether the tests pass or fail.
**Validation:** The focused baseline at `3b0ad00c` passed five existing tests in 4.32 seconds and found one `advance-cli-test-*` and two `do-work-cli-test-*` directories after the processes exited. The definitive post-exit tests are specified in D-03.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28252 tokens, `slugged: partial`. Matches `fixture-cost-is-subprocess-spawning`, `shipped-module-test-self-containment`, and `assertion-passes-when-feature-is-dead`.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — 9315 tokens, `slugged: partial`. Matches `disk-space-blind-spot`.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: validate-feedback Finding 1, see `do-work/user-requests/UR-204/input.md`*

## Triage

**Route: B** - Medium

**Reasoning:** The three CLI builders and the teardown pattern are identified. The module-wide audit has to resolve the full scope, and the proof has to observe real test-process exit for both statuses.

**Planning:** Not required

## Decisions

- **D-01 — DECIDE & STATE.** Keep cleanup package-local and follow suiteinstall's explicit post-`m.Run()` teardown. Record each successfully created path before any later operation can fail.
- **D-02 — DECIDE & STATE.** Include finalization's two lazily prepared repository templates in the same four-file scope. They already have post-run teardown, but fixture seeding can fail before the teardown knows their paths.
- **D-03 — DECIDE & STATE.** Name the regressions `TestAdvanceCLIBinaryTempDirCleanup`, `TestNextSelectionCLIBinaryTempDirCleanup`, and `TestFinalizationSharedTempDirCleanup`. Re-exec the current package test binary in a fresh private temp directory for each outcome and assert the resulting process status and residue. Keep the nextselection and finalization binary builds under the existing heavy-test opt-in. The focused probe enables that opt-in explicitly.
- **D-04 — DECIDE & STATE.** Redirect lifecycle timing events into private scratch and retain the output in this REQ's run files. The recorder normally writes into Git's common directory, outside the pre-dispatch write boundary. Use the actual planning span in the brief because its timing event was appended after the exploration event.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Source pointers verified on main at `3b0ad00c`. Paths below are relative to the CLI module.

| Candidate | Allocation and exit ownership |
| --- | --- |
| `internal/lifecycleadvance/advance_commands_test.go:379-396` | `advanceCLIBinary` allocates `advance-cli-test-*` at line 382. Calls at 283, 303 and 362 are reachable in ordinary runs. The package has no `TestMain`. |
| `internal/nextselection/next_commands_test.go:19-39` | `testCLIBinary` allocates `do-work-cli-test-*` at line 22. Its four callers at 53, 83, 114 and 161 are heavy-only. The package has no `TestMain`. |
| `internal/finalization/finalization_req499_test.go:21-46,460-492` | The heavy public recovery test calls `testCLIBinary` via `runPublicFinalizationCommand`. The allocation at line 30 has no cleanup in the existing `TestMain` at `finalization_commands_test.go:147-186`. |
| `internal/finalization/finalization_commands_test.go:188-228` | The two lazy repository templates are removed by `TestMain` when their globals are set. Both allocate before seeding, and a seeding failure such as `git add` can call `t.Fatalf` before the path is assigned at 199 or 224. Register both roots immediately after allocation and let `TestMain` remove partially built templates too. |
| `internal/finalization/finalization_commands_test.go:147-186` | The primary template is removed on startup failure after allocation and after `m.Run()` for either status. |
| `internal/suiteinstall/suite_commands_test.go:619-658` | REQ-607's pattern. The path is stored at 647 before build and removed at 629 after `m.Run()`. The original Context range ends before the allocation. |
| `internal/publication/publication_commands_test.go:355-372` | The shared parent is removed on setup failure and after `m.Run()` regardless of status. |
| `internal/corehelpers/commands_test.go:211-217` and `cmd/do-work-cli/gate_evidence_integration_test.go:15-19` | Each build uses an individual test's `t.TempDir()` and has no binary-wide owner. |

Audit condition: enumerate module-wide temp allocation, one-time/shared helpers, test entry points, and CLI build commands, then trace each test-owned shared directory from successful allocation through setup failures and process exit. The other test `sync.Once` uses, in suiteinstall's transaction test and toolboxcommands' gallery feedback test, coordinate events or stop functions without directory allocation. No other test-owned shared `os.MkdirTemp` allocation matched. Repeat the condition scan after implementing.

Lessons consulted: REQ-607's Lessons Learned (per-binary lifetime and removal after `m.Run()`), REQ-609's Lessons Learned (preserve template copying), REQ-506's Lessons Learned (make teardown proof fail with cleanup absent), REQ-505's Lessons Learned (cover all entry paths), and REQ-503's Lessons Learned (classifier evidence boundaries). The REQ-574 implementation and archived verification explain the per-file test budget and shared fixtures. The lesson index yielded no fitting required entry. Focused reading of the budget-dropped families informs the private temp directory, real execution markers, and runtime check.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go` — own the shared binary directory and add its subprocess regression.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go` — own the shared binary directory and add its subprocess regression.
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req499_test.go` — retain the shared CLI directory as soon as it is created.
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands_test.go` — remove the CLI directory in the existing teardown, register lazy fixture paths before seeding, and add subprocess regressions.

**Files I will NOT touch:** Suiteinstall's working reference pattern and the other covered test owners. The integrator owns release metadata. Previously leaked directories are outside this request.

**Acceptance criteria (restated from REQ):**
- [ ] Each affected package builds the real CLI inside its own private test temp root and removes the binary's directory after an ordinary passing test exit.
- [ ] Each affected package removes that directory after a deliberate test failure and preserves the nonzero exit status.
- [ ] A failure while populating either shared finalization template leaves no partially built template after the test process exits.
- [ ] A module-wide audit accounts for every shared test allocation meeting the condition. Existing focused tests still pass, and the nextselection and finalization CLI builds remain opt-in for ordinary test runs.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `f496786a` (main HEAD; REQ-776 released as 0.335.14 at `139588c2`; REQ-780's integrator may merge prose beside this REQ); only claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-783-preflight-probe.sh`: five existing tests in lifecycleadvance, nextselection and finalization, 4.3s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (153s) at `e1205c24` (REQ-776's final merge, run by its integrator from `.git/work-run-2026-12-03-222020/drain-head`, stage reuse off). HEAD moved after that gate by REQ-776's finalization and run records only.
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*
