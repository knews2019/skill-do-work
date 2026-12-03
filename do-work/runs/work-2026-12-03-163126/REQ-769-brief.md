# Builder Brief — REQ-769 (cleanup Pass 5 keeps hidden tracked edits, reads the invoking checkout, passes an offline locked worktree)

You are the builder for one work item of the do-work skill suite. You build in your own Git worktree and hand a branch back. The integrator merges, tests, reviews and releases. This brief needs only plain shell, Git and file edits; no tool of a particular agent is required.

- Operative name and branch: `worktree-agent-REQ-769-cleanup-hidden-edits-offline-lock`.
- Worktree (the ONLY tree you write, with the two exceptions below): `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-769-cleanup-hidden-edits-offline-lock`. The coordinator creates it from main HEAD (`0bbe5683` or later, release 0.335.1) right before dispatch, with the branch checked out. Do not create it yourself.
- Main tree (READ-ONLY for you): `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2`
- The request, with its decisions D-01 to D-07, Exploration and Scope: read `do-work/working/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md` from the MAIN tree (your worktree may hold an older copy).
- Main-tree paths you may write, by absolute path, never staged and never committed by you:
  1. Hand-back file: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-163126/REQ-769-handback.md`
  2. Progress log: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-163126/REQ-769-progress.log`. Before and after any command you expect to take over a minute, append one line `<UTC time> <phase> <command>` (UTC from `date -u +%Y-%m-%dT%H:%M:%SZ`).
- Two builders run in parallel in this run. The other one (REQ-770) works in `internal/lifecycleadvance/`. You share no file with it. Do not touch its area.

