# Review: REQ-781 (cleanup lists and sweeps stale run directories)

**Approve with follow-ups** — Pass 4 stale detection, explicit `--sweep-stale-runs` gating, and pre-delete revalidation work and pass all tests, but `CLEANUP-STALE-RUN` puts the destructive sweep flag into `next_argv` where agents follow commands literally (critical finding **I1**).
Route B | `4a08cef8..c00156cc`

## What's built
- `do-work-cli cleanup` evaluates non-consumed directories under `do-work/runs/` for staleness (manifest REQ IDs all uniquely archived and stopped, no queue/working reference, no `CHECKPOINT.md` claim, 14 days idle, all inputs readable) and reports each stale run with byte size and reason without changing exit status.
- Deletion runs only with `--sweep-stale-runs` (refused beside `--commit`, read-only with `--dry-run`) and revalidates eligibility and file/directory inventory right before removal.
- What is broken: `CLEANUP-STALE-RUN` emits `next_argv: ["do-work-cli", "cleanup", "--sweep-stale-runs"]`, violating the suite's `destructive-next-argv` rule and user-consent boundary.

## Required Checks

### 1. Consent and `next_argv` (D-12) — CRITICAL FINDING (I1)
- **Can an agent or loop sweep stale runs without user consent?** **Yes.**
- `cleanup_stale_runs.go:444-452` builds `CLEANUP-STALE-RUN` with `SeverityInfo`, `Fixability: FixabilityManual`, `AutomationStopReason: "deleting stale run scratch needs the user's explicit --sweep-stale-runs consent"`, and `NextArgv: []string{"do-work-cli", "cleanup", "--sweep-stale-runs"}`.
- `cleanup_commands.go:58` appends these findings after `result.Outcome` is finalized (`OutcomeSuccess`). `NormalizeResult` (`result_model.go:1115-1125`) strips a self-referencing `NextArgv` only when `Outcome == OutcomeRefused || Fixability == FixabilityRefused`. That clears `NextArgv` on `BLANKED-RECORD-REQUIRES-CONSENT` (`cleanup_git.go:136-139`) and `WORKTREE-REQUIRES-CONSENT` (`cleanup_git.go:278-281`), but **does not** strip `CLEANUP-STALE-RUN`. A live `cleanup --dry-run --format json` on this repo confirmed `"next_argv": ["do-work-cli", "cleanup", "--sweep-stale-runs"]` is emitted verbatim (and `renderText` prints `next: do-work-cli cleanup --sweep-stale-runs` at `result_model.go:1217-1219`).
- **Consumer check:** No Go code in the CLI (`advance`, `recover`, `checkpoint`, `doctor`, `finalization`) executes `cleanup`'s `next_argv`, and the end-of-loop prose (`actions/work-finalization-reference.md:23`) invokes `cleanup` without `--sweep-stale-runs`. However, agents and resuming sessions follow `next_argv` literally even when `fixability` is `manual` and `automation_stop_reason` warns against it — that exact failure caused `[family: destructive-next-argv]` in REQ-629 (handoff resume keeps claims; `lessons-do-work-cli.md:145`, `recovery_commands.go:98-104`, `run_status.go:358-364`, `actions/status.md:79`), and `actions/forensics.md:54` treats `next_argv` as the actionable remedy. Because `--sweep-stale-runs` has no per-run target token and deletes untracked scratch without rollback, one literal replay permanently deletes every eligible stale run without user consent.
- **Fix (I1):** drop the argv from `next_argv` and name the command only in the message (`automation_stop_reason`), and assert `len(finding.NextArgv) == 0` in `TestCleanupReportsStaleRunsWithoutDeleting`.

