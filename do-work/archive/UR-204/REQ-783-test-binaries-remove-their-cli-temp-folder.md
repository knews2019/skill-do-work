---
id: REQ-783
title: 'Test binaries remove the CLI temp folder they build into'
status: completed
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
integration_at: 2026-12-04T02:30:00Z
commit: 4aca8b59c49dcd74392c004194fd299440bf67d7
kb_status: pending
review_at: 2026-12-04T02:39:54Z
heavy_verified_at: 2026-12-04T02:39:54Z
heavy_verified_revision: 4aca8b59c49dcd74392c004194fd299440bf67d7
completed_at: 2026-12-04T02:40:37Z
release_at: 2026-12-04T02:40:37Z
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
- [x] **[PLAN]:** Follow suiteinstall's record-then-remove-after-`m.Run()` pattern; prove it by re-executing the test binary with a private TMPDIR (from the builder hand-back).
- [x] **[APPLY]:** RED commit `f437e65a` with tests only, then GREEN `473c1d16` with cleanup only (from the builder hand-back).
- [x] **[UNIFY]:** `git diff --stat main...HEAD` = the four Scope files, +361/-7; no debug output; `go vet` and `gofmt -l` clean; nothing outside Scope staged (from the builder hand-back).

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

*From the builder hand-back:*

