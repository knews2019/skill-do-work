# REQ-788 hand-back — clarify answers and the defer gate rewrite links to the records they move

Branch `worktree-agent-REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records`, tip `c26470a6`, built from main `8bb3b002`. Local only, not pushed.

## Commits

- `72ea2cc3` [REQ-788] RED: clarify and defer-gate moves must rewrite links to moved records (tests only)
- `c26470a6` [REQ-788] GREEN: one move-link planner for request-state and publication moves

## Files

All under `skills/do-work/tools/do-work-cli/internal/`.

- `markdownlinks/move_rewrites.go` (new): `LinkRewriteBlockedCode`, `LessonsIndexPath`, `DocumentRewrite` (moved from requeststate, same fields), `RewriteRefusal{Reason, Paths}`, `PlanMoveRewrites(repositoryRoot, moveMap, blockingDirtyPaths)` and the unexported `lessonsIndexRefresh`. The body is the former requeststate scan, lifted unchanged except that refusals are returned as `*RewriteRefusal`.
- `requeststate/state_plan.go`: `planLinkRewrites` builds the move map as before and calls `markdownlinks.PlanMoveRewrites` with an inline closure: `existingDirtyTrackedPaths` minus `preimageProvenDirtyPaths`. A refusal maps to `refuse(markdownlinks.LinkRewriteBlockedCode, reason, paths...)`. The local `lessonsIndexPath` and `lessonsIndexRefresh` are deleted. `planTargets` reads `markdownlinks.LessonsIndexPath`. Unused imports `context`, `errors` and `strconv` are removed. `existingDirtyTrackedPaths` and `preimageProvenDirtyPaths` stay (D-02).
- `requeststate/state_types.go`: `type DocumentRewrite = markdownlinks.DocumentRewrite` keeps its comment. `state_apply.go` compiles unchanged.
- `publication/publication_manifest.go`: `finalizePlan` first calls the new `appendMoveLinkRewrites`. When the plan has a repository root, every move mutation goes into the move map (paths through `containedPath`). Dirt comes from `classifyGatePreimages`, and an error from it blocks every path. A refusal becomes `refusedPlan(..., LINK-REWRITE-BLOCKED, reason, nil, paths...)`. Each rewrite becomes a `MutationReplace` with `ExpectedBytes`, `Contents` and `AllowUntracked: !gitPathTracked` (D-04).
- `publication/answer_test.go`: the two clarify tests, plus the helpers `seedClarifyClosureLinkFixture`, `clarifyLessonsIndex` and `clarifyClosureAnswerPlan`. Adds the `slices` import.
- `publication/defer_gate_test.go`: `TestDeferGateRewritesLinksToTheRequeuedParent`.

## Scope changes

none. The six files match the Scope list exactly, and `answer.go`, `defer_gate.go` and `state_apply.go` are untouched.

## Red-green evidence

RED, at `72ea2cc3`, with the probe and a focused `go test -run` (all three fail on behavior, and the package compiles):

- `TestClarifyAnswerClosingURRewritesLinksToMovedRecords`: `answer_test.go:1154: answer plan holds no replace mutation for docs/notes.md: [...{Kind:"move", Path:"do-work/queue/REQ-2-follow-up.md", ...`
- `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty`: `answer_test.go:1201: dirty linking document result = resultmodel.CommandResult{... Command:"answer", Outcome:"success", ...` (the answer succeeded where a refusal belongs).
- `TestDeferGateRewritesLinksToTheRequeuedParent`: `defer_gate_test.go:920: defer-gate plan holds no replace mutation for docs/notes.md: [...{Kind:"create", Path:"do-work/.req-reservations/REQ-901", ...`

GREEN, at `c26470a6`: the probe prints `REQ-788 probe PASS (3 named tests, one move-link planner)`, so all three named tests show `--- PASS`.

## Verification

From `skills/do-work/tools/do-work-cli`, at the GREEN tree:

- `go test -count=1 ./internal/markdownlinks/... ./internal/requeststate/... ./internal/publication/... ./internal/finalization/...`: all ok. markdownlinks 0.743s, requeststate 10.328s, publication 23.701s, finalization 56.850s. One run, no retries, no budget failures.
- `go vet` on the same four packages: clean.
- `gofmt -l` on the six Scope files: no output.
- REQ-785 regressions, run by name: `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit` PASS (0.59s), `TestURClosureRefusesWhenALinkingDocumentIsDirty` PASS (0.13s), `TestFinalizationCommitCarriesClosureLinkRewrites` PASS (1.00s). None of them was edited.
- Refusal reasons: the 5 reason strings were extracted from `main:state_plan.go` and from `move_rewrites.go`, and `diff` reports them byte-identical.
- Probe: `bash do-work/runs/work-2026-12-04-103429/REQ-788-probe.sh` from the worktree printed `REQ-788 probe PASS (3 named tests, one move-link planner)` in 2.1s, and again in 1.65s at `c26470a6`. At RED it failed in 1.2s on the three test failures above.
- At the worktree root: `bash _dev/tests/contract-regressions.sh` exit 0, `bash _dev/tests/shipped-package-reference-contract.sh` exit 0, `bash _dev/tests/quiet-grep-pipeline-audit.sh` exit 0, `git diff --check main...HEAD` exit 0.
- Not run, per the brief: `_dev/tests/maintainer-verify.sh` (the repository gate belongs to the integrator).

## P-A-U

- **PLAN:** Follow the brief's Design (D-01 to D-04). Lift the scan and the index refresh into `markdownlinks/move_rewrites.go` behind a caller-supplied dirt closure. Rewire requeststate with a type alias. Hook publication at the single `finalizePlan` chokepoint. Write the RED tests first, on the existing fixtures (a git-init clarify fixture, and the defer-gate template plus one two-call commit).
- **APPLY:** The RED commit holds only the tests. The GREEN commit holds the planner, the requeststate rewiring and the publication hook. No other file changed.
- **UNIFY:** `git diff --stat main...HEAD` lists exactly the six Scope files (366 insertions, 127 deletions). `git status --short` in the worktree is empty after both commits. I read the branch diff: it has no debug output, no stray files and no edits under `do-work/`. The mover search (Discovered Tasks) found no other record mover that bypasses the planner.

## Decisions

- **D-07** (DECIDE & STATE) **The requeststate dirt policy is an inline closure inside `planLinkRewrites`, not a new named helper.** Value: one place for REQ-789 to widen, and no new name. Risk: low. If REQ-789 grows the policy past about 15 lines, it can lift the closure into a named function then.
- **D-08** (DECIDE & STATE) **The planner keeps the refusal reason byte-identical, including the words "the transition … run the transition again", for publication refusals too.** Value: the REQ-785 tests and any callers that match on the reason keep working, as the brief requires. Risk: a clarify-answer or defer-gate user reads "transition" for their command. The finding code `LINK-REWRITE-BLOCKED` and the named paths carry the actionable part. A wording pass can make the noun a parameter later.
- **D-09** (DECIDE & STATE) **`appendMoveLinkRewrites` passes moves through `containedPath`, and on an unsafe move path it plans no rewrite and returns the plan unchanged.** `finalizePlan`'s existing loop then refuses `PUBLICATION-PATH-UNSAFE`. Value: no new refusal code, and the planner never sees a non-canonical path. Risk: none known.
- **D-10** (DECIDE & STATE) **`PlanMoveRewrites` keeps the exact signature the brief proposed.** Value: the probe and REQ-789 can rely on it. Risk: none.

## Discovered Tasks

- Mover search (`MutationMove`, `os.Rename`, `git mv`, `rootedfs.Rename` outside tests): the record movers are `answer.go:400` and `answer.go:988`, `defer_gate.go:200` (all now covered through `finalizePlan`) and `state_apply.go:66,81` (covered by `planLinkRewrites`). `finalization_prepare.go:296` only images publication move mutations (release plans hold none). The remaining `os.Rename` and `rootedfs.Rename` calls are atomic temp-file replaces, quarantine renames or toolbox staging. The exception is `toolboxcommands/report_organize.go:657`, which moves reports inside `ai-reports/` and already rewrites links with its own report-link rules. It does not move `do-work/` records, so it is out of scope. It is a second link model, though, and a candidate for a later consolidation REQ if the maintainer wants one model. No new task is filed. The cleanup package's documentation-link enrichment stays out of scope, as the brief says.