### 2. Entry-Path Sweep
Every code and prose path that deletes `do-work/runs/` directories:
1. **CLI exact-`consumed` Pass 4 (`cleanup_plan.go:182-192`):** emits `SWEEP-RUN-<name>`. Clean tracked runs delete via `gittransaction` + `applyOperation(OperationDelete)` (`cleanup_apply.go:290-294`) + `removeEmptySourceDirectories` (`cleanup_apply.go:215`). Wholly untracked runs route through `isUntrackedConsumedScratch` (`cleanup_apply.go:58,481-497`) to `applyConsumedScratch` (`cleanup_apply.go:499-552`). Existing exact-`consumed` sweep; unchanged.
2. **CLI stale-run Pass 4 (`cleanup_commands.go:37-40`):** `AddStaleRunSweeps` is called only when `options.sweepStaleRuns` is true (`--sweep-stale-runs`). `--commit --sweep-stale-runs` fails in `parseCommandOptions` (`cleanup_commands.go:95-97`). Clean tracked stale runs revalidate when `!options.DryRun` (`cleanup_apply.go:98-106`), delete via `gittransaction`, then remove empty dirs via `removeTrackedStaleRunDirectories` (`cleanup_apply.go:216`). Wholly untracked stale runs route to `staleScratchGroups` (`cleanup_apply.go:93-95`) and call `applyStaleRunScratch` only when `!options.DryRun` (`cleanup_apply.go:200-213`). Mixed tracked/untracked runs fail `isUntrackedConsumedScratch` and are refused intact. No other Go package or shipped script under `skills/` deletes `do-work/runs/`.
3. **Direct Go `ApplyPlan` gap (M3):** `ApplyPlan` itself guards untracked stale groups against `Commit: true` at `cleanup_apply.go:59-61` (using `consumedScratchCommitRefusedFinding`), but does not reject a tracked stale group if a Go caller constructs a plan and sets `ApplyOptions{Commit: true}` directly. No CLI path reaches this.
4. **Shipped action and crew prose:** `actions/cleanup.md` and `docs/cleanup-guide.md` honour `--sweep-stale-runs` and forbid automatic stale deletion. Fan-out owner self-deletion after `Status: consumed` (`actions/code-review.md:334`, `crew-members/background-agents.md:66-83`) is unchanged. However, three `background-agents.md` copies still state `"Cleanup may delete only consumed runs."` (restatement drift **I2**).

### 3. D-11 Untested Paths (Read-Through Verification)
1. **File tracked between preflight and deletion (`cleanup_stale_runs.go:324-332`):** **Obviously correct by reading.** `revalidateStaleRun(..., requireUntracked: true)` calls `cleanupGit(ctx, repositoryRoot, "ls-files", "--", planned.RunDirectory)` using `-C <repo> --literal-pathspecs` (`cleanup_git.go:399-412`). Any Git error fails closed; any tracked or staged path under `planned.RunDirectory` produces non-empty output starting with `do-work/`, failing `strings.TrimSpace(trackedPaths) != ""` and returning `"the run gained tracked paths after planning"` before any `Remove` runs (`cleanup_stale_runs.go:376-380`).
2. **Partial-removal risk label `STALE-RUN-SCRATCH-DELETE-RISK` (`cleanup_stale_runs.go:364-393`, `cleanup_apply.go:200-213`):** **Obviously correct by reading.** Every group starts as `"not applied"`; refused groups record `refusals` and `"not applied: refused at final revalidation"`; before the first file removal, the active group is labeled `"partial non-rollback stale-run deletion requires verification"`; completed groups become `"applied non-rollback stale-run deletion"`. Any `Remove` error returns immediately, `cleanup_apply.go:203-212` applies each group's exact state to `result.Changes`, sets `result.Outcome = resultmodel.OutcomeRisk`, and emits `STALE-RUN-SCRATCH-DELETE-RISK` with read-only `NextArgv: ["do-work-cli", "cleanup", "--dry-run"]`. (Tiny quirk: an `os.OpenRoot` failure at line 370 before any removal also emits this risk code while labeling all groups `"not applied"`.)

