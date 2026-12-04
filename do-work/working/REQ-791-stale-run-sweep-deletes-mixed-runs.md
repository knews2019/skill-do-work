---
id: REQ-791
title: 'Stale-run sweep deletes the mixed tracked and untracked runs that cleanup lists'
status: claimed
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
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` (modify) — the shared tracked/untracked classification inside `evaluateStaleRun`, the split carried on the evaluation, revalidation comparing splits, and the remainder check before untracked removal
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

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-209/input.md` for complete verbatim input.

*Source: "Cleanup sweep bug: Cleanup lists 3 old run folders as deletable with --sweep-stale-runs, then the sweep refuses them because their files are untracked-excluded. Value: the two messages stop contradicting each other."*

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `81116ef7` (main HEAD, the UR-209 claim commits); only the claimed working files, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-115416/REQ-791-preflight-probe.sh`: 7 existing tests, about 5s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (163s) at `dd364ee9` (REQ-790's merge, run by its integrator from the previous run's drain-head, stage reuse off). Since that merge only release files, lesson files and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*
