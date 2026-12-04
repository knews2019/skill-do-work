---
id: REQ-791
title: 'Stale-run sweep deletes the mixed tracked and untracked runs that cleanup lists'
status: completed
created_at: 2026-12-04T11:52:23Z
user_request: UR-209
related: [REQ-792, REQ-793]
batch: review-follow-ups-2026-12-04
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs_test.go]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-04T11:54:15Z
route: B
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-04T11:56:49Z
  basis:
    - Route B
    - 3-file write set
    - 6 acceptance criteria
dispatch_at: 2026-12-04T12:00:57Z
builder_handback_at: 2026-12-04T12:18:22Z
integration_at: 2026-12-04T12:18:35Z
review_at: 2026-12-04T12:28:59Z
kb_status: pending
heavy_verified_at: 2026-12-04T12:29:08Z
heavy_verified_revision: 9247ac30d28297a59cacb564ca58c17253c097ed
commit: 9247ac30d28297a59cacb564ca58c17253c097ed
completed_at: 2026-12-04T12:29:29Z
release_at: 2026-12-04T12:29:29Z
---
# Stale-Run Sweep Deletes the Mixed Tracked and Untracked Runs That Cleanup Lists

## What

`cleanup --dry-run` lists a stale run as `CLEANUP-STALE-RUN` and names `cleanup --sweep-stale-runs` as the deleting command. When that run holds both tracked files and an untracked file, the sweep then refuses it with `CLEANUP-GROUP-REFUSED` ("the target path already carries uncommitted work this transaction will not overwrite"). With the user's consent flag, the sweep must delete every run the listing offered, and the listing and the sweep must never disagree again.

## Why

The two messages contradict each other. Today three run folders show it in this repository: `do-work/runs/work-2026-09-05-170800`, `-182000` and `-183500`. Each has tracked files (`manifest.md`, a brief, and in two of them a probe script) plus one untracked hand-back (`REQ-588-handback.md`, `REQ-589-handback.md`, `REQ-590-handback.md`) that `.git/info/exclude` lines 33 to 35 ignore. Verified on 2026-12-04: `git ls-files` lists the tracked files, `git check-ignore -v` names the exclude lines, and `cleanup --dry-run` reports exactly these three as `CLEANUP-STALE-RUN`.

Root cause, verified in code: `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` preflights each group through `gittransaction.PreflightTargets`. An untracked target fails it with `FailureDirtyTarget`. The only escape, `isUntrackedConsumedScratch` (around line 483), requires every operation in the group to be untracked. A mixed run fails that test, so it falls to `preflightRefusedGroupFinding`. The listing, `StaleRunReports` in `internal/cleanup/cleanup_stale_runs.go`, never asks this question. So the listing and the sweep use two different predicates.

## Detailed Requirements

- With `--sweep-stale-runs` (and without `--dry-run`), a stale run that holds both tracked and untracked files is deleted whole: tracked files through the existing Git transaction, untracked files by the same revalidated removal the wholly untracked path already uses (`applyStaleRunScratch`), and the empty directories after both.
- The untracked part keeps the existing safety: revalidate the stale condition and the file inventory immediately before removal (`revalidateStaleRun`, `inventoryDifference`). A file added, replaced, changed or missing after planning refuses that run and keeps all of its files that were not yet removed.
- Ignored and untracked-not-ignored files are treated the same inside a listed stale run, as the wholly untracked path already does.
- One predicate: any run the sweep would refuse at plan time for a reason already known at listing time must not be listed as `CLEANUP-STALE-RUN`. Either it is listed and sweepable, or it is listed as held with that reason. A refusal from final revalidation (a change after planning) stays legitimate.
- `--sweep-stale-runs` stays incompatible with `--commit` and stays a no-op under `--dry-run` (REQ-781 decision D-04).
- The exact-`consumed` Pass 4 sweep and wholly untracked stale runs behave as today.

## Constraints

- Never delete anything the listing did not name. Consent covers exactly the listed runs and their listed files.
- Untracked files have no Git recovery. The existing stop reason already tells the user this, so no new prompt is added.
- Do not change `.git/info/exclude` or any run folder by hand. The three real runs are the maintainer's to sweep after this ships.

