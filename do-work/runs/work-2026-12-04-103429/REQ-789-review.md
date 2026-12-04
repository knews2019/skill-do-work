# Review: REQ-789 (naming and accepting dirty linking documents during closing finalization)

**Approve** — REQ-789 (naming and accepting dirty linking documents during closing finalization) meets every requirement, stays inside its five declared files, and passes all probe, vet, and package tests.
Route B | `1e6d3e05..e86f3dde` (merge `e86f3dde`, RED `ad5de92a`, GREEN `66f82722`)

## What's built
- `prepareManifestJournal` (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go`) now digests regular repository-relative files listed in `manifest.CommitPaths` into `requeststate.StateOptions.AcceptedPreimageDigests`, so a dirty linking document or `do-work/lessons-index.md` that the manifest commits is accepted and rewritten in one commit.
- A refused request-state plan in prepare now returns `lifecycleRefusalError`, keeping the original error string while preserving `Refusal.Paths`. All four prepare call sites wrap their failure or refusal with `withLifecycleRefusalPaths`, copying those paths into `AffectedPaths` and adding the resolving-step evidence line.
- Apply-time `FINALIZATION-LIFECYCLE-PLAN` (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:61-65`) now passes `plan.Refusal.Paths` (nil-safe) into `finalizationFailure` instead of `nil`.

## Decisions / risks for you
- None that block shipping. The integrator still needs to update the stale sentence in `_dev/primes/lessons-releases.md:11` during the lesson phase (finding F3 below), as already noted in the hand-back.

## Named Review Checks

### (a) Safety — **Pass (two pre-existing concurrent/inter-phase windows noted in F2)**

A dirty linking document is accepted only when `manifest.CommitPaths` lists it. Tracing the exact bytes from prepare to commit:

1. **Prepare digest (`finalization_prepare.go:52-74, 145-149`).** `prepareManifestJournal` first requires an empty index (`git diff --cached --quiet --exit-code`, line 107). `commitPathPreimageDigests` hashes only entries present in `manifest.CommitPaths` that are repository-relative clean slash paths pointing to existing regular non-symlink files (`os.Lstat`, `info.Mode().IsRegular()`). Any dirty document absent from `commit_paths` gets no digest.
2. **Prepare plan and dirt check (`finalization_prepare.go:158-164` -> `internal/requeststate/state_plan.go:93, 488-517, 567-584` -> `internal/markdownlinks/move_rewrites.go:48-100`).** `PlanMoveRewrites` reads each tracked Markdown document outside `do-work/` (line 74) and `do-work/lessons-index.md` (line 107) and records `DocumentRewrite{Path, ExpectedBytes, Bytes}`. Its `blockingDirtyPaths` closure calls `preimageProvenDirtyPaths` (`state_plan.go:567-584`), which re-reads every dirty target from disk and accepts it only when its live SHA-256 equals `AcceptedPreimageDigests[path]`. An edit between `commitPathPreimageDigests` (line 148) and `BuildPlan` (line 158) fails the hash match and refuses `LINK-REWRITE-BLOCKED`.
3. **Journal preimage snapshot (`finalization_prepare.go:165-176, 251`, `finalization_journal.go:126, 186`).** `statePlan.TargetPaths` includes every `DocumentRewrite.Path` (`state_plan.go:462-469`). `snapshotImages(repositoryRoot, statePlan.TargetPaths)` stores full preimage bytes and mode in `journal.LifecyclePreimages`, sealed by `ImageSetSHA256`.
   - *Window 1 (pre-existing intra-prepare race):* Between `BuildPlan` (line 158) and `snapshotImages` (line 169), `snapshotImages` re-reads the file from disk without checking its digest against `commitPathPreimageDigests` or `DocumentRewrite.ExpectedBytes`. A concurrent external edit in that sub-millisecond window would be recorded as `LifecyclePreimages` (while `LifecyclePostimages` holds the rewrite of the older bytes), and apply would then plan and write the rewrite of the newer bytes.
   - *Manifest emit to finalize gap (by design):* `finalize --auto-manifest` stores `ExpectedRequestSHA256` and `ExpectedCheckpointSHA256`, not digests for extra paths. An edit to a listed path between `--auto-manifest` and `finalize --manifest` is hashed fresh at prepare time, matching the existing `commit_paths` contract.
