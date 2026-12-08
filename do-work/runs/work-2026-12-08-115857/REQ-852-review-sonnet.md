# REQ-852 second blind review (claude-sonnet-5-5, effort high, range b6190773..947af706)

VERDICT: APPROVE. No must-fix finding. Overall 92% (Requirements 100, Code Quality 95, Test Adequacy 85, Scope 95). Acceptance: Pass.

## Findings

- F1 (impact-rule-change): `docs/product-requirements/core-cli.md` lines 461, 482, 511 and 806 still state the removed empty-index rule. Fix: reword each to "no staged change at a target path".
- F2 (impact-user-visible): `skills/do-work/actions/cleanup.md:251` still says the commit "refuses overlapping dirty targets or unrelated staged changes". Cleanup now refuses only staged changes at its own target paths.
- F3 (impact-rule-change, partly pre-existing): the knowledge-base init command (`internal/knowledgecommands/bkb_init.go:665`) still runs a bare commit, guarded by the whole-index preflight; it is now that preflight's only caller. Out of the request's named scope → report only.
- F4 (impact-negligible): `lessons-do-work-cli.md:99` and `prime-do-work-cli.md:45` describe the architecture publisher's whole-index preflight, which this change deleted.
- F5 (impact-negligible): during a merge or cherry-pick in progress the only-flag commit fails and the transaction rolls back cleanly; no test covers it → report only.
- F6 (impact-negligible): the new retire stop reason is tested only through the hook-driven case → report only.

## Evidence the reviewer gathered

- Scratch repository, git 2.50.1: with the only flag a new added file, a staged deletion, a rename and a partially staged file all commit correctly, and another session's staged file stays staged every time.
- Rollback probe with a failing commit hook and a foreign staged file: both helpers rolled back their own paths and left the foreign file staged. No committed test covers this.
- Index checks: the pre-commit refusals are narrowed to the target paths, which is right because rollback restores those paths. The whole-index preflight is left with one caller (F3). Finalization keeps its own whole-index checks.
- Other bare commits left: the worktree merge commit (out of scope) and the two in knowledge-base init (F3).
- RED proof: with the old sources of the three non-test files, the two new tests fail.
- Every extra file outside the captured write set was needed.
- The reviewer could not delete two temp folders: `/var/folders/2w/kw8sv6rd1z15yjykl787ryph0000gn/T/tmp.U0bQxZxaNi` and `/tmp/rv852_T`.