## Builder Guidance

Fix the sweep, not the listing (capture decision D-01 below). Keep the change inside `internal/cleanup`. If the clean split of a mixed run is not possible inside one transaction, the order is: Git transaction for tracked files first, then the revalidated untracked removal, then directories. Record the order you chose and what a failure between the two steps leaves behind.

## Red-Green Proof

**RED prompt/case:** A fixture run directory, unchanged for 20 days, naming only an archived completed REQ, holding a tracked `manifest.md` and an untracked `REQ-NNN-handback.md` ignored through `.git/info/exclude`. Run `cleanup --dry-run`, then `cleanup --sweep-stale-runs`.
**Why RED now:** The dry run lists it as `CLEANUP-STALE-RUN`; the sweep returns `CLEANUP-GROUP-REFUSED` with the dirty-target reason and deletes nothing.
**GREEN when:** The sweep deletes the tracked file (staged deletion), the untracked hand-back and the run directory, with no refusal. A second fixture where the hand-back changes between plan and apply refuses at final revalidation and keeps the hand-back. Proven by a new Go test in `internal/cleanup/cleanup_stale_runs_test.go`; the existing REQ-781 tests (`TestCleanupReportsStaleRunsWithoutDeleting`, `TestCleanupSweepsStaleRunsOnlyWithExplicitConsent`, `TestCleanupRevalidatesStaleRunsBeforeDeletion`, `TestCleanupKeepsPass4OutputWithoutStaleRuns`) stay green.
**Validation:** Inferred during capture

## Prior Implementation

REQ-781 (cleanup lists and sweeps stale run directories), archived at `do-work/archive/UR-202/REQ-781-cleanup-lists-and-sweeps-stale-run-directories.md`, commit `c2413357252cf1a726a0114062f71e7fe0e8c9fa`. It added `internal/cleanup/cleanup_stale_runs.go`, the `--sweep-stale-runs` flag (D-04), and split stale runs into wholly untracked groups (`applyStaleRunScratch`) and tracked groups (Git transaction). Mixed runs were not considered.

## Decisions