4. **Apply preimage verification and re-plan (`finalization_apply.go:52-66, 269-302`).** At `PhasePrepared`, `imageSetState` (line 53) compares live disk bytes and mode for every target against `LifecyclePreimages` and `LifecyclePostimages`. Any edit after prepare (or before resume) matches neither and refuses `FINALIZATION-LIFECYCLE-CONFLICT`. On `state == "pre"`, `lifecyclePlan` (line 269) passes `AcceptedPreimageDigests: recordedPreimageDigests(journal.LifecyclePreimages)` into `requeststate.BuildPlan`. Any edit between `imageSetState` and `lifecyclePlan` mismatches the recorded digest and refuses `LINK-REWRITE-BLOCKED` -> `FINALIZATION-LIFECYCLE-PLAN`.
5. **Apply write expected-bytes check (`finalization_apply.go:67` -> `internal/requeststate/state_apply.go:34-131` -> `internal/gittransaction/git_transaction.go:527-559`).** `plan.ExistingDirtyTargetPaths` carries the proven dirty targets (`state_plan.go:478`), with `Commit: false`. `gittransaction.ExecuteTransaction` verifies each dirty target is tracked and unstaged and snapshots it for rollback. Before replacing each rewritten document, `ApplyPlan` (`state_apply.go:108-120`) re-reads the file and enforces `bytes.Equal(currentDocumentBytes, rewrite.ExpectedBytes)`, aborting and rolling back on any mismatch before `atomicfile.ReplaceExisting(absolutePath, rewrite.Bytes)`.
6. **Commit verification (`finalization_apply.go:117-158, 544-554`, `finalization_discovery.go:1612-1651`, `internal/gittransaction/exact_commit.go:17-104`).** At `PhaseReleaseApplied`, `preparedCommitIdentity` (line 122) hashes the exact worktree diff of `EffectiveCommitPaths` into `journal.PreparedDiffSHA256`. `CommitExactPaths` stages and commits `EffectiveCommitPaths`, and `verifyPreparedCommit` checks that the committed diff equals `PreparedDiffSHA256`, flagging any change between line 122 and commit as `OutcomeRisk`.
   - *Window 2 (pre-existing inter-phase gap):* Between `ApplyPlan` (line 67, persisting `PhaseLifecycleApplied`) and `preparedCommitIdentity` (line 122), `advanceJournal` does not re-check `LifecyclePostimages` (and `verifyFinalState` at line 607 checks only `ArchivedPath` and `ReleasePostimages`). If a run crashes or pauses in that interval and an external edit changes the rewritten file before line 122, `preparedCommitIdentity` hashes and commits the edited bytes.

Both windows are pre-existing architecture traits across all lifecycle targets, not defects introduced by REQ-789. On an uncontended run, and against any edit between prepare and apply/resume, between `lifecyclePlan` and `ApplyPlan`, or between `preparedCommitIdentity` and commit, the exact bytes the plan read are rewritten and committed.

### (b) Dirty document not in `commit_paths` — **Pass**

When a dirty linking document or `do-work/lessons-index.md` is not listed in `manifest.CommitPaths`, `commitPathPreimageDigests` omits it. `planLinkRewrites` (`state_plan.go:498-513`) collects every unaccepted dirty rewrite path in `blocked` and stores the full slice in `StateRefusal.Paths`. `prepareManifestJournal` (`finalization_prepare.go:161`) returns `lifecycleRefusalError` before `PlannedPostimages`, before `snapshotImages`, before adopting release payloads, and before `writeJournal`, so nothing changes on disk or in Git. `withLifecycleRefusalPaths` (`finalization_commands.go:344-353`) copies all `refusal.Paths` into `Findings[0].AffectedPaths` and appends the resolving-step evidence line naming each path. `TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths` verifies both `finalize --auto-manifest` and `finalize --manifest` (including unchanged `HEAD` and unchanged file bytes). Standalone `complete` and `cancel` (`internal/requeststate/state_commands.go`) remain untouched, and `TestURClosureRefusesWhenALinkingDocumentIsDirty` still passes.

