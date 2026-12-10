# REQ-865 hand-back, fix round

Branch: `worktree-agent-REQ-865-retire-reports-success-when-commit-landed`
Tip commit: `ebb46f3f6093826b01c8264e072b283029e48d1f`

I first ran `git merge --no-edit main` in the worktree. It merged with no conflict.

## Files
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modified): on the landed-with-warning path, a `delete` change is labelled `applied` only when the path is gone from HEAD and the worktree. Otherwise its detail is `not applied`, and the path is added to the `RETIRE-COMMIT-WARNING` finding (paths and `not applied: <path>` evidence).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified): new `markUnappliedMoves` (a move is applied only when the source is gone from HEAD and the worktree and the destination exists), `pathPresentInHeadOrWorktree` and `unappliedEvidence`. A failing move gets `not applied …` and is named in `CLEANUP-COMMIT-WARNING`.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (modified): the findings check after the worktree pass counts only the worktree pass's own findings, so a lone commit warning keeps outcome `success` and exit 0.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified): new `TestRetireDoesNotLabelAppliedWhatTheCommitRestored`.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modified): new `TestCleanupDoesNotLabelAppliedAMoveWhoseSourceWasRestored` and `TestCleanupCommandKeepsSuccessForLoneCommitWarning` (through the CLI handler).

## Tests
Run from `skills/do-work/tools/do-work-cli`:
- RED, before the fix: `go test -p 1 ./internal/cleanup/ -run 'DoesNotLabelApplied|KeepsSuccessForLone'`: FAIL, all three new tests.
- `go build ./... && go vet ./internal/cleanup/`: pass.
- `go test -p 1 ./internal/cleanup/ -run 'Retire|Cleanup|Committed'`: `ok` (28.7s).
- `go test -p 1 ./internal/cleanup/` (whole package): `ok` (45.4s).
- `gofmt -l internal/cleanup`: reported `retire_apply.go` once (the struct-literal alignment). I ran `gofmt -w`; now no output.

Focused tests passed on first try: yes. The only miss was the gofmt alignment, fixed before commit.

Red-green evidence:
- `TestRetireDoesNotLabelAppliedWhatTheCommitRestored`. Before: `retire_test.go:675: restored deletion labelled applied: {Path:"do-work/archive/UR-001/REQ-001-x.md", Kind:"delete", Detail:"applied"}`. After: `ok`.
- `TestCleanupDoesNotLabelAppliedAMoveWhoseSourceWasRestored`. Before: `move with a restored source labelled applied: {Path:"do-work/archive/REQ-211-done.md", Kind:"move", Detail:"applied move from do-work/queue/REQ-211-done.md"}`. After: `ok`.
- `TestCleanupCommandKeepsSuccessForLoneCommitWarning`. Before: `outcome = findings, exit 1, codes [CLEANUP-COMMIT-WARNING]`. After: `ok`.

## Decisions
- D-01 (DECIDE & STATE): Only `delete` (retire) and `move` (cleanup) get a postcondition check, as the brief names. The retired-list write and link rewrites keep the `applied` label. Their content is not re-read here.
- D-02 (DECIDE & STATE): The check runs only when the post-commit check failed (`transaction.Failure != nil`). The clean path is unchanged and runs no extra git call.
- D-03 (DECIDE & STATE): The unapplied paths go into the existing single warning (paths and `not applied: <path>` evidence). No second finding was added.
- D-04 (DECIDE & STATE): The shared helper `pathPresentInHeadOrWorktree` lives in `cleanup_apply.go` (in the write set) and retire uses it. `cleanup_git.go` stays untouched.
- D-05 (DECIDE & STATE): F2 uses `len(worktreeFindings) > 0`. This is safe because `ApplyPlan` already sets `findings` itself for any other finding it returns with, so nothing it set is lost.
- D-06 (DECIDE & STATE): Cleanup consumed-scratch and stale-run deletions get no postcondition check. They are untracked and handled by their own risk path.

## Discovered Tasks
None.

## Lessons read
None.

## Checks
1. Planned before coding: yes (read the brief and both landed paths, wrote the three RED tests, saw them fail, then fixed).
2. Stayed inside scope: yes. Exactly F1 and F2; the files are the four write-set files plus `cleanup_commands.go` as the brief allows.
3. Ran `git diff --stat HEAD~1` (5 files, 140 insertions, 4 deletions), re-read every changed file, and left no debug output or unfinished markers. `git status --short` is empty.
