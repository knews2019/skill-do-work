# Builder brief for REQ-789 — a closing finalization names every dirty linking document and accepts the ones it commits

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases.

- Operative name and branch — `worktree-agent-REQ-789-closing-finalization-names-and-accepts-dirty-link-docs`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-789-closing-finalization-names-and-accepts-dirty-link-docs`. The coordinator creates it from main HEAD immediately before dispatch. Do not create it yourself.
- Read the current request, including D-01–D-07, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-789-closing-finalization-names-and-accepts-dirty-link-docs.md`. The verbatim source is `do-work/user-requests/UR-207/input.md`.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/REQ-789-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/REQ-789-progress.log`. Append a `<UTC> <phase> <command>` line before and after each command expected to run for more than a minute.
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.
- You need only plain shell, git and file edits. All Go commands run from `skills/do-work/tools/do-work-cli` inside the worktree.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. The REQ's Open Questions (D-01–D-07), Exploration and Scope. Exploration holds every file:line pointer at main `7a282611` and the result of a scratch prototype of D-01.
3. The released dependency REQ-788: `do-work/archive/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md` (Decisions D-07 and D-08) and `do-work/runs/work-2026-12-04-103429/REQ-788-handback.md` § Integration seams. The shared planner is `markdownlinks.PlanMoveRewrites`. The request-state dirt rule is the inline closure in `internal/requeststate/state_plan.go:498-511`. **Do not edit either one, and do not add a second planner.**
4. Lessons: `_dev/primes/lessons-releases.md` lines 5-11 (`canonical-link-outlives-its-target`), and in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` the bullets at lines 9-11 and 79-80 (`guard-on-one-entry-path`) and 99 and 106 (`opaque-evidence-projection`). `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md` § Lessons Learned names this exact refusal.

## Design (fixed by D-01–D-04)

All files are under `skills/do-work/tools/do-work-cli/internal/finalization/`.

- **`finalization_prepare.go` — acceptance (D-01).** Add a helper named `commitPathPreimageDigests(repositoryRoot string, commitPaths []string) map[string]string`. For each commit path that is non-empty, not absolute and cleans to a path inside the repository, it reads the file when it is an existing regular file (use `os.Lstat`, skip symlinks, directories and missing files) and maps the cleaned slash path to `digestBytes(contents)`. It silently skips anything else: the existing `normalizeRepositoryPaths(manifest.CommitPaths)` call later in the function still refuses a bad path with its unchanged message. Set `AcceptedPreimageDigests: commitPathPreimageDigests(repositoryRoot, manifest.CommitPaths)` in the `requeststate.StateOptions` literal (lines 104-108). Nothing else is needed for acceptance: the request-state closure already drops digest-proven dirt, and apply's `lifecyclePlan` already accepts the journal's lifecycle preimages.
- **`finalization_prepare.go` — typed refusal (D-02).** Add `type lifecycleRefusalError struct { Code, Reason string; Paths []string }`. Its `Error()` returns exactly `fmt.Sprintf("lifecycle plan refused: %s: %s", Code, Reason)`, the same bytes as today. At lines 117-121, return `lifecycleRefusalError{Code: statePlan.Refusal.Code, Reason: statePlan.Refusal.Reason, Paths: statePlan.Refusal.Paths}` in place of the `fmt.Errorf`. Return it as a value or a pointer, but use the same form in `errors.As`.
- **`finalization_commands.go` — one helper (D-03).** Add `withLifecycleRefusalPaths(result resultmodel.CommandResult, err error) resultmodel.CommandResult`. When `errors.As(err, &refusal)` finds a `lifecycleRefusalError` with at least one path, it sets `result.Findings[0].AffectedPaths` to the refusal paths and appends one evidence line: `commit or restore each named path, or list it in commit_paths (finalize --auto-manifest --extra-path), then run finalize again: <paths joined with ", ">`. Otherwise it returns the result unchanged. Wrap the two `commandFailure(..., "FINALIZATION-PREPARE", err.Error())` calls at line 43 (`handleFinalize`) and line 58 (`FinalizeBound`) with it. The outer codes do not change.
- **`finalization_auto_manifest.go` — the same helper (D-03).** Wrap both `autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-PREPARE-REFUSED", err.Error())` calls, at lines 195 and 209, with `withLifecycleRefusalPaths`. Change nothing else in this file: REQ-790 edits this block next.
- **`finalization_apply.go` — the resume path (D-04).** At lines 59-61, when `lifecyclePlan` returns an error, pass `plan.Refusal.Paths` (nil when `plan.Refusal` is nil) to `finalizationFailure` in place of `nil`. One nil-safe change, no new test.