### (c) Entry-path sweep — **Pass**

Repo-wide grep confirmed every production caller of `prepareManifestJournal`, `prepareJournal`, `prepareBoundJournal`, `FinalizeBound`, and `lifecyclePlan`:

| Entry path | Call chain | Refusal paths preserved? |
|---|---|---|
| `finalize --manifest <path>` | `handleFinalize` (`finalization_commands.go:42`) -> `prepareJournal` -> `prepareBoundJournal` -> `prepareManifestJournal` | Yes. Line 44 wraps `FINALIZATION-PREPARE` with `withLifecycleRefusalPaths`. Tested. |
| `finalize --auto-manifest` (dry run 1, draft manifest) | `handleAutoManifest` (`finalization_auto_manifest.go:193`) -> `prepareManifestJournal(..., nil, true)` | Yes. Line 195 wraps `FINALIZATION-PREPARE-REFUSED` with `withLifecycleRefusalPaths`. Tested. |
| `finalize --auto-manifest` (dry run 2, finalized manifest) | `handleAutoManifest` (`finalization_auto_manifest.go:208`) -> `prepareManifestJournal(..., manifestBytes, true)` | Yes. Line 209 wraps `FINALIZATION-PREPARE-REFUSED` with `withLifecycleRefusalPaths`. |
| `advance --finalization-manifest <path>` | `executeAdvanceFinalization` (`internal/lifecycleadvance/finalization_gate.go:35`) -> `finalization.FinalizeBound` (`finalization_commands.go:55`) -> `prepareBoundJournal` -> `prepareManifestJournal` | Yes. Line 59 wraps non-binding `FINALIZATION-PREPARE` with `withLifecycleRefusalPaths`. `finalization_gate.go:40-41` returns `result` directly with findings intact. |
| Resume / recovery from an existing journal | `finalize --manifest` (`finalization_prepare.go:118-126`), `recover-finalization` (`finalization_commands.go:95,112`), `recover` (`internal/lifecycleadvance/recovery_commands.go:49`) -> `advanceJournal` (`finalization_apply.go:52-66`) | Yes. `FINALIZATION-LIFECYCLE-CONFLICT` (line 55) passes `imagePaths(journal.LifecyclePostimages)`. `FINALIZATION-LIFECYCLE-PLAN` (line 61-65) passes `plan.Refusal.Paths` into both `Findings[0].AffectedPaths` (`finalization_apply.go:681`) and `Finalization.BlockedPaths` (`finalization_apply.go:718`), which `setAsideProjection` (`finalization_commands.go:284`) also preserves during `recover-finalization`. |
| Standalone `complete` / `cancel` | `handleStateCommand` (`internal/requeststate/state_commands.go:37`) -> `BuildPlan` -> `ApplyPlan` | Unchanged (constraint honored). No `commit_paths`; `refusalResult` already propagates `StateRefusal.Paths`. |

**Does `finalization_apply.go:61-65` need a test?** Not as a blocker. It is a four-line nil-safe pass-through into `finalizationFailure`, which is already tested with non-nil paths, and decision D-04 explicitly left it untested. Note one detail: D-04 said reaching it needs "a linking document edited between prepare and apply", but editing an already-planned linking document hits `imageSetState` at line 53 first (`FINALIZATION-LIFECYCLE-CONFLICT`). Line 61 actually fires when a *different* tracked `.md` document outside `LifecyclePreimages` is edited after prepare to link a moved record (or when a post-prepare archive collision appears). That scenario is deterministic and easy to cover in ~15 lines without concurrency hooks, so I record the missing test as a Minor report-only finding (F1).

### (d) Prepare error text — **Pass**

