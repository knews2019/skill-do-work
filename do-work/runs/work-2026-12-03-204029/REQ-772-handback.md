# REQ-772 hand-back (cleanup: hidden edits by index flag, flat group check, shared dirt check)

Builder worktree: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-772-cleanup-flag-rule-hidden-edits-flat-dependencies-shared-dirt-check`, branch `worktree-agent-REQ-772-cleanup-flag-rule-hidden-edits-flat-dependencies-shared-dirt-check`, base `b36afb3a`. The worktree is clean.

## Commits

- RED `87ff4c9e` — `[REQ-772] RED: hidden mode change, hidden deletion, unrunnable filter and survey hidden edit`
- GREEN `c09ca4bd` — `[REQ-772] GREEN: hidden edits by index flag, flat group check, one dirt reader`
- Review fixes `7aeeec5e` — `[REQ-772] review fixes: one main-tree branch helper, flag evidence in the survey` (see `## Review fixes`)

The GREEN commit was amended once before hand-back, to fold in the fix the mutation check found (D-02). Nothing was pushed or merged.

## Files

All Go paths are under `skills/do-work/tools/do-work-cli/internal/`.

- `cleanup/worktree_lifecycle.go` — `worktreeDirtyPaths` uses the flag rule: it reads `git ls-files -v -z`. A flagged file (tag `S`, `s` or `h`) that is present on disk counts as dirt. A missing `S` or `s` entry is a sparse gap and is skipped. A missing `h` entry counts as dirt. The `hash-object` call, the C-style path quoting, the count check and the mode/regular-file branch are deleted. `OwnedWorktreeLinks` is replaced by the exported `WorktreeDirtyPaths(ctx, mainRoot, worktreePath)`. `handleWorktree` parses the list once through `allWorktrees` and filters builder lanes inline, and the `bytes` and `os/exec` imports are gone.
- `cleanup/cleanup_git.go` — deleted `parseWorktrees` and `recoverGitContent`. `AddBlankedRepairs` now calls `RecoverGitContent` directly. Pass 5 uses `trees[0].Name` (the branch checked out in the main tree) as its integration branch, and its `show-ref` lookup for `main` is deleted.
- `cleanup/cleanup_apply.go` — deleted `resolveGroupDependencies`, `groupDependencyState`, `groupDependencyBlocker` and the state set-up loop. The new flat check: each required code must name a directly eligible group (`groupIndexByCode` comma-ok lookup). `dependencyRefusedGroupFinding` now takes the blocking code and gives one reason.
- `corehelpers/handoff.go` — the survey calls `cleanup.WorktreeDirtyPaths`. Deleted `parseHandoffStatus` and `handoffStatusRow`. The evidence is now `worktree=` and `path=`.
- `cleanup/cleanup_git_test.go` — RED: new `TestCleanupAsksConsentForEveryPresentOrDeletedAssumeUnchangedFile`. The `915db62a` equal-blob case moved there and now expects consent. The sparse control keeps only its absent skip-worktree file. GREEN: `TestDetachedAttributedWorktreeIsStillEnumerated` now reads `allWorktrees`.
- `cleanup/worktree_lifecycle_test.go` — RED: new `TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty`.
- `corehelpers/handoff_test.go` — RED: new `TestHandoffSurveyReportsHiddenEditInLinkedWorktree`. GREEN: deleted `TestHandoffStatusRowsAreTypedPerPathAndPreserveHostileNames`, because its parser is gone (D-01).
- `cleanup/cleanup_apply_test.go` — trimmed the `TRANSITIVE`, `CYCLE-A`, `CYCLE-B` and `REPEATED` cases (D-03). `SAFE` moved to index 0 (D-02). The structural refusal count went from 10 to 6.
- `skills/do-work/actions/cleanup.md` — Pass 5 step 1 is now one sentence: the integration branch is the branch checked out in the primary checkout, with no `main` rule and no `merge-tree` detail. Deleted the "Pass 5 stages nothing" paragraph, the `worktree-agent-*` rationalization row, the "Pass 5 was skipped" red flag and the Pass 5 checklist item. `:134` (scope) and `:140` (ask before discarding) are unchanged.
- `skills/do-work/docs/cleanup-guide.md` — the Pass 5 paragraph now names the integration branch instead of "local `main`, else the primary checkout's branch". This is a scope change.