- **D-01 (DECIDE & STATE, capture)** — The sweep is the wrong side, not the listing. The listing applies REQ-781's stale condition correctly and its stop reason already warns that untracked run files have no Git recovery, so the user's `--sweep-stale-runs` consent already covers them. The dirty-target refusal protects uncommitted user work in a path a transaction writes; here the path is run scratch inside a run proved stale and inventory-pinned at revalidation. Value: the three listed folders become sweepable on consent, and the contradiction goes away. Risk: an untracked file a person added to an old run is deleted with it; the 14-day inactivity check and the final inventory revalidation still guard it.
- **D-02 (DECIDE & STATE, capture)** — Keep the one-predicate rule as a requirement, so a future refusal class cannot reopen the contradiction. Value: the listing and the sweep stay paired. Risk: none known.
- **D-03 (DECIDE & STATE, capture)** — No dependency edge: this REQ shares no file with REQ-792 or REQ-793.
- **D-04 (DECIDE & STATE, pre-dispatch)** — The one shared predicate is a helper in `cleanup_stale_runs.go` (suggested name `classifyStaleRunFiles`) that `evaluateStaleRun` calls last, only after every existing hold reason passed. It lists the run's tracked files with one `git ls-files -z` over the run directory; every other regular file in the inventory is untracked, ignored or not. It then calls `gittransaction.PreflightTargets(ctx, repositoryRoot, trackedFiles, false)` on the tracked files, the same check the sweep's transaction runs, never a re-derived copy (lesson family `guard-on-one-entry-path`, REQ-772). A Git error, or a preflight failure such as a tracked file with uncommitted or staged edits, makes the run `ReportHeld` with reason `held: ` plus the failing path and reason. A run with no tracked file skips the preflight. The evaluation carries the tracked and untracked file lists to apply. Value: the listing, the plan and the final revalidation all run one check, so the listing can no longer offer a run the sweep refuses at plan time. Risk: the per-file preflight spawns about two Git processes per tracked file, and only for runs that already passed every other check. With 53 stale runs in this repository, that adds a few seconds to a cleanup until the maintainer sweeps them. A non-Git repository now lists its old runs as held, not stale; the sweep refused them before.
- **D-05 (DECIDE & STATE, pre-dispatch)** — In `ApplyPlan`, a group with `StaleRun` set skips the generic per-group `PreflightTargets` and `isUntrackedConsumedScratch` branch (`cleanup_apply.go:57-69`). It is routed by its planned split instead. Its tracked deletions join `eligibleGroups` and the one Git transaction. Its untracked deletions run in the non-rollback removal after the transaction. Wholly tracked, wholly untracked and mixed runs all take this one path. `isUntrackedConsumedScratch` stays for exact-consumed scratch only. `revalidateStaleRun` drops its `requireUntracked` flag: it compares the planned split with the fresh split and refuses with "the run's tracked files changed after planning" on any difference. Value: one route for every stale run, and no flag that encodes a run shape. Risk: the duplicate-group-code check (`cleanup_apply.go:48`) must still apply to stale groups, and the change labels must stay truthful per path ("stale-run deletion" for tracked files, "non-rollback stale-run deletion" for untracked ones).
- **D-06 (DECIDE & STATE, pre-dispatch)** — Order for a stale run outside `--dry-run`. (1) Before the transaction, run the full final revalidation: fresh stale predicate, inventory and split. A refused run keeps every file. (2) The Git transaction deletes the tracked files as staged deletions and rolls them back on failure; a failure marks the untracked part "not applied". (3) Immediately before the first untracked removal of each run, compare the current tree with the planned inventory minus the tracked files the transaction deleted, using `inventoryDifference`. The full stale predicate is not rerun here, because the transaction just deleted the tracked `manifest.md` and the predicate would read "no root manifest.md". (4) Remove directories deepest first. A refusal at step 3 leaves the tracked deletions staged and recoverable from Git, keeps every untracked file and the directory, and emits `CLEANUP-GROUP-REFUSED` for the run; its evidence says the tracked deletions are staged and how to restore them. Value: nothing without Git recovery is removed before the recoverable part succeeds. Risk: a step-3 refusal leaves a half-swept run with staged deletions, which the finding names.
- **D-07 (DECIDE & STATE, pre-dispatch)** — Delete the subtest "mixed tracked and untracked run is refused intact" (`cleanup_stale_runs_test.go:228`). It pins the contradiction this REQ removes, which REQ-781 D-07 had retained on purpose. The other subtests and the four REQ-781 test functions keep their names and assertions. Value: no test asserts the old refusal. Risk: none known; D-08's first test covers the same fixture shape with the new outcome.
- **D-08 (DECIDE & STATE, pre-dispatch)** — The builder uses exactly these new test names in `cleanup_stale_runs_test.go`; the GREEN probe `do-work/runs/work-2026-12-04-115416/REQ-791-probe.sh` requires a PASS line for each. (a) `TestCleanupSweepsMixedTrackedAndUntrackedStaleRun` is the RED case. Fixture: a run aged 20 days naming only an archived completed REQ, with a committed `manifest.md`, an untracked `REQ-NNN-handback.md` ignored through `.git/info/exclude`, and one untracked file that is not ignored. `cleanup --dry-run` lists it as `CLEANUP-STALE-RUN`. `cleanup --sweep-stale-runs` then returns no `CLEANUP-GROUP-REFUSED`, the run directory is gone, and `git status` shows `D` for `manifest.md`. (b) `TestCleanupMixedStaleRunRefusesLateUntrackedChange`: plan the sweep, rewrite the hand-back, re-age the tree, call `ApplyPlan`. The run is refused, every file including the tracked `manifest.md` is kept, no deletion is staged, and an independent stale run is still swept. (c) `TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt`: a stale run whose committed file has an uncommitted edit is listed as `CLEANUP-STALE-RUN-HELD` with a reason naming that file, never as `CLEANUP-STALE-RUN`. The sweep keeps it intact and emits no `CLEANUP-GROUP-REFUSED` for it. Across the fixture, every run the dry run lists as `CLEANUP-STALE-RUN` is swept without a refusal. Value: the integrator proves each behavior by name. Risk: a rename requires updating the probe.
- **D-09 (DECIDE & STATE, pre-dispatch)** — `EvaluateStaleRuns` keeps its signature and uses `context.Background()` for its Git reads, as `handleCleanup` already does; `evaluateStaleRun` gains a `ctx` parameter that `revalidateStaleRun` passes through. Value: `cleanup_commands.go` and the `planStaleSweep` helper stay unchanged. Risk: the listing's Git reads cannot be cancelled from the command, the same as every other cleanup Git call today.
- **D-10 (DECIDE & STATE, pre-dispatch)** — No production test hook for the gap between the transaction and the untracked removal (D-06 step 3). That check reuses `inventoryDifference`, which `TestCleanupRevalidatesStaleRunsBeforeDeletion` already exercises. The builder may add a subtest only if it can reach that point without a hook in production code. Value: no test-only seam in shipped code. Risk: the wording of the step-3 refusal evidence is not pinned by a test.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 29486 tokens, `slugged: partial` — matches families `paired-predicate-drift` (listing and sweep disagree), `ignored-path-is-expendable` and `time-is-not-authorization` (cleanup deletion rules).

