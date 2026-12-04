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

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 29486 tokens, `slugged: partial` — matches families `paired-predicate-drift` (listing and sweep disagree), `ignored-path-is-expendable` and `time-is-not-authorization` (cleanup deletion rules).

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-209/input.md` for complete verbatim input.

*Source: "Cleanup sweep bug: Cleanup lists 3 old run folders as deletable with --sweep-stale-runs, then the sweep refuses them because their files are untracked-excluded. Value: the two messages stop contradicting each other."*