## Scope changes

- `skills/do-work/actions/restart-with-parallel-handoff.md` (review F6, `7aeeec5e`): the survey description now names flagged entries and owned links.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` (one line, `7aeeec5e`): `worktreeDirtyPaths` now also returns flag tags (review F3), so `safeCheckout`'s call ignores the new return. Nothing else changed there.
- `skills/do-work/docs/cleanup-guide.md` (one sentence). The integration-branch change made its "local `main`; repositories without `main` use the primary checkout's branch" sentence false. This is the alternate-writer drift the action-files prime warns about. No other shipped file outside the Scope list states the old rule. I checked with `grep -rn 'Pass 5'` and `grep -rn 'local \`main\`'` over `skills/`.

## Red-green evidence

The RED run used base code plus the RED tests (`87ff4c9e`):

- `TestCleanupAsksConsentForEveryPresentOrDeletedAssumeUnchangedFile` — FAIL. Each of the three subtests (`REQ-151-mode-change`, `REQ-152-deleted-file`, `REQ-153-equal-to-index`) reported "cleanup removed a checkout with a hidden change: … Detail:removed worktree-agent-REQ-15x …". Each had no `WORKTREE-REQUIRES-CONSENT` finding, and "checkout folder did not survive a real cleanup: … no such file or directory".
- `TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty` — FAIL: exit 2 with `WORKTREE-GIT-FAILED`, evidence `git hash-object --stdin-paths: exit status 128: git-lfs clean -- 'large.bin': git-lfs: command not found … fatal: large.bin: clean filter 'lfs' failed`.
- `TestHandoffSurveyReportsHiddenEditInLinkedWorktree` — FAIL: `want one hidden-edit finding for first.txt, got []resultmodel.CommandFinding{}`.
- `TestCleanupKeepsCheckoutWithHiddenTrackedEdit` (the sparse control) — PASS on base and on GREEN.
- Two setup refusals came before RED, and I do not count them as RED. First, `request_state=unreadable`: the fixture had no `do-work/`, so I added one archived record. Second, `update-index --skip-worktree` ran the clean filter, so the fixture now sets the flag before it configures the filter.

GREEN at `c09ca4bd`: all four named tests pass (see the probe below).

The mutation check ran one mutation at a time in the foreground. A script restored each file in a `finally` block, ran `go vet` before `go test`, and every mutant compiled. Afterwards `git status` was clean.

- M1, a present flagged file is not dirt → fails `TestCleanupAsksConsent…` (mode-change and equal-to-index), `TestCleanupKeepsCheckoutWithHiddenTrackedEdit` (skip-worktree and assume-unchanged), `TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty` and `TestHandoffSurveyReportsHiddenEditInLinkedWorktree`.
- M2, a missing `h` entry is skipped → fails `TestCleanupAsksConsent…/worktree-agent-REQ-152-deleted-file`.
- M3, a missing `S`/`s` entry is dirt → fails `TestCleanupKeepsCheckoutWithHiddenTrackedEdit/clean_sparse_checkout`.
- M4, the survey parses `git status` itself → fails `TestHandoffSurveyReportsHiddenEditInLinkedWorktree`.
- M5a, the flat check ignores direct eligibility → fails `TestOperationGroupPrerequisitesFailClosed` and `TestURClosureWaitsForRequiredMemberArchival`.
- M5b, the flat check ignores a missing code. In the first cut this mutant SURVIVED (`groupCodeCounts[code] != 1` dropped). The fixture's group 0 (`DIRECT`) was ineligible, so a missing code looked up as index 0 was refused anyway. The fix is D-02. After it, both `found && …` and the bare `!directlyEligible[groupIndexByCode[code]]` fail `TestOperationGroupPrerequisitesFailClosed`.

## Verification

All commands ran from the worktree. `go test` ran from `skills/do-work/tools/do-work-cli`.

- `go test -count=1 ./internal/cleanup/... ./internal/corehelpers/...` → ok, ok (cleanup 14.4s, corehelpers 8.3s). After the amend: ok (21.9s), ok (14.4s); the times are higher under machine load. The baseline at `b36afb3a` took 15.0s and 8.9s.
- `go vet ./internal/cleanup/... ./internal/corehelpers/...` → clean. `go vet ./...` → clean.
- `gofmt -l` on the changed Go files → no output. `git diff --check b36afb3a HEAD` → exit 0.
- `bash _dev/tests/shipped-package-reference-contract.sh` → PASS (1.3s).
- `python3 _dev/tests/instruction-reading-volume.py` → exit 0 (1.1s).
- `bash _dev/tests/contract-regressions.sh` → "Contract regression checks passed." (22.3s). No per-file budget failure, so no retry. These three ran on the first GREEN cut. The amend changed only `cleanup_apply.go` and `cleanup_apply_test.go`, and none of the three checks reads them.
- The GREEN probe `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-204029/REQ-772-probe.sh` (run in the worktree) → `REQ-772 probe PASS (18 named tests)`, 7.3s, and again after the amend in 8.4s.
- Deletion grep: `grep -rn -e hash-object -e resolveGroupDependencies -e parseWorktrees -e recoverGitContent --include='*.go' internal/cleanup/ | grep -v _test.go` → no match.
- Net lines from `b36afb3a` to `c09ca4bd`:
  - Go non-test: +47 −221, net −174.
  - Go test: +134 −34, net +100.
  - `cleanup.md`: +1 −6, net −5.
  - `cleanup-guide.md`: +1 −1, net 0.
- `_dev/tests/maintainer-verify.sh` was not run (the orchestrator owns it).

## P-A-U

- **PLAN:** I confirmed C1, C3 and C4 in the code before deleting anything:
  - C1: the only `RequiredGroupCodes` producer is `cleanup_plan.go` (`CLOSE-UR` needs `ARCHIVE-*`, one level, from a map).
  - C3: `OwnedWorktreeLinks` had one caller (`handoff.go`).
  - C4: `parseWorktrees` had one production caller and one test. `recoverGitContent` had one caller.

  The plan, in order: write the RED tests in builder-named fixtures, then apply the flag rule, then the exported reader, then the C4/C1 deletions, then the integration branch, then the prose.
- **APPLY:** I changed only the planned files plus `cleanup-guide.md` (a scope change). The kept items are untouched: the `removeCleanupCandidate` rechecks, the `gitDir` `.git/worktrees` lookup, the current-directory check in `cleanupCandidates`, the plain `git` call in `EnrichDocumentationLinks`, `PostCommitVerify` and the second repository discovery in `ApplyWorktreeRepairs`. `worktree cleanup` keeps its narrower rule (D3): it still refuses only on `worktreeDirtyPaths`, not on ignored files or Git operations.
- **UNIFY:** `git diff --stat b36afb3a HEAD` lists 9 files, and I read every hunk. There are no debug prints and no leftover imports, and `go vet` is clean. The orchestrator's lesson update and the `lessons-do-work-cli.md`, `VERSION`, changelog and `do-work/` paths are untouched.

## Decisions

- **D-01 DECIDE & STATE** — The survey drops its `xy=` and `origin=` evidence and reads only `cleanup.WorktreeDirtyPaths`. Reason: nothing reads the two-letter codes; `grep` finds only the producer and its parser test. `restart-with-parallel-handoff.md` Step 3 asks for uncommitted files by name. Keeping a second status parser would contradict the REQ-769 lesson that all dirt readers share one answer. I deleted `TestHandoffStatusRowsAreTypedPerPathAndPreserveHostileNames` with its parser. This is an intentional cross-REQ change. Hostile names stay safe through `-z` and `strconv.Quote`. Cost: a staged rename now names only its new path in the survey, not its origin.
- **D-02 DECIDE & STATE** — The flat check is a comma-ok lookup (`!found || !directlyEligible[index]`) instead of `count != 1`. A duplicated code is already refused at direct preflight, so it is never directly eligible, and the count arm added nothing. The mutation check showed the missing-code arm was unpinned, because fixture group 0 was ineligible. `SAFE` now sits at index 0 with a one-line comment.
- **D-03 DECIDE & STATE** — I trimmed `TRANSITIVE`, `CYCLE-A`, `CYCLE-B` and `REPEATED`. A real plan cannot produce them: the plan is one level deep, and required codes are map keys, so they never repeat. Under the flat check, `REPEATED` would now pass. I kept `MIDDLE` and `DUPLICATE-DEPENDENT`, because a real plan can produce both (a dirty or colliding archive group, or two files with one request id). I also kept `MISSING` and `EMPTY-REQUIRED`. A real plan cannot produce them, but they are the only pin on the `!found` arm and cost no production code.
- **D-04 DECIDE & STATE (revised in review fixes `7aeeec5e`)** — Pass 5 and the worktree commands now share one helper, `mainTreeBranch`. It is the existing `symbolic-ref --quiet --short HEAD` read in the main tree, which `lifecycleRun.integrationBranch` already did. The first cut read `trees[0].Name` from the listing. That name is a path for a bare main record and for a detached main checkout (review F1, F2).
  - A bare layout now resolves its `HEAD` branch.
  - A detached main tree with candidates now gives `WORKTREE-BASE-UNAVAILABLE` with the evidence "the main tree has no checked-out branch to integrate into", instead of a `refs/heads//<path>` ref.
  - The behavior change from the old rule remains: a main checkout on another branch while `main` exists compares with the checked-out branch.