---

## Triage

**Route: B** - Medium

**Reasoning:** The outcome and the code area (`internal/cleanup`) are named and the root cause is verified, but the safe split of one stale run into a Git-transaction part and a non-rollback part, and the one shared listing/sweep predicate, need exploration of `ApplyPlan` and the REQ-781 revalidation before building.

**Planning:** Not required

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

All paths are under `skills/do-work/tools/do-work-cli/internal/cleanup/`, read at main `81116ef7`.

- **Where the sweep refuses.** `cleanup_apply.go:57` runs `gittransaction.PreflightTargets` on every target of every group. An untracked target fails it as `FailureDirtyTarget` (`gittransaction/git_transaction.go:206`: "dirty or (existed and not tracked)"). The escape at `cleanup_apply.go:59` calls `isUntrackedConsumedScratch` (`cleanup_apply.go:483`), which returns false as soon as one operation is tracked (`:494`). A mixed run therefore falls to `preflightRefusedGroupFinding` (`cleanup_apply.go:68`, built at `:612`), which is the `CLEANUP-GROUP-REFUSED` the user saw.
- **Routing after preflight.** `cleanup_apply.go:93-110`: a stale group that passed as untracked scratch goes to `staleScratchGroups` (removed later by `applyStaleRunScratch`, `cleanup_stale_runs.go:371`); a clean tracked stale group is revalidated at `:101` with `revalidateStaleRun(..., false)` and joins the one Git transaction (`:121-151`). After the transaction, `:201-214` runs the untracked removal and `:215-218` removes empty directories (`removeTrackedStaleRunDirectories`, `cleanup_stale_runs.go:405`). A transaction failure marks untracked stale groups "not applied" (`:165`).
- **Where the listing decides.** `EvaluateStaleRuns` (`cleanup_stale_runs.go:54`) calls `evaluateStaleRun` (`:83`), which checks inventory safety, the 14-day idle window and `staleRunHoldReason` (`:145`). It never asks Git anything, so it cannot see the tracked/untracked split or a dirty tracked file. `StaleRunReports` (`:441`) turns `Eligible` into `CLEANUP-STALE-RUN` and `ReportHeld` into `CLEANUP-STALE-RUN-HELD`.
- **Revalidation.** `revalidateStaleRun` (`cleanup_stale_runs.go:310`) reruns `evaluateStaleRun` on a fresh discovery at the planned instant, then `inventoryDifference` (`:343`, compares path set, inode via `os.SameFile`, size and mtime). Its `requireUntracked` branch (`:331`) refuses when the run "gained tracked paths after planning". Final revalidation cannot be rerun after the Git transaction on a mixed run: the real runs keep `manifest.md` tracked, so once the transaction deletes it the fresh predicate would read "no root manifest.md".
- **Plan wiring.** `AddStaleRunSweeps` (`cleanup_stale_runs.go:289`) makes one group `SWEEP-STALE-RUN-<name>` per eligible run with a delete operation per file and `StaleRun` set (`cleanup_plan.go:40-42`). `handleCleanup` (`cleanup_commands.go:38-69`) computes the evaluations once, adds the groups only with `--sweep-stale-runs`, and appends the reports after the outcome is set. `cleanup_commands.go:106` keeps `--commit` with `--sweep-stale-runs` a usage error (REQ-781 D-04).
- **The test that pins the bug.** `cleanup_stale_runs_test.go:228`, subtest "mixed tracked and untracked run is refused intact" of `TestCleanupSweepsStaleRunsOnlyWithExplicitConsent`, asserts today's refusal (it came from REQ-781 D-07, "retaining dirty/mixed refusal"). The fixture helpers to reuse are `newStaleRunFixture` (`:31`), `ageRunTree` (`:76`), `runCleanupCommand` (`:94`), `staleFindingFor` (`:106`), `assertRunIntact`/`assertRunGone` (`:115`, `:125`), `planStaleSweep` (`:334`) and `assertStaleRefusal` (`:350`); `runCleanupGit` and `writeCleanupFile` live in `cleanup_plan_test.go:239-256`.
- **Untouched neighbours.** The exact-`consumed` Pass 4 sweep keeps `isUntrackedConsumedScratch` and `applyConsumedScratch` (`cleanup_apply.go:483-554`); `TestConsumedUntrackedRunCommitRefusesScratchOnlyAndMixedDeletion` (`cleanup_apply_test.go:580`) keeps a consumed mixed run refused, which this REQ does not change.
- **Real evidence (read only).** `do-work/runs/work-2026-09-05-170800`, `-182000` and `-183500`: `git ls-files` lists `manifest.md`, the brief and (in two) the probe; `git status --ignored` shows the hand-back as `!!`, ignored by `.git/info/exclude` lines 33-35.
- **Lessons read** (the satellite is dropped for budget; these bullets were read directly in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`): `guard-on-one-entry-path` (REQ-772: "give the same answer as the other entry path" means call its helper), `final-boundary-identity`, `ignored-path-is-expendable`, `time-is-not-authorization`; REQ-781's Lessons Learned (carry the planned instant and full inventory into apply and rerun the same predicate; re-check reports after a mutation).

*Generated by the pre-dispatch agent (exploration done inline)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` (modify) — the shared tracked/untracked classification inside evaluateStaleRun, the split carried on the evaluation, revalidation comparing splits, and the remainder check before untracked removal
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modify) — stale-run groups bypass the generic per-group preflight and are routed by their planned split: tracked deletions into the Git transaction, untracked deletions into the revalidated removal after it
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs_test.go` (modify) — the three new tests named in D-08, and removal of the subtest that pins the old refusal (D-07)

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (D-09), `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go`, the retire files of REQ-792 (`skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`), `.git/info/exclude`, the three real run folders, `VERSION` and every changelog.

**Acceptance criteria (restated from REQ):**
- [ ] With `--sweep-stale-runs` and without `--dry-run`, a stale run holding tracked and untracked files is deleted whole: tracked files through the Git transaction, untracked files by the revalidated removal, then the empty directories.
- [ ] A file added, replaced, changed or missing after planning refuses that run and keeps every file not yet removed.
- [ ] Ignored and untracked-not-ignored files are treated the same inside a listed stale run.
- [ ] One predicate: a run the sweep would refuse at plan time for a reason known at listing time is never listed as `CLEANUP-STALE-RUN`; it is listed as `CLEANUP-STALE-RUN-HELD` with that reason.
- [ ] `--sweep-stale-runs` stays incompatible with `--commit` and is a no-op under `--dry-run`.
- [ ] The exact-`consumed` Pass 4 sweep and wholly untracked stale runs behave as today, and the REQ-781 tests stay green (with D-07's subtest removal).

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** (from the builder hand-back) Follow D-04 to D-06 and D-09. Use one helper for the listing, the plan and the final revalidation. Use one route in ApplyPlan for every stale run shape. Keep the order: full revalidation, then the transaction, then the remainder check, then untracked removal, then directories.
- [x] **[APPLY]:** (from the builder hand-back) Done as planned in the two Scope source files; the tests are in the Scope test file. Additions: D-13 (refusal under Commit), D-14 (directory removal), D-15 (an extra subtest in a third commit).
- [x] **[UNIFY]:** (from the builder hand-back) git diff --stat main...HEAD shows exactly the three Scope files (315 insertions, 50 deletions); none of the retire, markdownlinks, gittransaction or cleanup_commands files changed; no debug output; git diff --check, go vet and gofmt clean. Integrator re-check at merge 9247ac30: go vet and gofmt clean; the three new tests fail at RED 0c819bfd.

## Full Context

See `do-work/user-requests/UR-209/input.md` for complete verbatim input.

*Source: "Cleanup sweep bug: Cleanup lists 3 old run folders as deletable with --sweep-stale-runs, then the sweep refuses them because their files are untracked-excluded. Value: the two messages stop contradicting each other."*

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `81116ef7` (main HEAD, the UR-209 claim commits); only the claimed working files, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-115416/REQ-791-preflight-probe.sh`: 7 existing tests, about 5s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (163s) at `dd364ee9` (REQ-790's merge, run by its integrator from the previous run's drain-head, stage reuse off). Since that merge only release files, lesson files and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs_test.go` (modified)

**What was done:** The listing, the plan and the final revalidation now share one check, classifyStaleRunFiles: it splits a stale run's files into tracked and untracked with one git ls-files call and runs the sweep transaction's own PreflightTargets on the tracked part, so a run with a dirty tracked file is listed as CLEANUP-STALE-RUN-HELD instead of offered. In ApplyPlan every stale-run group skips the generic per-group preflight, is fully revalidated before the Git transaction (predicate, inventory and tracked split), and is split by splitStaleRunGroup: tracked deletions join the transaction, untracked ones (ignored or not) are removed after it once staleRunRemainderDifference proves the tree is the planned inventory minus the deleted tracked files; a refusal there names the git restore command. Commit mode refuses a stale run with untracked files (D-13). Three new tests (D-08) and one extra subtest (D-15) were added; the subtest that pinned the old mixed-run refusal was deleted (D-07).

## Decisions (from the builder hand-back)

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

*(from the builder hand-back)*

- `do-work/runs/work-2026-09-05-170800` is no longer listed as `CLEANUP-STALE-RUN` by the old binary or the new one. The REQ text says that three runs are listed, and today only `-182000` and `-183500` are. The maintainer may want to read its hold reason with `cleanup --dry-run` before the post-release sweep. This needs no code. -> report only

*(from the review, integrator-judged)*
- Review F1: a wholly untracked stale run inside a nested Git repository skips the Git preflight root check (classifyStaleRunFiles returns early with no tracked files) -> report only
- Review F2: add a direct test for the ApplyPlan Commit refusal of a stale run with untracked files (D-13) -> report only
- Review F3 (pre-existing, REQ-409): a rolled-back transaction labels tracked stale-run paths with the generic consumed-scratch deletion label -> report only

## Qualification

Passed. `advance REQ-791 --diff-range 9a84e997..9247ac30` reports qualify satisfied and scope-drift satisfied (after removing the backticks around one Go identifier in Scope, nothing else changed). The diff touches exactly the three declared files (`git diff 9a84e997..9247ac30 --stat`: 3 files, 315 insertions, 50 deletions); the files declared not to touch (cleanup_commands.go, gittransaction, the REQ-792 retire files, `.git/info/exclude`, the real run folders, VERSION, changelogs) are unchanged. No debug output; go vet and gofmt clean at the merge. RED re-checked: the three D-08 tests fail at RED 0c819bfd (extracted with git archive into scratch, no worktree record).

Requirement trace against the merged code:
- Mixed run deleted whole: ApplyPlan routes every stale group through splitStaleRunGroup; the tracked part joins the Git transaction, the untracked part goes to applyStaleRunScratch after it, directories last. Pinned by TestCleanupSweepsMixedTrackedAndUntrackedStaleRun (run gone, Git shows D for manifest.md, per-path change labels).
- Late change refuses and keeps files: revalidateStaleRun runs before the transaction for every stale run (predicate, inventory, tracked-split comparison); staleRunRemainderDifference re-checks the untracked remainder after it. Pinned by TestCleanupMixedStaleRunRefusesLateUntrackedChange (rewritten hand-back; file committed late), each keeping every file and leaving no staged deletion while an independent run is still swept.
- Ignored and not-ignored untracked files treated the same: classifyStaleRunFiles counts every non-tracked regular file as untracked; the fixture holds an ignored hand-back and non-ignored scratch, both removed with the non-rollback label.
- One predicate: classifyStaleRunFiles runs the transaction's PreflightTargets in evaluateStaleRun, which the listing, the plan and the revalidation all call. Pinned by TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt (dirty tracked file listed as held, naming the file; every listed run swept without refusal).
- Commit and dry-run unchanged: cleanup_commands.go is untouched (usage error for the commit flag with the sweep flag stays); ApplyPlan's revalidation and removals stay behind the DryRun check; commit mode refuses a stale run with untracked files (D-13).
- Pass 4 consumed sweep and wholly untracked runs: isUntrackedConsumedScratch now serves only consumed scratch; the REQ-781 tests stay green per the hand-back and are re-run by the gate.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at merge `9247ac30d28297a59cacb564ca58c17253c097ed`, run in the shared detached checkout with stage reuse off: exit 0, 161 s, first run. The 1-minute load was 4.89 before the start, and no other gate ran. Go per-file budget: the slowest do-work-cli file was finalization_recovery_test.go at 21.38 s (limit 30 s); the changed cleanup test file was not near the budget (3.8 s alone per the hand-back).
- GREEN probe `bash do-work/runs/work-2026-12-04-115416/REQ-791-probe.sh` (the three D-08 tests), run by `advance` with the gate input: the probe passed and the green-gate record holds the merge revision.
- Read-only `cleanup --dry-run` against the main checkout at the merge: 2 CLEANUP-STALE-RUN (work-2026-09-05-182000, -183500) and 7 CLEANUP-STALE-RUN-HELD. Run -170800 is held because this REQ's own working file names it; it becomes listable once REQ-791 is archived.

**Result:** ✓ All passing.

**Red-green validation (tdd: true):** I re-ran the three new tests from a clean export of the RED commit `0c819bfd` (git archive into scratch). The package compiled.
- TestCleanupSweepsMixedTrackedAndUntrackedStaleRun: failed before (the sweep refused the listed mixed run with CLEANUP-GROUP-REFUSED, dirty target), passes after.
- TestCleanupMixedStaleRunRefusesLateUntrackedChange: failed before (refused at plan time on the hand-back path, not at final revalidation on the run), passes after with both subtests.
- TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt: failed before (a run with a dirty tracked file listed as stale, then refused), passes after.

**New tests:** the three tests above plus the D-15 subtest, in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs_test.go`. The REQ-781 subtest that asserted the old mixed-run refusal is deleted (D-07); the four REQ-781 test functions pass unchanged inside the gate.