## Integration seams

- **REQ-785:** its three tests pass unchanged (see Verification), and all 5 refusal reasons are byte-identical (diff checked). Its D-08 survives: `PlanMoveRewrites` keeps the `rev-parse --is-inside-work-tree` fallback. The whole publication and requeststate package runs (which include plain-folder plan tests) pass.
- **REQ-789:** the final signature is `markdownlinks.PlanMoveRewrites(repositoryRoot string, moveMap map[string]string, blockingDirtyPaths func(paths []string) []string) ([]markdownlinks.DocumentRewrite, *markdownlinks.RewriteRefusal)`. Request-state builds its dirt closure inline in `planLinkRewrites` (`internal/requeststate/state_plan.go`, about lines 496-511). Today it computes `existingDirtyTrackedPaths(root, paths)` and drops the paths `preimageProvenDirtyPaths(root, dirty, plan.Options.AcceptedPreimageDigests)` proves. To accept a dirty linking document listed in `commit_paths` and proven by accepted preimage digests, REQ-789 widens that closure (or the `AcceptedPreimageDigests` it reads) there, and needs no second planner. Every dirty document is already named: the refusal carries every blocked path in `RewriteRefusal.Paths`, which flows to `refuse(...)` and `affected_paths`. For prepare's error to list all of them, REQ-789 only has to surface `Refusal.Paths` in its message. The publication closure lives in `appendMoveLinkRewrites` (`internal/publication/publication_manifest.go`), and finalization never replays answer or defer-gate plans, so REQ-789 should not need to touch it.
- **REQ-790:** no file in `internal/finalization/` was touched.
- **Publication cost:** the publication package took 22.294s at RED (base code plus the 3 failing tests) and 23.701s at GREEN, about +1.4s. A plan with a move now spawns `git ls-files`. In a plain folder it also spawns `git rev-parse`. Per rewritten document it spawns `git ls-files --error-unmatch` and `git diff --quiet` (classify), plus one more `ls-files` for `AllowUntracked`. Plans without moves (capture, release) take the empty-map early return and do no I/O. The plain-folder unit tests still plan no rewrite (REQ-785 D-08): the whole-package run passes.

## Proposed CHANGELOG entry

**Clarify answers and repository-gate deferrals repoint links to the records they move**

What changes for an installed copy: a clarify answer that archives a REQ or closes a UR, and a repository-gate deferral that returns a REQ to the queue, now repoint links in tracked Markdown outside `do-work/` in the same commit as the move. The lessons-index Tokens cell of each rewritten document is refreshed too. If a document that needs the rewrite has uncommitted changes, the command refuses `LINK-REWRITE-BLOCKED` before any write and names the dirty document. Request-state transitions and these publication commands now share one move-link planner.

## Proposed lesson

- [family: guard-on-one-entry-path] REQ-788: **key a cross-cutting rule on the chokepoint every plan passes, not on the commands known today.** REQ-785 put the link rewrite in the request-state planner, and three publication movers kept dead links. Hooking `finalizePlan` (which every publication plan passes) on the condition "the plan holds a move" covered clarify, UR closure and the defer gate with no per-command code.

## Lessons read

- `_dev/primes/lessons-releases.md`: the `canonical-link-outlives-its-target` bullets at lines 5, 7, 9 and 11 (REQ-715, 0.294.1, 0.303.1, REQ-785).
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, by family grep: `guard-on-one-entry-path` (lines 9, 10, 24, 26, 78, 79, 177), `publication-target-topology-classification` (114, 116, 123, 133, 168) and `fixture-cost-is-subprocess-spawning` (166). The last one shaped the defer-gate test: it uses the TestMain template plus exactly two git calls.
- `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md`: D-08 (a non-Git folder plans nothing) and Lessons Learned (the whole-package run caught the plain-folder regression). That is why the verification above ran whole packages.
