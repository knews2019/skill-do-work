Branch: worktree-agent-REQ-864-changelog-entry-refuses-emit-inside-repo-drops-fence-scanner
Tip commit: 6fe7aecdaa3efabe36197a982016f17b451dd60e

## Files

- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified) Checks the emit folder before the first release write. Counts every version heading line.
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modified) Covers root, nested, symlinked and case-aliased destinations. Replaces the fence-scanner test with a fenced second-heading refusal.

## Tests

All commands ran from `skills/do-work/tools/do-work-cli` with a private temporary directory.

- `go test -p 1 ./internal/finalization/ -run 'RefusesChangelogEntryEmitInsideRepository|RefusesAnEntryWithTwoReleaseHeadings' -v` failed before implementation. It passed after each fix.
- `go test -p 1 ./internal/finalization/ -run 'RefusesChangelogEntryEmitInsideRepository/case' -v` failed against the first implementation. It passed after the directory identity check.
- `go build ./... && go vet ./internal/finalization/` passed on both runs.
- `go test -p 1 ./internal/finalization/ -run 'AutoManifest|ChangelogEntry|Release'` passed on both runs. The external emit fixture finalized to `cleanup_complete`.
- `gofmt -l internal/finalization` printed nothing on either run.

Focused tests passed on first try: no. The first implementation passed the original cases. A follow-up test reproduced an in-repository write through alternate capitalization on macOS. Comparing directory identities fixed it.

Red-green evidence:

- `TestFinalizeAutoManifestRefusesChangelogEntryEmitInsideRepository/nested.json` failed with `expected FINALIZATION-AUTO-INPUT naming "do-work/working/nested.json", got FINALIZATION-MANIFEST-EMITTED`. Final result: `--- PASS: TestFinalizeAutoManifestRefusesChangelogEntryEmitInsideRepository/nested.json (0.05s)`.
- `TestFinalizeAutoManifestRefusesAnEntryWithTwoReleaseHeadings` failed with `expected one FINALIZATION-AUTO-RELEASE-ENTRY refusal, got FINALIZATION-MANIFEST-EMITTED`. Final result: `--- PASS: TestFinalizeAutoManifestRefusesAnEntryWithTwoReleaseHeadings (0.11s)`.

## Decisions

D-01 — DECIDE & STATE. Scope the guard to `--changelog-entry`. This route creates the release payload folder beside the emitted manifest. Hand-built `--release-manifest` runs use payloads the caller already supplied.

D-02 — DECIDE & STATE. Resolve both directories with `filepath.EvalSymlinks` and compare the emit folder and its ancestors to the root by filesystem identity. The case-alias test showed that resolved path strings can still differ for the same directory.

## Discovered Tasks

None.

## Lessons read

- `_dev/primes/lessons-releases.md`
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (scoped command contracts)

## Checks

1. Planned the refusal, heading change and regression cases before coding.
2. Kept the implementation and tests in the two finalization files.
3. Ran `git diff --stat main...HEAD` and reread both changed files. Checked for debug output and unfinished markers. The worktree was clean.