**Heavy verification plan** (`9a84e99765309b6ea2f8fe92e2263c1568cdb6ae..9247ac30d28297a59cacb564ca58c17253c097ed`; no uncovered paths):
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Reason: all three changed files sit under the do-work-cli subtree.
- staged-skills: same argv with `--heavy-lane staged-skills`. Reason: the changed files sit under `skills/`.
- updater: same argv with `--heavy-lane updater`. Reason: the do-work-cli subtree.
- installer: same argv with `--heavy-lane installer`. Reason: the do-work-cli subtree.

## Review

**Overall: 97%** | 2026-12-04T12:28:59Z

**Approve.** Reviewer: Gemini 4 Neon (high thought level), T3 delegate, read-only; full report in `do-work/runs/work-2026-12-04-115416/REQ-791-review.md`. Standard review (Route B) of `9a84e997..9247ac30`; no Restatement Sweep (not the wave's last integration).

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 94% |
| Test Adequacy | 94% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Named checks:** (a) one shared check: pass; the listing and the sweep both reach evaluateStaleRun and classifyStaleRunFiles, and no tried run shape (symlink, empty directory, deleted or staged tracked file, non-Git repository, tracked-only, untracked-only, duplicate group code, skipped collision check) makes them disagree. (b) data safety: pass; the reviewer ran the restore command against an unstaged deletion in a temp repository (exit 0, files back, untracked files intact), and a transaction failure returns before any untracked removal. (c) entry-path sweep: pass; only the cleanup command reaches the changed code; the dry run, the sweep, the commit flag (usage error) and direct ApplyPlan with Commit (D-13 refusal) were each checked, and the dry-run labels stay truthful. (d) the deleted REQ-781 subtest pinned only the old refusal; the independent-run guarantee is covered by three tests, and the four REQ-781 tests plus the consumed-scratch commit test pass. (e) anti-bloat: no new files, flags or decorative tests; unnamed additions are two production helpers, two test helpers, one constant and the D-15 subtest, all used.

**Findings (integrator-verified, all report only):**
- F1 (minor): a wholly untracked stale run skips the Git preflight, so a run inside a nested Git repository is no longer refused by the root check. Verified in classifyStaleRunFiles; impact negligible -> report only.
- F2 (minor): the D-13 refusal for direct ApplyPlan callers with Commit has no direct test; the command already rejects the flag pair. Verified -> report only.
- F3 (nit, pre-existing since REQ-409): on a rolled-back transaction, tracked stale-run paths carry the generic "consumed scratch deletion" label from changeForOperation. Verified at cleanup_apply.go:616 -> report only.

**Rejected findings:** none.
**Follow-ups created:** none.

*Reviewed by review-work action*

## Heavy Verification Plan

Base `9a84e99765309b6ea2f8fe92e2263c1568cdb6ae`, target `9247ac30d28297a59cacb564ca58c17253c097ed`; no uncovered paths.
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Reason: the changed files sit under the do-work-cli subtree.
- staged-skills: same argv with `--heavy-lane staged-skills`. Reason: the changed files sit under `skills/`.
- updater: same argv with `--heavy-lane updater`. Reason: the do-work-cli subtree.
- installer: same argv with `--heavy-lane installer`. Reason: the do-work-cli subtree.

## Heavy Verification Result

Target `9247ac30d28297a59cacb564ca58c17253c097ed`, execution revision `9247ac30d28297a59cacb564ca58c17253c097ed` (shared detached checkout, browser variable set, 1-minute load 4.61 at start). No lane skipped.
- do-work-cli-integrations: executed, exit 0, 79 s.
- staged-skills: executed, exit 0, 33 s.
- updater: executed, exit 0, 77 s.
- installer: executed, exit 0, 30 s.

## Lessons Learned

**What worked:** Putting the sweep's own preflight inside the evaluation the listing already calls closed the contradiction with no second predicate. Mutating each guard on its own showed which comparisons no test reached (the builder's M2 and M4); M4 earned the D-15 subtest.

**What didn't:** The first GREEN had no test reaching the tracked-split comparison; a late commit of an untracked file keeps its bytes and mtime, so only that comparison sees it.

**Worth knowing:** Run `work-2026-09-05-170800` is held only because this REQ's own working file names it; it becomes listable once this REQ is archived. A refusal after the Git transaction leaves unstaged deletions (without the commit flag), and `git restore --source=HEAD --staged --worktree -- <run>` brings them back.

## Orientation

Cleanup stale-run deletion (`skills/do-work/tools/do-work-cli/internal/cleanup/`): one evaluation decides listing, plan and revalidation; ApplyPlan splits each stale run into a Git-transaction part and a later revalidated untracked removal.

## Timing

Observed 2026-12-04T12:00:57Z to 2026-12-04T12:29:08Z: 28m 11s total, 35m 04s attributed across 5 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 17m 25s | 1 |
| review | 10m 03s | 1 |
| verification-gate | 7m 22s | 2 |
| handback-merge | 14s | 1 |

Slowest stage: builder-work / builder worktree build, 17m 25s, outcome success.
