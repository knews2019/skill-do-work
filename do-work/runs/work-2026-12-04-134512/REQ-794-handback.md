# REQ-794 hand-back — lessons-index Tokens become rough estimates; link refusal retry becomes neutral

Branch `worktree-agent-REQ-794-lessons-index-tokens-rough-estimates`, tip `89c5561e`, based on main `48569261`. Not pushed.

## Commits

- `06b15574` [REQ-794] RED: link tests drop lessons-index fixtures and caller-named retries
- `89c5561e` [REQ-794] GREEN: lessons-index Tokens become rough powers of ten; neutral link refusal

## Files

All Go paths are under `skills/do-work/tools/do-work-cli/internal/`.

- `finalization/finalization_closure_links_test.go` — the two dirty-index tests are retargeted to the linking document `docs/lessons.md` under the D-14 names `TestClosingFinalizationAcceptsADirtyLinkingDocumentListedInCommitPaths` and `TestClosingFinalizationNamesADirtyLinkingDocumentNotInCommitPaths`. New helpers `seedLinkingDocumentClosure` and `dirtyLinkingDocument`. Helper renamed to `assertNamedLinkingDocumentRefusal`; its "the finalize command" check is gone; the "no `transition`" check and the one-and-one count pin stay. Deleted `lessonsIndexLinkText`, `lessonsIndexHeader`, `lessonsIndexCallerRow`, `lessonsIndexRow`, `seedLessonsIndexClosure`, `dirtyLessonsIndex` and the `strconv` import.
- `requeststate/state_link_rewrite_test.go` — removed the index fixture line, `lessonsIndexFixture`, the index path in the committed list, the tokens check and `strconv`; fixture comment updated. The dirty-document test keeps only the "no `transition`" half.
- `publication/answer_test.go` — removed the index fixture line, `clarifyLessonsIndex`, the index path, the tokens check, and the "run the answer command again" half; deleted `TestDeferGateLinkRefusalNamesTheDeferGateRetry`. `strconv` stays used.
- `cleanup/retire_test.go` — deleted the tail from the `retireSatellitePath` constants through `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite`, plus the now-unused `strconv` and `slices` imports (D-16).
- `markdownlinks/move_rewrites.go` — deleted `LessonsIndexPath`, the refresh call in `PlanMoveRewrites`, `RefreshLessonsIndexTokens`, the `bytes` and `strconv` imports and the `commandName` parameter. The reason is now the exact D-13 sentence. Doc comments of `DocumentRewrite` and `PlanMoveRewrites` fixed.
- `cleanup/retire_plan.go` — deleted `planLessonsIndexRefresh` and its call (with it, `RETIRE-LESSONS-INDEX-BLOCKED`).
- `cleanup/retire_commands.go` — deleted the `refresh-lessons-tokens` branch; the `markdownlinks` import became unused and is gone.
- `requeststate/state_plan.go` — deleted the index change label and the `retryCommand` fallback; `PlanMoveRewrites` is called without a command name.
- `requeststate/state_types.go` — deleted `StateOptions.RetryCommand`; fixed the `DocumentRewrite` comment.
- `publication/publication_manifest.go` — dropped `string(plan.Operation)` from the `PlanMoveRewrites` call.
- `finalization/finalization_prepare.go`, `finalization/finalization_apply.go` — dropped `RetryCommand: "finalize"`. `commitPathPreimageDigests` stays (Requirement 2).
- `do-work/lessons-index.md` (D-15) — header states the D-01 rule and "Change it only when the prime audit flags `LESSONS-INDEX-ESTIMATE-DRIFT`"; seven Tokens cells rewritten.
- `skills/do-work/actions/capture-reference.md` — bare cost is "a rough power-of-ten estimate"; targeted cost clause is now "the count the index rounds to a power of ten" (D-11). Budget stays 2000.
- `skills/do-work/actions/review-work.md` — writer rule: nearest power of ten, written when the row is created, changed only when the prime audit flags it.
- `skills/do-work/crew-members/general.md`, `skills/do-work-toolbox/crew-members/general.md` — "a mechanical size estimate" became "a rough order-of-magnitude size, changed only when the audit flags it", byte-identical in both.
- `skills/do-work-toolbox/actions/prime.md` — Estimate drift check uses the D-02 factor-of-ten rule, strips thousands separators, and the fix writes the D-01 value. Report example is now `indexed 1,000, recomputed 12,400 (10x or more)`. Line 297 (`ceil(bytes / 4)` for instruction volume) unchanged.

