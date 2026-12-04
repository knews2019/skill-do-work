# Builder brief for REQ-794 — lessons-index Tokens become rough estimates; link refusal retry becomes neutral

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases. This is a deletion REQ: remove code, tests and prose before you reword anything, and expect `git diff --stat main...HEAD` to show more deletions than insertions.

- Operative name and branch — `worktree-agent-REQ-794-lessons-index-tokens-rough-estimates`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-794-lessons-index-tokens-rough-estimates`. The coordinator creates it from main HEAD immediately before dispatch. Do not create it yourself.
- Read the current request, including D-01 to D-15, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-794-lessons-index-tokens-rough-estimates.md`. The verbatim source is `do-work/user-requests/UR-210/input.md`. Its follow-up message (powers of ten, no refresh after edits, keep it simple) wins over the earlier "25%" wording.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-134512/REQ-794-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-134512/REQ-794-progress.log`. Append a `<UTC> <phase> <command>` line before and after each command expected to run for more than a minute.
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.
- You need only plain shell, git and file edits. No agent-specific tool is required.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, `_dev/primes/prime-action-files.md`, and `_dev/primes/lessons-releases.md` (the REQ's required lesson; its REQ-785 bullet describes the dirty-index refusal this REQ removes, and stays as history).
3. Lessons Learned of archived REQ-792 (`do-work/archive/UR-209/REQ-792-retire-refreshes-lessons-index-tokens.md`), REQ-793 (`do-work/archive/UR-209/REQ-793-link-refusal-names-caller-retry.md`) and REQ-789 (`do-work/archive/UR-207/REQ-789-closing-finalization-names-and-accepts-dirty-link-docs.md`). REQ-789's D-10 count pin is the wording coupling D-13 keeps intact.
4. The REQ's Exploration section: it holds every file:line target at main `3c14b15d`. Line numbers may drift; re-find each target by name.

## Commit 1 — RED, tests only

All paths are under `skills/do-work/tools/do-work-cli/`.

- `internal/finalization/finalization_closure_links_test.go`: retarget the two dirty-index tests to the linking document `docs/lessons.md` (D-14 names, exactly):
  - `TestClosingFinalizationAcceptsADirtyLinkingDocumentListedInCommitPaths` — seed with `seedClosureLinkFinalization(t, root, "docs/lessons.md", <link>)` and no index; dirty `docs/lessons.md` with an appended lesson line; emit with `--extra-path docs/lessons.md`; finalize must succeed in one commit that carries the moved record and `docs/lessons.md` holding both the caller's appended line and the rewritten link; the tree is clean after.
  - `TestClosingFinalizationNamesADirtyLinkingDocumentNotInCommitPaths` — both arms (auto-manifest draft refusal `FINALIZATION-PREPARE-REFUSED`, and `--manifest` with `docs/lessons.md` dropped from commit_paths refusing `FINALIZATION-PREPARE` before any write) must name exactly `[docs/lessons.md]`.
  - Rename the shared assertion helper to fit. Drop its `"the finalize command"` check; keep the "no `transition`" check and the count of exactly one LINK-REWRITE-BLOCKED line and exactly one line holding both "commit or restore" and "finalize again".
  - Delete `lessonsIndexLinkText`, `lessonsIndexHeader`, `lessonsIndexCallerRow`, `lessonsIndexRow`, `seedLessonsIndexClosure`, `dirtyLessonsIndex` once unused, and the `strconv` import.
  - Give each test a leading comment naming the REQ-789 failure it pins (prepare refused a dirty linking document listed in commit_paths; its refusal dropped the paths).
- `internal/requeststate/state_link_rewrite_test.go`: in `TestURClosureRefusesWhenALinkingDocumentIsDirty`, drop only the `"run the complete command again"` half of the assertion; keep the "no `transition`" half. Remove the index fixture, `lessonsIndexFixture`, the index path from the committed list and the tokens check in `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit`; drop `strconv`. Update the fixture doc comment.
- `internal/publication/answer_test.go`: same treatment for `TestClarifyAnswerClosingURRewritesLinksToMovedRecords` and `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty` (`clarifyLessonsIndex` goes; keep "no `transition`"). Delete `TestDeferGateLinkRefusalNamesTheDeferGateRetry` (D-09: defer-gate link coverage stays in `TestDeferGateRewritesLinksToTheRequeuedParent`). `strconv` stays used in this file.
- `internal/cleanup/retire_test.go`: delete the file tail from the `retireSatellitePath` constants through `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite`, plus the `strconv` import (D-10).
- Expected RED: the edited tests are expected to pass on base code. Base code already accepts a listed dirty linking document (REQ-789), and with no index in the fixture the refresh does nothing. This is a deletion REQ (D-07, `tdd: false`), so the RED signal is the GREEN probe below. On base code plus these tests it fails on the deletion-surface grep, because production code still holds `RefreshLessonsIndexTokens` and `RetryCommand`. Record the named-test results and the probe failure in the hand-back.

## Commit 2 — GREEN, deletions and prose

- `internal/markdownlinks/move_rewrites.go`: delete `LessonsIndexPath`, the refresh call in `PlanMoveRewrites`, and `RefreshLessonsIndexTokens`; drop the `bytes` and `strconv` imports; remove the `commandName` parameter; set the refusal reason to exactly (D-13): `a move would rewrite links in documents that have uncommitted changes; commit or restore them, then run the same command again`. Fix the `DocumentRewrite` and `PlanMoveRewrites` doc comments (no index row, no command name).
- `internal/cleanup/retire_plan.go`: delete `planLessonsIndexRefresh` and its call. `internal/cleanup/retire_commands.go`: delete the `refresh-lessons-tokens` branch; drop the `markdownlinks` import if it becomes unused.
- `internal/requeststate/state_plan.go`: delete the index change label and the `retryCommand` fallback; call `PlanMoveRewrites` without a command name. `internal/requeststate/state_types.go`: delete `RetryCommand`; fix the `DocumentRewrite` comment.
- `internal/publication/publication_manifest.go`: drop `string(plan.Operation)` from the `PlanMoveRewrites` call.
- `internal/finalization/finalization_prepare.go` and `internal/finalization/finalization_apply.go`: drop `RetryCommand: "finalize"`. Keep `commitPathPreimageDigests` (Requirement 2).
- `do-work/lessons-index.md` (D-15: the one `do-work/` path you may edit): rewrite the header sentence on `tokens` to the D-01 rule (nearest power of ten of `ceil(bytes / 4)` on a log scale, written with thousands separators, changed only when the prime audit flags `LESSONS-INDEX-ESTIMATE-DRIFT`). Re-measure each satellite with `wc -c` and set its cell; at `3c14b15d` the values are 10,000 / 10,000 / 1,000 / 10,000 / 10,000 / 10,000 / 1,000 in row order.
- `skills/do-work/actions/capture-reference.md` Required Lessons Budget Contract: the bare cost is the row's rough power-of-ten estimate; the targeted cost stays measured `ceil(bytes / 4)` and the clause "the same formula the index uses" becomes "the count the index rounds to a power of ten" (D-11). Budget stays 2000 (D-03).
- `skills/do-work/actions/review-work.md` lesson writer: `tokens` is the nearest power of ten, written when the row is created, changed only when the prime audit flags it.
- `skills/do-work/crew-members/general.md` and `skills/do-work-toolbox/crew-members/general.md`: replace "a mechanical size estimate" with "a rough order-of-magnitude size, changed only when the audit flags it". Byte-identical edit in both.
- `skills/do-work-toolbox/actions/prime.md` Estimate drift check: `indexed` is the Tokens cell with thousands separators removed; `actual >= 10 * indexed` or `actual * 10 <= indexed` is `LESSONS-INDEX-ESTIMATE-DRIFT`; the fix rewrites the cell to the D-01 value (D-02). Update the report example (for example `indexed 1,000, recomputed 12,400 (10x or more)`). Leave the line citing `ceil(bytes / 4)` for instruction volume as it is.
- Before editing, re-run the Tokens reader search (Requirement 3) and the grep in Red-Green Proof; after editing, the grep returns nothing.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`, run `go build ./...`, `go vet ./internal/markdownlinks/... ./internal/cleanup/... ./internal/requeststate/... ./internal/publication/... ./internal/finalization/...`, and `go test -count=1` on the same five packages. Run `gofmt -l` on the twelve Go Scope files. Report package times. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-134512/REQ-794-probe.sh` with your worktree as CWD. It must print `REQ-794 GREEN PASS (7 named tests, deletion surface, index cells, audit threshold)` within 30 seconds. Record the runtime and output.
3. At the worktree root, run `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, and `git diff --check`. Confirm `diff skills/do-work/crew-members/general.md skills/do-work-toolbox/crew-members/general.md` shows only the pre-existing differences. Read the branch diff; confirm `git diff --stat main...HEAD` lists only Scope files with net deletions and `git status --short` is clean after both commits.

