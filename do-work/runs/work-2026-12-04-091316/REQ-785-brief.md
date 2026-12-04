# Builder brief for REQ-785 — a lifecycle move rewrites links to the moved records in the same commit

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases.

- Operative name and branch — `worktree-agent-REQ-785-ur-closure-rewrites-links-to-moved-records`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-785-ur-closure-rewrites-links-to-moved-records`. The coordinator creates it from main HEAD immediately before dispatch. Do not create it yourself.
- Read the current request, including D-01–D-07, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-785-ur-closure-rewrites-links-to-moved-records.md`. The verbatim source is `do-work/user-requests/UR-205/input.md` (finding F2).
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-785-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-785-progress.log`. Append a `<UTC> <phase> <command>` line before and after each command expected to run for more than a minute (`date -u +%Y-%m-%dT%H:%M:%SZ`).
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.
- You may be any model. Everything here is plain shell, git and file edits.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` and `_dev/primes/prime-releases.md` (the REQ's `prime_files`); `_dev/primes/lessons-releases.md` in full (family `canonical-link-outlives-its-target`).
3. The REQ's Exploration: it maps every code site with line numbers at main `f692b31f`. Paths below are relative to `skills/do-work/tools/do-work-cli/`.
4. Dropped-for-budget lessons, read these bullets only in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`: line 99 (REQ-431, conditional document rewrites composed from current bytes), `guard-on-one-entry-path` (call the shared helper, never re-derive), `paired-predicate-drift`, `assertion-passes-when-feature-is-dead`. Read the Lessons Learned of archived REQ-776 (`do-work/archive/UR-202/REQ-776-*.md`), whose D-17 is exactly this gap.

## Design (decided; deviations go to Scope changes with a D-number)

- **D-01 shared package.** New leaf package `internal/markdownlinks` (standard library only). Move `rewriteMarkdownTargets` there (exported, e.g. `RewriteTargets(contents, documentPath, moveMap, blobPrefix)`), plus one exported resolver that turns a raw link target into `(repository path, fragment, form)`. Retire's `retireMarkdownReferences` (`internal/cleanup/retire_plan.go:548-587`) must resolve link targets through that same resolver, so "the scan calls it rewritable" and "the rewriter rewrites it" stay one predicate. Delete the private copy in `internal/cleanup/cleanup_git.go`. Keep today's rules: tokenization at `](`…`)`, title cut at whitespace, `#fragment` kept, a destination carrying its own `#fragment` (retire's anchors) replaces the link's fragment, a bare filename with no `/` is never rewritten.
- **D-02 blob form.** First-party blob prefix is `https://github.com/<owner>/<repo>/blob/main/`, with owner/repo read from `git remote get-url origin` (accept `https://github.com/O/R(.git)` and `git@github.com:O/R(.git)`). No origin or a non-GitHub origin gives an empty prefix: only relative links are rewritten. Expose this as one function both cleanup/retire and requeststate call.
- **D-06 form kept.** A relative link stays relative (recomputed from the linking document's folder); a blob link stays a blob link with the new repository path.
- **D-05 which moves.** Build the move map from every move the lifecycle plan makes: `SourcePath`→`DestinationPath` when they differ, plus every `AdditionalMoves` entry. Key on "the plan moves a file", not on UR closure.
- **Lifecycle plan** (`internal/requeststate/state_plan.go`, after the collision checks in `BuildPlan`, before `planTargets`): list tracked `*.md` outside `do-work/` (`git ls-files -z -- '*.md' ':(exclude)do-work/**'`, as `EnrichDocumentationLinks` does), skip a tracked file missing from the checkout, rewrite each from its current bytes, and keep each changed document as a planned rewrite `{Path, ExpectedBytes, Bytes}` on `StatePlan` (`state_types.go:88-110`). Add the paths to `TargetPaths` and `Changes` (kind `modified`, detail naming the link rewrite) in `planTargets`.
- **D-04 index tokens.** If a rewritten document has a row in `do-work/lessons-index.md` (first cell is the backticked satellite path), plan one more rewrite of the index that replaces only that row's Tokens cell with `(len(newBytes)+3)/4`. No index or no row: nothing. Cleanup and retire do not get this refresh.
- **D-03 refusal.** Plan-time refusal with code `LINK-REWRITE-BLOCKED`, naming the document, when a document that needs a rewrite (or the index) is dirty, or cannot be read, or the tracked-file listing fails. Dirt is accepted only where `Options.AcceptedPreimageDigests` proves the bytes (finalization resume), as `preimageProvenDirtyPaths` does. The refusal leaves every file unchanged.
- **Apply** (`internal/requeststate/state_apply.go`): inside the transaction, after the moves, re-read each planned document, compare with `ExpectedBytes` (return an error on mismatch, as the closure moves do at 73-77), `RecordTouched`, then `atomicfile.ReplaceExisting`. Add the rewrites to `PlannedPostimages` (152-224; keep the real file mode) and to `verifyAppliedState` (715-768).
- **Finalization needs no new code for the commit**: `finalization_prepare.go:188-198` already requires `commit_paths ⊇ statePlan.TargetPaths`, and `finalize --auto-manifest` adds required paths itself. Confirm this with the finalization test below; if it is not true, report it under Scope changes.
- **Bookkeeping rule**: the release guard (`finalization_release_guard.go`, called once at `finalization_prepare.go:154`) runs before the lifecycle writes, and a linking document must be clean at plan time, so the rewrite never enters the guard's input. Pin it with a test; do not edit `finalization_release_guard.go` (REQ-784 owns it).
- **Doc**: `skills/do-work/actions/cleanup.md` "Repoint Documentation Links" step 3 gains one sentence: a first-party blob URL is rewritten in blob form.

## Commit 1 — RED, tests only

Use these exact names (D-07). Give each top-level test a leading comment naming the failure it pins (the UR-201 and UR-202 closures that broke 6 lesson links, fixed by hand in `a9c03529` and `7b8c388b`).

| Test | File under the CLI module | Pins |
| --- | --- | --- |
| `TestRewriteTargetsRepointsRelativeAndBlobLinks` | `internal/markdownlinks/markdown_links_test.go` | relative and blob links both repointed with fragment kept; foreign-host URL, other-slug blob URL, bare filename and `do-work/` prose untouched; destination fragment replaces link fragment |
| `TestBlobPrefixFromOriginRemote` | `internal/markdownlinks/markdown_links_test.go` | https and ssh origin forms, `.git` dropped; no origin and non-GitHub origin give "" |
| `TestDocumentationLinkRewriteRepointsBlobURL` | `internal/cleanup/cleanup_git_test.go` | cleanup's link pass repoints a blob URL |
| `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit` | `internal/requeststate/state_link_rewrite_test.go` (new) | the REQ's RED case: fixture repo with `origin` set to a fake GitHub URL; archived `do-work/archive/REQ-0NN-x.md` of an open UR; tracked `_dev/primes/lessons-x.md` links it relatively, tracked `skills/x/lessons-x.md` by blob URL, both with `#lessons-learned`; `do-work/lessons-index.md` has a row for the skills satellite. `complete --commit` of the last REQ: one commit holds the moves, both rewritten links (fragments kept) and the index row whose Tokens equals `ceil(bytes/4)` of the new satellite; tree clean |
| `TestURClosureRefusesWhenALinkingDocumentIsDirty` | same file | control: the relative-linking satellite has an uncommitted edit; the transition refuses with `LINK-REWRITE-BLOCKED` naming it; every file byte-identical and HEAD unchanged |
| `TestFinalizationCommitCarriesClosureLinkRewrites` | `internal/finalization/finalization_closure_links_test.go` (new) | `finalize` of a REQ that closes its UR: the finalization commit contains the move and the rewritten document, and the auto-manifest's `commit_paths` names the document |
| `TestReleaseGuardIgnoresClosureLinkRewrites` | same file | maintainer-suite fixture (`seedMaintainerSuite`): implementation touches only `_dev/tests/…`; a shipped satellite under `skills/do-work/` links a UR member by blob URL; finalize with a release manifest is refused `RELEASE-WITHOUT-SHIPPED-CHANGE` and the satellite is unchanged |

Fixture helpers to reuse: `internal/requeststate/state_apply_test.go:56-80` with `newStateRepository` (706), `writeStateRequest` (`state_targets_test.go:36`), `writeStateUserRequest` (731), `handleStateCommand`; `internal/finalization/finalization_release_guard_test.go:12-34`. Keep finalization's heavy-test gating conventions if the new tests spawn the CLI.

Run the GREEN probe against the RED commit and save its failing output: the new tests must fail on the missing behaviour (or fail to compile for the missing package), not on fixture errors.

## Commit 2 — GREEN

Implement the Design above. Then search the CLI module once more for any other writer that moves a tracked record (`os.Rename` on a `do-work/` path inside a transaction) and report under Discovered Tasks any that does not now rewrite links; do not extend scope to it.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`: `go test -count=1 ./internal/markdownlinks/... ./internal/cleanup/... ./internal/requeststate/... ./internal/finalization/...`, `go vet` on the same packages, `gofmt -l` on every Go file you touched. Report package times. A 30-second per-file budget that fails once under load is rerun once and both runs are recorded.
2. With the worktree as CWD: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-785-probe.sh` must print `REQ-785 probe PASS (7 named tests, one rewriter)` within 30 seconds. Record runtime and output.
3. At the worktree root: `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, `git diff --check`. Confirm `git diff --stat main...HEAD` lists only the Scope files and `git status --short` is clean.

Never run the repository gate `_dev/tests/maintainer-verify.sh` (the integrator runs it). Three builders share this run. Write only the Scope files and the two main-tree notes above. Never edit `CHANGELOG.md`, `VERSION`, any other `do-work/` path, or anything under `/Users/t2/.claude/`. Commit by exact path. Begin both subjects with `[REQ-785]` and end both messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. RED commit first, then GREEN. Keep the branch local. Record open choices as D-08 onward and continue unattended; never stop to ask.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each change with its reason, or `none`.
- `## Red-green evidence` — RED probe output, GREEN probe output.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the branch diff checks.
- `## Decisions` — D-08 onward, DECIDE & STATE or ESCALATE with Value and Risk.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title and a "What changes for an installed copy" line: closing a UR (any lifecycle move) now rewrites relative and first-party blob-URL links to the moved records in the same commit, or refuses with `LINK-REWRITE-BLOCKED`; cleanup and retire also repoint blob URLs.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-784 (release guard judges the union of the REQ's own merges) edits `internal/finalization/finalization_release_guard.go` and its test file; this REQ adds only a new test file there. | State how `TestReleaseGuardIgnoresClosureLinkRewrites` behaves when REQ-784 lands: the guard must keep ignoring transition-made link rewrites whichever way it collects paths, because the rewrite is written after the guard runs and lands in the finalization commit, never in an implementation merge. If REQ-784's merge discovery could pick up a `[REQ-NNN] … request lifecycle` or finalization commit, say so. |
| REQ-786 (second retire run appends to `retired.md`) adds tests in `internal/cleanup/retire_test.go`; this REQ moves `rewriteMarkdownTargets` out of `internal/cleanup/`. | Confirm no test in `retire_test.go` calls `rewriteMarkdownTargets` by name, so REQ-786 does not depend on its location. |
| Finalization manifests written by hand must now list rewritten documents in `commit_paths`. | Report the refusal text a manifest without them gets, so the integrator can add them. |

## Notes for the integrator

- Pre-flight baseline: `do-work/runs/work-2026-12-04-091316/REQ-785-preflight-probe.sh` passed 9 named existing tests (cleanup rewriter and retire repoint, lifecycle closure and postimages, release guard) on main `f692b31f` in about 5 seconds.
- The GREEN probe fails on untouched main (the tests and `internal/markdownlinks` do not exist), as expected. Run it via `-- --probe-file` after the merge. Both scripts passed the quiet-grep scanner run directly and ShellCheck.
- This REQ changes shipped Go code under `skills/do-work/`, so it is a release member. The integrator picks the patch version (VERSION was 0.335.16 at run start) and writes the changelog and version files.
- A dirty linking document refuses the transition by design (D-03). With supplied-commit provenance the integrator's tree is clean at finalization, so this should not fire; if it does, commit the document, then finalize.

Return the branch tip, RED and GREEN results, verification, and any decision the integrator needs to resolve.