- **D-05 DECIDE & STATE** — `handleWorktree` reads `trees[0]` with no empty check. On success, `git worktree list` always prints the main worktree (a bare repository prints its own directory). A failed call already stops with `WORKTREE-GIT-FAILED`.
- **D-06 DECIDE & STATE** — `WorktreeDirtyPaths` ignores the error and invalid-line returns of `readWorktreeLinkConfig`. That function already returns nil paths in both cases, which keeps the deleted `OwnedWorktreeLinks` behavior: own nothing, so every link is dirt (fail toward consent).
- **D-07 DECIDE & STATE** — The flag rule reads only the tags `S`, `s` and `h`, as the REQ states. Status already reports unmerged entries (`M`/`m`) and ordinary entries (`H`). A path that status already listed is not added twice.

## Discovered Tasks

- `impact-minor` The `WORKTREE-DIRTY` next argv (`git status --short`) prints nothing for a flagged path. `git ls-files -v -- <path>` would show it. The survey half was fixed in `7aeeec5e` (review F3). The survey's next argv (`git diff`) still prints nothing for a flagged path; its verification argv now shows the flag. → report only
- `impact-minor` The board's `verify.go` (`skills/do-work-board/tools/queue-kanban/verify.go`, its `git status --porcelain -z` worktree read) is a separate dirt reader. It does not see skip-worktree or assume-unchanged files, so the board can call a worktree with a hidden edit clean or fixable. → report only
- `impact-minor` `ApplyWorktreeRepairs` clears `linkPaths` when `readWorktreeLinkConfig` reports an error or an invalid line, but that function already returns nil paths in both cases. The check is redundant and I left it alone (surgical rule). → report only

