# REQ-781 hand-back — cleanup lists and sweeps stale run directories

Branch `worktree-agent-REQ-781-cleanup-lists-and-sweeps-stale-run-directories`, tip `0847d5ea`, base `78c281f7`. Local only, not pushed or merged.

## Commits

- `25c00589` [REQ-781] RED: pin stale run reporting, consent sweep, revalidation and unchanged Pass 4
- `0847d5ea` [REQ-781] GREEN: Pass 4 lists stale run directories and sweeps them only with --sweep-stale-runs

## Files

- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` (new) — `EvaluateStaleRuns` (one predicate: rooted inventory with sizes and mtimes, manifest REQ ids, queue/working backlinks, unique stopped archived records, checkpoint claims, unreadable-input holds, 14-day idle); `AddStaleRunSweeps` (consent groups `SWEEP-STALE-RUN-<name>` carrying the verdict and inventory); `revalidateStaleRun` (fresh discovery at the planned instant, same predicate, inventory compare by path, kind, `os.SameFile`, size, mtime; for untracked runs also `git ls-files`); `applyStaleRunScratch` (per-group revalidate, then remove files and directories deepest first; truthful per-group labels); `StaleRunReports`.
- `.../cleanup/cleanup_stale_runs_test.go` (new) — the four named tests.
- `.../cleanup/cleanup_apply.go` — stale groups split into untracked scratch (revalidated right before removal) and clean tracked (revalidated before the transaction); change labels `planned/applied stale-run deletion` and `... non-rollback stale-run deletion`; refused groups labeled `not applied: refused at final revalidation`; partial removal gives `STALE-RUN-SCRATCH-DELETE-RISK` and outcome risk; empty leaf directories of tracked stale runs removed after the transaction.
- `.../cleanup/cleanup_commands.go` — `--sweep-stale-runs` flag, refused with `--commit`; evaluation with `time.Now()`; reports appended after the outcome is set.
- `.../cleanup/cleanup_plan.go` — `OperationGroup.StaleRun *StaleRunEvaluation` field.
- `.../repositorymodel/repository_model.go` — `RunManifestFile.ContentBytes` keeps the contained manifest read. Exact lines changed (new file numbering): 70-71 (comment), 77 (field), 235 (assignment). Nothing else in the file.
- `skills/do-work/actions/cleanup.md` — exceptions line, Steps flag sentence, Pass 4 heading and new step 5 (four conditions, missing manifest, reports, consent flag, final check), scope sentence, tracked/untracked split, report example, commit comment and template, staging sentence, "does NOT do" bullet, checklist.
- `skills/do-work/docs/cleanup-guide.md` — Pass 4 title and stale paragraph; summary bullet.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — the Scoped command contracts line on non-rollback Pass 4 deletion.

## Scope changes

none. All nine files are in the REQ write set.

## Red-green evidence

RED at `25c00589` (base code, tests only): `TestCleanupReportsStaleRunsWithoutDeleting/dry_run: cleanup_stale_runs_test.go:144: stale candidate run-a not reported: []resultmodel.CommandFinding{}`, same for run-c and the held B/D/E reports in both modes. The sweep and revalidation tests failed with `unknown cleanup option "--sweep-stale-runs"` and runs A/C still present. `TestCleanupKeepsPass4OutputWithoutStaleRuns` passed on base, as the brief allows for the compatibility control.

GREEN at `0847d5ea`: all four pass. The revalidation test gained five plan-to-apply mutation subcases (late checkpoint claim untracked and tracked, changed file, new nested directory, symlink added). Mutation check: with `revalidateStaleRun` forced to return "", all five subcases fail.

Probe `REQ-781-probe.sh` from the worktree: `--- PASS` for all four, `REQ-781 probe PASS (4 named tests)`, about 3 s.

## Verification

- `go test -count=1 ./internal/cleanup/... ./internal/repositorymodel/...` — ok (cleanup 22.3 s, repositorymodel 1.3 s), one run, no retry needed.
- `go vet` on both packages — clean. `gofmt -l` — clean.
- `bash _dev/tests/action-shell-blocks.sh` — passed (98 blocks, 35 files). `shipped-package-reference-contract.sh` — PASS. `quiet-grep-pipeline-audit.sh` — passed. `git diff --check` — clean.
- Read-only dry run of the built CLI against the main checkout: 53 `CLEANUP-STALE-RUN`, 8 `CLEANUP-STALE-RUN-HELD` (6 for a missing manifest, 1 for REQ-781's own working file naming `2026-11-05-req711`), nothing deleted. Exit 1 there comes from pre-existing worktree findings, not from stale reports.
- `maintainer-verify.sh` not run (integrator owns it).

## P-A-U

- PLAN — one predicate in a new file, evaluated in the command with the real clock and re-run at apply with the planned instant; consent groups carry the verdict; existing exact-consumed branch untouched.
- APPLY — as planned; the repository model change is one field.
- UNIFY — `git diff --stat 78c281f7..0847d5ea`: 9 files, +959/-18. Each file reviewed; no debug output; the two run files in the main tree were never staged.

## Decisions

- **D-08 (DECIDE & STATE)** — Held reports only list runs idle for 14 days or with an unreadable inventory; a recently changed run is silent. This follows D-06's "old companions". Value: the list stays short. Risk: a fresh run is not explained.
- **D-09 (DECIDE & STATE)** — Each verdict names only the first hold reason, in this order: inventory, checkpoint readability, queue/working readability, manifest, backlink, then per-ID record and claim. Value: one clear reason. Risk: a second reason shows only after the first clears.
- **D-10 (DECIDE & STATE)** — Revalidation reuses the planned instant as "now". Any write after planning has a newer mtime, so it fails the idle check as well as the inventory compare. Value: deterministic tests. Risk: none known.
- **D-11 (DECIDE & STATE)** — A file that becomes tracked between plan and apply is normally refused by the existing per-group Git preflight; the `git ls-files` check in revalidation covers the shorter window after preflight. No test seam reaches that inner window, so it has no dedicated subcase. The partial-removal risk label also has no subcase because no portable fixture forces `Remove` to fail after a successful revalidation.
- **D-12 (DECIDE & STATE)** — The stale report's machine fields: `CLEANUP-STALE-RUN` and `CLEANUP-STALE-RUN-HELD`, severity info, evidence `[reason, "bytes=<n>"]`, path in `affected_paths`. The candidate's `next_argv` is `do-work-cli cleanup --sweep-stale-runs`, with a stop reason saying it needs the user's consent.

## Discovered Tasks

none.

## Integration seams

- `repository_model.go`: REQ-781 adds only lines 70-71, 77 and 235 (RunManifestFile comment and field, discovery assignment). Check them beside REQ-777's allocator edits after merge.
- `actions/cleanup.md`: REQ-780 will route work-item deletion to retire. The shared sentences are the "Do NOT use when" exceptions line and the "What This Action Does NOT Do" first bullet; keep both the retire route and "run scratch is deleted (`Status: consumed`, or stale with the user's `--sweep-stale-runs`)".
- The probe is unchanged and passes.

## Proposed CHANGELOG entry

**Cleanup lists stale run directories and deletes them only with --sweep-stale-runs**

What changes for an installed copy: `cleanup` now reports each run directory under `do-work/runs/` that is stale — every REQ its manifest names is finished and archived, no queued or working REQ or checkpoint claim refers to it, and nothing in it changed for 14 days — with its size and reason. The report does not change the exit status, and the automatic end-of-loop cleanup never deletes these runs. Run `cleanup --sweep-stale-runs` to delete them (preview with `--dry-run --sweep-stale-runs`); cleanup checks each run again just before deleting and keeps any run that changed. Runs with no manifest are kept. The existing `Status: consumed` sweep is unchanged.

## Proposed lesson

- When a deletion is authorized by a predicate rather than a recorded status, carry the planned instant and the full inventory (directories included) into apply and rerun the same predicate there; a mutation test that disables the final check must make every boundary subcase fail.

## Lessons read

- `lessons-do-work-cli.md` targeted bullets: `[family: time-is-not-authorization]` (lines 80, 136) and `[family: ignored-path-is-expendable]` (lines 48, 50); Scoped command contracts (line 238).
- REQ archived `## Lessons Learned` sections for REQ-409 and REQ-432 were not opened separately; their constraints (exact rooted inventory, guard order) are restated in the REQ's Exploration, which I followed.
