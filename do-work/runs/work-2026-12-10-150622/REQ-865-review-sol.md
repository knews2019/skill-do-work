# REQ-865 review (Sol, gpt-6.2-sol, high, blind, range 0db2aeec..e72d9a85)

VERDICT: REQUEST-CHANGES. Overall 50%: Requirements 67, Code Quality 60, Test Adequacy 65, Scope 95, Risk Low, Acceptance Fail.

MUST-FIX (reviewer's label):
- F1 (impact-user-visible): a known commit id is treated as proof that every planned change applied. A pre-commit hook that restores a source (`git restore --source=HEAD --staged --worktree -- <source>`) makes retire exit 0 and report the deletion of `REQ-001-x.md` as `applied` while the file stays in HEAD and the worktree; cleanup reports an `applied move` while both source and archive copy remain. Label an operation `applied` only when its postcondition holds (a move: source gone and destination present). `retire_apply.go:120`, `cleanup_apply.go:205`, `gittransaction/exact_commit.go:145`.
- F2 (impact-user-visible): `cleanup --commit` returns `findings`, exit 1, when its only finding is `CLEANUP-COMMIT-WARNING` (a hook staged an extra file). `ApplyPlan` excludes the warning, but `handleCleanup` recounts all findings. Keep the `ApplyPlan` outcome unless the worktree pass adds a finding; test through the CLI handler. `cleanup_apply.go:248`, `cleanup_commands.go:90`.

Minor:
- F3 (impact-user-visible): retire now puts `git revert <sha>` in `next_argv` (rendered as `next:`); before it offered `git status --short`. Keep the revert in the warning text, keep a read-only next command. `retire_apply.go:133`.
- F4 (impact-rule-change): `actions/retire.md:42,52`, `actions/cleanup.md:199,251`, `docs/cleanup-guide.md:9`, `docs/product-requirements/core-cli.md:501` do not tell the reporter to surface the new commit warning.
- F5 (impact-user-visible, pre-existing): unidentified cleanup labels the move `rollback incomplete` and suggests another dry run. `cleanup_apply.go:187`.
- F6 (impact-negligible): weak assertions (`len(Evidence) > 0`, no `git reflog` argv check, loops that pass on an empty list). `retire_test.go:601,637`, `cleanup_apply_test.go:639`.

Checks: focused tests pass (35.97 s); base overlay RED for both named tests; reviewer overlay `TestReview865*` reproduced F1 and F2 through CLI dispatch; hook refusals still roll back with exit 3 and HEAD unchanged; `internal/gittransaction` diff empty.