## Proposed CHANGELOG entry

**Cleanup asks before removing any checkout with a flagged file, and the handoff survey sees hidden edits**

What changes for an installed copy:
- Cleanup Pass 5, `worktree remove` and `worktree status` now decide hidden edits by the index flag alone. They no longer hash files.
- A file marked assume-unchanged or skip-worktree that is present on disk now asks for consent, even when it equals its index entry. This also catches an executable-bit-only change.
- A deleted assume-unchanged file asks for consent.
- A skip-worktree file absent from disk is still a sparse-checkout gap, and a clean sparse checkout is still removed.
- `worktree status` no longer fails the whole report when a flagged file's clean filter cannot run (for example `filter=lfs` without git-lfs).
- `handoff-state-survey` reports hidden edits through the same reader, and its dirty findings carry `worktree=` and `path=` evidence without the two-letter status code.
- Pass 5 compares candidates with the branch checked out in the primary checkout, as the `worktree` commands do, instead of preferring local `main`.

## Proposed lesson

- [family: guard-on-one-entry-path] REQ-772: a map lookup that falls back to index 0 can hide a missing key when the fixture's group 0 happens to fail the same check. The flat prerequisite check's missing-code arm survived a mutation until an eligible group was placed first. When a check indexes by a looked-up position, put an entry that passes at index 0.

Replacement for the REQ-769 lesson sentence ("The check went into the shared dirt reader `worktreeDirtyPaths`, which compares each flagged file on disk with its index blob, …"):