### 4. Requirements Trace and Probe Verification
- **Stale condition (`cleanup_stale_runs.go:28,83-231`):** Delivered — 14-day inclusive idle cutoff across all files and directories (`inventoryRunTree`), never sufficient alone; no queue/working REQ naming the run (`containsWholeName`) or its manifest IDs; every whole `REQ-<digits>` in root `manifest.md` uniquely archived, stopped (`schemanormalization.IsStopped`), undamaged, outside `archive/hold/`; no `CHECKPOINT.md` claim.
- **Unreadable evidence holds (`cleanup_stale_runs.go:87-91,146-175,196-198`):** Delivered — unreadable tree/symlink/special file, unreadable `CHECKPOINT.md`, unreadable `queue/` or `working/` warnings or `ContentBytes == nil`, missing/unreadable `manifest.md`, or manifest with no REQ ID all hold.
- **Report-only default with size and reason (`cleanup_commands.go:37-40,58`, `cleanup_stale_runs.go:434-461`):** Delivered for dry-run and normal calls, except **I1** (`next_argv` carries `--sweep-stale-runs`) and **M2** (post-sweep real run still appends pre-sweep `CLEANUP-STALE-RUN` findings for deleted runs).
- **Explicit flag only (`cleanup_commands.go:38-40,70-71,95-97`):** Delivered — `--sweep-stale-runs` required, `--dry-run` forbids deletion, `--commit` rejected.
- **Revalidation before deletion (`cleanup_stale_runs.go:303-357`, `cleanup_apply.go:100,201`):** Delivered for both tracked and untracked runs (re-runs predicate at planned instant + compares path, kind, `os.SameFile`, size, mtime, plus `git ls-files` for untracked).
- **Exact-`consumed` sweep & no-stale Pass 4 output unchanged (`cleanup_plan.go:182-192`, `cleanup_stale_runs.go:75,435-441`):** Delivered.
- **`actions/cleanup.md` prose (`actions/cleanup.md:16,31,119,127-139,213,296,334`):** Delivered — documents all four conditions, missing manifest, report-only default, `--sweep-stale-runs`, and revalidation.
- **Four probe tests verified by reading and running:**
  - `cd skills/do-work/tools/do-work-cli && go test -v -count=1 -run 'StaleRun|Pass4Output' ./internal/cleanup/` -> **PASS (5.822s)**: `TestCleanupReportsStaleRunsWithoutDeleting` (2 subtests), `TestCleanupSweepsStaleRunsOnlyWithExplicitConsent` (5 subtests), `TestCleanupRevalidatesStaleRunsBeforeDeletion` (6 subtests incl. 5 plan-to-apply mutations), `TestCleanupKeepsPass4OutputWithoutStaleRuns` (2 subtests).
  - Full package tests: `go test -count=1 ./internal/cleanup/... ./internal/repositorymodel/...` -> **PASS** (19.382s, 0.738s). `go vet` -> clean.

### 5. Edited Bullet in `lessons-do-work-cli.md`
- **Partially false against the code (M1).** Line 240 says: *"Entirely untracked Pass 4 run scratch is the sole non-rollback deletion: an exact `Status: consumed` run, or a stale run the user swept with `--sweep-stale-runs`. Immediately before removal, rerun its eligibility and compare its exact inventory, directories included."*
- True for stale runs (`cleanup_stale_runs.go:136,336-357` records and compares directories). **False** for exact-`consumed` runs: `applyConsumedScratch` (`cleanup_apply.go:527-534`) skips directories (`if entry.IsDir() { return nil }`) and compares only regular-file paths (matching `planDirectoryDelete` at `cleanup_plan.go:277-279`).

