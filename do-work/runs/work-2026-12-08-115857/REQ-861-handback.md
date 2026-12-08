# REQ-861 hand-back (round 1 + Fix Round 1)

Branch: `worktree-agent-REQ-861-owned-index-resync-keeps-foreign-staged-entries`
Tip commit: 4ce5ab4597eb15841784078024cb93756aab2033

## Files
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified) — round 1: commit id from git objects, conflict check before the index restore. Fix round: ownership from the allowlist, commit id proven by message and paths.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` (modified) — round 1: two tests. Fix round: four more tests.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified in round 1 only) — the coordinator moved that entry to the finalization commit. Not touched in the fix round.

`git_transaction.go` needed no edit: `ExecuteTransaction` and `CommitExactPaths` both call the shared `commitStagedPaths`.

## Tests
Round 1:
- `go build ./... && go vet ./internal/gittransaction/` — pass.
- `go test -p 1 ./internal/gittransaction/ -run 'OwnedIndexResync|UTF16'` — before the fix FAIL (4 subtests), after pass.
- `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/` and `go test -p 1 ./internal/finalization/ -run 'PrimaryCommit|ExactCommit|Review'` — all ok.
- Hand probes in scratch repos under `mktemp -d`: root commit, detached HEAD, printing hooks, owned deletion + rename, formatter hook with a deletion: all success with the correct id.
- Focused tests passed on first try (round 1): no. My two new tests failed first, as intended; then everything passed.
- Red-green evidence (round 1):
  - `TestOwnedIndexResyncKeepsForeignStagedAncestorFile`. Before: `conflicting staged ancestor must report committed risk: {Outcome:success ...`. After: pass.
  - `TestCommitIdSurvivesUTF16LogOutputEncoding`. Before: `outcome = committed_state_risk, commit = "" ... could not identify its commit.` After: pass.

## Decisions
Round 1:
- D-01 DECIDE & STATE: one change in `exact_commit.go` covers both helpers (shared `commitStagedPaths`).
- D-02 DECIDE & STATE: removed the `-c core.abbrev=no -c color.ui=never` flags from `git commit`; they existed only for the text parse.
- D-03 DECIDE & STATE: the conflict check only runs when the resync would restore something, so there is no whole-index check and ordinary staged files stay allowed.
- D-04 DECIDE & STATE: the lessons entry used the existing family `commit-preflight-before-side-effect` (since moved by the coordinator).
- (Round 1's rule "oldest commit after the recorded head with that head as parent" is replaced by D-F2 below.)

See also the decisions in Fix Round 1.

## Discovered Tasks
- **impact-negligible** A post-commit hook that resets and makes a replacement commit with the same message and the same paths cannot be told from the transaction's own commit by any rule that reads only the commit; only the reflog would show it. → report only
- **impact-negligible** A foreign entry staged in the instant between the conflict listing and the restore is a timing race and needs index locking (out of scope by the coordinator's instruction). → report only
- **impact-negligible** `CommitExactPaths` on an unborn branch reports a rollback at `rev-parse HEAD` (pre-existing). → report only
- **impact-negligible** The hook-visible `core.abbrev` and `color.ui` values are gone now (hooks see git's defaults). → report only

## Lessons read
- `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, and in `lessons-do-work-cli.md` the entries tagged `guard-on-one-entry-path`, `commit-preflight-before-side-effect`, `staged-addition-looks-deleted` (round 1). Nothing new read in the fix round.

## Checks
1. Planned before coding: yes, both rounds.
2. Stayed inside the request's scope: yes (one source file and its test file in the fix round; `lessons-do-work-cli.md` untouched).
3. Ran `git diff --stat main...HEAD` (2 files, 195 insertions, 21 deletions), re-read the changed source, no debug output or unfinished markers. `git status --short` is empty.

## Fix Round 1
Commit: `4ce5ab4597eb15841784078024cb93756aab2033` — `[REQ-861] Owned-index resync decides ownership from the allowlist; commit id proven by message and paths`

Files: `exact_commit.go` (modified), `exact_commit_test.go` (modified).

### C1 — ownership from the allowlist
- Fix: `reconcileCommittedIndex` now refuses any entry the diff returns that is not exactly one of the owned paths (error names that path, so the caller reports the existing committed-state risk with the commit id). The restore names only owned paths. The conflict listing (`requireNoForeignIndexEntries`) now checks only ancestor paths with exact equality; the "below an owned path" half was removed because the scoped diff already reports such entries and the new check refuses them (delete before add).
- Test: `TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath` (transaction and exact).
  - RED: `foreign staged child must report committed risk: {Outcome:success ...` (both subtests).
  - GREEN: pass; outcome `committed_state_risk`, reason names `reports/candidate/child`, `git show :reports/candidate/child` returns `child`.
- Test: `TestOwnedIndexResyncIgnoresSiblingPrefixAndUnrelatedStagedFiles` (a `reports/candidate2` file and `other.txt` staged beforehand, formatter hook repair runs): passed before and after (guards against over-blocking).

### C2 — commit id proven by the commit itself
- Fix: `ownCommitID(ctx, root, headBefore, message, paths)` lists `headBefore..HEAD` (whole history on an unborn branch), reads each commit with `cat-file commit` (immune to `i18n.logOutputEncoding`), keeps those whose message equals the transaction's message (trimmed) and whose changed paths contain every committed path. Exactly one is the own commit; none or several give the existing unknown-id outcome (no revert command).
- Test: `TestOwnCommitIdIsProvenByMessageAndPaths`, three reproduced cases:
  - foreign commit between the recorded head and the commit (calls `commitStagedPaths` directly with the stale head). RED: `own commit not named: err = <nil>, result = {Outcome:committed_state_risk ...` (round 1 code accepted nothing here). GREEN: pass, `CommitSHA` equals HEAD (the own commit, not the foreign one).
  - hook amends the message. RED: `rewritten commit must give the unknown-id outcome: {Outcome:success ...`. GREEN: pass, unknown-id outcome, no revert command.
  - hook resets and makes a replacement commit with another message. RED: `... {Outcome:success ...`. GREEN: pass, unknown-id outcome, no revert command.
- Test: `TestOwnCommitStaysIdentifiedWhenHookAddsAPath` (a pre-commit hook adds a path to the own commit): green before and after; pins the decision below.

### Test commands, first try
- `go build ./... && go vet ./internal/gittransaction/` — passed.
- `go test -p 1 ./internal/gittransaction/` — passed on first try after the first implementation.
- `go test -p 1 ./internal/cleanup/ ./internal/toolboxcommands/` — NOT first try: `TestRetireReportsRevertWhenCommitVerificationFails` failed (cleanup) with `retire could not identify its commit`. Cause: my first C2 rule demanded the commit's paths equal the owned paths exactly. Fixed by D-F2.
- `go test -p 1 ./internal/finalization/ -run 'PrimaryCommit|ExactCommit|Review'` — NOT first try: `TestReviewPrimaryCommitFailurePreservesCommittedRisk` failed for the same reason. Fixed by D-F2.
- After the fix all four commands pass: gittransaction ok (13.5s), cleanup ok (39.6s), toolboxcommands ok (42.8s), finalization ok (3.8s). `TestRetireRevertAfterForeignCommit`, `TestRetireOmitsRevertForUnknownCommit` and the UTF-16 test are green.

### Decisions (Fix Round 1)
- D-F1 DECIDE & STATE: ownership is the allowlist passed to the commit (`paths`) in a set lookup; the diff output is only a list of candidates. Simplest rule that closes C1.
- D-F2 DECIDE & STATE (departs from the brief's wording): the paths proof is "the commit changes every committed path" instead of "equals the committed paths". Why: existing tests (`TestRetireReportsRevertWhenCommitVerificationFails`, `TestReviewPrimaryCommitFailurePreservesCommittedRisk`) pin that a pre-commit hook adding a path still gives a risk result that names the commit and its revert command. An exact-equality proof turned those into "unknown id". The old exact check stays right after the id is found, so such a commit still reports `committed paths ... do not match` as a risk with its id. All three reproduced C2 cases still end in the unknown-id outcome, except as listed in Discovered Tasks.
- D-F3 DECIDE & STATE: the message comparison trims whitespace on both sides, because `git commit -m` normalizes trailing whitespace. `cat-file commit` is used so the stored message is read byte-wise, not through the log output encoding.
- D-F4 DECIDE & STATE: `git rev-list` without `--first-parent` and without a parent condition; a foreign commit before the own one is filtered by message and paths instead.