> The check went into the shared dirt reader `worktreeDirtyPaths`. Since REQ-772 it decides by index flag alone: a skip-worktree or assume-unchanged file present on disk is dirt, and so is a missing assume-unchanged file. A missing skip-worktree file is a sparse gap. Cleanup, `worktree remove`, `worktree status` and the handoff survey all get the same answer.

## Lessons read

- Whole: `CLAUDE.md`; under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, `testing.md`, `backend.md`.
- Whole: `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, `_dev/primes/prime-action-files.md`, `skills/do-work/specs/bug-fix.md`.
- Archived REQ-769: Detailed Requirements, Constraints, Implementation Summary, Decisions (D-08 to D-10 recorded there; the brief's D-02 and D-03 are the hashing and mode-limit decisions summarized in this REQ), Discovered Tasks and Lessons Learned.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, by family only: `canonical-worktree-cleanup` (line 15), `guard-on-one-entry-path` (lines 17, 19, 71, 72, 166) and `ignored-path-is-expendable` (lines 46, 48).

## Review fixes

Commit `7aeeec5e` is one new commit, with no amend. The worktree is clean.

- **F1 + F2:** I added `mainTreeBranch(ctx, mainRoot)` in `worktree_lifecycle.go`, the shared `symbolic-ref --quiet --short HEAD` read.
  - `lifecycleRun.integrationBranch` calls it, with its refusals unchanged.
  - `ApplyWorktreeRepairs` calls it in place of `trees[0].Name`.
  - When candidates exist and no branch is checked out, Pass 5 returns `WORKTREE-BASE-UNAVAILABLE` with the evidence "the main tree has no checked-out branch to integrate into", affecting the main root. It does not run `rev-parse` on a broken ref.
  - D-04 is updated.
- **F5:** new test `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree`, with three subtests:
  - `main checkout on develop while main exists`. RED on the reviewer's mutation (the old local-`main`-first rule restored on top of the fix): FAIL. It passed on `c09ca4bd`, which already used the main checkout's branch. GREEN: PASS.
  - `bare repository layout`. RED on `c09ca4bd`: FAIL, `WORKTREE-BASE-UNAVAILABLE` with evidence `git rev-parse --verify refs/heads//…/repo.git^{commit}: … Needed a single revision`. GREEN: PASS, removal of `t3/done` planned.
  - `detached main checkout`. RED on `c09ca4bd`: FAIL, the same `refs/heads//<path>` evidence. It also failed under the local-`main` mutation. GREEN: PASS, one finding with the detached-head reason.
- **F3:** `worktreeDirtyPaths` now also returns a map from each path that the flag rule added to its `ls-files -v` tag. `WorktreeDirtyPaths` passes the map through, and the internal callers ignore it.
  - For such a path, the survey adds `flag=<tag>` evidence and uses `git -C <worktree> ls-files -v -- <path>` as the verification argv.
  - Ordinary status paths keep `git status --short -- <path>`.
  - Test: I extended `TestHandoffSurveyReportsHiddenEditInLinkedWorktree` to assert `flag=S` and the `ls-files -v -- first.txt` argv. RED on `c09ca4bd`: FAIL ("hidden-edit finding does not explain its flag"). GREEN: PASS.
- **F6:** `restart-with-parallel-handoff.md:51` now describes the survey's dirty state as status without owned links, plus flagged files (findings carry `flag=`). This is a scope change.
- **F4, F7:** left to finalization, as the review assigns.

Verification at `7aeeec5e`:
- `go test -count=1 ./internal/cleanup/... ./internal/corehelpers/...`: ok (15.9s) and ok (7.8s).
- `go vet ./...`: clean. `gofmt -l internal/`: no output. `git diff --check`: exit 0.
- `contract-regressions.sh`: passed (22.0s). `shipped-package-reference-contract.sh`: PASS. `instruction-reading-volume.py`: exit 0.
- The probe now names `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree`: `REQ-772 probe PASS (19 named tests)`, 7.6s.

Net lines `c09ca4bd..7aeeec5e`: Go non-test +37 −20 (net +17), Go test +69 −0, prose +1 −1. The local-`main` mutation ran in the foreground, the file was restored from a copy, and the restore was confirmed by `grep -c show-ref` returning 0.