`lifecycleRefusalError.Error()` (`finalization_prepare.go:43-45`) returns `fmt.Sprintf("lifecycle plan refused: %s: %s", err.Code, err.Reason)`, which is byte-identical to the old `fmt.Errorf("lifecycle plan refused: %s: %s", statePlan.Refusal.Code, statePlan.Refusal.Reason)` at `1e6d3e05`. All four callers still pass `err.Error()` as `Evidence[0]`, and refusals without paths return unchanged.

### Anti-bloat count — **Clean**

- Unplanned files: **0** (exact 5 files declared in `## Scope`).
- New CLI flags, manifest fields, or `StateOptions` fields: **0** (reuses `AcceptedPreimageDigests` and `--extra-path`).
- Unplanned production helpers or types: **0** (`lifecycleRefusalError` = D-02, `commitPathPreimageDigests` = D-01, `withLifecycleRefusalPaths` = D-03).
- Decorative tests: **0** (exact 2 named tests from D-07; 3 shared constants and 4 small test helpers in `finalization_closure_links_test.go`, each called 2 to 3 times).

### `finalization_auto_manifest.go` check — **Pass**

Verified in `git diff 1e6d3e05..e86f3dde`: the only edits in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` are the two `withLifecycleRefusalPaths` wraps at lines 195 and 209 (+2/-2, zero line-number shift, ready for REQ-790 (auto-manifest provenance check)).

## Findings

**Important:**
- None

**Minor:**
- **F1:** `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:61-65` has no dedicated test for the folded-in `FINALIZATION-LIFECYCLE-PLAN` refusal path, and D-04's trigger note is slightly imprecise (an edit to an already-planned linking document hits `imageSetState` at line 53 first; line 61 fires when an unrelated tracked Markdown file not in `LifecyclePreimages` is edited after prepare to link a moved record, which is deterministic to test). — `impact-negligible` -> report only
- **F2:** Two narrow pre-existing windows remain for non-manifest-digested targets across prepare -> apply -> commit: `snapshotImages` (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go:169`) re-reads target files without checking them against `commitPathPreimageDigests` / `DocumentRewrite.ExpectedBytes`, and `advanceJournal` does not re-verify `LifecyclePostimages` between `ApplyPlan` (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:67`) and `preparedCommitIdentity` (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:122`). Pre-existing across all lifecycle targets, not introduced by REQ-789 (naming and accepting dirty linking documents during closing finalization). — `impact-negligible` -> report only
- **F3:** `_dev/primes/lessons-releases.md:11` (the 0.335.18 bullet for REQ-785 (rewriting links to moved records on UR closure)) still ends with "so a closing REQ's own lesson edits go in after finalization", which REQ-789 (naming and accepting dirty linking documents during closing finalization) makes stale. Already queued for the integrator's lesson update in REQ-789's Exploration and hand-back; not builder scope drift. — `impact-user-visible` -> report only

**Nit:**
- None

## Requirements Checklist
- [x] A refused lifecycle plan in prepare becomes a typed finding whose `affected_paths` lists every path in the refusal and whose evidence keeps the inner code (`LINK-REWRITE-BLOCKED`), keyed on "the refusal carries paths" — delivered (`finalization_prepare.go:38-45,161`, `finalization_commands.go:44,59,344-353`, `finalization_auto_manifest.go:195,209`).
- [x] The finding's next action names the resolving step: commit or restore each named path, then run finalize again — delivered (`finalization_commands.go:351`, also naming `commit_paths` / `--extra-path` per D-03).
- [x] A dirty document that needs the rewrite and is listed in `commit_paths` is accepted via `AcceptedPreimageDigests` with no new option or flag, and the finalization commit carries the caller's edit plus the rewrite — delivered (`finalization_prepare.go:52-74,148`, pinned by `TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths`).
- [x] A dirty document not in `commit_paths` still refuses with its path named, and standalone `complete` and `cancel` calls are unchanged — delivered (pinned by `TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths` and untouched `internal/requeststate/`).
- [x] Original input UR-207 (closing the two link-rewrite gaps left by REQ-785) item F2 resolved without adding a second move-link planner — delivered.
- [x] TDD RED-before-GREEN verified (`ad5de92a` added only the two tests; `66f82722` added the four production edits).

