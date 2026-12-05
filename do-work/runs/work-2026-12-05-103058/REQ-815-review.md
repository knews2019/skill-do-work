# REQ-815 review (stage-exact-deletion checks the path before it stages anything)

Reviewer: independent Claude, Route A quick scan, orchestrated mode. Diff range `f31277c4..11fa09c0` (3 files, +63/-13). Builder: OpenAI Codex.

## Verdict

Approve. The real run now checks before it stages, and it stages with `git rm --cached`, which can only remove one index entry. Every refusal I tried left `.git/index` byte-identical. Three minor findings, all report only: one inaccurate "codes unchanged" claim, stale rule wording, and no test pinning the no-index-write part of the check.

## Evidence

- `go test -count=1 ./internal/corehelpers/` in `skills/do-work/tools/do-work-cli`: `ok` (6.8 s).
- `DO_WORK_MAINTAINER_TIER=heavy bash _dev/tests/prescribed-shell-cases/stage-exact-deletion.sh` (TMPDIR in the scratchpad): `2 cases, 0 failures`, exit 0.
- RED check: the head test file run against the base source fails both new tests with `refusal changed index: "first.txt\n"` and `"tracked/first.txt\ntracked/second.txt\n"`.
- Behaviour matrix: base and head binaries built from `git archive` of each revision, 14 scenarios x real/dry, fresh throwaway repo per cell, `shasum .git/index` before and after. Script: `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-815/reviewer/matrix.sh`.

Real-run rows (exit code, index bytes, finding code, cached diff after):

| Scenario | Base f31277c4 | Head 11fa09c0 |
|---|---|---|
| modified file | 2, CHANGED, STAGE-VERIFY-FAILED, `M first.txt` | 2, SAME, STAGE-VERIFY-FAILED, empty |
| tracked dir, one modified + one deleted | 2, CHANGED, STAGE-VERIFY-FAILED, `M`+`D` staged | 2, SAME, STAGE-VERIFY-FAILED, empty |
| tracked dir, fully deleted | 2, CHANGED, STAGE-VERIFY-FAILED, two `D` staged | 2, SAME, STAGE-VERIFY-FAILED, empty |
| path never tracked | 2, SAME, HELPER-USAGE | 2, SAME, STAGE-VERIFY-FAILED |
| untracked file | 2, SAME, HELPER-USAGE | 2, SAME, STAGE-VERIFY-FAILED |
| literal `*` (no such file), first.txt deleted | 2, SAME, HELPER-USAGE | 2, SAME, STAGE-VERIFY-FAILED |
| `:(glob)*` present, others deleted | 2, CHANGED, STAGE-VERIFY-FAILED | 2, SAME, STAGE-VERIFY-FAILED |
| stat-dirty, content unchanged (path itself) | 2, CHANGED, STAGE-VERIFY-FAILED | 2, SAME, STAGE-VERIFY-FAILED |
| stat-dirty other file + modified path | 2, CHANGED, `M first.txt` staged | 2, SAME, empty |
| clean tracked deletion | 0, staged `D first.txt` | 0, staged `D first.txt` |
| `:(glob)*` deleted (plus first.txt) | 0, staged only `D :(glob)*` | 0, staged only `D :(glob)*` |
| already staged (`git rm`) | 0, ALREADY-STAGED, SAME | 0, ALREADY-STAGED, SAME |
| staged via `git rm --cached`, file still present | 0, ALREADY-STAGED, SAME | 0, ALREADY-STAGED, SAME |
| staged modification, then file deleted | 0, `D first.txt` | 0, `D first.txt` |

Dry-run rows match base in code and exit everywhere except two base bugs the head fixes: stat-dirty dry run changed the index on base (SAME on head), and `:(glob)*` deleted dry run was refused on base (`DELETION-DRY-RUN-NOT-DELETED`, exit 2) and passes on head (`DELETION-DRY-RUN`, exit 0) because the precheck now reads the path literally.

Raw Git checks (throwaway repo, stat-dirty file, git 2.50.1): `git diff --cached` and `git -c diff.autoRefreshIndex=false diff -- a` both leave the index hash unchanged. `git --literal-pathspecs rm --cached --quiet -- a` leaves another stat-dirty entry's mtime unchanged in `ls-files --debug`. Without `-r` it refuses a directory (`fatal: not removing 't' recursively without -r`, 128). Race probes: a file that reappears with new content while the index matches HEAD is removed from the index only (stays untracked, nothing staged); a file with staged content that differs from both HEAD and the reappeared file makes `git rm` refuse (exit 1, index unchanged, the handler returns HELPER-USAGE).

## Asked checks