## Commit 1 — RED, tests only

Add the two tests below to `internal/finalization/finalization_closure_links_test.go`, with these exact names (D-07). Give each a leading comment that names the failure it pins: REQ-785's integrator hit this refusal on its own lesson edit and had to commit the lesson after finalization (REQ-785 decision D-14), which the Step 9 contract forbids.

Shared fixture, put in one small helper in the same file:
1. `repositoryRoot := newFinalizationRepository(t)`.
2. Write `do-work/lessons-index.md` BEFORE seeding (the seed helper runs `git add .` and commits): a line `| Path | Tokens |`, a line `| --- | --- |`, and a row `` | `docs/lessons.md` | N | `` where N is `(len(satellite bytes)+3)/4` for the satellite bytes before the rewrite. The satellite bytes are `"# Lessons\n\n- A lesson. " + linkText + "\n"`, which is what `seedClosureLinkFinalization` writes.
3. `seedClosureLinkFinalization(t, repositoryRoot, "docs/lessons.md", "[REQ-030](../do-work/archive/REQ-030-x.md#lessons-learned)")`.
4. Dirty the index with the caller's own edit, for example one more row for another satellite, `` | `docs/other.md` | 5 | ``. Leave it uncommitted.

| Test | Steps and assertions |
| --- | --- |
| `TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths` | Run `emitClosureManifest(t, root, "--provenance", "primary_commit", "--extra-path", "do-work/lessons-index.md")`; assert `emitted.CommitPaths` contains `do-work/lessons-index.md`. Run `runAutoManifest(root, "--manifest", writeClosureManifest(t, emitted))` and require success. Find the record-moving commit as `TestFinalizationCommitCarriesClosureLinkRewrites` does (`git log -1 --format=%H -- do-work/archive/UR-030/REQ-030-x.md`). Finalization makes two commits (the finalize commit, then `record commit hash`), so pin that commit and never `HEAD~1`. Assert its `diff-tree` names `do-work/lessons-index.md` and `docs/lessons.md`. Assert `git show <commit>:do-work/lessons-index.md` equals the expected bytes: the caller's added row is present AND the `docs/lessons.md` row holds the post-rewrite count, `(len(rewritten satellite)+3)/4`. Assert `git status --porcelain -- do-work/lessons-index.md docs/lessons.md` is empty. |
| `TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths` | Part 1, auto-manifest: call `runAutoManifest` directly (`emitClosureManifest` fails the test on a refusal) with the same arguments as `emitClosureManifest` but with no `--extra-path`. Assert outcome refused, `Findings[0].Code == "FINALIZATION-PREPARE-REFUSED"`, `Findings[0].AffectedPaths` equal to exactly `[do-work/lessons-index.md]`, one evidence line containing `LINK-REWRITE-BLOCKED`, and one containing both `commit or restore` and `finalize again`. Part 2, `finalize --manifest`: in a second fresh fixture, emit the manifest while the index is still clean (before step 4), drop `do-work/lessons-index.md` from `emitted.CommitPaths`, then dirty the index and run `runAutoManifest(root, "--manifest", writeClosureManifest(t, emitted))`. Assert outcome not success, `Findings[0].Code == "FINALIZATION-PREPARE"`, the same `AffectedPaths`, HEAD unchanged and the index bytes unchanged. |

Run the GREEN probe (below) against your RED commit. Expected at RED: the accepted test fails at `emitClosureManifest` (auto-manifest refuses `LINK-REWRITE-BLOCKED`), and the refusal test fails on `AffectedPaths` being nil. Save that output. The package must compile at RED.

## Commit 2 — GREEN