- **D-05 — DECIDE & STATE.** Finalization uses one mutex-guarded registry of roots (CLI folder plus both templates) instead of assigning the template path variables early. Value: tests never read a half-built template through `semanticLegacyTemplateRoot` or `plannedFinalizationTemplateRoot`, because a `t.Fatalf` inside `sync.Once` still marks the Once done. Risk: low; registration is one call per allocation. The now-redundant `RemoveAll` on copy failure was removed.
- **D-06 — DECIDE & STATE.** The three parents use local copies of the child-run logic instead of a shared helper package (D-01). Value: no new package, each copy about 30 lines. Risk: three copies can drift.
- **D-07 — DECIDE & STATE.** Child "built under the private root" check compares `EvalSymlinks` of the binary's grandparent with `TMPDIR`, because macOS maps `/var` to `/private/var`. Risk: none.
- **D-08 — DECIDE & STATE.** The advance parent test is not heavy-gated: its builder already runs in ordinary runs (REQ's context). It adds two cached CLI builds (about 0.4s each).
- Brief difference: brief said the finalization setup-fail rows run before `go build`. They skip the CLI build on purpose so `GIT_CONFIG_COUNT=invalid` cannot break `go build`'s VCS stamping. No other brief/code mismatch found; line numbers matched.

*Integrator:*

- **D-09 — DECIDE & STATE.** The builder-work timing event is not recorded. `record-timing-event` ends the span when it is called, and the builder handed back at 02:16Z while the integrator started at 02:29Z, so a late call would add 13 minutes of queue wait to the builder span. Risk: the `## Timing` fold has no builder-work row.
- **D-10 — DECIDE & STATE.** Brief point 2: the new tests stay where the builder put them. The ordinary advance regression adds 0.62 s (integrator run); the nextselection and finalization regressions are heavy-only and take 0.64 s and 0.85 s. Value: the leak check runs in every ordinary run of the one package whose leak happened in ordinary runs. Risk: none at this cost; if the gate's per-file budget fails on `advance_commands_test.go`, gate the parent behind the heavy opt-in.
- **D-11 — DECIDE & STATE.** The verification-gate (gate run) and review timing events are not recorded: each span had already ended when the integrator reached the recording step, and a late call would stretch it. The hand-back merge and the heavy drain were recorded in the call that ended them. Risk: the `## Timing` fold lacks those two rows.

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

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go` (modified) — records advanceCLIBinaryDir right after os.MkdirTemp; a new TestMain removes it after m.Run() and exits with the run status; new TestAdvanceCLIBinaryTempDirCleanup (rows pass, fail; ordinary runs).
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go` (modified) — records cliBinaryDir after MkdirTemp; new TestMain with the same removal; new TestNextSelectionCLIBinaryTempDirCleanup (rows pass, fail; parent heavy-gated).
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands_test.go` (modified) — a mutex-guarded root registry (registerFinalizationTempRoot); both lazy templates register right after MkdirTemp; the existing TestMain removes every registered root after m.Run(); new TestFinalizationSharedTempDirCleanup (rows pass, fail, semantic-setup-fail, planned-setup-fail; parent heavy-gated).
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req499_test.go` (modified) — testCLIBinary registers its folder right after MkdirTemp.

**What was done:** each of the three test binaries that builds the CLI into a shared os.MkdirTemp folder now removes that folder after m.Run(), whatever the exit status. Finalization's two lazy repository templates are registered before seeding, so a failing git add no longer leaves a half-built template. Each package gained a regression that re-runs its own test binary against a private TMPDIR for a passing and a failing child and requires the private root to be empty after the child exits.

Builder: Claude Sonnet 5.5 (high), T3 delegate. RED f437e65a, GREEN 473c1d16, merged as 4aca8b59 (pre f4d33acc). 4 files, +361/-7, test files only.

## Discovered Tasks

none (from the builder hand-back). Repeat audit: every non-`t.TempDir()` test-owned `os.MkdirTemp` in the module is accounted for: the three CLI folders and two templates (fixed), suiteinstall's CLI folder and publication's template parent (already cleaned after `m.Run()`), finalization's primary template (cleaned on startup failure and after `m.Run()`).

## Qualification

**Gate records:** `advance --diff-range f4d33acc..4aca8b59` → `qualify` satisfied (no debug artifacts) and `scope-drift` satisfied. The first call refused with QUALIFY-CLAIMED-PATH-MISSING and SCOPE-UNDECLARED-TOUCH because the Implementation Summary backticked Go identifiers (TestMain, m.Run() and others), which the classifier reads as paths; the identifiers were unbackticked, nothing else changed. No `do-work/`, `CHANGELOG.md` or `VERSION` hunks in the project diff.

**Requirement trace (read against the merged files and re-run by the integrator from `git archive` copies of RED `f437e65a` and merge `4aca8b59`, each with a private TMPDIR):**
- "Each affected package builds the real CLI inside its own private test temp root and removes the binary's directory after an ordinary passing test exit": lifecycleadvance and nextselection each gained a TestMain that removes the recorded folder after m.Run(); finalization's existing TestMain removes every registered root. The pass rows of all three regressions build the CLI under the private root (grandparent check, D-07) and pass at the merge; at RED they fail with `temp entries left after the test binary exited with status 0: [advance-cli-test-…]` / `[do-work-cli-test-…]`.
- "Removes that directory after a deliberate test failure and preserves the nonzero exit status": each fail row requires child status 1 plus the intentional-failure marker and an empty root; RED fails with `status 1: [...]`, merge passes.
- "A failure while populating either shared finalization template leaves no partially built template": the semantic-setup-fail and planned-setup-fail rows break git with `GIT_CONFIG_COUNT=invalid` and require the `git [add .]` marker; RED leaves `finalization-semantic-legacy-template-…` and `finalization-planned-template-…`, merge leaves nothing. Both templates register right after MkdirTemp (`finalization_commands_test.go` initSemanticLegacyTemplate / initPlannedFinalizationTemplate).
- "Module-wide audit; focused tests pass; nextselection and finalization CLI builds stay opt-in": the nextselection and finalization parents skip unless `DO_WORK_HEAVY_TESTS=1`; the advance parent runs in ordinary runs (D-08) and adds 0.62 s to an ordinary `lifecycleadvance` run (integrator measurement: two rows at 0.32 s and 0.30 s), so brief point 2's heavy opt-in is not needed (D-10). The module-wide audit is repeated by the reviewer (brief point 3c).

**Scope:** the builder touched exactly the four write-set files (+361/-7, `git diff --stat f4d33acc..4aca8b59`); all are `_test.go` files.

## Testing

**Tests run:** repository gate `bash _dev/tests/maintainer-verify.sh` at merge `4aca8b59` in the shared detached checkout (stage reuse off): exit 0, 155 s, load 3.47 at start. Slowest do-work-cli file in the gate: `internal/finalization/finalization_recovery_test.go` 18.70 s (under the 30 s budget); `advance_commands_test.go` did not approach it. Recorded with `advance --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-03-222020/REQ-783-probe.sh` → `green-gate` satisfied, probe PASS (11 required checks).
**Result:** ✓ green.
**Red-green validation (integrator re-run, private TMPDIR, `git archive` copies):** at RED `f437e65a` all 8 rows fail with `temp entries left after the test binary exited with status 0|1: [advance-cli-test-…]`, `[do-work-cli-test-…]`, `[finalization-semantic-legacy-template-…]`, `[finalization-planned-template-…]`; at merge `4aca8b59` all 8 pass and the private root is empty. Ordinary cost: TestAdvanceCLIBinaryTempDirCleanup 0.62 s; heavy-only: TestNextSelectionCLIBinaryTempDirCleanup 0.64 s, TestFinalizationSharedTempDirCleanup 0.85 s.
**New tests:** TestAdvanceCLIBinaryTempDirCleanup (`skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go`), TestNextSelectionCLIBinaryTempDirCleanup (`skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go`), TestFinalizationSharedTempDirCleanup (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands_test.go`).
**Heavy verification plan:** range `f4d33acc3af384ca0b6d61d9ed26b7d22ce4959b..4aca8b59c49dcd74392c004194fd299440bf67d7`; lanes do-work-cli-integrations, staged-skills, updater, installer (each `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>`; reason: the four changed files match the lanes' `skills/do-work/tools/do-work-cli` or `skills` subtree).

## Review

**Overall: 100%** | 2026-12-04T02:39:54Z
**Verdict:** Approve

Reviewer: Gemini 4 Neon (high), T3 delegate, read-only; report `do-work/runs/work-2026-12-03-222020/REQ-783-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings:** None
**Minor findings:** None
**Brief checks:** (a) every shared folder in the three packages is recorded right after MkdirTemp and removed after m.Run() for any status; finalization's primary template is also removed on setup failure before m.Run(). (b) registerFinalizationTempRoot only appends; lazyFinalizationTempRoots is read only in TestMain after m.Run(), so no running test loses a folder. (c) module-wide audit: every non-t.TempDir test MkdirTemp has an exit owner; the integrator repeated the grep and found the same eight allocations (three CLI folders and two templates fixed here, suiteinstall's CLI folder, publication's template parent, finalization's primary template). (d) RED fails at `f437e65a` (reviewer and integrator both saw it).
**Anti-bloat:** 0 extra files, options or decorative tests. Unnamed helpers (registerFinalizationTempRoot, lazyFinalizationTempRoots, requireUnderPrivateRoot, three child runners) are each used. The ~30 duplicated lines per package (D-06) were judged acceptable.
**Integrator verification:** the 100% score is an opinion; each claim above was checked against the diff and the integrator's own RED/GREEN runs. No finding was rejected because none was raised.
**Restatement sweep:** this REQ only: nothing in `skills/` or `_dev/primes/` restates how test binaries clean their temp folders.
**Lessons check (brief point 4):** REQ-607's (per-binary singletons use os.MkdirTemp and clean up in TestMain) is the pattern this REQ applies. REQ-506's (break the cleanup on purpose and confirm the test fails) is met by the RED run. REQ-609's (remove .git before os.CopyFS onto an initialized template) does not apply: the templates copy into a fresh MkdirTemp folder.
**Follow-ups created:** None

## Heavy Verification Plan

- Base: `f4d33acc3af384ca0b6d61d9ed26b7d22ce4959b`; target: `4aca8b59c49dcd74392c004194fd299440bf67d7`.
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the four changed files match subtree `skills/do-work/tools/do-work-cli`.
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the four changed files match subtree `skills`.
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — subtree `skills/do-work/tools/do-work-cli`.
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — subtree `skills/do-work/tools/do-work-cli`.

## Heavy Verification Result

- Target `4aca8b59c49dcd74392c004194fd299440bf67d7`, execution revision `4aca8b59c49dcd74392c004194fd299440bf67d7` (shared detached checkout, `QUEUE_KANBAN_BROWSER` set, no `HEAVY-RUN-LANE-SKIPPED`).
- do-work-cli-integrations: executed, exit 0, 75 s.
- staged-skills: executed, exit 0, 33 s.
- updater: executed, exit 0, 72 s.
- installer: executed, exit 0, 30 s.

## Lessons Learned

**What worked:**
- Re-running the package's own test binary (os.Executable with a -test.run filter and an env row marker) against a private TMPDIR observes the real process exit, so the check sees what TestMain does after m.Run(); the RED commit proved each row fails without the cleanup.
- A registry filled right after MkdirTemp, read only after m.Run(), covers a sync.Once fixture whose seeding can t.Fatal, without publishing a half-built path to tests.

**What didn't:**
- The first qualify pass refused because Go identifiers in the Implementation Summary were backticked; the classifier reads every backticked word there as a path.

**Worth knowing:**
- When a test binary shares a temp folder through sync.Once, record the path before any step that can t.Fatal and remove it after m.Run(); t.TempDir() is per test and cannot own it.

## Orientation

do-work-cli test packages that build the CLI once per test binary (lifecycleadvance, nextselection, finalization, suiteinstall) own that folder in TestMain and remove it after m.Run().

## Timing

Observed 2026-12-04T02:29:56Z to 2026-12-04T02:39:00Z: 9m 04s total, 3m 36s attributed across 2 events, 5m 28s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 3m 32s | 1 |
| handback-merge | 4s | 1 |

Slowest stage: verification-gate / heavy drain, 3m 32s, outcome success.
