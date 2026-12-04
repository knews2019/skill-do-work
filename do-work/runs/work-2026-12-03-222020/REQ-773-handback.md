# REQ-773 hand-back

Branch `worktree-agent-REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record`, tip `2c60999f`.

## Commits
- `5ddb9988` [REQ-773] RED: cleanup retains unreadable missing worktrees; worktree cleanup keeps unrelated records (tests only)
- `2c60999f` [REQ-773] GREEN: retain unreadable missing worktrees; worktree cleanup removes only its own record

## Files
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go`: dropped the `tree.Locked && !tree.Prunable` guard; any missing folder with unfound records is skipped in `cleanupCandidates`. `gitDir` unchanged; `attached[tree.Name]++` still precedes it.
- `.../worktree_lifecycle.go`: `steps` is now `worktree remove -- <path>` (when a path exists) then `branch -d`. No `git worktree prune`. `folderMissing` still used for the dirty check.
- `.../cleanup_git_test.go`: `TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers` (+ `os/exec` import).
- `.../worktree_lifecycle_test.go`: `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord`.
- `skills/do-work/actions/fan-out-reference.md` line 101, `skills/do-work/actions/work-reference.md` line 362: trailing `git worktree prune` removed.

## Scope changes
none

## Red-green evidence
RED (after `5ddb9988`, saved in `do-work/runs/work-2026-12-03-222020/REQ-773-red-output.txt`): both `relative-paths` and `unmatched-gitdir` fail with `an unreadable missing worktree stopped enumeration: [could not locate Git metadata for ...]`; both `missing-builder-folder` and `existing-builder-folder` fail with `unrelated missing worktree record was pruned`. All are assertion failures, no compile errors.
GREEN (after `2c60999f`): probe prints `REQ-773 probe PASS (4 required PASS checks)`, 3s. The probe fails at base by design (tests absent).

## Verification
- `gofmt -l internal/cleanup`: empty. `go vet ./internal/cleanup/...`: clean.
- `go test -count=1 ./internal/cleanup/...`: ok, 18.8s wall. No retry needed.
- `contract-regressions.sh` exit 0 (23s); `shipped-package-reference-contract.sh` PASS; `instruction-reading-volume.py` exit 0; `quiet-grep-pipeline-audit.sh` PASS; `git diff --check main...HEAD` clean.
- `git diff --stat main...HEAD`: exactly the six Scope files; `git status --short` empty.
- Git 2.50.1: `relative-paths` subtest ran (not skipped).

## P-A-U
- PLAN: followed D-01 to D-06.
- APPLY: RED tests first, then the two Go edits and two prose edits.
- UNIFY: checked the diff stat (6 files, 260+/12-), no debug leftovers, no REQ-781/782 file touched.

## Decisions
- D-07 DECIDE & STATE: the brief's "`git worktree add -h` check" must run inside a repository (outside one it prints a "not a git repository" error and the test would skip falsely). The subtest runs it with `Dir` set to the fixture repo and looks for `relative-paths`.
- D-08 DECIDE & STATE: the lifecycle test gives each subtest (`missing-builder-folder`, `existing-builder-folder`) its own repository with its own `feature/other-missing`, so a prune in one cannot hide a failure in the other. Subtests are named `missing-builder-folder` and `existing-builder-folder`; the probe asserts only the top-level name.
- D-09 DECIDE & STATE: the unmatched-gitdir fixture writes `<path>/./.git` as a string concat, because `filepath.Join` would clean the `./` away and the records would match.
- Verified by test: after `git worktree remove -- <missing path>`, `git branch -d` succeeds (`missing-builder-folder` passes).

## Discovered Tasks
none

## Integration seams
- No REQ-781 or REQ-782 file touched; cleanup package tests pass. Reference-volume and contract tests pass. Test wall time 18.8s for the package; probe 3s.

## Proposed CHANGELOG entry
Title: "Cleanup Leaves an Unreadable Missing Worktree Untouched, and Worktree Cleanup Removes Only Its Own Record" (no earlier entry uses it).
What changes for an installed copy: cleanup no longer stops with WORKTREE-ENUMERATION-FAILED when a linked worktree's folder is missing and its Git records cannot be found (for example a moved `--relative-paths` worktree), locked or not. It reports that worktree as retained (or asks for consent for an unlocked `worktree-agent-*` lane), keeps its branch, and cleans the other worktrees. `do-work-cli worktree cleanup` now removes only the target worktree's own record and no longer deletes the records of other missing worktrees. The fan-out and work reference prose drop the trailing `git worktree prune`.

## Proposed lesson
`git worktree prune` is repository-wide; remove one worktree with `git worktree remove -- <path>` (works on a missing folder, frees the branch for `branch -d`). Update the REQ-693 bullet at `lessons-do-work-cli.md:50` accordingly.

## Lessons read
None (dropped for budget per the REQ; used the REQ's Exploration and brief).
