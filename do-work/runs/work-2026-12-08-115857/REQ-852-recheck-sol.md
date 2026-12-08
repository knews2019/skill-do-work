VERDICT: NEW-MUST-FIX

The new reconciliation can discard an unrelated staged snapshot and report success, and the commit parser can report failure after a valid commit lands.

### C1

The original formatter case is fixed. `TestFormatterHookKeepsOwnedIndexInSync` failed on `36ffc0c0` with `MM owned.txt` in both helpers and passed on `5cb4de27`, preserving the staged and unstaged bytes of `other.txt`. Scratch Git checks covered deletion, rename, and an unstaged edit left after formatting. Reconciliation is skipped when `git commit` returns an error.

C1 still fails its unrelated-staging requirement when a staged file occupies an ancestor of an owned path. See the first must-fix below.

### C2

Fixed for both wrong-revert cases. `TestRetireRevertAfterForeignCommit` and `TestRetireOmitsRevertForUnknownCommit` failed on the parent and passed on the fix. The parent named the foreign commit in both cases. The fix names the retire commit when known and offers `git reflog` when it cannot identify the commit. `TestUnidentifiedPrimaryCommitHoldsJournalWithoutRevert` also failed on the parent and passed on the fix, including recovery.

Scratch checks passed for root commits, detached HEAD, SHA-256, and hooks that print text. Hook output went to stderr. Explicit `-q` suppressed the summary, and neither helper passes it. Apple Git still emitted English under `fr_FR.UTF-8`, so translated summaries remain unverified.

### C3

Fixed for the reported merge states. `TestArchitectureMergeLeavesNoReportDirectories` failed on the parent and passed on the fix. Direct `architecture-report-preflight --commit --publish` runs confirmed that both unresolved and resolved merges changed from `rolled_back` with `reports/` left behind to `refused` with no `reports/`. A resolved cherry-pick was also refused. Publication succeeded with unrelated staged and dirty files and preserved their bytes.

### T1-T3

The revised rule text describes the ordinary exact-path behavior, and both cited doctor tests passed. The guarantee that unrelated staging survives is too broad until the ancestor collision is fixed. [Core CLI requirements](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/docs/product-requirements/core-cli.md:481)

The search found no live prose repeating the former empty-index rule for the shared helpers. The remaining live empty-index requirements apply to worktree merge and finalization. The architecture lesson explicitly marks its old guard as superseded. [Worktree merge](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/actions/worktree-isolation-reference.md:83), [finalization](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:491), [architecture lesson](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:99)

### New findings

**MUST-FIX**

- **`impact-critical`** Git can evict an unrelated index entry while restoring an owned path. A scratch post-commit hook staged `reports/candidate` as a file, then changed its working bytes. The parent preserved both snapshots. The fix restored the committed `reports/candidate/index.html` entry, silently evicted the staged ancestor, and returned success. `git show :reports/candidate` failed afterward while the newer working bytes remained. The owned-path recheck misses the evicted ancestor. [exact_commit.go:127](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:127)
- **`impact-user-visible`** `git config i18n.logOutputEncoding UTF-16` changes the SHA bytes in Git’s commit summary. With that setting, the same architecture command committed successfully on both revisions. The parent returned exit 0. The fix returned exit 4 with `committed_state_risk` and `git reflog` because the ASCII regex could not read the SHA. [exact_commit.go:82](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:82)

**Minor**

- **`impact-user-visible`** Cleanup labels an unidentified landed commit `rollback incomplete` because it uses the presence of a SHA to identify committed risk. Its suggested action is another cleanup dry run. [cleanup_apply.go:179](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go:179)
- **`impact-negligible`** The finalization assertions now establish cleanliness only for effective commit paths. They can miss changes elsewhere after failure or recovery. The cancellation test still verifies risk and preserves committed bytes, but now allows an empty SHA and no revert after HEAD advances. [review_regressions_test.go:122](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go:122), [git_transaction_cancellation_test.go:181](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_cancellation_test.go:181)

### Checks I ran

- `go build ./...` and `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/` passed.
- `go test -p 1 ./internal/finalization/ -run '^(TestReviewPrimaryCommitFailurePreservesCommittedRisk|TestUnidentifiedPrimaryCommitHoldsJournalWithoutRevert|TestReviewPrimaryCommitRejectsHookContentChanges)$' -count=1 -v` passed.
- `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/ ./internal/finalization/ -run '^(TestFormatterHookKeepsOwnedIndexInSync|TestRetireRevertAfterForeignCommit|TestRetireOmitsRevertForUnknownCommit|TestArchitectureMergeLeavesNoReportDirectories|TestUnidentifiedPrimaryCommitHoldsJournalWithoutRevert)$' -count=1 -v` failed all five new tests as expected with the fix’s test files overlaid on the parent. All five passed on the fix.
- `git diff --check 36ffc0c0 5cb4de27` passed. I deleted the private exports and fixtures. One broad `git grep` surfaced matches from excluded directories. I discarded those matches and repeated the audit within `skills/`, `docs/`, and `_dev/`.