Apply the Design above, nothing more. Keep the error text of prepare byte-identical. Run `gofmt -w` on the touched files.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`, run `go test -count=1 ./internal/finalization/... ./internal/requeststate/... ./internal/lifecycleadvance/...` (log the start and end in the progress log; finalization takes about a minute). Run `go vet` on the same packages and `gofmt -l` on the five Scope files. Report package times. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. Run the REQ-785 and REQ-788 regressions by name and report them: `TestFinalizationCommitCarriesClosureLinkRewrites`, `TestReleaseGuardIgnoresClosureLinkRewrites`, `TestFinalizeAcceptsWorkingRequestDirtWrittenByThePipeline` (finalization) and `TestURClosureRefusesWhenALinkingDocumentIsDirty` (requeststate). None of them may be edited.
3. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/REQ-789-probe.sh` with your worktree as the working directory. It must print `REQ-789 probe PASS (2 named tests, one move-link planner)` within 30 seconds. Record the runtime and output.
4. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh` and `git diff --check main...HEAD`. Confirm `git diff --stat main...HEAD` lists exactly the five Scope files and `git status --short` is empty after both commits.

Write only the five Scope files and the two main-tree notes above. Commit by exact path (never `git add -A` or `git commit -a`). Begin both subjects with `[REQ-789]` and end both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. RED commit first, then GREEN. Keep the branch local, never push. Builders in this run are chained by depends_on, so you build alone. The repository gate `_dev/tests/maintainer-verify.sh`, the merge, `CHANGELOG.md` and `VERSION` belong to the integrator: never run or edit them. Never edit any other `do-work/` path or anything under `/Users/t2/.claude/`. Record open choices as D-08 onward and continue unattended.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — explain each change or write `none`.
- `## Red-green evidence` — the RED failure lines for both tests and the GREEN PASS lines.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the exact branch diff checks.
- `## Decisions` — D-08 onward, DECIDE & STATE or ESCALATE, each with Value and Risk.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title and a short "What changes for an installed copy" paragraph: a closing finalization now accepts a dirty linking document or lessons index that the manifest lists in commit_paths, and every prepare refusal that carries paths names them in `affected_paths`.
- `## Proposed lesson` — one bullet or `none`. If you write one, it should also say that the last sentence of the REQ-785 bullet in `_dev/primes/lessons-releases.md` line 11 ("so a closing REQ's own lesson edits go in after finalization") is now stale; the integrator edits that file, not you.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-788 (released 0.335.20) owns `markdownlinks.PlanMoveRewrites` and the request-state dirt closure. | Confirm `state_plan.go` and `move_rewrites.go` are untouched, and that the REQ-785 and REQ-788 regressions above pass unchanged. |
| REQ-790 (next in the chain) edits `finalization_auto_manifest.go` near lines 193-202 (provenance and earlier merges checked before the first dry run) and `finalization_journal.go`. | Name your exact edits in `finalization_auto_manifest.go` (only the two `withLifecycleRefusalPaths` wraps at the first and second dry run) with their final line numbers, and confirm `finalization_journal.go` is untouched. |
| `advance --finalization-manifest` reaches prepare through `FinalizeBound` (`internal/lifecycleadvance/finalization_gate.go:35`). | Report the lifecycleadvance package result. |

## Notes for the integrator

- The focused baseline `REQ-789-preflight-probe.sh` (10 existing tests in requeststate and finalization) passed at main `7a282611` in 6 seconds. The coordinator records it with the repository gate via `advance`.
- The GREEN probe failed at main `7a282611` in about 1 second because the named tests are absent, as expected. Run it through `-- --probe-file` after the merge. Both probe scripts pass the quiet-grep scanner directly (`quiet_grep_pipeline_offenders`), because the repository audit sees tracked files only.
- REQ-788 review findings F1 (the "transition" wording) and F2 (the publication dirt check reads worktree vs HEAD) stay report only: D-05 and D-06 give the reasons.
- The Step 9 contract in `skills/do-work/actions/work-finalization-reference.md:15` already routes lesson paths through `--extra-path`; after this REQ that contract works for a closing REQ, so no prose change is needed.