## Acceptance Testing

**Result: Pass** (Implementation and Integration stages verified)
- `bash do-work/runs/work-2026-12-04-103429/REQ-789-probe.sh`: PASS (both named tests pass; no `PlanMoveRewrites(` call in non-test `internal/finalization/`).
- `go vet ./internal/finalization/... ./internal/requeststate/... ./internal/lifecycleadvance/...`: exit 0, no warnings.
- `go test -count=1 ./internal/finalization/... ./internal/requeststate/... ./internal/lifecycleadvance/...`: all green (`internal/finalization` 59.9s, `internal/requeststate` 9.3s, `internal/lifecycleadvance` 47.3s).

## Suggested Additional Testing
- **Unassessed delivery stages:** Deployment and Live acceptance are unassessed here (not yet released or run against an installed copy; the integrator runs the repository gate and release checks after review).
- **Edge case:** Add a ~15-line test covering `finalization_apply.go:61-65` by preparing a journal, dirtying a separate tracked `.md` document (not in `LifecyclePreimages`) with a link to `REQ-030`, calling `advanceJournal`, and asserting `FINALIZATION-LIFECYCLE-PLAN` populates `AffectedPaths` and `BlockedPaths`.
- **Edge case:** Exercise two simultaneous dirty linking documents outside `commit_paths` to confirm both appear in `AffectedPaths` and in the resolving-step evidence line.

## Scores (on the record — not the headline)

**Overall: 96%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All 4 acceptance criteria and UR-207 F2 delivered |
| Code Quality | 95% | Minimal, idiomatic Go, byte-identical prepare text, clean Naming for Reach |
| Test Adequacy | 90% | Strong RED-GREEN tests for both prepare paths; apply-time line 61 untested (F1) |
| Scope | 100% | Exact 5 Scope files, 0 bloat, auto-manifest edits limited to lines 195 and 209 |
| Risk | Low | Two narrow pre-existing concurrent/inter-phase windows (F2), none introduced by REQ-789 |
| Acceptance | Pass | Implementation and Integration verified (probe, vet, and 3 test packages green) |

## Follow-ups created
- None (3 findings report only)

## Review

**Overall: 96%** | 2026-12-04T11:20:48Z
**Verdict:** Approve

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:**
- None

**Minor findings:**
- F1: `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:61-65` (`FINALIZATION-LIFECYCLE-PLAN` path pass-through) has no dedicated test, and D-04's trigger note should say an unrelated tracked Markdown file edited after prepare (already-planned targets hit `imageSetState` at line 53 first) — `impact-negligible` -> report only
- F2: Pre-existing narrow TOCTOU/inter-phase windows remain between `BuildPlan` (`finalization_prepare.go:158`) and `snapshotImages` (`finalization_prepare.go:169`) and between `ApplyPlan` (`finalization_apply.go:67`) and `preparedCommitIdentity` (`finalization_apply.go:122`) across all non-manifest-digested lifecycle targets — `impact-negligible` -> report only
- F3: `_dev/primes/lessons-releases.md:11` (the 0.335.18 REQ-785 bullet) still states that a closing REQ's own lesson edits go in after finalization; already noted for the integrator's lesson phase — `impact-user-visible` -> report only

**Acceptance:** Pass — Implementation and Integration stages verified (`REQ-789-probe.sh`, `go vet`, and `go test -count=1` across `internal/finalization`, `internal/requeststate`, and `internal/lifecycleadvance` all passed).
**Restatement sweep:** redefined closing-finalization acceptance of dirty linking documents in `commit_paths` (`_dev/primes/lessons-releases.md:11` stale sentence flagged in F3; full cross-repo sweep skipped because this is not the wave's last integration).
**Suggested testing:** 3 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
