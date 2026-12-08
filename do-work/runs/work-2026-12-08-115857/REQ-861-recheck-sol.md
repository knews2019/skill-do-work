VERDICT: NEW-MUST-FIX

The fix passes the supplied regressions, but it can remove foreign index entries and block finalization after an ordinary Git commit.

### C1

Fixed for the supplied case. `TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath` failed on `fca977b7` in both helpers. Each returned `success`, and `git ls-files --stage -- reports/candidate` showed the staged child was gone. On `4ce5ab45`, both helpers returned `committed_state_risk`, named `reports/candidate/child`, and preserved its index entry and worktree bytes. The sibling-prefix and unrelated staged-file test passed on both commits.

### C2

Fixed for the supplied cases. All three `TestOwnCommitIdIsProvenByMessageAndPaths` subtests failed on `fca977b7` and passed on `4ce5ab45`. The fix identifies the transaction commit after an unrelated commit and returns an empty SHA and revert command after either message-changing rewrite. The hook-added-path control passed on both commits. Additional tests confirmed that the fix skips a same-message commit on different paths and returns no revert command when two commits match.

One wrong-target case remains. A second session committed the same path and message with `--no-verify`. A normal `commit-msg` hook added a sign-off to the transaction’s commit, leaving the other session’s SHA as the sole match. Both revisions returned `git revert <foreign SHA>`. `impact-critical`

### New findings

**MUST-FIX**

- **The resync removes foreign descendants that Git’s cached diff omits.** I edited `reports/candidate`, then used a post-commit hook to stage `reports/candidate/child` before reconciliation. I reproduced this with default settings using `git add -N` and with a staged submodule using `diff.ignoreSubmodules=all`. In both helpers, `4ce5ab45` returned `success` and removed the child’s index entry. Its worktree bytes remained. `fca977b7` reported the conflicting path and preserved the index and worktree in both cases. The new guard trusts the scoped diff to enumerate descendants, but `git restore --staged -- reports/candidate` can remove entries that diff omits. `impact-critical` [exact_commit.go](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:157)
- **Git’s message cleanup and ordinary message hooks make valid commits unidentifiable.** Default cleanup of whitespace within a multiline message, a `commit-msg` sign-off, and a `prepare-commit-msg` issue prefix all produced a valid commit and a clean index. `4ce5ab45` returned `committed_state_risk` with an empty SHA and no revert command in all three cases. `fca977b7` succeeded. The sign-off hook also reproduced an end-to-end finalization failure. The primary commit landed, the journal entered manual hold, and recovery set the request aside. The prior revision completed finalization. `impact-user-visible` [exact_commit.go](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:101) [finalization_apply.go](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:149)

**Minor (report-only)**

None.

### Checks I ran

- `go build ./...` — passed.
- `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/` — all passed.
- `go test -p 1 ./internal/finalization/ -run 'PrimaryCommit|ExactCommit|Review'` — passed.
- `go test -p 1 ./internal/gittransaction/ -count=1 -v -run '^(TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath|TestOwnedIndexResyncIgnoresSiblingPrefixAndUnrelatedStagedFiles|TestOwnCommitIdIsProvenByMessageAndPaths|TestOwnCommitStaysIdentifiedWhenHookAddsAPath)$'` — all passed on the fix. C1 and C2 failed on the prior revision. Both controls passed on both revisions.
- `go test -p 1 ./internal/gittransaction/ -count=1 -v -run '^TestPinnedReview'` — reproduced the index and message findings. Formatted commits passed in the regular suite. Clean UTF-8 multiline messages, detached HEAD, and an exact-path rename passed in the scratch checks.
- `go test -p 1 ./internal/gittransaction/ -count=1 -v -run '^(TestPinnedRootCommit|TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath)$'` — root commits passed on both revisions through `ExecuteTransaction` and the shared helper. The C1 index and worktree observations matched the results above.
- `go test -p 1 ./internal/finalization/ -count=1 -v -run '^TestPinnedMessageTrailerBlocksFinalization$'` — reproduced the manual hold on the fix and passed on the prior revision.

All tests ran in private exports after the verification lanes cleared. The exports were removed.
