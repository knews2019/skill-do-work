VERDICT: REQUEST-CHANGES

Both captured staging cases pass, but the change can leave its own rollback staged, report a rollback that left directories behind, and tell the user to revert another session’s commit.

### Findings

**MUST-FIX**

1. **F1 · `impact-critical` · A successful commit can leave a reverse change staged.** A pre-commit formatter that edits and stages an owned file writes to Git’s temporary commit index. The real index retains the pre-hook bytes. In the exported CLI, `do-work-note --commit review-note` returned `success` with `MM do-work/notes.md`. The cached diff removed the hook’s formatting, while the unrelated entry stayed staged. The path equality check passes because the hook changed bytes on an allowed path. Keep the whole-index check removed and verify the **owned** index entries against the commit before returning success. Add a formatter-hook regression for both helpers. [git_transaction.go:712](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go:712), [exact_commit.go:85](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:85)
2. **F2 · `impact-user-visible` · Architecture leaves directories after reporting rollback.** With an unrelated merge conflict, `architecture-report-preflight --commit --publish draft.html reports/candidate` returned `rolled_back` with `GIT-COMMIT-FAILED`, leaving both `reports/` and `reports/candidate/`. The removed preflight refused that state before creating either directory. Keep ordinary staged changes allowed and put owned directory creation inside rollback or refuse the incompatible Git state before claiming directories. → report only [architecture.go:184](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/toolboxcommands/architecture.go:184)
3. **F3 · `impact-critical` · The new retire message can direct users to revert someone else’s work.** A post-commit hook ran an ordinary commit of `foreign` after retire’s commit. The resulting stop reason named `git revert 58bcf4a…` for `another session`. The retirement was its parent, `4e11850…`. The new message turns a pre-existing HEAD attribution ambiguity into an explicit undo instruction. Bind the revert target to the transaction’s commit. When attribution is uncertain, report the uncertainty and omit the revert command. [git_transaction.go:688](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go:688), [retire_apply.go:109](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go:109)
4. **F4 · `impact-rule-change` · Current instructions still require the old whole-index rule.** Update the canonical rules and proof names at `core-cli.md:461,463,481,483,511,806,808`, point the cleanup action at the current rule, and update the prime’s preflight guidance. Annotate the historical architecture lesson at line 99 to mark the superseded guard and test. → report only [core-cli.md:461](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/docs/product-requirements/core-cli.md:461), [cleanup.md:251](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/actions/cleanup.md:251), [prime-do-work-cli.md:45](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/prime-do-work-cli.md:45), [lessons-do-work-cli.md:99](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:99)

**Minor**

5. **F5 · `impact-user-visible` · Pre-existing BKB staging race.** In-repository `bkb init --commit` still makes a bare commit after preflight and scaffold writes, so a concurrent stage can ride along before verification detects it. It is a separate writer outside the two helpers named by REQ-852. Keep its whole-index guard for the current bare commit. The other BKB bare commit initializes a fresh repository. → report only [bkb_init.go:631](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_init.go:631)
6. **F6 · `impact-user-visible` · Pre-existing exact-commit rollback reporting gap.** `unstageExactPaths` ignores restore errors and uses the caller’s context. Cancellation can leave its own entries staged while the result says rollback succeeded. → report only [exact_commit.go:101](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:101)
7. **F7 · `impact-negligible` · Review record.** The pinned REQ capture has all three P-A-U boxes unchecked. The blind-review boundary leaves later execution records unassessed. → report only

**Nit:** None.

### Requirements checklist

- **Delivered** — Both helpers run `git commit --only -m … -- <paths>` with literal pathspecs after targeted staging (`git_transaction.go:683–689,1456–1458`, `exact_commit.go:58–68`).
- **Partly delivered** — Both whole-index postchecks are gone and path equality remains. F1 shows that path equality leaves an own-index regression undetected.
- **Partly delivered** — Both entry checks are path-scoped. Cleanup and timestamp repair correctly dropped their redundant whole-index preflights. Architecture’s replacement misses F2.
- **Partly delivered** — A landed commit gets revert guidance and a refused commit keeps the old stop reason (`retire_apply.go:91–111`). F3 reproduces guidance naming the wrong commit.
- **Delivered** — The callback-staged and pre-staged `other.txt` cases both succeed, land only the owned path, and leave `other.txt` staged.
- **Delivered** — Eligibility, lookup lines, `show`, approval flow, link rewriting, and dirty-document refusal retain their existing paths. The retire integration tests cover the exact lookup and rewritten-link output and staged/unstaged document refusal (`retire_test.go:289–333`, `retire_standalone_test.go:238`).
- **Partly delivered** — On a normal hook refusal, retire restored its files and preserved the foreign staged blob and later worktree edit. Architecture regressed as in F2. F6 predates the change.
- **Delivered** — The full plan rebuild and moved-HEAD refusal remain (`retire_apply.go:56,137–147`). The bare merge commit remains at `worktree_lifecycle.go:351`.

### Checks I ran

In a private `git archive 947af706` export, from the CLI module, with Go 1.27.4 and Git 2.50.1:

```sh
go build -p 1 ./...
go vet -p 1 ./internal/gittransaction/ ./internal/cleanup/
go test -p 1 -count=1 ./internal/gittransaction/
go test -p 1 -count=1 ./internal/cleanup/ -run '^(TestCleanupPreflightRemediationMatchesEveryReachableFailureKind|TestConsumedUntrackedRunCommitRefusesScratchOnlyAndMixedDeletion|TestRetireStandaloneTransactionGuards|TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks|TestRetireReportsRevertWhenCommitVerificationFails)$'
go test -p 1 -count=1 ./internal/doctor/ -run '^(TestRepairTimestampsRefusesDirtyTarget|TestRepairTimestampsDryRunAndCommitTouchOnlyTheExactTarget)$'
go test -p 1 -count=1 ./internal/publication/ -run '^TestRemediationF9CommitGuardsAndPostCommitRiskExposeExactRevert$'
go test -p 1 -count=1 ./internal/toolboxcommands/ -run '^TestArchitecturePublishCommitCommitsPublishedBundle$'
```

All passed. `git diff --check b6190773..947af706` passed. For RED, I overlaid only the non-test `internal/gittransaction` sources from `git archive b6190773` onto the export, then ran:

```sh
go test -p 1 -count=1 ./internal/gittransaction/ -run '^(TestTransactionLeavesFileStagedDuringMutation|TestCommitExactPathsLeavesUnrelatedWorktreeChangesUntouched)$'
```

Both failed as captured. The old transaction committed `other.txt` and `target.txt` and reported `committed_state_risk`. The old exact commit refused with `dirty_index`.

- **Git probes.** `git commit --only -m untracked -- new` exited 1 until `git add new`. After `git rm gone`, `git commit --only -m adds-deletes -- gone new` committed `D gone` and `A new` and kept `A other` staged. Committing a partially staged path took the later worktree bytes and put those bytes in the index. The exact helper refuses that input. `git mv source destination` followed by a commit naming both paths produced `A destination` and `D source` in the verifier’s diff, and `R100` with `-M`.
- **Rollback probes.** A rejecting hook followed by path-scoped `git restore` cleared own staging and preserved `git ls-files --stage -- other` byte-for-byte. Exported `retire --commit` with that hook returned `rolled_back`, kept the old stop reason, preserved HEAD and the foreign staged blob, and restored the archive. `CommitExactPaths` likewise scopes its restore to own paths on ordinary failure. F6 covers restore errors.
- **Entry paths.** `git grep` of both helpers, `PreflightTargets`, `FailureDirtyIndex`, `--commit`, stop strings and commit argv traced retire, cleanup, timestamp repair, capture-files, answer, release, defer-gate, lifecycle apply and provenance, advance checkpoint, interview export/ingest/reset, memory remember/forget/bootstrap, note, architecture, portfolio, and both report-image routes. The two exact-helper callers are finalization’s primary and metadata commits. The only other bare Go commits are BKB’s two paths and the excluded merge.
- **Remaining guards.** `indexIsEmpty` is called by `PreflightTargets` for its whole-index branch, the dirty opt-in check (`:532`), the transaction target guard (`:617`), rollback verification (`:1054`), and the exact helper’s allowlist guard (`exact_commit.go:37`). Keep the four scoped checks for rollback and staged-target safety. `PreflightTargets` callers are cleanup apply and stale-run cleanup (`false`), doctor (`false`), and in-repo BKB (`options.commit`). Keep BKB’s branch for its later bare commit. Architecture’s removed `true` check also protected its pre-claim boundary. Keep finalization’s separate prepare, auto-manifest and commit-safety guards (`finalization_prepare.go:134`, `finalization_auto_manifest.go:138`, `finalization_apply.go:485`) for journal admission and shared-state recovery.
- **Scope.** Beyond the four declared files, `cleanup_apply.go` and `doctor_repair.go` needed preflight changes. `transaction_findings.go` aligns diagnostics with scoped failures. `architecture.go` needed an aligned guard, but removed too much. The seven extra test files cover their corresponding behavior: `cleanup_apply_test.go`, `retire_standalone_test.go`, `retire_test.go`, `doctor_repair_test.go`, `exact_commit_test.go`, `publication_commands_test.go`, and `architecture_test.go`. No unrelated feature changes found.
- **Suggested testing.** Add a hook that restages an owned file, an architecture refusal that checks directory absence, and a retire case where another commit advances HEAD. Live consumer acceptance was unassessed. The private export was deleted.

## Review

**Overall: 50%** | <timestamp>

| Dimension | Score |
|-----------|-------|
| Requirements | 75% |
| Code Quality | 60% |
| Test Adequacy | 80% |
| Scope | 95% |
| Risk | Critical |
| Acceptance | Fail |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**

- F1. A successful commit can leave a reverse change staged on an owned path — impact-critical
- F2. Architecture leaves report directories after reporting rollback — impact-user-visible → report only
- F3. Retire can direct users to revert another session’s commit — impact-critical
- F4. Current instructions and proof references still describe the old whole-index rule — impact-rule-change → report only

**Minor findings:** F5 pre-existing BKB stage race, impact-user-visible → report only. F6 pre-existing exact rollback reporting gap, impact-user-visible → report only. F7 pinned checklist incomplete, impact-negligible → report only.  
**Acceptance:** Fail — Local implementation and integration passed the captured RED/GREEN but reproduced F1–F3 through CLI entry points.  
**Restatement sweep:** redefined staged-index preconditions, post-commit guarantees, dirty-index diagnostics, and retire revert guidance. Stale current references are listed in F4.  
**Suggested testing:** 3 items  
**Follow-ups created:** None (caller-owned evidence-only review)

*Reviewed by review-work action*
