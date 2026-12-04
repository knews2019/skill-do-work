# REQ-789 hand-back — a closing finalization names every dirty linking document and accepts the ones it commits

Branch `worktree-agent-REQ-789-closing-finalization-names-and-accepts-dirty-link-docs`, tip `66f82722`, base main `7a282611`. Not pushed.

## Commits

- `ad5de92a` [REQ-789] RED: closing finalization with a dirty lessons index, named and accepted
- `66f82722` [REQ-789] GREEN: closing finalization accepts listed dirty link docs and names refused paths

## Files

All under `skills/do-work/tools/do-work-cli/internal/finalization/`.

- `finalization_prepare.go` — new `lifecycleRefusalError{Code, Reason, Paths}` (lines 36-45), `Error()` text byte-identical to the old `fmt.Errorf`. New `commitPathPreimageDigests` (lines 47-75): digests every commit_paths entry that is a regular file inside the repository (Lstat, skips symlinks, directories, missing, absolute and `..` paths). `StateOptions.AcceptedPreimageDigests` set from it (line 148). The refusal returns the typed error by value (line 161). Added import `path`.
- `finalization_commands.go` — new `withLifecycleRefusalPaths` (lines 341-354). Wraps the `FINALIZATION-PREPARE` failure in `handleFinalize` (line 44) and `FinalizeBound` (line 59). Added import `strings`.
- `finalization_auto_manifest.go` — the two `FINALIZATION-PREPARE-REFUSED` returns wrapped with `withLifecycleRefusalPaths` (lines 195 and 209). Nothing else.
- `finalization_apply.go` — the `FINALIZATION-LIFECYCLE-PLAN` failure passes `plan.Refusal.Paths` (nil-safe) instead of nil (lines 61-65).
- `finalization_closure_links_test.go` — the two named tests, fixture helpers `seedLessonsIndexClosure`, `dirtyLessonsIndex`, `lessonsIndexRow`, and the assertion helper `assertNamedLessonsIndexRefusal`. Added import `strconv`.

## Scope changes

none

## Red-green evidence

RED (probe against `ad5de92a`, exit 1, output kept at `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/31b3af1f-ca9d-4785-a93a-b4d24cdc0d2e/scratchpad/build-REQ-789/red-probe.txt`):

```
finalization_closure_links_test.go:186: auto-manifest result = ... Outcome:"refused" ... Code:"FINALIZATION-PREPARE-REFUSED" ... AffectedPaths:[]string(nil), Evidence:[]string{"lifecycle plan refused: LINK-REWRITE-BLOCKED: the transition moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the transition again"} ...
--- FAIL: TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths (0.10s)
finalization_closure_links_test.go:228: affected_paths = [], want [do-work/lessons-index.md] (finding ... Code:"FINALIZATION-PREPARE-REFUSED" ...)
--- FAIL: TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths (0.10s)
```

The package compiled at RED. Both failures match the brief's expectation (accepted test fails at `emitClosureManifest` with LINK-REWRITE-BLOCKED; refusal test fails on nil `AffectedPaths`).

GREEN (probe against `66f82722`):

```
REQ-789 probe PASS (2 named tests, one move-link planner)
bash  1.56s user 1.07s system 110% cpu 2.380 total
```

## Verification

Run from the worktree, at `66f82722`:

1. `go test -count=1 ./internal/finalization/... ./internal/requeststate/... ./internal/lifecycleadvance/...` — all ok, first run, no retry: finalization 60.3s, requeststate 9.9s, lifecycleadvance 47.0s.
2. `go vet` on the same three packages — clean. `gofmt -l internal/finalization/` — empty.
3. Named regressions, all `--- PASS`, none edited: `TestFinalizationCommitCarriesClosureLinkRewrites` (1.08s), `TestReleaseGuardIgnoresClosureLinkRewrites` (0.35s), `TestFinalizeAcceptsWorkingRequestDirtWrittenByThePipeline` (0.66s), `TestURClosureRefusesWhenALinkingDocumentIsDirty` (0.11s).
4. `bash do-work/runs/work-2026-12-04-103429/REQ-789-probe.sh` — PASS in 2.4s.
5. `bash _dev/tests/contract-regressions.sh` exit 0, `bash _dev/tests/shipped-package-reference-contract.sh` exit 0, `bash _dev/tests/quiet-grep-pipeline-audit.sh` exit 0, `git diff --check main...HEAD` exit 0.

## P-A-U

