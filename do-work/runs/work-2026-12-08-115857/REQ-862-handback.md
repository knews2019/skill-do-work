# REQ-862 hand-back (round 1 plus Fix Round 1)

Branch: `worktree-agent-REQ-862-commit-helper-binds-commit-by-reflog-and-updates-exact-index-entries`
Tip commit: 3fb3ab00e420d3c043931aea503597238c5bab74

Two commits on the branch: `c218798e` (round 1) and `3fb3ab00` (Fix Round 1). The worktree is clean. Git version used for all checks: 2.50.1 (Apple Git-155). The sections up to `## Fix Round 1` are round 1; where Fix Round 1 changed something, a `[superseded]` note points to the new text.

## Files

- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified): the message-and-paths commit matching, the history-shape rule, the conflict listing and the pathspec restore are deleted. A reflog-action lookup and an exact-entry index writer replace them. Lines in this file against the pre-REQ code `a972afbe`, both rounds together: +71 added, -83 removed (net -12). Round 1 alone was +63 / -83.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` (modified): new tests for cases a to e, root commit, detached HEAD, file mode, and (Fix Round 1) the formatter-reflog and atomic-refusal cases. Two old tests changed (see Tests). Against `a972afbe`: +296 / -32.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modified): `runGit` now calls a new `runGitWithEnvironment` that adds `KEY=value` entries to one git call. +8 lines, no behaviour change for `runGit`. See D-01.

## Mechanism checks

All checked by hand in scratch repos under `mktemp -d`.

Reflog action (`GIT_REFLOG_ACTION=do-work-commit-X git commit --only -m msg -- path`):
- Ordinary commit: HEAD reflog subject is `do-work-commit-X: msg`.
- Root commit: subject is `do-work-commit-X: m` (not `commit (initial)`).
- Detached HEAD: subject is `do-work-commit-X: m`.
- `commit-msg` hook (adds a sign-off) and `prepare-commit-msg` hook (adds a prefix), plus a message with inner blank-line runs: subject is `do-work-commit-X: PFX msg`. The stored message differs from the input, the action prefix is still there.
- Post-commit hook that makes a further commit and then amends: three entries, all with the action, newest first (`am`, `hookc`, `m`). The OLDEST one is the transaction's own commit. [superseded in part: Fix Round 1 adds the "new since the recorded head" test to the oldest-match scan]
- `i18n.logOutputEncoding=UTF-16`: `git reflog` prints UTF-16 bytes. `git log -g --encoding=UTF-8 --format='%H %gs' HEAD` prints plain UTF-8.
- Unborn HEAD with no reflog: `git log -g HEAD` exits 128. The code treats an error or no matching entry as the unknown-id outcome.

`git update-index` (without `--replace`):
- Entry exists at an ancestor path (a staged file `reports/candidate`), adding `reports/candidate/index.html`: refused, exit 128, index byte-identical afterwards.
- Entry exists below the path (a real descendant, an intent-to-add entry from `git add -N`, or a gitlink 160000), adding the file `reports/candidate`: refused, exit 128, index byte-identical afterwards. The error names the path.
- Several `--cacheinfo` options in one call, second one refused: nothing from that call is applied. [superseded: the new `--force-remove` mixed call is in Fix Round 1]
- A path with a comma, a space and a non-ASCII letter works in the `mode,object,path` form. A path starting with `-` works with `--cacheinfo`.
- Modes 100644, 100755, 120000 and 160000 are accepted verbatim.
- `--force-remove -- reports/candidate` when only `reports/candidate/index.html` is in the index: exit 0, and the child entry is untouched. It drops only the exact path. A path not in the index: exit 0, no change. The worktree file stays in place.

## Tests

Round 1 commands, all from `skills/do-work/tools/do-work-cli`, in the worktree:
- `go build ./... && go vet ./internal/gittransaction/` : passed.
- `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/ -count=1` : passed.
- `go test -p 1 ./internal/finalization/ -count=1` : passed, 57 s.

Focused tests passed on first try (round 1): no. After the code was done, `TestOwnedIndexKeepsForeignEntryBelowOwnedFile/submodule` failed because my test hook was wrong. I fixed the test hook, not the code.

Changed existing tests (round 1):
- `TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath`: it pinned the old rule (result must be `committed_state_risk` naming the child). With exact entries, a deleted owned path has no index entry to write, so the foreign child is not touched and the result is plain success. The test now asserts success, the right id, and that the child is still staged. See D-02.
- `TestOwnCommitIdIsProvenByMessageAndPaths`: renamed to `TestOwnCommitIdIgnoresForeignAndRewrittenCommits` (name and comment pinned the deleted rule). Its assertions are unchanged and pass.

Round 1 red-green (red = new tests against the old `exact_commit.go`; both helpers each):
- `TestOwnedIndexKeepsForeignEntryBelowOwnedFile` (case a, intent-to-add and submodule). Red: `foreign entry below the owned file must report committed risk: {Outcome:success ...`. Green: `--- PASS`.
- `TestCommitIdSurvivesMessageRewrites` (case b sign-off, case c prefix, case d message cleanup). Red: `outcome = committed_state_risk, commit = "", want "<head>", failure = ... could not identify its commit`. Green: `--- PASS`.
- `TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath` (changed expectation). Red: `deleting the owned path must succeed with id <head>: {Outcome:committed_state_risk ...`. Green: `--- PASS`.
- `TestCommitIdOnRootCommitAndDetachedHead` and `TestFormatterHookKeepsCommittedModeInIndex` (executable and symlink): these passed against the old code too. They stay as proofs that the new mechanism handles root commits, detached HEAD, and verbatim mode and object.
- Case e (same-path, same-message second session) is now in `TestOwnCommitIdSurvivesSameMessageForeignCommit`, rebuilt in Fix Round 1 (below).

## Decisions

D-01 DECIDE & STATE: changed `git_transaction.go`, outside `exact_commit.go`. `runGit` had no way to set an environment variable, and `GIT_REFLOG_ACTION` must reach only the one `git commit` call. I split `runGit` into `runGit` plus `runGitWithEnvironment` (8 added lines). The alternative was a copy of the 15-line `runGit` body in `exact_commit.go`. Rule used: do not duplicate the cancellation and process-group setup.

D-02 DECIDE & STATE: a foreign index entry below a deleted owned path now gives plain success, not a risk. The helper writes nothing for that path, so the foreign entry is not touched, which is what the requirement asks for. Only a refused write (the owned file edited, with a foreign entry above or below it) gives the risk outcome, naming the path.

D-03 DECIDE & STATE: the own commit is returned only while it is an ancestor of HEAD (`git merge-base --is-ancestor`). A post-commit hook that amends or reset-and-replaces leaves the original commit out of history, and a revert command for it would be wrong. That case keeps the existing unknown-id outcome with no revert command. The check never reads the message, the summary or the shape of history.

D-04 DECIDE & STATE: the index step compares the committed entry with the index entry (`ls-tree -r -z` against `ls-files -s -z`, both limited to owned paths and matched by exact path) and writes only differing owned entries. An ordinary commit writes nothing to the index. [superseded in part: Fix Round 1 replaces the two update-index calls by one, see D-06]

D-05 DECIDE & STATE: the action is `do-work-commit-` plus `crypto/rand.Text()` (Go 1.24 or newer; `go.mod` says `go 1.24.0`). The reflog line match is the prefix `<action>:`. The whole HEAD reflog is read; no entry-count cap, to avoid a magic number.

## Discovered Tasks

- **impact-user-visible** The rollback before a commit lands still uses pathspec restores: `unstageExactPaths` in `exact_commit.go` and the two `restore --staged -- <path>` calls in `ExecuteTransaction`'s rollback (`git_transaction.go`, around lines 1043 and 1097). A foreign intent-to-add or submodule entry below an owned path, present at entry (the entry check uses `git diff --cached`, which omits those entries), could be removed if the commit then fails before it lands. → report only
- **impact-negligible** `CommitExactPaths` on an unborn branch stages the file and then fails at `rev-parse HEAD` with `rolled_back` while the file is still staged (finding F3 in `REQ-861-review-sol.md`). → report only
- **impact-negligible** `lessons-do-work-cli.md` and the core-cli requirements text may still describe the old "diff, then restore by pathspec" index step and message matching. I did not search or edit them (lessons are coordinator-owned). → report only
- **impact-user-visible** A second session's `git reset` (or any HEAD move) in the instant between the head read and the reflog read can still change which commit is HEAD afterwards. The result is then the existing "HEAD changed" risk or unknown id, never a wrong revert target, but a tagged entry cannot be told from a foreign move there. (Named report-only by the coordinator.) → report only
- **impact-negligible** A hook that expires reflog entries (`git reflog expire`) removes the evidence, so the helper reports the unknown-id outcome with no revert command. (Named report-only by the coordinator.) → report only
- **impact-negligible** A hook that swaps an empty owned file for an intent-to-add entry: the entry's mode and object equal the committed empty blob, so the compare treats it as in sync and leaves the intent-to-add flag. (Named report-only by the coordinator.) → report only
- **impact-negligible** The `git stash` formatter case needs `unset GIT_LITERAL_PATHSPECS` in the hook. `runGit` passes `--literal-pathspecs`, git exports that to hooks, and `git stash` then fails with `pathspec ':/' did not match`. Found while writing the Fix Round 1 test. A hook that stashes without the unset makes the commit fail (rolled back), as it did before this work. → report only

## Checks

1. Planned before coding: yes, in both rounds. Read the request and reports, checked each mechanism by hand, wrote each failing test, saw it fail, then wrote the fix.
2. Stayed inside the request's scope: yes. The only file outside `exact_commit.go` and its test is `git_transaction.go` (D-01). Nothing under `do-work/` in the worktree, no `CHANGELOG.md`, no `VERSION`, no lessons file was touched.
3. Ran `git diff --stat` and `git diff --numstat` for both rounds, re-read every changed file, ran `gofmt -l` (clean) and searched the diff for debug output and unfinished markers (none).

## Fix Round 1

Commit: `3fb3ab00e420d3c043931aea503597238c5bab74` — `[REQ-862] Fix round: own commit must be new since the recorded head; index step is one atomic update-index call`

### Files (this round)

- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified): +39 / -31. `ownCommitID` takes `headBefore` and skips a tagged entry that is `headBefore` or reachable from it. `syncOwnedIndexEntries` builds one `update-index` call.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` (modified): +134 / -42. Three new tests, the second-session test rebuilt, and a small `commitOwnedPaths` helper.

### Hand checks

C1 (Git 2.50.1, scratch repos, `GIT_REFLOG_ACTION=ACT` on the commit):
- A `pre-commit` hook that runs `git reset -q HEAD` and re-stages: the reflog gets `<parent> ACT: updating HEAD` BELOW the commit's own entry `<new> ACT: m`. The extra entry points at the parent (the commit that was HEAD before the call). Confirmed.
- A `pre-commit` hook running `git stash push -q --keep-index` and `git stash pop -q`: same result, the extra entry is `<parent> ACT: updating HEAD`. Confirmed. The stash commits live in `refs/stash`, not in the HEAD reflog.
- `reset` in `prepare-commit-msg` and in `commit-msg`: also `<parent> ACT: updating HEAD` entries (two of them, one per hook). Same rule rejects them.
- Unborn branch (root commit) with a `git reset -q` in `pre-commit`: git writes NO reflog entry for the reset on an unborn branch; only `<new> ACT: m` exists. With `headBefore` empty there is nothing to filter, and the root-commit test passes.
- A hook cannot create a commit before git makes the own commit in any ordinary way. A nested `git commit` in `pre-commit` makes its own commit and the outer `git commit` then exits 1 (`nothing to commit`). A nested commit in `commit-msg` makes the outer commit fail with `fatal: cannot lock ref 'HEAD': is at <nested> but expected <parent>`. In both cases HEAD moved and the outer call errored, which is the existing "commit failure after HEAD changed" path: unknown id, no revert command. The nested commit is never named.
- Rule chosen (as asked): an entry can be the own commit only when it is not `headBefore` and not reachable from it. The scan takes the oldest tagged entry that passes, then the existing "reachable from HEAD after the commit" check applies.

C2 (one `git update-index` invocation, scratch repo):
- `update-index --force-remove ./gone --add --cacheinfo 100644,<obj>,blk/child`, where `blk` is an existing file entry: exit 128 and the index is byte-identical, `gone` still there. One call is all-or-nothing, including the removal.
- Several removals and several additions, one addition refused (`blk/c`): exit 128, index byte-identical.
- Order matters: `--force-remove ./x --add --cacheinfo ...,x/y` works (exit 0, `x` gone, `x/y` added). `--add --cacheinfo ...,x/y --force-remove ./x` is refused (exit 128, index unchanged). So removals go first.
- `--force-remove` ends option parsing if it is followed by `--`, so the removals are given as `./path` (no `--`). A path starting with `-` and a path with a space and a non-ASCII letter both work this way.
- Success path: removals and additions both applied in one call, worktree untouched.

### Red and green (each through both public helpers; "red" = round 1 code, `c218798e`, with the new tests)

C1, `TestFormatterHookReflogEntryIsNotTheOwnCommit` (hooks: `reset`, `stash keep-index`, `reset twice`; modes `transaction` and `exact`, six subtests):
- RED: `exact_commit_test.go:476: own commit not named: result = {Outcome:committed_state_risk ...}, failure = &{Kind:committed_state_risk Reason:HEAD changed after the transaction committed Paths:[]}, head = <new>, parent = <parent>` — the result named the parent (and `git revert <parent>`) in all six.
- GREEN: `--- PASS: TestFormatterHookReflogEntryIsNotTheOwnCommit` with all six subtests passing; it asserts success, `CommitSHA == HEAD`, `CommitSHA != parent`, and `RevertArgv == git revert <HEAD>`.

C2, `TestRefusedIndexStepLeavesWholeIndexUntouched` (two owned paths: `gone.txt` deleted with a post-commit hook that stages a snapshot for it, and `reports/candidate` edited with a hook-staged `add -N` child below it; modes `transaction` and `exact`):
- RED: `exact_commit_test.go:507: git show :gone.txt: exit status 128` (the snapshot entry was removed before the refused addition), both modes.
- GREEN: `--- PASS: TestRefusedIndexStepLeavesWholeIndexUntouched`; asserts risk outcome, `:gone.txt` still `snapshot`, and the foreign child entry still staged.

Second-session test, `TestOwnCommitIdSurvivesSameMessageForeignCommit`: now runs through both public helpers, in two subtests each (`between the head read and the own commit`, `after the own commit`). For the "between" case a stand-in `git` on `PATH` lands a same-path, same-message commit with plumbing just before the helper's own `commit --only`; a sign-off hook makes the own message differ. Run against the pre-REQ code `a972afbe` with this test file: all four subtests FAIL (`own commit not named: result = {Outcome:committed_state_risk ... RevertArgv:[git revert <foreign>]}` for "between", `own commit not named after a later commit: result = {Outcome:success ...}` for "after"). On the fix: all four PASS.

### Test commands (Fix Round 1)

- `go build ./... && go vet ./internal/gittransaction/` : passed.
- `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/ -count=1` : passed (24.5 s, 38.4 s, 47.9 s).
- `go test -p 1 ./internal/finalization/ -count=1` : passed, 59 s.

Passed on first try: no, for the new tests. The first C1 test run used a stash hook that git itself broke (`GIT_LITERAL_PATHSPECS` reaches hooks, so `git stash` failed and no commit landed); I fixed the hook in the test (`unset GIT_LITERAL_PATHSPECS`). I also tried a test for "owned file replaced by a directory with an owned file below it"; neither public helper accepts that shape (the transaction refuses the target, `git commit --only` fails), so I removed it instead of keeping a test that cannot reach the code. The production code passed all focused tests once after each fix.

### Decisions (Fix Round 1)

D-06 DECIDE & STATE: the index step is one `update-index` invocation: `update-index --add [--force-remove ./path ...] --cacheinfo mode,object,path ...`. Git applies options in order and writes the index only when all of them applied, so a refusal changes nothing, and the error text says the index was left exactly as it was. Removals come first. Removal paths carry a `./` prefix (no `--`, so the later `--cacheinfo` options still parse). Replaces the two-call design in D-04.

D-07 DECIDE & STATE: for C1 the filter is the one the coordinator named (not `headBefore` and not reachable from it), applied inside the oldest-first scan, one `merge-base --is-ancestor` call per tagged entry. When `headBefore` is empty (unborn branch) no filter is applied; checked by hand that a reset on an unborn branch writes no entry. I did not add a second rule (for example "differs from the next older entry").

D-08 DECIDE & STATE: no test for removal-before-addition ordering. The shape that needs it cannot be built through either public helper (see above); the order is verified by hand only.

### Package test time

`go test -p 1 ./internal/gittransaction/ -count=1`: about 10 s before the REQ-862 work (`a972afbe`, measured twice: 10.2 s and 9.8 s), 24.5 s now on this machine. The rise comes from about 30 new subtests (many run both helpers), each a fresh repository with 5 to 10 git processes and a hook, at 0.3 to 0.7 s each. No test sleeps and no test makes more repositories than it needs. The slowest new tests: `TestFormatterHookReflogEntryIsNotTheOwnCommit` 2.0 s (6 subtests), `TestOwnCommitIdSurvivesSameMessageForeignCommit` 1.9 s (4), `TestCommitIdSurvivesMessageRewrites` 1.6 s (6), `TestFormatterHookKeepsCommittedModeInIndex` 1.4 s (4), `TestOwnedIndexKeepsForeignEntryBelowOwnedFile` 1.4 s (4). I did not trim any case.

### Checks (Fix Round 1)

1. Planned before coding: yes (hand checks first, then red tests, then the fix).
2. Stayed inside scope: yes. Only `exact_commit.go` and its test changed this round. The report-only items are listed under `## Discovered Tasks`, none fixed.
3. Ran `git diff --stat`, re-read both changed files, `gofmt -l` clean, no debug output or unfinished markers.