1. **Entry-path sweep.** One handler, one launcher. `commands.go:62` maps `stage-exact-deletion` to `handleStageDeletion` (`git_helpers.go:115`). Callers: `skills/do-work/scripts/stage-exact-deletion.sh:9`, run by `skills/do-work/actions/commit.md:117` (Step 5, XD paths); `commands_test.go:318` (dry run). Other code that stages deletions, none of which carries the protected-deletion contract: `gittransaction/exact_commit.go:58` (`add -A` on the exact commit paths, requires an empty index first, stages content by design); `gittransaction/git_transaction.go:684` (`add -A` on transaction commit paths, content by design) and `:1143`, `:1200` (`rm --cached --ignore-unmatch` in rollback, unstaging its own paths); `finalization/finalization_discovery.go:1640` (`add -A` into a temporary `GIT_INDEX_FILE`, real index untouched); `knowledgecommands/bkb_init.go:661`, `:848` (`add -A` on knowledge files) and `:772` (`rm --cached -r --force --ignore-unmatch` rollback of its own paths); prose `actions/cleanup.md:257` (`git add -u -- do-work/runs/<run>/` for a run folder Pass 4 just deleted). None of these stages a path whose content must stay out of the index, so none has the stage-before-check flaw in the REQ's sense.
2. (a) Every refused case above left `.git/index` byte-identical on head, real and dry, including both stat-dirty cases. (b) Clean deletion stages exactly `D <path>` (exit 0); already-staged returns `DELETION-ALREADY-STAGED` (exit 0, index unchanged). (c) Confirmed: `diff.autoRefreshIndex=false` stops the worktree diff from writing the index (base dry run without it rewrote the index on a stat-dirty path); `diff --cached` never writes it; the `rm --cached --quiet` call has no `-r`, no `-f`, `--literal-pathspecs`, and one pathspec after `--`. (d) Exit codes are unchanged for every outcome. Finding codes are unchanged except for a path not in the index (never tracked, untracked, missing literal): `HELPER-USAGE` became `DELETION-STAGE-VERIFY-FAILED` (F1).
3. **Anti-bloat.** Nothing extra: no new helper, option or file. One local (`repositoryRoot`), two one-line comments, and `--literal-pathspecs` added to the "next command" hints. Both new tests are the two the REQ named.
4. **Rule text.** `core-cli.md:621` still matches the behaviour, but "succeeds without running `git add`" is stale: the command never runs `git add` now. The Proof line (`:623`) does not name the two new refusal tests (F2).

## Review

**Overall: 94%** | 2026-12-05T12:14:25Z

| Dimension | Score |
|-----------|-------|
| Requirements | 98% |
| Code Quality | 96% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go:129` — a path not in the index (never tracked, untracked, missing literal) now reports `DELETION-STAGE-VERIFY-FAILED` where base reported `HELPER-USAGE` (exit 2 both). The new code is more accurate, but the REQ's Implementation Summary and D-02 say "Finding codes are unchanged". Fix: correct that sentence in the REQ and the changelog entry; no code change. impact-negligible → report only
- F2 `docs/product-requirements/core-cli.md:621` — "succeeds without running `git add`" is stale (the command never runs `git add`), and the Proof line at `:623` omits `TestStageExactDeletionRefusesModifiedFile` and `TestStageExactDeletionRefusesTrackedDirectory`. Same stale phrase in `skills/do-work/actions/commit.md:120` ("without `git add -u`"). Fix: say "without changing the index", add the two tests to Proof, drop the `git add -u` mention in commit.md. impact-negligible → report only
- F3 `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go:152` — no test pins the no-index-write precheck: deleting `-c diff.autoRefreshIndex=false` keeps every test green, yet a refused stat-dirty path would then rewrite index stat data (base dry run did). Fix: one test that touches a tracked file without changing it, runs a refused stage, and compares `.git/index` bytes before and after. impact-negligible → report only
- F4 (pre-existing) `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go:141` — a `git rm --cached` failure returns `HELPER-USAGE` ("the command line is invalid"), which misnames a Git refusal; now reachable only through a race. Fix: a typed finding such as `DELETION-STAGE-REFUSED` with Git's output. impact-negligible → report only

**Acceptance:** Pass — refusals leave the index byte-identical in 9 real-run cases; clean, literal-magic and already-staged deletions succeed as before.
**Restatement sweep:** redefined `handleStageDeletion` check order and the two predicates `exactWorktreeDeletion` / `exactCachedDeletion` (literal pathspecs, no index refresh); both predicates have no caller outside `git_helpers.go`.
**Suggested testing:** 1 item (F3 stat-dirty index-bytes test)
**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*