- **PLAN:** Follow D-01–D-04 exactly: digest commit_paths bytes into `AcceptedPreimageDigests` in prepare, return a typed refusal with unchanged text, project its paths through one helper at the four prepare call sites, and pass refusal paths on apply's lifecycle-plan failure. Tests first with the D-07 names.
- **APPLY:** RED commit with tests only, then the four production edits in one GREEN commit, `gofmt -w` on the touched files. No other file written.
- **UNIFY:** `git diff --stat main...HEAD` lists exactly the five Scope files (190 insertions, 6 deletions). `git status --short` is empty. `git diff --name-only main...HEAD` shows `state_plan.go`, `move_rewrites.go` and `finalization_journal.go` untouched. `grep 'PlanMoveRewrites('` in non-test finalization code finds nothing (probe check). No debug output in the diff.

## Decisions

- **D-08 (DECIDE & STATE):** `withLifecycleRefusalPaths` also returns the result unchanged when it has no findings, besides the brief's "no typed refusal or no paths" rule. Value: no index panic if a future caller passes an empty result. Risk: none; all four current callers always build one finding.
- **D-09 (DECIDE & STATE):** `commitPathPreimageDigests` skips a path that cleans to `.`, `..`, or starts with `../` or `/`, in addition to absolute paths. Value: never reads outside the repository. Risk: none; `normalizeRepositoryPaths` still refuses those paths later with its unchanged message.
- **D-10 (DECIDE & STATE):** The refusal test asserts exactly one evidence line holding `LINK-REWRITE-BLOCKED` and exactly one holding both `commit or restore` and `finalize again`. The inner reason also says "commit or restore them, then run the transition again", so the second check needs both phrases to stay unambiguous. Value: the test pins the new line, not the old wording. Risk: if REQ-788 F1 later rewords the inner reason to say "finalize again", the count becomes 2 and this test must be updated.

## Discovered Tasks

none

## Integration seams

- **REQ-788 (released 0.335.20):** `internal/requeststate/state_plan.go` and `internal/markdownlinks/move_rewrites.go` are untouched (`git diff --name-only main...HEAD` lists neither). The REQ-785 and REQ-788 regressions listed under Verification pass unchanged. No second planner: finalization does not call `PlanMoveRewrites(`.
- **REQ-790 (next in chain):** my only edits in `finalization_auto_manifest.go` are the two wraps, final lines 195 (first dry run, draft manifest) and 209 (second dry run): `return withLifecycleRefusalPaths(autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-PREPARE-REFUSED", err.Error()), err)`. Line numbers did not shift. `finalization_journal.go` is untouched.
- **`advance --finalization-manifest`:** reaches prepare through `FinalizeBound`, now wrapped. `internal/lifecycleadvance` passes (47.0s).
- **Behavior note for the integrator:** with digests set, prepare's `StatePlan.ExistingDirtyTargetPaths` now holds proven dirty targets (`state_plan.go:476-479`). Prepare never applies its plan, so nothing reads it there. Apply's own plan was already built this way.

## Proposed CHANGELOG entry

**Closing Finalization Accepts a Listed Dirty Lessons Index and Names Refused Paths**

What changes for an installed copy: a closing finalization now accepts a dirty linking document or `do-work/lessons-index.md` that the manifest lists in `commit_paths` (for example through `finalize --auto-manifest --extra-path`). The finalization commit carries your edit and the link or token rewrite together. Every prepare refusal that carries paths now names them in `affected_paths` and adds the next step: commit or restore each named path, or list it in `commit_paths`, then run finalize again.

## Proposed lesson

- [family: opaque-evidence-projection] REQ-789: **an error string is a projection that drops paths.** Prepare turned a request-state refusal into `fmt.Errorf`, so a closing finalization blocked on a dirty lessons index named no file, and the dirty file listed in `commit_paths` refused even though finalization commits it anyway. Keep a refusal typed until the finding is built, and accept bytes the caller already vouches for. The integrator should also edit the 0.335.18 REQ-785 bullet in `_dev/primes/lessons-releases.md` (line 11): its last sentence, "so a closing REQ's own lesson edits go in after finalization", is now stale, because the lesson edit goes in through `--extra-path`.

## Lessons read

- `_dev/primes/lessons-releases.md` lines 5-11, family `canonical-link-outlives-its-target` (4 bullets, including the 0.335.18 REQ-785 bullet).
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` lines 9-11 and 79-80 (`guard-on-one-entry-path`: REQ-772, REQ-784, REQ-788, 0.305.31, REQ-658) and lines 99 and 106 (`opaque-evidence-projection`: REQ-430, REQ-446).
- REQ-788 D-07/D-08 and its hand-back § Integration seams, via the REQ-789 Exploration section (no separate read; the brief's pointers were sufficient).
