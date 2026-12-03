## Commits

- `924a8c68a6aafaac241e06ab091ebd25f81e3e05` [REQ-769] Reproduce three cleanup worktree regressions
- `51a30ebcfcb70cdd5c58b8cbc242ef42986bbf64` [REQ-769] Protect cleanup worktrees with hidden edits or active claims

Branch `worktree-agent-REQ-769-cleanup-hidden-edits-offline-lock` is ready for integration at `51a30ebc`.

## Files

Under `skills/do-work/tools/do-work-cli/internal/cleanup/`:

- Modified `cleanup_git_test.go` to reproduce hidden edits, invoking-checkout claims, and offline locks.
- Modified `worktree_lifecycle.go` to compare flagged, present files against their index blobs.
- Modified `cleanup_git.go` to read request state from the invoking checkout and the primary checkout.
- Modified `cleanup_linked_worktrees.go` to look up offline metadata and keep enumerating when a missing locked checkout's metadata is unavailable.

Created the hand-back and appended to the progress log in the main tree's run directory. Both are outside the branch commits.

## Scope changes

None.

## Red-green evidence

| Test | RED at `924a8c68` | GREEN at `51a30ebc` |
| --- | --- | --- |
| `TestCleanupKeepsCheckoutWithHiddenTrackedEdit` | Both flags failed with “cleanup removed a checkout with a hidden edit,” “missing retention finding,” and “hidden edit did not survive” (`no such file or directory`). | Both flags passed. Pass 5 retained the checkouts in a real run and the edited files survived. |
| `TestCleanupReadsRequestStateFromInvokingCheckout` | “cleanup planned removal of the claimed lane” followed by “missing working-state retention finding: []”. | Passed with `WORKTREE-REQUIRES-CONSENT` and `request_state=working`. |
| `TestCleanupPassesOfflineLockedWorktree` | “offline locked worktree stopped enumeration: [git rev-parse --absolute-git-dir: exit status 128: fatal: cannot change to '…/offline': No such file or directory]”. | Passed. The locked checkout and its rebase branch were retained, and the stale checkout was planned for removal. |

The sparse checkout control passed in both commits. At base `0bbe5683` the GREEN probe exited 1 with `FAIL: TestCleanupKeepsCheckoutWithHiddenTrackedEdit did not report PASS` (0.600 s). At the tip it printed `REQ-769 probe: all three regression tests passed` (1.302 s).

## Verification

Times in the last column are wall clock.

| Command | Result | Time |
| --- | --- | --- |
| `gofmt -l internal/cleanup/` | No output | 0.030 s |
| `go vet ./internal/cleanup/` | Clean | 0.268 s |
| `go test -count=1 ./internal/cleanup/...` | Passed | 16.586 s |
| `go test -count=1 ./internal/corehelpers/...` | Passed | 10.484 s |
| `go test -count=1 -run "^(${names})$" ./internal/cleanup/` with all `^func Test` names from `cleanup_git_test.go` | Passed at base and tip, both below 30 s | 6.117 s before, 6.800 s after (Go reported 5.944 s and 6.657 s) |
| `bash _dev/tests/contract-regressions.sh` | Passed at the default fast tier | 23.170 s |
| `bash _dev/tests/quiet-grep-pipeline-audit.sh` | Passed | 1.028 s |
| `git diff --stat main...HEAD` and `git diff --check main...HEAD` | Four scope files, clean diff | Under 0.1 s |
| `bash <run-dir>/REQ-769-preflight-probe.sh` | Passed | 6.708 s |
| `bash <run-dir>/REQ-769-probe.sh` | All three regressions passed | 1.302 s |

The by-hand lifecycle check used a scratch repository outside the project. The installed subcommand for removal is `worktree cleanup` (D-08).

```bash
bash "/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-769-cleanup-hidden-edits-offline-lock/skills/do-work/tools/do-work-cli.sh" --repo-root "/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/build-REQ-769/manual-2lwlppj5/repo" --format json worktree cleanup REQ-121 --name worktree-agent-REQ-121-hidden
```

It exited 1 with `WORKTREE-DIRTY`. The branch, folder, and edit survived. In the same fixture, `worktree status` returned `dirty=true` for the hidden edit and `dirty=false` for the clean-filter and quoted-name controls. The fixture and all three calls took 0.543 s.

A second scratch check used `cleanup --dry-run` with an offline locked checkout whose registration Git listed but whose metadata path cleanup could not match. The checkout stayed retained, and cleanup planned removal of the stale checkout without an enumeration failure. The first output check used the wrong JSON key, then the check passed with `observed_evidence` (0.204 s).

## P-A-U

- PLAN — Reproduce the three failures, then put the checks in the shared dirt reader, request-state selection, and worktree metadata lookup.
- APPLY — Commit the failing tests first, then implement the fixes and run the Green probe and focused checks.
- UNIFY — Reviewed `git diff --stat main...HEAD` for `cleanup_git.go`, `cleanup_git_test.go`, `cleanup_linked_worktrees.go`, and `worktree_lifecycle.go`. Verified a clean diff and worktree.

## Decisions

- **D-08 DECIDE & STATE** — Verify the lifecycle removal path using the registered `worktree cleanup REQ-121 --name …` syntax. It reaches the `removeBuilderWorktree` code named by the brief.
- **D-09 DECIDE & STATE** — Quote paths for Git's line-based input so leading quotes and trailing carriage returns keep their literal meaning. A newline-containing path still counts as dirt.

## Discovered Tasks

None.

## Integration seams

- The shared dirt reader covers Pass 5 planning and its pre-removal recheck, lifecycle removal, and lifecycle status. The by-hand lifecycle check exercised both CLI commands. The comparison covers file content, with executable-bit-only changes on flagged files outside that comparison.
- `corehelpers/handoff.go` reads `cleanup.OwnedWorktreeLinks`. That function is unchanged and the corehelpers tests passed.
- `cleanup_git_test.go` ran in 6.117 s before and 6.800 s after, below the 30-second budget.
- REQ-770 shares no branch file with this change. The integrator owns the release bump and changelog mirrors.

## Proposed CHANGELOG entry

### Cleanup Keeps Checkouts With Hidden Edits and Passes an Offline Locked Worktree

What changes for an installed copy

Cleanup Pass 5 keeps a linked checkout when a tracked file marked skip-worktree or assume-unchanged has local content edits. `worktree cleanup` refuses to remove that checkout, and `worktree status` reports it as dirty. A builder lane stays protected when its request lives in `do-work/working/` in the checkout running cleanup. Cleanup can continue past a locked worktree whose folder is missing.

## Proposed lesson

- [family: guard-on-one-entry-path] Git status can omit local content edits behind index flags. Check flagged entries in the shared dirt reader used by cleanup, removal, and status. Pair a real removal attempt with a clean sparse checkout control.

## Lessons read

- The do-work-cli prime and its Traps.
- The do-work-cli satellite bullets for `guard-on-one-entry-path`, `closed-enumeration-for-a-condition`, `canonical-worktree-cleanup`, `ignored-path-is-expendable` (REQ-693), and `fixture-cost-is-subprocess-spawning`.
- REQ-693 (missing worktree folders and owned-link dirt), including Lessons Learned.
