# REQ-861 hand-back

Branch: `worktree-agent-REQ-861-owned-index-resync-keeps-foreign-staged-entries`
Tip commit: fca977b76730c0ce7c74721bb6cea6e9ba7c8ada

## Files
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified) — the commit id now comes from `git rev-list`; a new check stops the index resync when an index entry conflicts with an owned path. The regexp and its two `-c` flags are gone.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` (modified) — two new tests, each run for both helpers.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified) — one new lessons entry, family `commit-preflight-before-side-effect`.

`git_transaction.go` needed no edit: `ExecuteTransaction` and `CommitExactPaths` both call the one shared `commitStagedPaths`, so both helpers get the same behaviour from `exact_commit.go`.

## Tests
- `go build ./... && go vet ./internal/gittransaction/` — pass.
- `go test -p 1 ./internal/gittransaction/ -run 'OwnedIndexResync|UTF16'` — before the fix: FAIL (4 subtests). After the fix: pass.
- `go test -p 1 ./internal/gittransaction/` — ok (13.9s, includes `TestFormatterHookKeepsOwnedIndexInSync` and the cancellation tests).
- `go test -p 1 ./internal/cleanup/ ./internal/toolboxcommands/` — ok (cleanup 55.6s, toolboxcommands 90.9s; the whole package, includes `TestRetireRevertAfterForeignCommit` and `TestRetireOmitsRevertForUnknownCommit`).
- `go test -p 1 ./internal/finalization/ -run 'PrimaryCommit|ExactCommit|Review'` — ok (8.8s).
- Hand probes in scratch repos under a private `mktemp -d` (throwaway test file, deleted, not committed):
  - root commit (unborn branch, transaction creates a file): success, own commit id returned.
  - detached HEAD (exact commit): success, commit id equals HEAD.
  - hooks pre-commit, post-commit and commit-msg that print a fake `[main <40 hex>] ...` line: success, correct commit id (the fake line is ignored).
  - owned deletion + rename (`gone.txt`, `old.txt` to `new.txt`): success, clean status.
  - formatter hook with an owned deletion in the same commit: success, clean status.
  - `CommitExactPaths` on an unborn branch was not probed; it already fails earlier at `rev-parse HEAD`, unchanged by this fix.
- Focused tests passed on first try: no. The first run of my two new tests failed, as intended (red). After the fix, every focused test passed on the first run. One probe of mine was wrong (it used `RecordTouched` for a new file) and I fixed the probe, not the code.
- Red-green evidence:
  - `TestOwnedIndexResyncKeepsForeignStagedAncestorFile` (transaction and exact). Before: `conflicting staged ancestor must report committed risk: {Outcome:success ...`. After: pass (outcome `committed_state_risk`, reason names `reports/candidate`, `git show :reports/candidate` still returns the staged bytes).
  - `TestCommitIdSurvivesUTF16LogOutputEncoding` (transaction and exact). Before: `outcome = committed_state_risk, commit = "" ... Reason:Git committed the changes but the transaction could not identify its commit.` After: pass (success, commit id equals HEAD).

## Decisions
- D-01 DECIDE & STATE: One change in `exact_commit.go` covers both helpers, because both call `commitStagedPaths`. I did not touch `git_transaction.go`.
- D-02 DECIDE & STATE: The own commit is the oldest commit in `<head before>..HEAD` (`rev-list --parents --reverse --first-parent`; the whole history when the branch was unborn). I accept it only when its parent is exactly the head recorded before the commit. Otherwise the id is "unknown": same text as today and no revert command. `git commit` creates its commit before any post-commit hook, so the oldest one is ours, and `TestRetireRevertAfterForeignCommit` stays green.
- D-03 DECIDE & STATE: The conflict check lists index entries at the paths the resync would restore plus their ancestor paths, using `git ls-files -z` with literal pathspecs. A conflict is an entry that is an ancestor of a restore path or lies below it. It runs only when the resync would restore something, so no new whole-index check, and ordinary staged files elsewhere stay allowed. On conflict it returns an error naming both paths; the caller already turns that into `committed_state_risk` with the commit id and revert command.
- D-04 DECIDE & STATE: I removed the `-c core.abbrev=no -c color.ui=never` flags from `git commit` because they existed only for the text parse.
- D-05 DECIDE & STATE: The lessons entry uses the existing family `commit-preflight-before-side-effect` and the version word `unreleased`; the coordinator should put the real version in at release. I did not edit `do-work/lessons-index.md` (forbidden path). No new family and no index token change are needed: the satellite's token cell is the rough `10,000` and the family is already listed.

## Discovered Tasks
None.

## Lessons read
- `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` (opened first, per the task).
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` entries tagged `guard-on-one-entry-path`, `commit-preflight-before-side-effect`, `staged-addition-looks-deleted`.
- Crew-member rules and the archived REQ-852 sections named in the task.

## Checks
1. Planned before coding: yes (read the code and the reviewer's repro, wrote the two failing tests, then the fix).
2. Stayed inside the request's scope: yes (one source file, its test file, one lessons entry).
3. Ran `git diff --stat main...HEAD` (3 files, 130 insertions, 10 deletions), re-read every changed file in the diff, and left no debug output or unfinished markers. The throwaway probe file was deleted. `git status --short` in the worktree is empty.
