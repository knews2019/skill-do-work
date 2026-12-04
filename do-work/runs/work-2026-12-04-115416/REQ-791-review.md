## Review: REQ-791

**Approve** — REQ-791 (stale-run sweep deleting mixed tracked/untracked runs) resolves the listing/sweep contradiction safely, keeps existing guarantees green, and stays in its 3-file scope.
Route B | `9a84e997..9247ac30` (merge `9247ac30`)

### Required Checks (a)–(e)

- **(a) One shared check — PASS.** Listing (`EvaluateStaleRuns`/`StaleRunReports`) and sweep (`ApplyPlan`/`revalidateStaleRun`) call `evaluateStaleRun` → `classifyStaleRunFiles` (`git ls-files -z` + `gittransaction.PreflightTargets`). Shapes checked:
  - *Symlink/special*: held by `inventoryRunTree`. *Empty dir*: empty root held; nested empty dir removed by `removeStaleRunDirectories`.
  - *Deleted tracked file*: unstaged ` D` fails `PreflightTargets` (held); staged `git rm` disappears from both `ls-files` and `inventory`, so both accept remaining files. *Staged add*: `ls-files` lists it, `PreflightTargets` (`A `) holds it.
  - *Non-Git repo*: `ls-files` fails (held). *Nested Git subdir*: tracked/mixed hit `resolveRepositoryRoot` mismatch (held); wholly untracked skip `PreflightTargets` (`len(trackedFiles)==0`), so both accept them (no disagreement, drops pre-REQ-791 nested-root refusal — Minor).
  - *Tracked-only / untracked-only*: split via `splitStaleRunGroup`, agree. *Duplicate group code*: checked at `cleanup_apply.go:48-51` before `group.StaleRun != nil` (`:52`). *Skipped `existingDestination`*: safe (`AddStaleRunSweeps` emits only `OperationDelete`, empty `DestinationPath`).

- **(b) Data safety — PASS.** Order (`cleanup_apply.go:113-236`, `cleanup_stale_runs.go:445-501`): (1) `revalidateStaleRun`; (2) `ExecuteTransaction` deletes tracked files; (3) `staleRunRemainderDifference` checks planned inventory minus tracked files (`inventoryDifference:428` ignores dir mtime via `!entry.isDirectory`); (4) untracked files and dirs removed. Temp-repo check verified `git restore --source=HEAD --staged --worktree -- do-work/runs/run-a` exits 0, restores unstaged tracked deletions (and emptied leaf dirs), and keeps untracked/ignored files intact. On transaction failure (`cleanup_apply.go:171-193`), `staleScratchGroups` get `"not applied"` and `ApplyPlan` returns before `applyStaleRunScratch`, deleting nothing untracked.

- **(c) Entry-path sweep — PASS.** Only `cleanup` (`handleCleanup`, `cleanup_commands.go:28`, via `cmd/do-work-cli/main.go:34`) reaches `EvaluateStaleRuns`, `AddStaleRunSweeps`, `ApplyPlan`, `StaleRunReports` (`retire`/`worktree`/`show` do not). Callers: `evaluateStaleRun` (`EvaluateStaleRuns`, `revalidateStaleRun`); `classifyStaleRunFiles` (`evaluateStaleRun`); `revalidateStaleRun`/`applyStaleRunScratch`/`removeTrackedStaleRunDirectories`/`splitStaleRunGroup` (`ApplyPlan`); `staleRunRemainderDifference` (`applyStaleRunScratch`). `--dry-run` lists only; `--sweep-stale-runs` sweeps; `--dry-run --sweep-stale-runs` mutates nothing and `markStaleRunChanges` (`:199-200`) labels tracked `"planned stale-run deletion"` and untracked `"planned non-rollback stale-run deletion"`; `--commit --sweep-stale-runs` fails at `parseCommandOptions:106`; direct `ApplyPlan` with `Commit: true` refuses untracked/mixed at `:105-108` (D-13).

- **(d) Deleted REQ-781 subtest & regressions — PASS.** `"mixed tracked and untracked run is refused intact"` pinned only the old bug; sweeping independent `run-c` on `run-a` refusal stays covered in `TestCleanupRevalidatesStaleRunsBeforeDeletion`, `TestCleanupMixedStaleRunRefusesLateUntrackedChange`, and `TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt`. All 4 REQ-781 tests and `TestConsumedUntrackedRunCommitRefusesScratchOnlyAndMixedDeletion` pass.

- **(e) Anti-bloat & D-08 tests — PASS.** 0 new files, 0 new flags/options, 0 decorative tests. Unnamed additions: 2 production helpers (`splitStaleRunGroup`, `staleRunRemainderDifference`), 2 test helpers + 1 const (`newMixedStaleRunFixture`, `changeDetails`, `mixedRunHandback`), and 1 earned subtest (`"untracked file committed"`, D-15). All 3 D-08 tests exist and pass: `TestCleanupSweepsMixedTrackedAndUntrackedStaleRun`, `TestCleanupMixedStaleRunRefusesLateUntrackedChange`, `TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt`.

### Acceptance & Suggested Testing
**Pass** (Implementation + Integration): `go vet ./internal/cleanup/...`, `go test -count=1 ./internal/cleanup/...` (30.2s), targeted `TestCleanup` + consumed-scratch `-v` (12.8s), read-only `cleanup --dry-run` on ROOT, temp-repo `git restore` check.
- Live acceptance (unassessed): post-archive `cleanup --dry-run` then `--sweep-stale-runs` on `work-2026-09-05-170800`, `-182000`, `-183500`.
- Edge case: direct `ApplyPlan` `Commit: true` stale-run test (D-13) and mixed `--dry-run --sweep-stale-runs` label test.

## Review

**Overall: 97%** | 2026-12-04T12:24:43Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 94% |
| Test Adequacy | 94% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None
**Minor findings:**
- `cleanup_stale_runs.go:278-280`: skipping `PreflightTargets` on `len(trackedFiles)==0` lets wholly untracked stale runs in a nested Git subdir bypass `resolveRepositoryRoot` — impact-negligible → report only
- `cleanup_apply.go:105-108`: D-13 direct `ApplyPlan` commit guard lacks a direct test; wholly tracked stale runs under `Commit: true` with a dirty index fail at transaction level (`CLEANUP-TRANSACTION-DIRTY_INDEX`) — impact-negligible → report only
- Nit (`cleanup_apply.go:181,199`, pre-existing REQ-781): on rollback, tracked stale-run paths label `"rolled back consumed scratch deletion"` — impact-negligible → report only

**Acceptance:** Pass — Implementation and Integration verified (`internal/cleanup` suite, `go vet`, ROOT dry-run, `git restore`); live sweep unassessed
**Restatement sweep:** nothing redefined
**Suggested testing:** 2 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