## Scope changes

none. All 18 files are the REQ's write set; no other path changed.

## Red-green evidence

- RED (base code + RED commit tests, before any production edit): the 7 probe tests plus `TestDeferGateRewritesLinksToTheRequeuedParent` all PASS, as the brief expected (requeststate 1.4s, publication 2.1s, finalization 2.6s, cleanup 2.0s). The probe exits 1 in 3.4s on the deletion-surface check: `Deleted refresh or retry surface is still present:` listing `retire_commands.go:124-125` (`LessonsIndexPath`, `refresh-lessons-tokens`), `retire_plan.go:144-152` (`RefreshLessonsIndexTokens`, `RETIRE-LESSONS-INDEX-BLOCKED`), `finalization_apply.go:275` and `finalization_prepare.go:146` (`RetryCommand`), and more.
- GREEN: `bash .../REQ-794-probe.sh` from the worktree prints `REQ-794 GREEN PASS (7 named tests, deletion surface, index cells, audit threshold)`, exit 0, 5.6s; rerun on the final tip `89c5561e`: same output, 4.9s.

## Verification

Run in the worktree.

1. `go build ./...` — OK. `go vet` on the five packages — OK. `gofmt -l` on the twelve Go Scope files — no output.
2. `go test -count=1 ./internal/markdownlinks/... ./internal/cleanup/... ./internal/requeststate/... ./internal/publication/... ./internal/finalization/...` — all ok, 1m32s wall: markdownlinks 0.65s, cleanup 46.2s, requeststate 12.4s, publication 30.2s, finalization 90.9s. No retry needed. This ran before the two comment-only rewraps folded into the GREEN commit; after them `go build ./...`, `go vet ./internal/requeststate/`, `go test ./internal/markdownlinks/` (ok 1.3s) and the GREEN probe re-ran green.
3. `bash _dev/tests/contract-regressions.sh` — exit 0, 55s ("Contract regression checks passed."). `bash _dev/tests/shipped-package-reference-contract.sh` — exit 0, 2s (PASS). `bash _dev/tests/quiet-grep-pipeline-audit.sh` — exit 0, 2s (161 tracked shell files). `git diff --check` — clean.
4. `diff skills/do-work/crew-members/general.md skills/do-work-toolbox/crew-members/general.md` — 7 lines, the same 7 as on main (Prime Discovery paragraph and the `actions/prime.md` path); the REQ-794 edit is identical in both.
5. `git status --short` — clean after both commits.
6. Not run (integrator's): `_dev/tests/maintainer-verify.sh`, full `go test ./...` of the module.

## P-A-U

- **PLAN:** Delete before rewording. Tests first (RED commit), then the production deletions, then six prose files and the index. Re-find each target by name; re-run the Tokens reader search.
- **APPLY:** Done as planned. Tokens reader search before editing (`git grep` for `tokens. is|ceil(bytes|tokens: N|mechanical size|25%|refresh.*tokens` over `skills` and `_dev`, excluding lesson satellites and changelogs) found only the files in Scope plus `prime.md:297` (kept) and an unrelated CSS `25%` and an experiment log. No Go, `_dev/tests` or Python reader of a Tokens value. The deletion-surface grep over `internal/` returns nothing after GREEN. Outside `internal/`, the only hit for the old names is the REQ-792 lesson bullet in `lessons-do-work-cli.md` (history, kept) and CHANGELOG history (kept).
- **UNIFY:** `git diff --stat main...HEAD` lists exactly the 18 Scope files: **87 insertions, 422 deletions** (net −335). Go code alone (12 files): 70 insertions, 406 deletions at the first GREEN cut. Read the whole branch diff; no debug artifacts, no stray files.

## Decisions

- **D-16 (DECIDE & STATE) — drop the `slices` import in `retire_test.go` too.** Value: the brief named only `strconv`, but `slices` was used only by the deleted tail, and `go vet` failed on it. Risk: none; build and vet pass.
- **D-17 (DECIDE & STATE) — the "accepts" test checks the whole tree is clean after finalize** (`git status --porcelain` with no path filter) instead of only the two named paths. Value: pins "the tree is clean after" as the brief says. Risk: a future fixture that leaves an unrelated untracked file would fail this test; today it passes.
- **D-18 (DECIDE & STATE) — the index header lists the D-01 boundaries** (about 316, 3,162 and 31,623). Value: a writer can pick the cell without computing a logarithm. Risk: none; it restates D-01.
- **D-19 (DECIDE & STATE) — amended the GREEN commit (unpushed, my own) to rewrap two doc comments** that the deletion left over 100 characters. Value: one GREEN commit instead of a fix-up. Risk: none; the branch was never shared.

## Discovered Tasks

none

## Integration seams

- Sibling seams: none.
- Final Tokens cells and measured satellite bytes (`wc -c`, at the worktree from main `48569261`):

| Satellite | Bytes | ceil(bytes / 4) | Tokens cell |
| --- | ---: | ---: | ---: |
| `_dev/primes/lessons-action-files.md` | 36,618 | 9,155 | 10,000 |
| `_dev/primes/lessons-kanban-board.md` | 30,460 | 7,615 | 10,000 |
| `_dev/primes/lessons-releases.md` | 4,385 | 1,097 | 1,000 |
| `_dev/primes/lessons-shell-commands.md` | 37,361 | 9,341 | 10,000 |
| `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` | 37,260 | 9,315 | 10,000 |
| `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` | 120,815 | 30,204 | 10,000 |
| `skills/do-work/tools/lessons-do-work-update.md` | 3,387 | 847 | 1,000 |

  Each row stays within a factor of ten until a 1,000 row passes 10,000 tokens (40,000 bytes) or a 10,000 row passes 100,000 tokens; one lesson bullet cannot get there. Note: `lessons-do-work-cli.md` at 30,204 now rounds to 10,000 but is under the D-02 audit threshold (100,000), as D-02 intended.
- REQ-789 count pin: `assertNamedLinkingDocumentRefusal` still counts exactly one `LINK-REWRITE-BLOCKED` line and exactly one line holding both "commit or restore" and "finalize again". The D-13 sentence holds "commit or restore" but not "finalize again", so only the outer hint at `finalization_commands.go:351` matches. Both arms of `TestClosingFinalizationNamesADirtyLinkingDocumentNotInCommitPaths` pass with it.

## Proposed CHANGELOG entry

**Lessons-index token counts become rough estimates; link refusals stop naming a command**

What changes for an installed copy: the `Tokens` value in `do-work/lessons-index.md` is now a rough order-of-magnitude estimate, the nearest power of ten of `ceil(bytes / 4)` (`100`, `1,000`, `10,000`). No command rewrites it after a lesson edit, and the prime audit flags `LESSONS-INDEX-ESTIMATE-DRIFT` only when a row is off by a factor of ten. The `RETIRE-LESSONS-INDEX-BLOCKED` refusal and the `refresh-lessons-tokens` change kind of `retire` are gone. `LINK-REWRITE-BLOCKED` now says "commit or restore them, then run the same command again" instead of naming a command. Old exact counts in a project stay within a factor of ten, so they need no migration.

## Proposed lesson

- [family: guard-on-one-entry-path] (for `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`) REQ-794: an exact stored value that every writer must refresh reopens the stale-value bug with each new writer (REQ-792 fixed retire, then cleanup was found skipping it). Making the value a rough estimate that only an audit corrects deleted the whole writer obligation, and a refusal sentence that names no command removed REQ-793's per-caller plumbing.

## Lessons read

- `_dev/primes/lessons-releases.md` — whole file (required lesson; `canonical-link-outlives-its-target` REQ-785 bullet kept as history).
- `do-work/archive/UR-209/REQ-792-retire-refreshes-lessons-index-tokens.md` → `## Lessons Learned` (grep the lowest-level writer's callers).
- `do-work/archive/UR-209/REQ-793-link-refusal-names-caller-retry.md` → `## Lessons Learned` (shared planner took the caller's name; reversed here by D-12).
- `do-work/archive/UR-207/REQ-789-closing-finalization-names-and-accepts-dirty-link-docs.md` → `## Lessons Learned` (D-10 count pin wording coupling, kept intact).
