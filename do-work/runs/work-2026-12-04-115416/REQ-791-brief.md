# Builder brief for REQ-791 — the stale-run sweep deletes the mixed runs that cleanup lists

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases. This brief needs only plain shell, Git and file edits.

- Operative name and branch — `worktree-agent-REQ-791-stale-run-sweep-deletes-mixed-runs`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-791-stale-run-sweep-deletes-mixed-runs`. The coordinator creates it from main HEAD immediately before dispatch. Do not create it yourself.
- Read the current request, including D-01 to D-10, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-791-stale-run-sweep-deletes-mixed-runs.md`. The verbatim source is `do-work/user-requests/UR-209/input.md`.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-791-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-791-progress.log`. Append a `<UTC> <phase> <command>` line before and after each command expected to run for more than a minute.
- The hand-back and progress log are your only two writable main-tree paths. Keep them out of the index and your commits.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` (the REQ's prime), especially Traps `guard-on-one-entry-path` and `final-boundary-identity`.
3. The REQ's Exploration (file:line pointers into `internal/cleanup/`) and Decisions D-04 to D-10. They fix the design; follow them.
4. The Lessons Learned section of `do-work/archive/UR-202/REQ-781-cleanup-lists-and-sweeps-stale-run-directories.md` (the change that introduced the stale-run sweep).
5. The dropped lessons satellite is too large to read whole. Read only its bullets for these families in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (search for the family tag): `guard-on-one-entry-path`, `final-boundary-identity`, `ignored-path-is-expendable`, `time-is-not-authorization`, `fixture-cost-is-subprocess-spawning`.

## What to build (summary of D-04 to D-06)

- **One predicate (D-04).** Add a helper in `cleanup_stale_runs.go` (suggested name `classifyStaleRunFiles`). `evaluateStaleRun` calls it last, only when every existing hold reason passed. It lists the run's tracked files with one `git ls-files -z` over the run directory. Every other regular file in the inventory counts as untracked, ignored or not. It then calls `gittransaction.PreflightTargets(ctx, repositoryRoot, trackedFiles, false)`, the exact check the sweep's transaction runs. Do not write a re-derived copy of that check. A Git error or a preflight failure makes the run `ReportHeld` with `held: <path and reason>`. A run with no tracked file skips the preflight. Carry the tracked and untracked file lists on `StaleRunEvaluation`.
- **One route (D-05).** In `ApplyPlan` (`cleanup_apply.go`), a group with `StaleRun` set skips the generic per-group preflight and the `isUntrackedConsumedScratch` branch. Route it by its planned split: tracked deletions join the one Git transaction, untracked deletions run after it. Keep the duplicate-group-code check for stale groups. `isUntrackedConsumedScratch` stays for exact-consumed scratch only. Replace `revalidateStaleRun`'s `requireUntracked` flag with a comparison of the planned split and the fresh split.
- **Order (D-06), outside `--dry-run`.**
  1. Run the full final revalidation for every stale group before the transaction: fresh predicate, inventory and split. A refused run keeps every file.
  2. The Git transaction deletes the tracked files (staged deletions, rolled back on failure). On failure, the untracked part is "not applied".
  3. Immediately before each run's first untracked removal, compare the tree with the planned inventory minus the tracked files just deleted, using `inventoryDifference`. Do not rerun the full predicate here: the transaction has just deleted the tracked `manifest.md`.
  4. Remove directories deepest first.

  A step-3 refusal keeps every untracked file and the directory and emits `CLEANUP-GROUP-REFUSED` for the run. Its evidence says that the tracked deletions are staged and can be restored from Git.
- Keep change labels truthful per path: "stale-run deletion" for tracked files, "non-rollback stale-run deletion" for untracked ones, "planned …" under `--dry-run`.
- `EvaluateStaleRuns` keeps its signature and uses `context.Background()` (D-09). `cleanup_commands.go` stays unchanged.

## Commit 1 — RED, tests only

Use these exact names in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs_test.go` (D-08). Give each top-level test a leading comment that names the failure it catches. Reuse the existing fixture helpers (`newStaleRunFixture`, `ageRunTree`, `runCleanupCommand`, `staleFindingFor`, `assertRunIntact`, `assertRunGone`, `planStaleSweep`, `assertStaleRefusal`, `runCleanupGit`, `writeCleanupFile`). Write the `.git/info/exclude` line into the fixture repository only, never the real one.

| Test | What it proves |
| --- | --- |
| `TestCleanupSweepsMixedTrackedAndUntrackedStaleRun` | The RED case. Fixture: a run aged 20 days that names only an archived completed REQ. It has a committed `manifest.md`, an untracked `REQ-NNN-handback.md` ignored through the fixture's `.git/info/exclude`, and one untracked file that is not ignored. `cleanup --dry-run` lists it as `CLEANUP-STALE-RUN`. `cleanup --sweep-stale-runs` then returns no `CLEANUP-GROUP-REFUSED`, the run directory is gone, and `git status --short` shows `D` for the manifest. |
| `TestCleanupMixedStaleRunRefusesLateUntrackedChange` | Plan the sweep, rewrite the hand-back, re-age the tree, then call `ApplyPlan`. The run is refused with `CLEANUP-GROUP-REFUSED`, every file is kept (the tracked manifest too), no deletion is staged for it, and an independent stale run (`run-c`) is still swept. |
| `TestCleanupListsStaleRunOnlyWhenTheSweepAcceptsIt` | A stale run whose committed file has an uncommitted edit is listed as `CLEANUP-STALE-RUN-HELD`, with a reason naming that file. It is never listed as `CLEANUP-STALE-RUN`. The sweep keeps it intact and emits no `CLEANUP-GROUP-REFUSED` for it. Across the fixture, every run the dry run lists as `CLEANUP-STALE-RUN` is swept without a refusal. |

In the same RED commit, delete the subtest "mixed tracked and untracked run is refused intact" of `TestCleanupSweepsStaleRunsOnlyWithExplicitConsent` (D-07). It asserts the refusal this REQ removes.

Run the GREEN probe against the RED commit. The first and third tests must fail for the reason in the REQ: the dry run lists the run, and the sweep refuses it or lists a dirty run as stale. Save that output for `## Red-green evidence`. The second test may already pass at RED, because today's sweep refuses the whole mixed run. If so, record it and explain it.

## Commit 2 — GREEN

Implement D-04 to D-06 and D-09 in `cleanup_stale_runs.go` and `cleanup_apply.go` only. Keep every REQ-781 test green: `TestCleanupReportsStaleRunsWithoutDeleting`, `TestCleanupSweepsStaleRunsOnlyWithExplicitConsent`, `TestCleanupRevalidatesStaleRunsBeforeDeletion` and `TestCleanupKeepsPass4OutputWithoutStaleRuns`. Also keep the consumed-scratch tests green: `TestConsumedUntrackedRunIsDeletedWithTruthfulNonRollbackEvidence` and `TestConsumedUntrackedRunCommitRefusesScratchOnlyAndMixedDeletion`.

## Verify in the worktree

1. Run `go test -count=1 ./internal/cleanup/...` from `skills/do-work/tools/do-work-cli`. Also run `go vet ./internal/cleanup/...` and `gofmt -l internal/cleanup/`. Report the package time. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-791-probe.sh` with your worktree as the current directory. It must print `REQ-791 GREEN probe: 3 tests passed`. Record the runtime and output.
3. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/REQ-791-preflight-probe.sh` from the worktree. The pre-flight baseline must still print `7 tests passed`. Its subtest for the old refusal is gone, and that is expected.
4. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh` and `git diff --check`. Confirm that `git diff --stat main...HEAD` lists exactly the three Scope files and that `git status --short` is clean after both commits.
5. Never run the repository gate `_dev/tests/maintainer-verify.sh`. It belongs to the integrator.
6. Never run `cleanup` without `--dry-run` against the main checkout. The three real mixed runs (`do-work/runs/work-2026-09-05-170800`, `-182000`, `-183500`) are the maintainer's to sweep after release.

Write only the Scope files and the two main-tree notes above. Commit by exact path, never `git add -A` or `git commit -a`. Begin both subjects with `[REQ-791]`, and end both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Make the failing tests-only commit first, then the fix commit. Keep the branch local. Two builders share this wave (REQ-791 and REQ-792). The repository gate, the merge, the changelogs, `VERSION` and every other `do-work/` path belong to the integrator. Nothing under `/Users/t2/.claude/` is ever edited. Record open choices as D-11 onward and continue unattended. Never stop to ask a question.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — explain each change, or write `none`.
- `## Red-green evidence` — the RED failures per test (dry-run listing plus sweep refusal), then the GREEN PASS lines.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY and UNIFY, including the exact branch diff checks.
- `## Decisions` — D-11 onward, as DECIDE & STATE or ESCALATE, each with Value and Risk. Include the observed cost of the listing's Git reads if you measured it.
- `## Discovered Tasks` — work outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — a descriptive title and a short "What changes for an installed copy" paragraph. It says that `cleanup --sweep-stale-runs` now deletes listed stale runs that mix tracked and untracked files, that a run with uncommitted tracked edits is listed as held, and that untracked files still have no Git recovery.
- `## Proposed lesson` — one bullet, or `none`.
- `## Lessons read` — the exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-792 (retire refreshes lessons-index tokens) builds in parallel. It edits the same package, `internal/cleanup/`, but its write set is `retire_plan.go`, `retire_commands.go`, `retire_test.go` and `internal/markdownlinks/move_rewrites.go`. | Confirm that your diff touches none of those files. Both branches share the `internal/cleanup` test binary, so report the full `go test ./internal/cleanup/...` result, which the integrator reruns after both merges. |
| REQ-793 builds after REQ-792 and edits `internal/markdownlinks/` and its callers. | No shared file is expected. Report anything in `internal/cleanup` you had to touch outside Scope. |
| `gittransaction.PreflightTargets` is now called from the listing path too. | State that `internal/gittransaction` is unchanged. If you needed to change it, stop and record an ESCALATE decision; do not change it silently. |

## Notes for the integrator

- The pre-flight baseline `REQ-791-preflight-probe.sh` passed 7 named tests on main `81116ef7` in about 5 seconds. The coordinator records pre-flight with the repository gate through `advance`.
- The GREEN probe `REQ-791-probe.sh` fails on untouched main (exit 1, because the named tests are absent), as expected. Run it via `-- --probe-file` after the builder lands. Both scripts passed the quiet-grep scanner when run directly.
- After release, the maintainer can sweep the three real runs with `cleanup --sweep-stale-runs`. A dry run first should list them as `CLEANUP-STALE-RUN`.
