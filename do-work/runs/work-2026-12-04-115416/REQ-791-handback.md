# REQ-791 hand-back — the stale-run sweep deletes the mixed runs that cleanup lists

Branch `worktree-agent-REQ-791-stale-run-sweep-deletes-mixed-runs`, tip `d04afa41`, base main `81116ef7`. Local only, never pushed.

## Commits

- `0c819bfd` [REQ-791] RED: stale-run sweep must delete the mixed runs the listing offers (tests only)
- `d2bc4a44` [REQ-791] stale-run sweep deletes the mixed runs cleanup lists (GREEN)
- `d04afa41` [REQ-791] pin the tracked-split comparison at final revalidation (one subtest, see D-15)

## Files

All under `skills/do-work/tools/do-work-cli/internal/cleanup/`.

- `cleanup_stale_runs.go`
  - `StaleRunEvaluation` carries `trackedFiles` and `untrackedFiles`.
  - New `classifyStaleRunFiles` (D-04). It runs one `git ls-files -z -- <run>`. Every other regular file in the inventory counts as untracked, ignored or not. It then calls `gittransaction.PreflightTargets(ctx, root, tracked, false)` when the run has tracked files. `evaluateStaleRun` gains `ctx` and calls the helper last. A Git error or a preflight failure makes the run `ReportHeld` with `held: ...`.
  - `EvaluateStaleRuns` keeps its signature and uses `context.Background()` (D-09).
  - `revalidateStaleRun` loses `requireUntracked`. It now compares the planned tracked list with the fresh one ("the run's tracked files changed after planning").
  - New `staleRunRemainderDifference` (D-06 step 3). It compares the tree with the planned inventory minus the tracked files the transaction deleted, using `inventoryDifference`.
  - `applyStaleRunScratch` drops `ctx`. It now removes the untracked part of every stale run after the transaction, and runs step 3 first. When it refuses a run whose tracked files are already deleted, the evidence names the restore command.
  - `removeTrackedStaleRunDirectories` skips runs that have untracked files (D-14).
- `cleanup_apply.go`
  - In `ApplyPlan`, a `StaleRun` group skips the generic per-group preflight and the `isUntrackedConsumedScratch` branch. The duplicate-code check still runs first.
  - The group is then routed by `splitStaleRunGroup` (new). Its tracked part goes to `eligibleGroups` plus `staleTrackedGroups`. Its untracked part goes to `staleScratchGroups`.
  - The full revalidation runs for each stale group before the transaction, outside `--dry-run`.
  - Under `Commit`, a stale group with untracked files is refused (D-13).
  - `isUntrackedConsumedScratch` now serves exact-consumed scratch only.
- `cleanup_stale_runs_test.go`
  - Three new tests (D-08) and the helpers `newMixedStaleRunFixture` and `changeDetails`.
  - The subtest "mixed tracked and untracked run is refused intact" is deleted (D-07).

## Scope changes

- The work used three commits, not two. The third commit adds one subtest to `TestCleanupMixedStaleRunRefusesLateUntrackedChange`, in a file inside Scope (D-15). No file outside Scope changed.

## Red-green evidence

RED: the three tests at `0c819bfd` against the untouched code. Output excerpt; the full output is in the scratch file `red.txt`.

- `TestCleanupSweepsMixedTrackedAndUntrackedStaleRun`: FAIL. The dry run listed run-a as `CLEANUP-STALE-RUN`, because the test's `t.Fatalf` guard on that listing did not fire. The sweep then returned `CLEANUP-GROUP-REFUSED`: `SWEEP-STALE-RUN-run-a: GIT-DIRTY-TARGET: target path "do-work/runs/run-a/.hidden-scratch" is already dirty or not restorable from Git`. It also reported exit=1, outcome=findings, "run run-a still exists", "tracked manifest deletion not visible to Git", and no change labels.
- `TestCleanupMixedStaleRunRefusesLateUntrackedChange`: FAIL at RED. I expected it might pass, but it fails. Today's code refuses the mixed run at plan time with the dirty-target preflight, so the refusal's affected path is the file `do-work/runs/run-a/.hidden-scratch`. The test expects the run directory, which a final-revalidation refusal names. The test failed on that refusal, which comes from the old dirty-target check. It did not fail on file loss: every file was kept.
- `TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt`: FAIL. The dry run listed run-a, which has an uncommitted edit to a committed file, as `CLEANUP-STALE-RUN`, and no `CLEANUP-STALE-RUN-HELD` finding existed. The sweep then refused run-a (`.../lanes/one/output.log` dirty) and run-c (`.../result.md` untracked, a mixed run).

GREEN at `d04afa41` (`go test -v`):

