# REQ-862 hand-back

Branch: `worktree-agent-REQ-862-commit-helper-binds-commit-by-reflog-and-updates-exact-index-entries`
Tip commit: c218798e1ff95da1792994d3db763bcffd7bea28

One commit on the branch. The worktree is clean. Git version used for all checks: 2.50.1 (Apple Git-155).

## Files

- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified): the message-and-paths commit matching, the history-shape rule, the conflict listing and the pathspec restore are deleted. A reflog-action lookup and an exact-entry index writer replace them. Lines in this file: +63 added, -83 removed (net -20).
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` (modified): new tests for cases a to e plus root commit, detached HEAD and file mode. Two old tests changed (see Tests).
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modified): `runGit` now calls a new `runGitWithEnvironment` that adds `KEY=value` entries to one git call. +8 lines, no behaviour change for `runGit`. See D-01.

## Mechanism checks

All checked by hand in scratch repos under `mktemp -d`.

Reflog action (`GIT_REFLOG_ACTION=do-work-commit-X git commit --only -m msg -- path`):
- Ordinary commit: HEAD reflog subject is `do-work-commit-X: msg`.
- Root commit: subject is `do-work-commit-X: m` (not `commit (initial)`).
- Detached HEAD: subject is `do-work-commit-X: m`.
- `commit-msg` hook (adds a sign-off) and `prepare-commit-msg` hook (adds a prefix), plus a message with inner blank-line runs: subject is `do-work-commit-X: PFX msg`. The stored message differs from the input, the action prefix is still there.
- Post-commit hook that makes a further commit and then amends: three entries, all with the action, newest first (`am`, `hookc`, `m`). The OLDEST one is the transaction's own commit.
- `i18n.logOutputEncoding=UTF-16`: `git reflog` prints UTF-16 bytes. `git log -g --encoding=UTF-8 --format='%H %gs' HEAD` prints plain UTF-8.
- Unborn HEAD with no reflog: `git log -g HEAD` exits 128. The code treats an error or no matching entry as the unknown-id outcome.

`git update-index` (without `--replace`):
- Entry exists at an ancestor path (a staged file `reports/candidate`), adding `reports/candidate/index.html`: refused, exit 128, index byte-identical afterwards.
- Entry exists below the path (a real descendant, an intent-to-add entry from `git add -N`, or a gitlink 160000), adding the file `reports/candidate`: refused, exit 128, index byte-identical afterwards. The error names the path.
- Several `--cacheinfo` options in one call, second one refused: nothing from that call is applied (the first entry was not added). One call is all-or-nothing.
- A path with a comma, a space and a non-ASCII letter works in the `mode,object,path` form. A path starting with `-` works with `--cacheinfo`, and with `--force-remove -- -dash`.
- Modes 100644, 100755, 120000 and 160000 are accepted verbatim.
- `--force-remove -- reports/candidate` when only `reports/candidate/index.html` is in the index: exit 0, and the child entry is untouched. It drops only the exact path. A path not in the index: exit 0, no change. The worktree file stays in place.

## Tests

Commands, all from `skills/do-work/tools/do-work-cli`, in the worktree:
- `go build ./... && go vet ./internal/gittransaction/` : passed.
- `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/ -count=1` : passed (15.1s, 36.3s, 47.6s).
- `go test -p 1 ./internal/finalization/ -count=1` : passed, 57 s wall time (the whole package).
- The named earlier regression tests were run with `-v` and pass: `TestFormatterHookKeepsOwnedIndexInSync`, `TestOwnedIndexResyncKeepsForeignStagedAncestorFile`, `TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath` (changed, see below), `TestCommitIdSurvivesUTF16LogOutputEncoding`, `TestRetireRevertAfterForeignCommit`, `TestRetireOmitsRevertForUnknownCommit`, plus `TestOwnCommitStaysIdentifiedWhenHookAddsAPath`.

Focused tests passed on first try: no. After the code was done, `TestOwnedIndexKeepsForeignEntryBelowOwnedFile/submodule` failed because my test hook was wrong (`update-index --add` refused while the owned entry was still in the index, so the hook staged nothing). I fixed the test hook, not the code.

Changed existing tests:
- `TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath`: it pinned the old rule (result must be `committed_state_risk` naming the child). With exact entries, a deleted owned path has no index entry to write, so nothing touches the foreign child and the result is plain success. The test now asserts success, the right id, and that the child is still staged. See D-02.
- `TestOwnCommitIdIsProvenByMessageAndPaths`: renamed to `TestOwnCommitIdIgnoresForeignAndRewrittenCommits` (name and comment pinned the deleted rule). Its assertions are unchanged and pass.

Red-green evidence (red = run against the old `exact_commit.go` with the new tests; green = after the change). Each test runs for both helpers (`transaction` and `exact`):
- `TestOwnedIndexKeepsForeignEntryBelowOwnedFile` (case a, intent-to-add and submodule). Red: `foreign entry below the owned file must report committed risk: {Outcome:success ...`. Green: `--- PASS`.
- `TestCommitIdSurvivesMessageRewrites` (case b sign-off, case c prefix, case d message cleanup). Red: `outcome = committed_state_risk, commit = "", want "<head>", failure = ... could not identify its commit`. Green: `--- PASS`.
- `TestOwnCommitIdSurvivesSameMessageForeignCommit/before_the_own_commit` (case e, sign-off hook plus a same-message `--no-verify` foreign commit). Red: `own commit not named: err = <nil>, result = {Outcome:committed_state_risk ...`. Green: `--- PASS`. This one calls `commitStagedPaths` directly with a stale recorded head, because both helpers share it and a foreign commit cannot be injected between the two steps of a real call.
- `TestOwnCommitIdSurvivesSameMessageForeignCommit/after_the_own_commit` (same-message commit made later by a hook). Red: `own commit not named after a later commit: ... result = {Outcome:success ...`. Green: `--- PASS`.
- `TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath` (changed expectation). Red: `deleting the owned path must succeed with id <head>: {Outcome:committed_state_risk ...`. Green: `--- PASS`.
- `TestCommitIdOnRootCommitAndDetachedHead` and `TestFormatterHookKeepsCommittedModeInIndex` (executable and symlink): these passed against the old code too. They are kept as proofs that the new mechanism handles root commits, detached HEAD, and verbatim mode and object for a changed mode or a symlink.

## Decisions

D-01 DECIDE & STATE: changed `git_transaction.go`, outside `exact_commit.go`. `runGit` had no way to set an environment variable, and `GIT_REFLOG_ACTION` must reach only the one `git commit` call. I split `runGit` into `runGit` plus `runGitWithEnvironment` (8 added lines). The alternative was a copy of the 15-line `runGit` body inside `exact_commit.go`. Rule used: do not duplicate the cancellation and process-group setup.

D-02 DECIDE & STATE: a foreign index entry below a deleted owned path now gives plain success, not a risk. The helper writes nothing for that path, so the foreign entry is not touched, which is what the requirement asks for. Only a refused write (the owned file edited, with a foreign entry above or below it) gives the risk outcome, naming the path.

D-03 DECIDE & STATE: the own commit is returned only while it is an ancestor of HEAD (`git merge-base --is-ancestor`). The reflog lookup finds the original commit even after a post-commit hook amended or reset-and-replaced it. A revert command for a commit that left history is wrong, so that case keeps the existing unknown-id outcome with no revert command. This keeps `TestOwnCommitIdIgnoresForeignAndRewrittenCommits` and `TestRetireOmitsRevertForUnknownCommit` valid. The check never reads the message, the summary or the shape of history.

D-04 DECIDE & STATE: the index step compares the committed entry with the index entry (`ls-tree -r -z` against `ls-files -s -z`, both limited to owned paths and matched by exact path) and writes only differing owned entries. An ordinary commit writes nothing to the index. Removals run first, then additions, as two `update-index` calls. If the additions are refused after removals succeeded, only owned entries were changed (they already match the commit). The error text says so.

D-05 DECIDE & STATE: the action is `do-work-commit-` plus `crypto/rand.Text()` (Go 1.24 or newer; `go.mod` says `go 1.24.0`). The reflog line match is the prefix `<action>:`. The whole HEAD reflog is read; no entry-count cap, to avoid a magic number.

## Discovered Tasks

- **impact-user-visible** The rollback before a commit lands still uses pathspec restores: `unstageExactPaths` in `exact_commit.go` and the two `restore --staged -- <path>` calls in `ExecuteTransaction`'s rollback (`git_transaction.go`, around lines 1043 and 1097). A foreign intent-to-add or submodule entry below an owned path, present at entry (the entry check uses `git diff --cached`, which omits those entries), could be removed if the commit then fails before it lands. The request covers only the post-commit index step. → report only
- **impact-negligible** `CommitExactPaths` on an unborn branch stages the file and then fails at `rev-parse HEAD` with `rolled_back` while the file is still staged (finding F3 in `REQ-861-review-sol.md`, not changed by this request). → report only
- **impact-negligible** `lessons-do-work-cli.md` and the core-cli requirements text may still describe the old "diff, then restore by pathspec" index step and message matching. I did not search or edit them (lessons are coordinator-owned). → report only

## Checks

1. Planned before coding: yes. Read the request, the code and the three review reports, then verified both mechanisms by hand, then wrote the tests, saw them fail, then wrote the code.
2. Stayed inside the request's scope: yes. The only file outside `exact_commit.go` and its test is `git_transaction.go` (D-01). Nothing under `do-work/` in the worktree, no `CHANGELOG.md`, no `VERSION`, no lessons file was touched.
3. Ran `git diff --stat main...HEAD` (3 files, +275 -115), re-read every changed file, ran `gofmt -l` (clean), searched the diff for debug output and unfinished markers (none). Old function names (`reconcileCommittedIndex`, `requireNoForeignIndexEntries`, `containsAll`) have no remaining references outside `do-work/`.
