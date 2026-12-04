# REQ-785 hand-back: a lifecycle move rewrites links to the moved records in the same commit

Branch `worktree-agent-REQ-785-ur-closure-rewrites-links-to-moved-records`, tip `3467f6f191ba0ead3f6568065388aebd0a30d68a`, base main `f692b31f`. Local only, not pushed.

## Commits

- `b2b2fe6c` [REQ-785] RED: pin closure link rewrites, blob-URL repointing and the release-guard bookkeeping rule
- `3467f6f1` [REQ-785] GREEN: a lifecycle move rewrites links to the moved records in the same commit

## Files

Paths are under `skills/do-work/tools/do-work-cli/` unless they start with `skills/do-work/actions/`.

- `internal/markdownlinks/markdown_links.go` (new): leaf package, standard library only. `ResolveTarget` (raw link target to repository path, fragment and form), `ScanLinks` (every resolvable `](`…`)` destination with byte offsets), `RewriteTargets(contents, documentPath, moveMap, blobPrefix)` (keeps the link's form and fragment; a destination `#fragment` replaces the link's), `BlobPrefixFromOrigin(ctx, root)` (`https://github.com/O/R/blob/main/` from an https or `git@github.com:` origin, `.git` dropped; otherwise "").
- `internal/markdownlinks/markdown_links_test.go` (new): `TestRewriteTargetsRepointsRelativeAndBlobLinks`, `TestBlobPrefixFromOriginRemote`.
- `internal/cleanup/cleanup_git.go`: private `rewriteMarkdownTargets` deleted. `EnrichDocumentationLinks` reads the blob prefix once and calls `markdownlinks.RewriteTargets`.
- `internal/cleanup/cleanup_apply.go`: the `OperationRewriteLinks` step calls the shared rewriter with the origin's blob prefix (D-09).
- `internal/cleanup/retire_plan.go`: `retirePlan.blobPrefix`; `retireMarkdownReferences` takes link targets from `markdownlinks.ScanLinks` (one predicate with the rewriter, blob URLs included); `planChanges` calls the shared rewriter.
- `internal/cleanup/cleanup_git_test.go`: `TestDocumentationLinkRewriteRepointsBlobURL`.
- `internal/requeststate/state_types.go`: `DocumentRewrite{Path, ExpectedBytes, Bytes}` and `StatePlan.DocumentRewrites`.
- `internal/requeststate/state_plan.go`: `planLinkRewrites` (called in `BuildPlan` after the collision checks, before `planCheckpoint`) builds the move map from `SourcePath→DestinationPath` and every `AdditionalMoves` entry, lists tracked `*.md` outside `do-work/`, skips missing and non-regular files, rewrites from current bytes, plans the `do-work/lessons-index.md` Tokens refresh (`lessonsIndexRefresh`), and refuses `LINK-REWRITE-BLOCKED` for unreadable or unproven-dirty documents. `planTargets` declares the rewritten paths and adds `modified` changes.
- `internal/requeststate/state_apply.go`: inside the transaction, after the moves, each rewrite checks `ExpectedBytes`, calls `RecordTouched`, then `atomicfile.ReplaceExisting`. `PlannedPostimages` projects them with the real file mode. `verifyAppliedState` checks them.
- `internal/requeststate/state_link_rewrite_test.go` (new): `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit`, `TestURClosureRefusesWhenALinkingDocumentIsDirty`.
- `internal/finalization/finalization_closure_links_test.go` (new): `TestFinalizationCommitCarriesClosureLinkRewrites`, `TestReleaseGuardIgnoresClosureLinkRewrites`. In-process `Handlers()` calls only, no CLI spawn.
- `skills/do-work/actions/cleanup.md`: Repoint Documentation Links step 3 gains one sentence: this repository's own blob URL stays a blob URL with the new path.

## Scope changes

- None to the files. `git diff --stat main...HEAD` lists exactly the 12 `write_set` files.
- One stale shipped sentence is outside the write set and was left alone: see D-10.
- The brief said finalization needs no new code for the commit. Confirmed: `TestFinalizationCommitCarriesClosureLinkRewrites` passes with no finalization source change, and `--auto-manifest` names the rewritten document in `commit_paths` by itself.

## Red-green evidence

RED, at `b2b2fe6c` (probe stops at its first package):

```
# github.com/knews2019/skill-do-work/do-work-cli/internal/markdownlinks [...markdownlinks.test]
internal/markdownlinks/markdown_links_test.go:43:29: undefined: RewriteTargets
internal/markdownlinks/markdown_links_test.go:70:13: undefined: BlobPrefixFromOrigin
FAIL	github.com/knews2019/skill-do-work/do-work-cli/internal/markdownlinks [build failed]
```

The other packages' RED tests ran individually at the RED tree. Each failed on the missing behaviour, not on a fixture:

- cleanup: `blob-URL link operation missing` (only the move operation was planned).
- requeststate: the closure commit carried the moves but not `_dev/primes/lessons-x.md`, `skills/x/lessons-x.md` or `do-work/lessons-index.md`, and both links still named `do-work/archive/REQ-020-x.md`. The dirty control returned `Outcome:"success"` (`STATE-APPLIED`) instead of `LINK-REWRITE-BLOCKED`.
- finalization: `auto-manifest commit_paths [...] do not name the rewritten document` and `commit_paths [...] do not name the satellite the closure rewrites`.

GREEN, at `3467f6f1`, worktree as CWD: `REQ-785 probe PASS (7 named tests, one rewriter)`, exit 0, 5 seconds. An earlier run on the uncommitted GREEN tree took 7 seconds.

## Verification

From `skills/do-work/tools/do-work-cli`:

- `go test -count=1 ./internal/markdownlinks/... ./internal/cleanup/... ./internal/requeststate/... ./internal/finalization/...`
  - Run 1: markdownlinks ok 0.49s, cleanup ok 35.9s, finalization ok 78.5s, requeststate FAIL 10.5s. 12 existing plan-only tests ran in non-Git temporary folders and were refused `LINK-REWRITE-BLOCKED` because `git ls-files` exited 128. Fixed by D-08. This was a real defect, not a budget flake.
  - Run 2 (requeststate and markdownlinks after D-08): requeststate ok 10.0s, markdownlinks ok 1.2s.
- `go test -count=1 ./...` (whole CLI module, every `BuildPlan` caller): every package ok. Total runtime not recorded.
- `go vet` on the four packages: clean. `gofmt -l` on the four packages: no files.

At the worktree root:

- `bash _dev/tests/audit-lockins.sh`: exit 0, 3s, "Audit lock-in regressions passed."
- `bash _dev/tests/shipped-package-reference-contract.sh`: exit 0, 2s, "PASS".
- `bash _dev/tests/contract-regressions.sh`: exit 0, 26s, "Contract regression checks passed."
- `bash _dev/tests/quiet-grep-pipeline-audit.sh`: exit 0, under 1s, "passed (132 tracked shell files ...)".
- `git diff --check`: clean. `git status --short`: clean.

No 30-second budget failure happened, so nothing was rerun for load.

## P-A-U

- **PLAN:** Follow the brief's Design: one leaf package for the link model, cleanup and retire on it, lifecycle plan data `DocumentRewrites` declared as transaction targets, apply guarded by `ExpectedBytes`, postimages and post-commit verification extended.
- **APPLY:** Two commits, RED then GREEN, exactly as planned, plus D-08 (non-Git folder) found by the package run.
- **UNIFY:** `git diff --stat main...HEAD` lists the 12 Scope files only (765 insertions, 86 deletions). `git status --short` is clean. Reviewed every changed file. No debug output and no leftover TODO. `git grep rewriteMarkdownTargets` outside `do-work/` finds only a dated HTML report in `ai-reports/2026-09_18-reports/`, which is history and stays.

## Decisions

- **D-08** (DECIDE & STATE) **A folder that is not a Git work tree has nothing to rewrite.** When `git ls-files` fails, the planner checks `git rev-parse --is-inside-work-tree`. Outside a work tree it plans no rewrites. Inside one it refuses `LINK-REWRITE-BLOCKED`, as D-03 says. Value: plan-only callers on plain folders keep working, and 12 existing tests stay green. Risk: low, because the transaction itself needs Git.
- **D-09** (DECIDE & STATE) **Cleanup's apply step reads the blob prefix from `origin` at apply time.** It does not carry the prefix in `CleanupOperation`, because that type lives in `cleanup_plan.go`, which is outside the write set. Value: the diff stays in scope. Risk: an `origin` changed between plan and apply gives a different prefix. This is negligible because cleanup plans and applies in one command.
- **D-10** (ESCALATE) **`skills/do-work/actions/retire.md` line 38 is now stale.** It ends "Relative links in tracked Markdown outside `do-work/` now point at each id's line in `retired.md`; absolute URL links are not rewritten." Retire now also rewrites this repository's own blob URLs. Proposed replacement for that sentence pair: "Relative links, and links written as this repository's own GitHub blob URL, in tracked Markdown outside `do-work/` now point at each id's line in `retired.md`; other absolute URLs are not rewritten." Value: the shipped doc matches the code. Risk: none. It is one shipped doc line outside this REQ's write set, so the integrator adds it to the merge or the release.
- **D-11** (ESCALATE) **Under `primary_commit` provenance, a dirty linking document refuses the closure.** Suppose the implementation edits a satellite (uncommitted, as `primary_commit` allows) that also links a record the closure moves. Finalize then refuses `LINK-REWRITE-BLOCKED` naming the satellite, as D-03 requires. Workaround: commit the implementation and finalize with `supplied_commit`, which is the integrator's normal path. Value of keeping it: the rewrite never runs over bytes the plan did not prove. Risk: an occasional refusal on the `primary_commit` path. A later change could accept a dirty document that is in `commit_paths`.
- **D-12** (DECIDE & STATE) **Every transition that moves a file scans for links, claim and recover included (D-05).** In this repository that reads 844 tracked Markdown files per claim or close. The cost was not measured separately; the whole-module test run showed no slowdown worth noting. Value: links to `do-work/queue/` and `do-work/working/` paths follow the record too. Risk: a dirty document linking a queued REQ now refuses its claim. This is rare, and the refusal names the document.

