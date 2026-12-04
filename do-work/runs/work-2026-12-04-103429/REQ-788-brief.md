# Builder brief for REQ-788 — clarify answers and the defer gate rewrite links to the records they move

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases.

- Operative name and branch — `worktree-agent-REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records`. The coordinator creates it from main HEAD immediately before dispatch. Do not create it yourself.
- Read the current request, including D-01 to D-06, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md`. The verbatim source is `do-work/user-requests/UR-207/input.md`.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/REQ-788-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/REQ-788-progress.log`. Append a `<UTC> <phase> <command>` line before and after each command expected to run for more than a minute (`date -u +%Y-%m-%dT%H:%M:%SZ`).
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.
- You need only plain shell, git, Go and file edits. No agent-specific tool is required.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`, then `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`.
2. The REQ's Exploration and Scope. Then read, inside `skills/do-work/tools/do-work-cli/`: `internal/requeststate/state_plan.go:486-683` (the planner you lift, and the two dirt helpers that stay), `internal/markdownlinks/markdown_links.go`, `internal/publication/publication_manifest.go:143-205` (`finalizePlan`), `internal/publication/defer_gate.go:513-560` (`classifyGatePreimages`, `gitPathTracked`), and `internal/requeststate/state_link_rewrite_test.go` (the REQ-785 test shape you mirror).
3. The archived REQ-785 record, `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md`: its Decisions D-01 to D-12 and Lessons Learned. Its D-08 (a plain folder plans nothing) must survive the lift.
4. Lessons: `_dev/primes/lessons-releases.md`, bullets tagged `canonical-link-outlives-its-target`. In `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, read only the bullets tagged `guard-on-one-entry-path`, `publication-target-topology-classification` and `fixture-cost-is-subprocess-spawning` (grep for `[family: <slug>]`).

## Design (fixed by D-01 to D-04; deviate only with a recorded decision)

**Shared planner, new file `internal/markdownlinks/move_rewrites.go`.** Export exactly this name, because the GREEN probe searches for it:

```go
const LinkRewriteBlockedCode = "LINK-REWRITE-BLOCKED"
const LessonsIndexPath = "do-work/lessons-index.md"

// DocumentRewrite: moved here from requeststate (same fields).
type DocumentRewrite struct { Path string; ExpectedBytes []byte; Bytes []byte }

type RewriteRefusal struct { Reason string; Paths []string }

// PlanMoveRewrites plans link rewrites for every move in moveMap (source -> destination,
// repository-relative slash paths). blockingDirtyPaths receives the paths the plan would
// rewrite and returns those that must refuse (dirty and not accepted by the caller).
func PlanMoveRewrites(repositoryRoot string, moveMap map[string]string,
    blockingDirtyPaths func(paths []string) []string) ([]DocumentRewrite, *RewriteRefusal)
```

Move the body of `planLinkRewrites` (from `git ls-files` to the dirty check) and all of `lessonsIndexRefresh` into it. Keep the behavior and every refusal reason sentence byte-identical: empty map plans nothing; a listing failure outside a work tree plans nothing; inside one it refuses with no path; deleted and non-regular documents are skipped; an unreadable document refuses naming it; a malformed index row refuses naming the index; blocking dirty paths refuse naming each one. The exact parameter shape is yours if a better one keeps one planner and lets each caller supply its own dirt acceptance; record it as a decision.

**requeststate.** `state_plan.go`: `planLinkRewrites` keeps building the move map, then calls `markdownlinks.PlanMoveRewrites` with a closure that returns `existingDirtyTrackedPaths(...)` minus `preimageProvenDirtyPaths(...)` (journal-proven dirt stays accepted). A refusal maps to `refuse(markdownlinks.LinkRewriteBlockedCode, refusal.Reason, refusal.Paths...)`. Delete the local `lessonsIndexRefresh` and `lessonsIndexPath`; line 466 reads `markdownlinks.LessonsIndexPath`. Keep `existingDirtyTrackedPaths` and `preimageProvenDirtyPaths` where they are (D-02). `state_types.go`: replace the struct with `type DocumentRewrite = markdownlinks.DocumentRewrite`, keeping its comment, so `state_apply.go` compiles unchanged.

