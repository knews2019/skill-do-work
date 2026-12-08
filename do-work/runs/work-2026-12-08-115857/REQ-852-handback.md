Branch: worktree-agent-REQ-852-retire-commits-only-own-files
Tip commit: 36ffc0c098cc729db3d6b7caa9c14b0284a16c95

## Files

- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified) Allow unrelated staging during cleanup group preflight.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modified) Cover tracked cleanup and untracked scratch together with unrelated staging.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modified) Name the landed commit’s revert command in the stop reason.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` (modified) Check that retire preserves a staged edit to a document it would rewrite.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified) Test staged work during retire and the recovery message after a hook changes the commit.
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_repair.go` (modified) Limit timestamp repair preflight to the repair targets.
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_repair_test.go` (modified) Check that a repair commits only its request and preserves unrelated staging.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` (modified) Commit only the changed allowlisted paths and protect their staged preimages.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit_test.go` (modified) Cover unrelated staging and a partially staged target.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modified) Commit the planned literal paths and allow unrelated staging before and after the commit.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go` (modified) Reproduce staging inside the mutation and cover staged deletion at an untracked opt-in.
- `skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings.go` (modified) Scope dirty-index diagnostics to the paths that must be clear.
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go` (modified) Expect a successful capture with unrelated staging intact.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/architecture.go` (modified) Remove the redundant whole-index preflight before claiming report directories.
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/architecture_test.go` (modified) Verify the report commits by itself while another file stays staged.

## Tests

All commands ran from `skills/do-work/tools/do-work-cli` in the assigned worktree.

- `go test -v ./internal/gittransaction/ ./internal/cleanup/ -run '^(TestTransactionLeavesFileStagedDuringMutation|TestCommitExactPathsLeavesUnrelatedWorktreeChangesUntouched|TestRetireReportsRevertWhenCommitVerificationFails)$'` failed on all three cases before the implementation and passed afterward.
- `go test ./internal/cleanup/ ./internal/doctor/ ./internal/publication/ ./internal/toolboxcommands/ -run '^(TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks|TestConsumedUntrackedRunCommitRefusesScratchOnlyAndMixedDeletion|TestRepairTimestampsDryRunAndCommitTouchOnlyTheExactTarget|TestRemediationF9CommitGuardsAndPostCommitRiskExposeExactRevert|TestArchitecturePublishCommitCommitsPublishedBundle)$'` failed in all four packages before the implementation and passed afterward.
- `go test ./internal/gittransaction/ ./internal/cleanup/ ./internal/doctor/` first failed on the old standalone-retire refusal. It passed after updating that case.
- `go test -json -p 1 ./internal/publication/ ./internal/toolboxcommands/ ./internal/gittransaction/ ./internal/cleanup/ ./internal/doctor/` passed all five packages. The slowest changed test file took 10.67 seconds. Two untouched files exceeded 30 seconds in this run.
- `go build ./...` passed.
- `go vet ./internal/gittransaction/ ./internal/cleanup/` passed.

The isolated budget checks used the installed Apple Git 2.50.1 binary and the gate’s Git configuration. The 25 defer-gate tests took 10.80 seconds, down from 34.41. The 31 second-opinion tests took 16.59 seconds, down from 30.79. Both passed.

```sh
TMPDIR=/var/folders/2w/kw8sv6rd1z15yjykl787ryph0000gn/T/tmp.kQEydLs6IR
export TMPDIR
for test_file in internal/publication/defer_gate_test.go internal/toolboxcommands/report_second_opinion_test.go; do
  test_names=$(sed -nE 's/^func (Test[[:alnum:]_]+)\(.*/\1/p' "$test_file" | paste -sd '|' -)
  PATH="/Library/Developer/CommandLineTools/usr/bin:$PATH" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null ../../../../_dev/tests/run-go-tests-with-budget.sh . "./$(dirname "$test_file")/" -run "^($test_names)$" || exit $?