## Discovered Tasks

- **Lifecycle rewrite against release payloads.** The lifecycle phase runs before the release phase. Suppose a release-managed changelog links a record the closure moves. The lifecycle would rewrite the changelog, and the release phase's expected-payload check would then fail mid-finalization. Today `skills/do-work/CHANGELOG.md` names record paths only in prose, so this does not fire. I did not check whether prepare already refuses overlapping lifecycle and release targets.
- **Retire leaves lessons-index tokens stale (pre-existing, D-04).** When retire rewrites a satellite's links, its `do-work/lessons-index.md` Tokens cell is not refreshed.
- **Other movers.** The search for `os.Rename` and `rootedfs.Rename` across the module found no other code that moves a tracked `do-work/` record. `ai-report-organize` (`internal/toolboxcommands/report_organize.go`) moves `ai-reports/` files with its own link rewriter. It is not a record mover, so it is noted here only.

## Integration seams

- **REQ-784 (release guard judges every listed merge).** This REQ adds only `finalization_closure_links_test.go` in `internal/finalization/`. It edits no finalization source; REQ-784's brief line 74 expects an edit to `finalization_apply.go`, but none was needed. REQ-784 judges an explicit list (`earlier_merge_hashes` plus `implementation_hash`), each read by its first-parent diff, and discovers nothing by commit subject. So a `[REQ-NNN] … request lifecycle` commit or a finalization commit enters the guard only if the integrator lists it by hand. `TestReleaseGuardIgnoresClosureLinkRewrites` uses `primary_commit`, where REQ-784 refuses `earlier_merge_hashes`, and the guard there reads the working-tree diff intersected with `commit_paths` before any lifecycle write. The test therefore keeps passing after REQ-784 lands. One caution for REQ-784's docs: a standalone `complete --commit` that closes a UR now writes shipped satellites in that lifecycle commit, so listing such a commit as an "earlier merge" would count the rewrite as shipped.
- **REQ-786 (second retire run appends to `retired.md`).** `git grep rewriteMarkdownTargets` finds no call in any test, `retire_test.go` included, so REQ-786 does not depend on where the rewriter lives. This REQ changes `retire_plan.go`: the `retirePlan` struct gains a field, `scanRetireReferences` and `retireMarkdownReferences` gain a `blobPrefix` parameter, and `planChanges` changes one line. If REQ-786 also edits `retire_plan.go`, expect a textual merge in those spots only.
- **Hand-written finalization manifests.** They must now list every rewritten document, and `do-work/lessons-index.md` when its tokens change, in `commit_paths`. Without them, prepare refuses with `commit_paths omits planned lifecycle or release targets: <comma-separated paths>` (`finalization_prepare.go`, the missing-paths check). `finalize --auto-manifest` adds them itself.

## Proposed CHANGELOG entry

**Closing a UR rewrites links to the records it moves in the same commit**

What changes for an installed copy: closing a UR, and any other lifecycle move, now rewrites relative links and this repository's own GitHub blob-URL links to the moved records. The rewrite covers tracked Markdown outside `do-work/`, keeps each link's `#fragment`, and refreshes the satellite's `do-work/lessons-index.md` tokens, all in the commit that moves the record. When a linking document is dirty or unreadable, the transition refuses with `LINK-REWRITE-BLOCKED` naming the document and changes nothing. `cleanup` and `retire` also repoint first-party blob URLs now. A blob URL counts as first-party when its owner and repository match the `origin` remote.

## Proposed lesson

- [family: canonical-link-outlives-its-target] (REQ-785, 2026-12-04): **a rewriter that knows one link form protects one form.** Closing UR-201 and UR-202 broke 6 lesson links because the only rewriter resolved relative targets, and shipped satellites link by blob URL. The move itself now calls one shared link model that resolves both forms. The retire scan uses that same scan, so "held as unrewritable" and "rewritten" cannot drift.

## Lessons read

- `_dev/primes/lessons-releases.md` in full (856 tokens), family `canonical-link-outlives-its-target`: the 0.294.1, 0.303.1 and 2026-11-09 bullets.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`: line 99 (REQ-431, compose shared-document rewrites from current bytes during apply; this is why apply rechecks `ExpectedBytes` and cleanup's apply reads current bytes), line 7 (`paired-predicate-drift`), lines 9, 23, 25, 77 and 78 (`guard-on-one-entry-path`). I found the `assertion-passes-when-feature-is-dead` family by grep only and did not read it.
- `do-work/archive/UR-202/REQ-776-retire-command-removes-old-covered-archived-urs.md`: D-17, D-19 and the run-end note at line 385 (absolute URLs neither rewritten nor held). This led to D-10.
