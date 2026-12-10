# REQ-865 hand-back

Branch: `worktree-agent-REQ-865-retire-reports-success-when-commit-landed`
Tip commit: `7f1693701040d79c27429329a10e85d68bd3a6ab`

## Files
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modified): the failure branch now runs only when `CommitSHA` is empty. A landed commit takes the clean path (empty-folder removal, "applied" relabel, `RETIRE-COMMITTED`). When `transaction.Failure` is set, one `RETIRE-COMMIT-WARNING` finding (warning severity) carries the reason and `git revert <sha>`. The old "commit landed" sub-branch was deleted.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified): a failure with a known `CommitSHA` appends one `CLEANUP-COMMIT-WARNING` finding (warning severity, `git revert <sha>`) and the run continues as success. The error path is for failures without a commit id. The dead `RevertArgv` and "committed state at risk" handling in that error path was deleted. The final "findings" outcome ignores this one warning.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified): `TestRetireReportsRevertWhenCommitVerificationFails` and `TestRetireRevertAfterForeignCommit` now expect success, `RETIRE-COMMITTED` with the commit id, and no `RETIRE-TRANSACTION-FAILED`. The first also checks the single warning, applied changes and no empty `UR-001` folder.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modified): `TestCommittedRiskPreservesExactRevertArgvAndDoesNotClaimApplied` replaced by `TestCleanupReportsSuccessWhenCommitLandedWithKnownID`; added the `slices` import.

## Tests
Run from `skills/do-work/tools/do-work-cli`:
- `go test -p 1 ./internal/cleanup/ -run 'Retire|Cleanup|CommittedRisk'` before the change: FAIL (3 tests, see evidence).
- `go build ./... && go vet ./internal/cleanup/`: pass.
- `go test -p 1 ./internal/cleanup/` (whole package, after fixing my own test assertion): `ok` in 58.6s.
- `gofmt -l internal/cleanup`: no output.

Focused tests passed on first try: no. After the code was done, my new cleanup test failed once because I checked `Detail == "applied"` while the real value is `applied move from ...`. I changed the test to a prefix check.

Red-green evidence:
- `TestRetireReportsRevertWhenCommitVerificationFails`. Before: `retire_test.go:632: outcome = committed_state_risk, findings = [RETIRE-ELIGIBLE(UR-001,REQ-001) RETIRE-SUMMARY() RETIRE-TRANSACTION-FAILED(UR-001)]`. After: `ok` (whole package).
- `TestCleanupReportsSuccessWhenCommitLandedWithKnownID`. Before: `outcome = committed_state_risk` with `CLEANUP-TRANSACTION-COMMITTED_STATE_RISK`. After: `ok`.
- `TestRetireOmitsRevertForUnknownCommit` was not changed and stays green (`committed_state_risk`, `git reflog` stop reason).

## Decisions
- D-01 (DECIDE & STATE): The warning codes are `RETIRE-COMMIT-WARNING` and `CLEANUP-COMMIT-WARNING`. The request names no code. The names follow the existing `RETIRE-*` and `CLEANUP-*` families.
- D-02 (DECIDE & STATE): `TestRetireRevertAfterForeignCommit` also flipped to success. A foreign post-commit hook commit still leaves the own commit id known (`CommitSHA` set), so the request's rule applies to it. I kept the `HEAD^` own-id check as `commit=<own>` evidence on `RETIRE-COMMITTED`.
- D-03 (DECIDE & STATE): In cleanup, the outcome stays `success` with the warning. The old end rule turned any finding into outcome `findings`, so it now ignores this one warning (`len(result.Findings) > commitWarnings`). Other findings still give `findings`.
- D-04 (DECIDE & STATE): In cleanup the warning is appended at once, so it survives the later early returns (spent-scratch and stale-run risks). Those still return `risk`, with the warning kept.
- D-05 (DECIDE & STATE): I deleted the cleanup error path's `RevertArgv` next-argv and "committed state at risk" label. Both ran only when a commit id was known, and that case no longer reaches the error path.
- D-06 (DECIDE & STATE): I replaced the old cleanup test `TestCommittedRiskPreservesExactRevertArgvAndDoesNotClaimApplied` instead of keeping it. It pinned the old outcome. The new test pins the new split. The request also asks to keep the unidentified-commit side. In cleanup that side is not pinned by a test, because `gittransaction` is not to be changed and I found no cheap fixture that loses the commit id. Retire pins it via `TestRetireOmitsRevertForUnknownCommit`.

## Discovered Tasks
- **impact-user-visible** Cleanup's unidentified-commit path (`CommitSHA` empty with a committed-risk failure) has no test in the cleanup package → report only
- **impact-negligible** `skills/do-work/CHANGELOG.md:537` says a dirty `do-work/lessons-index.md` stops the commit with `RETIRE-TRANSACTION-FAILED`. This is still true (pre-commit stop, no commit), so no change is needed → report only

## Lessons read
None. I did not read the lessons satellite (the request marks it dropped for budget) or the crew-member files beyond what the task text states. I read the request, `retire_apply.go`, `cleanup_apply.go`, the matching tests and the `gittransaction` result code.

## Checks
1. Planned before coding: yes (read the request and both callers, then wrote the failing tests, then the change).
2. Stayed inside the request's scope: yes. Only the four files in the request's write set changed. `gittransaction` is untouched.
3. Ran `git diff --stat main...HEAD` (4 files, 57 insertions, 29 deletions), re-read every changed file, and left no debug output or unfinished markers.