**publication.** In `finalizePlan` (`publication_manifest.go`), before the sort, when `plan.RepositoryRoot != ""` and the plan holds at least one `MutationMove`: build the move map from every move mutation (Path to DestinationPath) and call `markdownlinks.PlanMoveRewrites`. The dirt closure uses `classifyGatePreimages(plan.RepositoryRoot, paths...)`: return its dirty list, and on error return every path (fail closed). A refusal returns `refusedPlan(plan, markdownlinks.LinkRewriteBlockedCode, refusal.Reason, nil, refusal.Paths...)`. Each rewrite becomes `PlannedMutation{Kind: MutationReplace, Path, ExpectedBytes, Contents: Bytes, AllowUntracked: !gitPathTracked(root, Path)}` (D-04). A small unexported helper beside `finalizePlan` is fine. Do not edit `answer.go` or `defer_gate.go` (D-03): every plan reaches `finalizePlan`. Apply, verify and refusal reporting already handle replace mutations and `Refusal.Paths`.

## Commit 1 — RED, tests only

Use these exact names (D-06). Give each a leading comment naming the failure it pins (REQ-785 review F1: clarify and the defer gate moved records without the rewriter). Use the string literal `"LINK-REWRITE-BLOCKED"` in tests, not the new constant, so RED fails on behavior rather than on compilation.

| Test | File under the CLI module | What it proves |
| --- | --- | --- |
| `TestClarifyAnswerClosingURRewritesLinksToMovedRecords` | `internal/publication/answer_test.go` | git repo (`runGitFixture` init plus `-c user.*` commit, as `answer_test.go:114-121`); clarify REQ in `do-work/queue/` with `builder_decided: true`, `user_request: UR-1`, active `do-work/user-requests/UR-1/input.md` (fixture shape `answer_test.go:16-32` with an active UR); a tracked `docs/notes.md` linking `../do-work/user-requests/UR-1/input.md` and the queued REQ; a `do-work/lessons-index.md` row for `docs/notes.md` (table shape `state_link_rewrite_test.go:39-43`). Build the answer plan with `CloseUserRequest`, assert a replace mutation for `docs/notes.md`, then `ApplyPlan(ctx, plan, false, true)`. In the new commit (`git show --name-only --format= HEAD`), assert `docs/notes.md` and `do-work/lessons-index.md` sit beside the moves, the links now name `../do-work/archive/UR-1/input.md` and `../do-work/archive/UR-1/<REQ file>`, and the Tokens cell equals `(len(newBytes)+3)/4`. |
| `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty` | `internal/publication/answer_test.go` | same fixture, then an uncommitted edit to `docs/notes.md`. Build the plan and `ApplyPlan`: the outcome is refused, the finding code is `LINK-REWRITE-BLOCKED`, and its affected paths contain `docs/notes.md`. HEAD, the queued REQ, the UR folder and the dirty bytes of `docs/notes.md` are unchanged. |
| `TestDeferGateRewritesLinksToTheRequeuedParent` | `internal/publication/defer_gate_test.go` | `newDeferGateRepository(t, false)`, then write `docs/notes.md` linking `../do-work/working/REQ-101-parent.md` and commit only that path (two git calls; the fixture-cost lesson). Build the defer-gate plan with `deferGateManifest(...)`, assert a replace mutation for `docs/notes.md`, apply as `TestDeferGateCreatePublishesOneAtomicDependencyLifecycle` does, and assert the file now links `../do-work/queue/REQ-101-parent.md`. |

Run the GREEN probe below against the RED commit. Base code plus these tests must fail on missing behavior (no replace mutation, old links after the commit, or a success where a refusal belongs). Save the failing assertion lines for the hand-back. On untouched main the same probe already fails earlier with `Missing PASS for TestClarifyAnswerClosingURRewritesLinksToMovedRecords`.

## Commit 2 — GREEN, the shared planner