done
```

Focused tests passed on first try: no. The first package run found that `TestRetireStandaloneTransactionGuards/staged_unrelated` still expected refusal. I retargeted that row to a staged linking document. The successful retire test checks that unrelated staging survives.

Red-green evidence:

- `TestTransactionLeavesFileStagedDuringMutation` failed with `outcome = committed_state_risk, failure = &{Kind:committed_state_risk Reason:committed paths ["other.txt" "target.txt"] do not match exact committable paths ["target.txt"] Paths:[]}`. Afterward: `--- PASS: TestTransactionLeavesFileStagedDuringMutation (0.33s)`.
- `TestCommitExactPathsLeavesUnrelatedWorktreeChangesUntouched` failed with `outcome = refused, failure = &{Kind:dirty_index Reason:an exact-path commit requires an empty existing index Paths:[]}`. Afterward: `--- PASS: TestCommitExactPathsLeavesUnrelatedWorktreeChangesUntouched (0.25s)`.
- `TestRetireReportsRevertWhenCommitVerificationFails` failed with `stop reason = "retire changed nothing it could not roll back; read the reason, fix it, and plan again"`. Afterward: `--- PASS: TestRetireReportsRevertWhenCommitVerificationFails (1.23s)`.

## Decisions

D-01 DECIDE & STATE. The helper called ExecuteExactCommit in the request is named CommitExactPaths in this checkout. I changed its existing implementation and extended its own test file.

D-02 DECIDE & STATE. Both commit helpers now check only their declared paths for existing staged changes. CommitExactPaths unstages those paths on failure. ExecuteTransaction accepts opted-in untracked files, which can still have a deletion staged against HEAD. The tests cover both preimages. The global post-commit checks are gone. Both helpers still compare the committed paths with their plan.

D-03 DECIDE & STATE. I kept the path-specific check for ExistingDirtyTargetPaths and the path-specific verification after rollback. They protect the preimage used by the mutation and verify that rollback cleared only its staging. Dirty-index remediation now uses the affected paths when present.

D-04 DECIDE & STATE. I kept the optional whole-index check in PreflightTargets. Knowledge-base initialization requests it before a separate bare commit. Cleanup groups and doctor repair now request exact target checks. The extra architecture commit preflight duplicated the existing dry-run target checks once the global commit guard was removed. Its dry-run still precedes directory creation.

D-05 DECIDE & STATE. I kept finalization’s index checks in preparation and commitSafety. They define when the journal can start and when recovery stops the whole run for shared staging. The auto-manifest preflight reports the same condition.

D-06 DECIDE & STATE. I updated the cleanup, doctor, publication and architecture tests that expected the former refusal. The retire CLI tests exercise both a successful commit alongside staged work and a landed commit whose hook changes its path list. A staged edit to a document scheduled for rewriting still refuses retire.

## Discovered Tasks

- **impact-user-visible** Knowledge-base initialization has its own bare commits in `internal/knowledgecommands/bkb_init.go`. Another writer could stage a file after its preflight. → report only
- **impact-rule-change** The transaction and timestamp-repair rules in `docs/product-requirements/core-cli.md` still describe a globally empty index. The preflight trap in the CLI prime also describes the former architecture guard. → report only

## Lessons read

`skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, entries tagged `guard-on-one-entry-path`, `commit-preflight-before-side-effect` and `staged-addition-looks-deleted`.

## Checks

I planned the tests and audited the commit callers before coding. The changes stay within REQ-852. I ran `git diff --stat main...HEAD`, reviewed every changed file again, and checked the diff for debug output and unfinished markers. `gofmt -l` and `git diff --check main...HEAD` produced no output. `git status --short` was empty. `git log --oneline main..HEAD` listed only the commit above.

## Fix Round 1 (after blind reviews)

`5cb4de27 [REQ-852] Protect exact-path commits across hooks and merge conflicts`

**C1–C3 used the same RED and GREEN command** from the CLI module:

```sh
go test -p 1 ./internal/{gittransaction,cleanup,toolboxcommands} -run 'TestFormatterHookKeepsOwnedIndexInSync|TestRetireRevertAfterForeignCommit|TestArchitectureMergeLeavesNoReportDirectories'
```

- **C1** Both helpers initially returned success with `MM owned.txt`. Both now verify the formatted index entry against the commit and preserve unrelated staging.
- **C2** Retire initially suggested reverting the foreign commit. It now uses the full object ID reported by the committing Git process. If Git cannot identify the commit, recovery directs the caller to `git reflog` and omits the revert.
- **C3** Rollback initially left `reports/candidate/`. Architecture now checks before creating directories. Both conflicted and resolved-but-unfinished merge cases pass.

**Test record.** The first GREEN attempt failed to compile because of an escaped regexp delimiter. After correction, all three regressions passed.

- `go test -p 1 ./internal/cleanup -run TestRetireOmitsRevertForUnknownCommit` and `go test -p 1 ./internal/finalization -run TestUnidentifiedPrimaryCommitHoldsJournalWithoutRevert` each failed RED and passed GREEN.
- `go test -p 1 ./internal/{gittransaction,cleanup,doctor,toolboxcommands,finalization}` found an obsolete whole-index assertion. I scoped it to journal-owned paths. `go test -p 1 -json ./internal/{gittransaction,cleanup,doctor,toolboxcommands,finalization,publication}` then passed all six packages on its first run.
- `go build ./...`, `go vet ./internal/{gittransaction,cleanup,toolboxcommands,finalization}`, and both requested documentation checks passed first try. The Markdown grep found no further obsolete live rule.

**Changed Go files** under the CLI’s `internal/` directory, all with the `.go` suffix:

```text
cleanup/{retire_apply,retire_test}
finalization/{finalization_apply,review_regressions_test}
gittransaction/{exact_commit,exact_commit_test,git_transaction,git_transaction_cancellation_test,transaction_findings}
toolboxcommands/{architecture,architecture_test}
```

**Changed rule text:** T1 [core-cli.md](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-852-retire-commits-only-own-files/docs/product-requirements/core-cli.md:461) lines 461, 463, 481, 483, 501, 511, 513, 806 and 808. T2 [cleanup.md:251](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-852-retire-commits-only-own-files/skills/do-work/actions/cleanup.md:251). T3 [prime:45](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-852-retire-commits-only-own-files/skills/do-work/tools/do-work-cli/prime-do-work-cli.md:45) and [lessons:99](/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-852-retire-commits-only-own-files/skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:99).

`git status --short` produced no output.  
Branch tip `5cb4de2752a2abc6062e069ebc98ffc205b4ccc2`.