Write only the Scope files and the two main-tree notes above. Commit by exact path. Begin both subjects with `[REQ-794]` and end both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Tests-only RED commit first, then GREEN. Keep the branch local. One builder runs in this wave. The repository gate `_dev/tests/maintainer-verify.sh`, merge, `CHANGELOG.md`, `VERSION` and the release belong to the integrator. Apart from `do-work/lessons-index.md` (D-15), keep every `do-work/` path and `/Users/t2/.claude/` outside your writes. Do not edit archived REQs, CHANGELOG history or existing lesson bullets. Record open choices as D-16 onward and continue unattended.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — explain each change or write `none`.
- `## Red-green evidence` — RED test and probe results; GREEN probe output.
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including exact branch diff checks and the insertion/deletion counts.
- `## Decisions` — D-16 onward, using DECIDE & STATE or ESCALATE with Value and Risk.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title and a short "What changes for an installed copy" paragraph per Requirement 8 (rough power-of-ten Tokens, no refresh after edits, the audit flags only a factor-of-ten miss, `RETIRE-LESSONS-INDEX-BLOCKED` and `refresh-lessons-tokens` are gone, `LINK-REWRITE-BLOCKED` says "run the same command again").
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| No sibling REQ in this run. | Write `none` for sibling seams. |
| The integrator's lesson capture edits `do-work/lessons-index.md` after the merge through the run helper, which leaves Tokens alone. | Report the final Tokens cells and the satellite byte counts you measured, so the integrator can confirm its lesson append keeps each row within a factor of ten. |
| REQ-789's count pin couples the finalization test to the outer finalize hint in `internal/finalization/finalization_commands.go` (not in Scope). | Confirm the pin still counts one line of each kind against the D-13 sentence. |

## Notes for the integrator

- The focused baseline `REQ-794-preflight-probe.sh` passed 13 named tests on main `3c14b15d` in about 5 seconds. The coordinator records pre-flight with the repository gate through `advance`.
- The GREEN probe failed on untouched main, as expected, with `Missing PASS for TestClosingFinalizationAcceptsADirtyLinkingDocumentListedInCommitPaths`. Its index-cell check flags today's seven exact values and passes a copy rounded per D-01. Run it via `-- --probe-file` after the builder lands. Both scripts are untracked, so the quiet-grep audit cannot see them; they were checked by hand (no pipeline feeds a quiet grep) and the repository audit passed.
- The integrator picks the patch version (0.335.25 at run start) and writes the changelogs and version metadata.

Return the branch tip, RED and GREEN results, verification, and any decision the integrator needs to resolve.