Implement the Design section. Then search the CLI module once more for `MutationMove`, `os.Rename` and `git mv` outside tests and confirm no other record mover bypasses a planner that now calls `PlanMoveRewrites`. Report the result under Discovered Tasks (the cleanup package's documentation-link enrichment is a separate apply-time planner and stays out of scope).

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`, run `go test -count=1 ./internal/markdownlinks/... ./internal/requeststate/... ./internal/publication/... ./internal/finalization/...` (whole packages: REQ-785's D-08 regression was caught only by a whole-package run), then `go vet` on the same packages and `gofmt -l` on the six Scope files. Report package times. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/REQ-788-probe.sh` with your worktree as CWD. It must print `REQ-788 probe PASS (3 named tests, one move-link planner)` within 30 seconds. Record the runtime and output.
3. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh` and `git diff --check`. Read the branch diff and confirm `git diff --stat main...HEAD` lists exactly the six Scope files and `git status --short` is clean after both commits.

Write only the Scope files and the two main-tree notes above. Commit by exact path. Begin both subjects with `[REQ-788]` and end both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Start with the failing tests-only commit, then the implementation commit. Keep the branch local. Builders in this run are chained by `depends_on`, so you build alone; REQ-789 branches from main after this REQ releases. The repository gate `_dev/tests/maintainer-verify.sh`, merge, `skills/do-work/CHANGELOG.md` and `VERSION` belong to the integrator. Never edit any other `do-work/` path or anything under `/Users/t2/.claude/`. Record open choices as D-07 onward and continue unattended.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — explain each change or write `none`.
- `## Red-green evidence` — the failing assertion per test on RED, PASS lines on GREEN.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the exact branch diff checks.
- `## Decisions` — D-07 onward, DECIDE & STATE or ESCALATE, each with Value and Risk.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — a descriptive title (what shipped, no codename) and a short "What changes for an installed copy" paragraph: a clarify answer that archives a REQ or closes a UR, and a repository-gate deferral that returns a REQ to the queue, now repoint links in tracked Markdown outside do-work/ in the same commit, or refuse LINK-REWRITE-BLOCKED naming the dirty document.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-785 (released 0.335.18) built `planLinkRewrites`, `lessonsIndexRefresh` and the markdownlinks rewriter that this REQ lifts. | Confirm `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit`, `TestURClosureRefusesWhenALinkingDocumentIsDirty` and `TestFinalizationCommitCarriesClosureLinkRewrites` pass unchanged, and that every refusal reason string is byte-identical. |
| REQ-789 (next in this run, depends on this REQ) will let a closing finalization accept a dirty linking document listed in `commit_paths`, proven by accepted preimage digests, and name every dirty document in prepare's error. It works through the shared planner's dirt-acceptance seam. | State the final `PlanMoveRewrites` signature and where requeststate builds its dirt closure, so REQ-789 can widen acceptance there without a second planner. |
| REQ-790 (after REQ-789) works only in `internal/finalization/`. | No overlap expected; report any finalization file you had to touch. |
| Publication plans now spawn `git ls-files` whenever they hold a move. | Report the publication package time before and after, and confirm plain-folder unit tests still plan no rewrite (REQ-785 D-08). |

## Notes for the integrator

- Pre-flight: the focused baseline `do-work/runs/work-2026-12-04-103429/REQ-788-preflight-probe.sh` passed 11 named existing tests (requeststate link rewrite and dirt helper, markdownlinks rewriter, answer, defer-gate and publication apply, finalization closure-link commit) at main `8bb3b002` in about 5 seconds. The coordinator records pre-flight with the repository gate through `advance`.
- The GREEN probe `do-work/runs/work-2026-12-04-103429/REQ-788-probe.sh` failed on untouched main in under 1 second with `Missing PASS for TestClarifyAnswerClosingURRewritesLinksToMovedRecords`, as expected. Run it through `-- --probe-file` after the builder lands. Both scripts passed the quiet-grep scanner run directly on them (the repository audit scans tracked files only) and ShellCheck.
- Scope uses plain words for Go identifiers and the finding code, because the qualify classifier reads backticked words in Scope as paths (REQ-785 D-13).
- The integrator picks the patch version and writes the root changelog, its installed mirror and version metadata.
