VERDICT: REQUEST-CHANGES

The patch fixes both reported reproductions, but the resync can still silently unstage foreign work, and the new commit lookup can recommend reverting another session’s commit.

### Findings

1. **F1 · MUST-FIX · impact-critical. The resync can still remove foreign index entries.** When the transaction deletes `reports/candidate` and a post-commit hook stages `reports/candidate/child`, the scoped diff reports only the child. The guard treats that diff result as the ownership list, accepts the child as an exact match, and restores it away. Both helpers returned `success`, and `git show :reports/candidate/child` found no entry. I also staged a foreign ancestor after `ls-files` returned and before `restore` ran. That entry was evicted and the helper again returned `success`. Check conflicts against the original allowlist and hold the Git index lock across validation and an update limited to exact owned entries. [exact_commit.go:140](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:140)
2. **F2 · MUST-FIX · impact-critical. The oldest descendant can belong to another session.** I advanced `HEAD` after the helper read it and before Git started the owned commit. The baseline returned success with the owned SHA. The patch returned `committed_state_risk` with `git revert` targeting the foreign commit at `HEAD^`. A post-commit amend and a reset followed by a replacement commit also produced false success with the replacement SHA. Bind the SHA to the ref update made by the commit invocation, and use the existing unknown-ID outcome without a revert command when the update cannot be attributed. Retire displays the returned SHA directly in its recovery instructions. [exact_commit.go:83](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:83), [retire_apply.go:109](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go:109)
3. **F3 · Minor · impact-user-visible. Exact-path commits on unborn branches have a pre-existing rollback issue.** Both revisions stage the file, fail `rev-parse HEAD`, and report `rolled_back` even though `git ls-files --stage` still lists the file. The transaction helper successfully made a root commit when the mutation recorded the new file as created. [exact_commit.go:58](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:58)
4. **F4 · Nit · impact-negligible. Removing the two flags also changes configuration inherited by hooks.** With repository values `core.abbrev=5` and `color.ui=always`, a scratch post-commit hook observed `no` and `never` on the baseline invocation, then `5` and `always` on the new invocation. `rev-list` still returned a full SHA. [exact_commit.go:102](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:102)

### Requirements checklist

- **Partly · Preserve every foreign index entry.** Both static conflict probes preserved the entire index byte for byte. The deleted-path and concurrent-index probes lost staged entries. `exact_commit.go:140–155`
- **Partly · Detect ancestor files and staged descendants before restore.** Both directions were detected with the owned file present in the commit. The descendant escaped detection when the commit deleted the owned file. `exact_commit.go:149–154,170–185`
- **Partly · Leave the index alone, report committed-state risk, and name the conflicting path.** Both detected cases met all three conditions. The missed cases returned success. `exact_commit.go:125–126,181–185`
- **Delivered · Use Git plumbing for IDs despite output encoding or locale.** `rev-list --parents` emits object IDs without reading the commit summary. Both UTF-16 regressions passed. `exact_commit.go:83–96`
- **Partly · Identify the transaction’s own commit after a hook adds a commit.** One and two appended commits preserved attribution. An amend or reset-and-replace could substitute a different commit. `exact_commit.go:88–117`
- **Partly · Report unknown IDs without a revert command.** The unknown-ID retire test passed, and a reset back to the original `HEAD` produced risk with an empty revert command. F2 shows cases where the lookup guesses a SHA. `exact_commit.go:111–116`, `git_transaction.go:1409–1414`
- **Delivered · Share the behavior across both helpers.** Both commit paths call `commitStagedPaths`. `exact_commit.go:67`, `git_transaction.go:689`
- **Partly · Keep the fix narrow.** The diff is limited to the shared helper, regression tests, and the coordinator-requested lesson. Hook configuration inheritance also changed. `exact_commit.go:102`, `lessons-do-work-cli.md:5`
- **Delivered · Keep ordinary foreign staging allowed without a whole-index check.** The lookup is path-scoped. The formatter test and scratch probes preserved unrelated staging and `reports/candidate2/child`, including an owned filename with pathspec characters, a space, and non-ASCII text. `exact_commit.go:170–185`, `exact_commit_test.go:61–95`
- **Delivered · Prove the two captured regressions red and green.** Both tests failed on the baseline and passed on the merge in both helper modes. [exact_commit_test.go:103](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go:103)

### Checks I ran

- `git diff --stat a1ff5bcf..c0d3cc02`, `git diff a1ff5bcf..c0d3cc02`, and `git diff --check a1ff5bcf..c0d3cc02`. Reviewed all three changed files. The whitespace check passed.
- `git show cfbc5852:do-work/working/REQ-861-owned-index-resync-keeps-foreign-staged-entries.md` and `git grep -n -E 'reconcileCommittedIndex\(|ownCommitID\(|commitStagedPaths\(|requireNoForeignIndexEntries\(|CommitExactPaths\(|ExecuteTransaction\(' c0d3cc02 -- skills/do-work/tools/do-work-cli`. Traced both finalization commits and the transaction callers in cleanup, retire, doctor, interview, memory, publication, request state, and toolbox. Checkpoint and the private memory log use the non-commit path.
- After `pgrep -f maintainer-verify.sh` cleared, exported both revisions using `git archive` and ran these commands in the private exports. `go build ./...` passed. `go test -p 1 ./internal/gittransaction/` passed. `go test -p 1 ./internal/cleanup/ -run 'TestRetireRevertAfterForeignCommit|TestRetireOmitsRevertForUnknownCommit'` passed. `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/ ./internal/finalization/` passed.
- `go test -p 1 -overlay "$base/REG-review-overlay.json" ./internal/gittransaction/ -run '^TestReview' -count=1 -v`, with `REG` set to `before` and `after`. Compared the recorded outcomes, staged bytes, worktree bytes, and commit IDs. These probes reproduced F1 and F2 and confirmed that the original ancestor entry survived on the merge in both modes.
- `go test -p 1 -overlay "$base/root-merge.json" ./internal/gittransaction/ -run '^TestReviewRootAndDetachedMerge$' -count=1 -v`. The correctly recorded root transaction and the detached exact-path commit with a merge parent both passed.
- `go test -p 1 -overlay "$base/regression-overlay.json" ./internal/gittransaction/ -run 'TestOwnedIndexResyncKeepsForeignStagedAncestorFile|TestCommitIdSurvivesUTF16LogOutputEncoding' -count=1 -v`. The baseline returned exit 1 with all four expected failures. I reran it after correcting the scratch wrapper’s exit-status capture. The temporary exports were removed.

## Review

**Overall: 72%** | <timestamp>  
Requirements 65%  
Code Quality 70%  
Test Adequacy 80%  
Scope 95%  
Risk High  
Acceptance Fail

- F1 · impact-critical
- F2 · impact-critical
- F3 · impact-user-visible → report only
- F4 · impact-negligible → report only

**Acceptance:** Fail. Foreign staged entries and commit attribution still fail under the conditions shown above.  
**Suggested testing:** Add regressions for a staged child after an owned deletion, staging between validation and repair, a concurrent commit before the owned commit, and post-commit amend and reset-and-replace.  
**Follow-ups created:** None (caller-owned evidence-only review)