```
--- PASS: TestCleanupSweepsMixedTrackedAndUntrackedStaleRun (0.41s)
--- PASS: TestCleanupMixedStaleRunRefusesLateUntrackedChange (0.43s)
    --- PASS: .../rewritten_hand-back
    --- PASS: .../untracked_file_committed
--- PASS: TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt (0.47s)
--- PASS: TestCleanupReportsStaleRunsWithoutDeleting (0.27s)
--- PASS: TestCleanupSweepsStaleRunsOnlyWithExplicitConsent (0.86s)
--- PASS: TestCleanupRevalidatesStaleRunsBeforeDeletion (0.74s)
--- PASS: TestCleanupKeepsPass4OutputWithoutStaleRuns (0.33s)
```

Mutation checks: each one edits one guard, then `git checkout` restores the file.

- M1 skips the step-1 revalidation. `TestCleanupMixedStaleRunRefusesLateUntrackedChange` and `TestCleanupRevalidatesStaleRunsBeforeDeletion` fail.
- M2 skips the step-3 remainder check. No test fails. No test can reach this check without a hook, as D-10 accepted.
- M3 skips the listing preflight. `TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt` fails.
- M4 drops the split comparison. No test failed at `d2bc4a44`. At `d04afa41`, `.../untracked_file_committed` fails.

## Verification

All commands ran in the worktree.

- `go test -count=1 ./internal/cleanup/...`
  - Run 1, after GREEN: ok, 27.5 s.
  - Run 2, at the tip: ok, 33.4 s for the whole package, with the REQ-792 builder running alongside.
  - The tests in `cleanup_stale_runs_test.go` alone: ok, 3.8 s, well under the 30 s per-file budget. No retry was needed.
- `go vet ./internal/cleanup/...`: clean. `gofmt -l internal/cleanup/`: empty.
- `bash .../REQ-791-probe.sh`: `REQ-791 GREEN probe: 3 tests passed`, 2 s, exit 0.
- `bash .../REQ-791-preflight-probe.sh`: `REQ-791 pre-flight baseline: 7 tests passed`, 4 s, exit 0.
- `bash _dev/tests/contract-regressions.sh`: exit 0 ("Contract regression checks passed.").
- `bash _dev/tests/quiet-grep-pipeline-audit.sh`: exit 0 (151 tracked shell files).
- `git diff --check main...HEAD`: clean.
- `git status --short` in the worktree: clean.
- Read-only `cleanup --dry-run` against the main checkout, with `GIT_OPTIONAL_LOCKS=0`, comparing a binary built at `81116ef7` (old) and one built at the tip (new):
  - Both binaries took 1.25 s.
  - Both report 2 `CLEANUP-STALE-RUN` and 7 `CLEANUP-STALE-RUN-HELD` findings.
  - The listed stale runs today are `work-2026-09-05-182000` and `-183500`. `-170800` is no longer listed by either binary, so it is held or changed, which is outside this REQ.
  - The new binary holds no run for a preflight or classification reason.
- I never ran `maintainer-verify.sh`, and I never ran cleanup without `--dry-run` against the main checkout.

## P-A-U

- **PLAN.** Follow D-04 to D-06 and D-09. Use one helper for the listing, the plan and the final revalidation. Use one route in `ApplyPlan` for every stale run shape. Keep the order: full revalidation, then the transaction, then the remainder check, then untracked removal, then directories.
- **APPLY.** Done as planned in the two Scope source files. The tests are in the Scope test file. Additions: D-13 (refusal under `Commit`), D-14 (directory removal), and D-15 (an extra subtest).
- **UNIFY.**
  - `git diff --stat main...HEAD` shows exactly three files: `cleanup_apply.go` (+51/-), `cleanup_stale_runs.go` (+134/-) and `cleanup_stale_runs_test.go` (+180/-), with 315 insertions and 50 deletions in total.
  - `git diff --name-only main...HEAD` touches none of `retire_*`, `markdownlinks`, `gittransaction` or `cleanup_commands.go`.
  - The diff has no debug output.
  - `git diff --check` is clean, and vet and gofmt are clean.

## Decisions

- **D-11 (DECIDE & STATE).** Without `--commit`, the cleanup transaction deletes files with `os.Remove`. It stages nothing, because `git add` runs only in commit mode (`git_transaction.go` around line 684). So the deletions show in Git as ` D` (unstaged). The brief said "staged", so the step-3 refusal evidence avoids that word. It says: "the Git transaction already deleted the run's N tracked files; restore them with `git restore --source=HEAD --staged --worktree -- <run>`". That command works whether the deletion is staged or not.
  - Value: the evidence is true.
  - Risk: none known.
- **D-12 (DECIDE & STATE).** `classifyStaleRunFiles` has no own check for a tracked file that is missing from disk or is not a regular file. `PreflightTargets` already refuses both: the first as dirty through `git status`, the second as "not a regular file" through `inspectTargets`.
  - Value: no re-derived copy of the preflight (lesson `guard-on-one-entry-path`).
  - Risk: none known.
- **D-13 (DECIDE & STATE).** When `ApplyPlan` gets `Commit` and a stale group with untracked files, it refuses that run with `CLEANUP-GROUP-REFUSED`. The command already rejects `--commit --sweep-stale-runs`, so this only protects direct callers. Before this change, the same case was refused through `consumedScratchCommitRefusedFinding`.
  - Value: untracked files are never deleted by a commit-mode run.
  - Risk: none known.