## Read first (in your worktree)
1. `skills/do-work/crew-members/general.md`, `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, `testing.md`.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` (the REQ's prime; read its Traps).
3. The lesson satellite `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` was dropped for budget. Read only these bullets with a fixed-string grep for the family marker, not the whole file:
   - `[family: guard-on-one-entry-path]`: a guard on one entry path is not a guard. This is why D-01 puts the F1 check in the shared dirt reader.
   - `[family: closed-enumeration-for-a-condition]`: test the condition, not today's spellings. This is D-02.
   - `[family: canonical-worktree-cleanup]`: macOS `/var` and `/private/var` spell the same folder; compare folders with `os.SameFile`, never by string. This is D-04.
   - `[family: ignored-path-is-expendable]` (the REQ-693 bullet): every place that runs a non-forced `git worktree remove` needs the same dirt answer.
   - `[family: fixture-cost-is-subprocess-spawning]`: the cost of a cleanup test is the Git processes it spawns; the per-file budget is 30 seconds.
4. `CLAUDE.md` (maintainer preferences: simple, delete before you add, focused tests that name the failure they pin).
5. The archived REQ-693 (worktree missing folder and owned-link dirt): `do-work/archive/UR-154/REQ-693-worktree-missing-folder-and-owned-link-dirt.md`, its Lessons Learned.
6. The code, all under `skills/do-work/tools/do-work-cli/internal/cleanup/` (line numbers at `0bbe5683`):
   - `cleanup_linked_worktrees.go` 17-65 `cleanupCandidates` (the marker loop at 25-41 is where F8 aborts), 93-161 `removeCleanupCandidate` (the recheck at 117), 165-187 `gitDir`, 189-220 `safeCheckout`.
   - `cleanup_git.go` 216-293 `ApplyWorktreeRepairs` (the single snapshot at 231-232, the blocking test at 260-268, the finding text at 269), 366-401 `worktreeRequestState`.
   - `worktree_lifecycle.go` 520-542 `worktreeDirtyPaths`, and its two other callers: `worktree status` at 259 and `worktree remove` at 381.
   - `cleanup_commands.go` 30 and 43: `handleCleanup` passes the invoking checkout as `repositoryRoot`.
   - Tests: `cleanup_git_test.go` (Pass 5 tests; `TestCleanupIncludesUnprefixedWorktreesAndContentMergedT3Branches` at 353 already locks a worktree and runs from a linked caller; `TestCleanupRetainsActiveOrAmbiguousBuilderRequests` at 202 asserts `request_state=`). Fixture helpers: `cleanupRepository` in `cleanup_plan_test.go:228`, `writeCleanupFile`, `commitCleanupFixture`, `runCleanupGit`, `cleanupRequest`.

## Decided (do not reopen)
- **D-01:** the F1 check lives in `worktreeDirtyPaths`, so Pass 5 (`safeCheckout`, plan and recheck), `worktree remove` and `worktree status` all see a hidden edit. `safeCheckout` itself does not change for F1.
- **D-02:** a flagged entry is every cached index entry whose `git ls-files -v` tag is not exactly `H`. Do not enumerate `S` and lower case as a list of two.
- **D-03:** the comparison: one `git ls-files -v -s -z` listing in the worktree (each NUL record is `<tag> <mode> <blob> <stage><TAB><path>`), keep stage-0 flagged entries, skip an entry whose path is absent from disk (`os.Lstat` reports not-exist: a sparse checkout leaves files out this way), then one `git hash-object --stdin-paths` call (it applies the same clean filters `git status` would) for the present regular-file entries, and compare each returned blob with the index blob. A differing blob adds the path to the dirty list. Fail toward keeping: a present flagged entry whose index mode is not a regular file (`100644` or `100755`), a present path that is not a regular file on disk, a path containing a newline (it cannot go through `--stdin-paths`), and any Git error all count as dirt or return the error, never as clean. An executable-bit-only change is a known gap; say so in a code comment only if you keep it.
- **D-04:** the invoking checkout is the `repositoryRoot` argument of `ApplyWorktreeRepairs`. Read its request state with `repositorymodel.DiscoverRepository(repositoryRoot)` only when `os.SameFile` says it differs from `trees[0].Path`; otherwise reuse the primary snapshot. A lane is blocked when either state is neither `settled` nor `absent`. The finding's `request_state=` shows the protecting state: the primary checkout's state when it protects, else the invoking checkout's state.
- **D-05:** `gitDir` uses its common-Git-directory lookup whenever the checkout folder is missing (`os.Lstat(tree.Path)` reports not-exist), not only when `tree.Prunable`. When that lookup still fails for a locked tree with a missing folder, `cleanupCandidates` skips that tree's markers and continues. A prunable tree whose metadata cannot be found keeps today's error. The locked tree is still retained through the existing `tree.Locked` test in `ApplyWorktreeRepairs`.
- **D-06:** no change to `skills/do-work/actions/cleanup.md`; no sentence of Pass 5 becomes false.
- **D-07:** the three new tests, all in `internal/cleanup/cleanup_git_test.go`, with exactly these names (the GREEN probe looks for them):
  - `TestCleanupKeepsCheckoutWithHiddenTrackedEdit`
  - `TestCleanupReadsRequestStateFromInvokingCheckout`
  - `TestCleanupPassesOfflineLockedWorktree`

## What to build
Two commits.

**Commit 1 (RED, tests only).** Add the three tests. The comment above each names the real failure it pins (the reproductions in the REQ's Review Evidence). Use `t.TempDir()` folders and the existing fixture helpers. Keep Git process counts low (one repository per test, subtests reuse it where they can).

1. `TestCleanupKeepsCheckoutWithHiddenTrackedEdit` (F1). A linked worktree on a non-builder branch (for example `feature-x`) at the tip of `main`. Subtest per flag: `git update-index --skip-worktree tracked.txt`, then one line appended to `tracked.txt`; same with `--assume-unchanged` on a second worktree. Run `ApplyWorktreeRepairs` from the primary checkout WITHOUT `DryRun`. Assert: no change for that worktree, a `WORKTREE-RETAINED` finding whose evidence holds `safe_checkout=false`, and the folder and the edited file still exist with the edit. Third subtest, the control: a clean sparse checkout (a worktree where a tracked file is skip-worktree and absent from disk, made with `git sparse-checkout set --no-cone <one path>` or with `--skip-worktree` plus removing the file) is planned for removal in a `DryRun` call. It must also pass at base (it is the "a flag alone is not dirt" guard), so say in the hand-back that it is green on both sides.
2. `TestCleanupReadsRequestStateFromInvokingCheckout` (F3). Primary checkout on `main` holds `do-work/queue/REQ-NNN-*.md` with status `pending`, committed. A linked checkout on branch `coord` (the coordinator) at the same tip, where the request is moved to `do-work/working/` with status `claimed` (uncommitted is fine: request discovery reads the disk). A clean lane `worktree-agent-REQ-NNN-sample` created from `main`. Run `ApplyWorktreeRepairs(ctx, <coord path>, WorktreeRepairOptions{DryRun: true})`. Assert: no planned change for the lane, a `WORKTREE-REQUIRES-CONSENT` finding for it whose evidence holds `request_state=working`, and the lane folder and branch still exist. Use a request number with no meaning elsewhere (for example REQ-121).
3. `TestCleanupPassesOfflineLockedWorktree` (F8). One locked worktree (`git worktree lock`) whose folder is then moved away with `os.Rename` into another `t.TempDir()`; check `git worktree list --porcelain` shows `locked` and no `prunable` for it (so the fixture really builds the refused condition). One stale worktree on a merged non-builder branch. To pin "markers are still read": write `rebase-merge/head-name` with `refs/heads/t3/offline-rebase` into the locked worktree's administrative folder (`<common git dir>/worktrees/<name>/`), and create the branch `t3/offline-rebase` at the `main` tip with no checkout. Run `ApplyWorktreeRepairs` with `DryRun: true`. Assert: no `WORKTREE-ENUMERATION-FAILED`; a planned change for the stale worktree; a `WORKTREE-RETAINED` finding for the locked one; no planned change naming `t3/offline-rebase` (the marker kept it attached).

Run the three tests and record the failure text of each. Each must fail on its assertion, not on a compile error, except the sparse control subtest, which passes.

**Commit 2 (GREEN, the code).**
- `worktree_lifecycle.go`: extend `worktreeDirtyPaths` per D-02 and D-03. Keep its owned-links filter and its status parsing as they are. Update its comment to name the flagged-entry check and why (status hides flagged entries).
- `cleanup_linked_worktrees.go`: `gitDir` per D-05 (condition: prunable OR folder missing); `cleanupCandidates` continues past a locked tree with a missing folder whose metadata is not found. Do not change `safeCheckout`, `cleanupMergeProof` or `removeCleanupCandidate`.
- `cleanup_git.go`: `ApplyWorktreeRepairs` per D-04. `worktreeRequestState` does not change.
- No force, no new flag, `--discard-worktree` unchanged, the merge proof, the ignored-file check and the owned-links handling unchanged, a locked worktree never removed.

**Not yours:** `VERSION`, both `CHANGELOG.md` files, `skills/do-work/actions/cleanup.md`, anything under `do-work/` except the hand-back and the progress log, `internal/lifecycleadvance/` and `internal/repositorymodel/`.

## Rules
- Write only inside the Scope's file list (the four files above). If the request's own requirements need another file, proceed and report it under "Scope changes" with the reason; otherwise stop and report.
- Out-of-scope finds go to "Discovered Tasks" in the hand-back. Do not fix them.
- Commit by exact path (`git add <paths>`). Never `git add -A` or `git commit -a`. Commit subjects start with `[REQ-769]`. End each commit message with the line `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Do not push. Do not merge. Do not start subagents. Do not ask the user a question: an open choice becomes a decision in the hand-back.
- Never run the repository gate `_dev/tests/maintainer-verify.sh`; the integrator runs it. A 30-second per-file time budget that fails once under load is rerun once, and both runs are recorded.
- Nothing under `/Users/t2/.claude/` is ever edited.

## Verify before you hand back (all from your worktree)
1. In `skills/do-work/tools/do-work-cli`: `gofmt -l internal/cleanup/` prints nothing; `go vet ./internal/cleanup/` is clean; `go test -count=1 ./internal/cleanup/...` passes (record its time); `go test -count=1 ./internal/corehelpers/...` passes (it reads `cleanup.OwnedWorktreeLinks`).
2. The time of the whole of `cleanup_git_test.go` alone, before and after your change. Before: about 5.6 s at `0bbe5683` on a quiet machine. Get the names with a grep of `^func Test` in that file and pass them to `go test -count=1 -run '^(<names>)$' ./internal/cleanup/`.
3. `bash _dev/tests/contract-regressions.sh` and `bash _dev/tests/quiet-grep-pipeline-audit.sh`.
4. `git diff --stat main...HEAD` lists only the four Scope files.
5. The pre-flight probe still passes at your tip: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-163126/REQ-769-preflight-probe.sh`, run with your worktree as the current directory (it runs the existing Pass 5 and worktree lifecycle tests by name).
6. The GREEN probe: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-163126/REQ-769-probe.sh`, run with your worktree as the current directory, prints `REQ-769 probe: all three regression tests passed`. It fails at base by design: the three tests do not exist there, so it stops on the first missing PASS line.
7. A by-hand check of `worktree remove` (D-01): in a scratch repository outside every Git tree, a builder worktree with a skip-worktree edit is refused with `WORKTREE-DIRTY` by `bash <worktree>/skills/do-work/tools/do-work-cli.sh --repo-root <scratch> --format json worktree remove <operative name>` (read `worktree_lifecycle.go` for the exact subcommand and arguments first). Record the command and the finding code. No test is required for this path unless it costs under one second; if you add one, report it under "Scope changes".

## Hand-back file content
Use these headings:
- `## Commits` — hash and subject each.
- `## Files` — every file created or modified, with the verb.
- `## Scope changes` — "none", or each change with its reason.
- `## Red-green evidence` — each new test failing after commit 1 (the failure text) and passing after commit 2; the sparse control green on both sides; the GREEN probe failing at base and passing at your tip.
- `## Verification` — each command above with its result and time; for a rerun under load, both runs.
- `## P-A-U` — three short lines: PLAN, APPLY, UNIFY; the UNIFY line lists what you checked in `git diff --stat`.
- `## Decisions` — D-08 onward (D-01 to D-07 are taken), each marked DECIDE & STATE or ESCALATE, with Value and Risk for ESCALATE.
- `## Discovered Tasks`
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — a descriptive title that says what shipped (for example "Cleanup Keeps Checkouts With Hidden Edits and Passes an Offline Locked Worktree"; check that no earlier entry uses it) and the line "What changes for an installed copy". There: cleanup Pass 5 keeps a linked checkout whose tracked file is marked skip-worktree or assume-unchanged and was edited, where it used to delete it; `worktree remove` refuses the same checkout and `worktree status` shows it dirty; a builder lane is kept when the checkout that runs cleanup holds its request in `do-work/working/`; a locked worktree on a missing folder no longer stops cleanup of every other worktree.
- `## Proposed lesson` — one bullet, or "none".
- `## Lessons read` — the five family bullets above, REQ-693, and the prime.

## Integration seams
The sibling REQ-770 (queue-mode `advance`, `internal/lifecycleadvance/`) shares no file with this REQ. The seams are in behaviour:

| Seam | What you report |
| --- | --- |
| `worktreeDirtyPaths` has three callers: Pass 5 `safeCheckout`, `worktree remove`, `worktree status`. | That each now sees a hidden edit, and the by-hand `worktree remove` result (Verify 7). |
| `corehelpers/handoff.go:106` reads `cleanup.OwnedWorktreeLinks`, not the dirt reader. | Confirm its tests pass and you did not change `OwnedWorktreeLinks`. |
| The 30-second per-file budget of `cleanup_git_test.go`. | Its time before and after (Verify 2). |
| Release: Pass 5 changes shipped behaviour. | Nothing to write; the integrator writes `VERSION` and both changelogs from your proposed entry. |

## Notes for the integrator (the builder does nothing about these)
- **Release:** the integrator writes `CHANGELOG.md`, its byte-identical mirror `skills/do-work/CHANGELOG.md`, and `VERSION` (a patch bump at its own finalization; REQ-770 releases separately).
- **GREEN probe:** `do-work/runs/work-2026-12-03-163126/REQ-769-probe.sh` (`-- --probe-file`). Pre-flight probe: `do-work/runs/work-2026-12-03-163126/REQ-769-preflight-probe.sh`; it passed at `0bbe5683` on 2026-12-03 in 5.3 s. The GREEN probe fails at `0bbe5683` with `FAIL: TestCleanupKeepsCheckoutWithHiddenTrackedEdit did not report PASS`, as expected.

Your final message: under 2000 characters. State the branch tip hash, the three test results, the `cleanup_git_test.go` time before and after, the `worktree remove` by-hand result, the verification results, and anything the integrator must decide.