### 6. Anti-Bloat Audit
- **Files:** 0 unrequested files (all 9 match REQ-781 Scope).
- **Options/flags:** 0 unrequested options (only `--sweep-stale-runs`).
- **Decorative tests:** 0 (exactly the 4 probe-pinned tests from D-05; all 10 test helpers are reused across subtests).
- **Helpers not named by REQ:** `cleanup_stale_runs.go` adds 13 focused functions (`EvaluateStaleRuns`, `evaluateStaleRun`, `inventoryRunTree`, `staleRunHoldReason`, `manifestRequestIDs`, `normalizeRequestID`, `containsWholeName`, `AddStaleRunSweeps`, `revalidateStaleRun`, `inventoryDifference`, `applyStaleRunScratch`, `removeTrackedStaleRunDirectories`, `removeStaleRunDirectories`, `StaleRunReports` — 14 total) plus 1 small 6-line helper `markStaleRunChanges` in `cleanup_apply.go:232-238`. Every helper serves a required behavior; no speculative abstractions or dead code.

---

## Review

**Overall: 60%** | 2026-12-03T23:44:43Z

| Dimension | Score |
|-----------|-------|
| Requirements | 90% |
| Code Quality | 85% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Critical |
| Acceptance | Partial |

**Verdict:** Approve with follow-ups (Critical risk caps overall at 60%; **I1** requires a fix).

**Important findings:**
- **I1:** `cleanup_stale_runs.go:444-452` sets `NextArgv: ["do-work-cli", "cleanup", "--sweep-stale-runs"]` on `CLEANUP-STALE-RUN` (`FixabilityManual`, `OutcomeSuccess`), bypassing `NormalizeResult`'s refusal strip (`result_model.go:1115-1125`) so agents following `next_argv` literally (`lessons-do-work-cli.md:145`) can delete untracked stale runs without consent; fix: drop the argv from `next_argv` and name the command only in the message — `impact-critical` -> fix required
- **I2:** Restatement drift — `skills/{do-work,do-work-knowledge,do-work-toolbox}/crew-members/background-agents.md:74,82,224-225` still say `"Cleanup may delete only consumed runs."`; `repository_model.go:71-72` keeps `"Cleanup consumes only manifests whose exact status is 'consumed'"` above `ContentBytes` — `impact-rule-change` -> report only

**Minor findings:**
- **M1:** `lessons-do-work-cli.md:240` claims both `consumed` and stale untracked deletions compare `"directories included"`; true for stale (`cleanup_stale_runs.go:136,336-357`), false for `consumed` (`cleanup_apply.go:527-534` skips dirs) — `impact-rule-change` -> report only
- **M2:** `cleanup_commands.go:58` appends pre-apply `StaleRunReports` after a real `--sweep-stale-runs`, listing deleted runs as needing consent — `impact-user-visible` -> report only
- **M3:** `cleanup_apply.go:59-61` refuses untracked stale runs under `Commit: true` with a `"consumed scratch"` message and leaves tracked stale runs unguarded in direct Go `ApplyPlan` calls — `impact-negligible` -> report only

**Nit findings:**
- **N1:** `cleanup_stale_runs_test.go` omits unreadable `CHECKPOINT.md`/`queue/`/`working/` hold tests (`cleanup_stale_runs.go:146-157,196-198`); `StaleRunEvaluation` has single-word exported fields `Eligible`/`Reason` (`cleanup_stale_runs.go:45,47`) — `impact-negligible` -> report only

**Acceptance:** Partial — Implementation & Integration verified (`go test` green on 4 probe tests + full `cleanup`/`repositorymodel`, `go vet` clean); Deployment/Live unassessed; live `--dry-run` confirmed **I1**.
**Restatement sweep:** redefined Pass 4 run-directory deletion boundary (`consumed`-only -> `consumed` or stale with `--sweep-stale-runs`)
**Suggested testing:** 2 items (consumer copy dry-run/sweep after **I1** fix; chmod-000 `CHECKPOINT.md`/`queue/`/`working/` hold tests)
**Follow-ups created:** I1 (`impact-critical`, fix required); 5 noncritical findings (I2, M1, M2, M3, N1) report only

*Reviewed by review-work action*