- **D-14 (DECIDE & STATE).** `removeTrackedStaleRunDirectories` skips runs that have untracked files. `applyStaleRunScratch` removes those directories after the last file, and keeps them when it refuses the run.
  - Value: a run refused at step 3 keeps its planned directories, including empty leaf directories.
  - Risk: the existing `removeEmptySourceDirectories(eligibleGroups)` still removes a leaf directory that the tracked deletions emptied, as it does for every tracked cleanup group. The run root stays.
- **D-15 (DECIDE & STATE).** I added a third commit with the subtest "untracked file committed" under `TestCleanupMixedStaleRunRefusesLateUntrackedChange`. Mutation check M4 showed that no test reached the planned/fresh split comparison. A file committed after planning keeps its bytes and mtime, so only that comparison sees it. Without the comparison, the newly tracked file would be removed as untracked.
  - Value: the comparison is pinned by a test.
  - Risk: none known. The top-level test name the probe needs is unchanged.
- **D-16 (DECIDE & STATE, follows D-06).** Before this change, a wholly untracked run reran the full stale predicate immediately before its removal. It now reruns it before the Git transaction, like every other stale run. Immediately before removal it gets only the step-3 inventory check.
  - Value: one route and one order for every run shape.
  - Risk: a checkpoint claim or queue edit that lands during the transaction is not seen for any run, wholly untracked runs included. That window lasts as long as the transaction, normally under a second, and is empty when no stale run has tracked files.
- **D-17 (measurement).** The listing's added Git reads cost nothing measurable on the main checkout today: 1.25 s for both the old and the new binary with 2 stale runs. The cost grows by one `ls-files` per run that passed every other check, plus about 2 Git processes per tracked file of such a run.

## Discovered Tasks

- `do-work/runs/work-2026-09-05-170800` is no longer listed as `CLEANUP-STALE-RUN` by the old binary or the new one. The REQ text says that three runs are listed, and today only `-182000` and `-183500` are. The maintainer may want to read its hold reason with `cleanup --dry-run` before the post-release sweep. This needs no code.

## Integration seams

- **REQ-792 (retire in `internal/cleanup/`).** My diff touches none of `retire_plan.go`, `retire_commands.go`, `retire_test.go` or `internal/markdownlinks/move_rewrites.go`. The full `go test -count=1 ./internal/cleanup/...` result on my branch is ok: 27.5 s the first time and 33.4 s at the tip, under load. Rerun it after both merges.
- **REQ-793.** I touched no `internal/cleanup` file outside Scope.
- **`gittransaction`.** `internal/gittransaction` is unchanged. `PreflightTargets` is now called from the listing path too (`classifyStaleRunFiles`), with `requireEmptyIndex=false`.
- **Signatures.** `applyStaleRunScratch` dropped its `ctx` parameter, `revalidateStaleRun` dropped `requireUntracked`, and `evaluateStaleRun` gained `ctx`. All callers are in my two files. `cleanup_commands.go` is unchanged.

## Proposed CHANGELOG entry

**Stale-run sweep deletes the mixed tracked and untracked runs that cleanup lists**

What changes for an installed copy:

- `cleanup --sweep-stale-runs` now deletes every stale run that `cleanup --dry-run` lists, including runs that mix committed files with untracked or ignored files such as a builder hand-back. Before, the sweep refused these runs with `CLEANUP-GROUP-REFUSED`.
- Tracked files are deleted through the guarded Git transaction and can be restored from Git.
- Untracked files are deleted after that, and they still have no Git recovery.
- A run whose committed files carry uncommitted edits is now listed as `CLEANUP-STALE-RUN-HELD` with a reason that names the file. It is never offered for the sweep.

## Proposed lesson

- [family: paired-predicate-drift] A final check that compares several facets of a planned deletion (the predicate, the inventory, the Git split) needs one mutation per facet. A late `git add` plus commit keeps bytes and mtime, so only the split comparison sees it, and REQ-791's first GREEN had no test that reached that comparison. Disable each comparison alone and confirm that a named test fails.

## Lessons read

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`: bullets of the families `guard-on-one-entry-path` (lines 9, 10, 11, 25, 27, 79, 80, 180), `final-boundary-identity` (75, 76, 104, 105, 111, 112, 113, 123), `ignored-path-is-expendable` (54, 56), `time-is-not-authorization` (86, 144) and `fixture-cost-is-subprocess-spawning` (169).
- `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`: Traps `guard-on-one-entry-path` (line 22) and `final-boundary-identity` (line 33).
- `do-work/archive/UR-202/REQ-781-cleanup-lists-and-sweeps-stale-run-directories.md`: section `## Lessons Learned`.
- The crew-member files `general`, `coding-guardrails`, `shared-principles` and `testing` were not opened in full. I applied `communication-style` (loaded in the session) and the naming and test rules from `CLAUDE.md`.
