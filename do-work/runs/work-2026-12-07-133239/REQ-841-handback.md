# REQ-841 handback — protect finalization preimages

Ready for integration. The F1 regression passed on the committed tip. The coordinator can copy the proposed request sections and probe below after the current main writer returns.

## Commits

- Supplied worktree `/Users/t2/.t3/worktrees/skill-do-work2/t3-dd5466d3-3c8d5efa6a905602`, branch `t3/req-841-safe-resume`.
- Base `af27bec18e2be1cbd811547370fabaafe59c218d` includes the REQ-838 request-record fix at `90096f19df3b7ff1cef3b9118bbb87d0e5069097`.
- RED `a9685600b2f82cce4ddfd33bfa38d3d32132dde9` adds object-store regression tests.
- RED supplement `2f652721e5d7f7c863236c0d216526cefaaa800d` covers the auto-manifest entry point, raw index bytes and both primary-commit recovery modes.
- GREEN and tip `6c811e6ac42f6edf7175c082faed2df8a436cbd4` implements the fix. All three commits carry the requested co-author trailer. Builder worktree clean.

## Files

Exact implementation and test manifest for the request record.

- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go` (created)
- `skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go` (modified)

## Scope changes

The estimate anticipated four files. The nine-file manifest includes the shared inventory classifier, the CLI paths that project its refusal and the existing archive and recovery tests. The changes cover one reported defect. The only builder outputs on the main checkout are this handback and the progress log.

## Implementation Summary

Fresh manifests receive `FINALIZATION-PROTECTED-DECLARED-PATH` with the request ID and blocked paths before finalization digests files or saves a journal. Auto-manifest checks extra paths before repository discovery. The planner hashes only declared, modified tracked files from the checked inventory.

Finalization checks the live inventory again before computing the prospective diff, after lifecycle or release writes can create ambiguous additions. A new exclusion at this phase uses the existing rollback. The temporary index reads committed objects through Git alternates and writes prospective objects to a disposable directory. An interrupted journal with a recorded identity still recognizes its existing primary commit before checking whether a new commit is safe.

## Red-green evidence

- **F1, declared bytes.** `TestFinalizationRefusesProtectedPreimages` found the synthetic blob in the original repository after both the explicit `.env` and ordinary-named copy refusals. An explicitly declared ignored key also reached successful finalization on the baseline. At the tip, each case returns the typed refusal and the correct path and request ID. The test compares all object IDs, checks the sentinel ID separately, compares the real index bytes and HEAD, and verifies that no journal was created.
- **F1, generated addition.** `TestFinalizationPreservesExcludedSecretBesideArchiveAddition` found new Git objects on RED. On GREEN the lifecycle-created archive path is named as blocked, rollback restores the working state, HEAD stays fixed, the index is unstaged, and the complete object inventory is identical.
- **F1, private preparation.** `TestReviewPreparedIdentityIncludesAdditionsAndDeletionsWithoutChangingIndex` found prospective objects in the real store on RED. GREEN also proves that the private computation matches a later real commit containing an edit, an addition and a deletion.
- **Auto-manifest.** `TestAutoManifestRefusesProtectedExtraPath` emitted a manifest for a malformed secret-named record on RED. GREEN returns the typed refusal without publishing a manifest, private payload or journal.
- **Recovery control.** `TestReviewRecoveryRecognizesTrackedAndNewFilesBeforePrimaryPhasePersisted` passed on the baseline and tip in both provenance modes. The supplied-commit case recovers the original primary while foreign work is staged.
- Original RED harness exited 1. The supplemental RED used Go's source overlay with production files extracted from the tests-only commit and exited 1. The nine-test tip probe exited 0 with an executed PASS for every name. Logs are in `/tmp/work-2026-12-07-133239/build-REQ-841/red.log`, `red-extra.log` and `tip-probe.log` in the same directory.

## Verification

- Ran `_dev/tests/run-go-tests-with-budget.sh skills/do-work/tools/do-work-cli ./internal/corehelpers ./internal/finalization` with fresh test execution. Exit 0, 185 top-level passes, 58 seconds wall time. The slowest test file was `internal/finalization/finalization_req499_test.go` at 13.75 seconds, below the 30-second limit. Log at `/tmp/work-2026-12-07-133239/build-REQ-841/suites.log`.
- Four heavy-only tests skipped under the focused configuration. They are `TestRealCommandRendersActionableTextAndJSON`, `TestAllSeventeenPublicCommandsRunInTextAndJSONWithStableStatusAndNoDryRunEffects`, `TestFinalizationSharedTempDirCleanup` and `TestPublicRecoverFinalizationMovesURThenAllowsRealClaim`. A separate targeted run confirmed these skips (`/tmp/work-2026-12-07-133239/build-REQ-841/skips.log`). The coordinator owns the full project gate.
- Module-wide `go vet ./...` exited 0. `gofmt -l` was empty for all nine changed files and `git diff --check af27bec18e2be1cbd811547370fabaafe59c218d..6c811e6ac42f6edf7175c082faed2df8a436cbd4` exited 0.
- Tip probe package times were 0.212 seconds for corehelpers and 3.016 seconds for finalization. All fixtures were synthetic.

## P-A-U

- [x] **[PLAN]** Trace F1 through manifest preimages, lifecycle-generated additions, prospective staging and interrupted-commit recognition. Pin object IDs, index and HEAD on the baseline before implementing.
- [x] **[APPLY]** Check exact paths against the canonical inventory before content reads and prospective staging. Give the temporary index its own object destination. Preserve the final staging gate and matching-commit recovery.
- [x] **[UNIFY]** Review all entry points and the complete diff. Run focused package suites with the per-file budget, module vet, formatting checks and the exact nine-test probe on the committed tip.

## Decisions

- **D-01.** Apply the canonical name rule even when status omits a clean or ignored declared path, and honor the inventory's origin and ambiguity classifications. A directory pathspec can select a protected descendant. The existing matcher remains the sole owner of patterns and the request-record exception.
- **D-02.** Refuse a fresh protected declaration before a journal exists. Recheck after lifecycle writes so an addition that first becomes excluded then follows normal journal rollback and recovery.
- **D-03.** Keep prospective objects private for both manifest and discovery callers. Preserve the final check immediately before real staging and the existing recognition of a commit that already landed.

## Discovered Tasks

None for the queue.

## Integration seams

The branch starts after the REQ-838 classifier change and extends its lifecycle archive test. The changed files are in the CLI inventory and finalization packages. REQ-840's board files are outside the manifest. The coordinator owns the merge, request/probe persistence, release metadata and wider verification.

## Proposed CHANGELOG entry

- Fixed finalization leaving protected file contents in Git’s object store after a refusal, including additions excluded because their origin is ambiguous.

## Proposed lesson

[family: commit-preflight-before-side-effect] A temporary Git index can still write blobs into the repository. Check the protected inventory before reading declared preimages, repeat the check after lifecycle writes, and give prospective staging a disposable object store. Test the object inventory as well as HEAD and the real index.

## Lessons read

Reviewed the CLI prime and its lessons on commit preflight before side effects, guard placement across entry points, typed refusal evidence, recovery ownership, classification and scoped verification. Reviewed the shell prime and associated lessons on command status and pattern-list drift, release guidance, work implementation guidance, the Finding-Closure Ratchet and the requested crew guidance. The request names the shell prime and carries no required_lessons list.

## Proposed GREEN probe

Copy this text into the run probe when the coordinator owns main. The exact script was run from the branch tip.

```bash
#!/usr/bin/env bash
set -euo pipefail

export PATH="/Library/Developer/CommandLineTools/usr/bin:$PATH"
export GOFLAGS=-p=2 GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
cd "$(git rev-parse --show-toplevel)/skills/do-work/tools/do-work-cli"
test_names=(
  TestFinalizationRefusesProtectedPreimages
  TestAutoManifestRefusesProtectedExtraPath
  TestFinalizationPreservesExcludedSecretBesideArchiveAddition
  TestReviewPreparedIdentityIncludesAdditionsAndDeletionsWithoutChangingIndex
  TestReviewRecoveryRecognizesTrackedAndNewFilesBeforePrimaryPhasePersisted
  TestFinalizationArchivesCredentialNamedRequest
  TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside
  TestInventoryRequestRecordNames
  TestInventoryMatchesRetainedSecretOriginAndAmbiguityMatrix
)
test_pattern="$(IFS='|'; printf '%s' "${test_names[*]}")"
output="$(go test -count=1 -timeout=30s -v -run "^(${test_pattern})$" ./internal/corehelpers ./internal/finalization)" || {
  printf '%s\n' "$output"
  exit 1
}
printf '%s\n' "$output"
for name in "${test_names[@]}"; do
  grep -Fq -- "--- PASS: $name (" <<<"$output" || exit 1
done
```
