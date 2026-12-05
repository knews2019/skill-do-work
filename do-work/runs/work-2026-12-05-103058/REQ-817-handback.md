# REQ-817 hand-back (cleanup Pass 5 never removes the worktree or deletes the branch named main)

Route B. Branch `worktree-agent-REQ-817-cleanup-pass-5-never-removes-main`, tip `0b4a56f4`, base `b126b7c8`.

## Commits
- `9fab1854` [REQ-817] RED: Pass 5 must keep a linked main worktree and refs/heads/main
- `0b4a56f4` [REQ-817] GREEN: cleanup Pass 5 never removes the worktree or branch named main

## Files
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` — `cleanupCandidates` skips a linked tree whose branch is `main`, beside the existing base-branch skip; the function comment now says why.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` — new `TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch`.

ROOT files written (coordinator commits by exact path): `do-work/working/REQ-817-cleanup-pass-5-never-removes-main.md` (route, estimate, Triage, Decisions, Plan, Exploration, Scope), `do-work/runs/work-2026-12-05-103058/REQ-817-preflight-probe.sh`, `REQ-817-probe.sh`, this hand-back.

## Scope changes
None. The diff matches the two Scope files and the captured `write_set`.

## Red-green evidence
- RED at `9fab1854` (code at `b126b7c8`): `go test -count=1 -run '^TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch$' ./internal/cleanup/` failed: "Pass 5 removed the main worktree ... changes=[{... Kind:worktree Detail:removed main at c774207a...}]". That is the stated reason: the main worktree was a merged candidate and was removed.
- GREEN at `0b4a56f4`: the same test passes; `REQ-817-probe.sh` prints "REQ-817 probe: 2 tests passed" (the new test and `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree`).

## Verification
- `go test -count=1 ./internal/cleanup/` in the worktree: ok (37.4 s).
- `gofmt -l` clean, `go vet ./internal/cleanup/` clean.
- `REQ-817-preflight-probe.sh` at ROOT main HEAD `423b62c4`: "4 tests passed" (7 s). Pre-flight NOT recorded (brief).
- `bash _dev/tests/quiet-grep-pipeline-audit.sh`: passed; both probes use here-strings and no process substitution (checked by grep, since they are untracked).
- `_dev/tests/maintainer-verify.sh` not run (integrator's job).
- Kanban prime rules: none applied (no board change).

Pre-flight argv for the coordinator:
`bash skills/do-work/tools/do-work-cli.sh --repo-root /Users/t2/Desktop/e1-experimental-repos/skill-do-work2 --format json advance REQ-817 --request-path do-work/working/REQ-817-cleanup-pass-5-never-removes-main.md --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- bash do-work/runs/work-2026-12-05-103058/REQ-817-preflight-probe.sh`

## Decisions
- D-01: only the branch named `main` is protected; no `origin/HEAD` lookup (the user named `main`).
- D-02: the fix removes the candidate and adds no finding. A non-candidate tree never had a report line, and a warning on every run would turn clean runs into outcome findings. This departs from the capturer's note "its usual report line".
- D-03: the unattached-branch loop reads only `t3/` and `worktree-agent-*` refs, so it needs no check.
- D-04: test name fixed as above; the GREEN probe names it and the REQ-772 base test.
- D-05: pre-flight left to the coordinator.

## Discovered Tasks
None.

## Proposed CHANGELOG entry
**Cleanup keeps the main branch when the primary checkout is on another branch.** What changes for an installed copy: `do-work-cli cleanup` no longer removes a linked worktree that has `main` checked out, and no longer deletes `refs/heads/main`, when the primary checkout sits on another branch that contains `main`. The comparison base for Pass 5 is still the primary checkout's branch.

## Proposed lesson
- [family: guard-on-one-entry-path] Changing which branch counts as the integration base also changed which branch was protected from deletion, because one variable did both jobs; when a refactor moves the base, check every guard that read the old base and keep the protection as its own condition.
