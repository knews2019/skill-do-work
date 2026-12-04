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
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28091 tokens, `slugged: partial` so no targeted form; matched because it is the satellite of the module this REQ edits.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — 9045 tokens, `slugged: partial`; matched on family `disk-space-blind-spot` (shared resources fill the disk unnoticed).

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: validate-feedback Finding 1, see `do-work/user-requests/UR-204/input.md`*
