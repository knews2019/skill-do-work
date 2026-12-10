Branch: worktree-agent-REQ-864-changelog-entry-refuses-emit-inside-repo-drops-fence-scanner
Tip commit: 6784d51102f35896bdecf5f8718c3fd325a77c23

## Files

- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified) Inspects the emit path before creating release payloads. Refuses directories and symlinks with the original argument in the finding. Checks the resolved path of an existing file.
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modified) Covers seven rejected paths, detects temporary writes and checks both symlink targets. Verifies that an existing external manifest can be replaced and finalized.

## Tests

Commands ran from `skills/do-work/tools/do-work-cli` with a private temporary directory.

- `go test -p 1 ./internal/finalization/ -run 'DirectoryOrSymlinkEmitBeforeWrites|BuildsTheReleaseFromAChangelogEntry' -v` failed before the fix. All seven refusal cases passed after the fix. The external regular-file case finalized to `cleanup_complete`.
- `go build ./... && go vet ./internal/finalization/` passed.
- `go test -p 1 ./internal/finalization/ -run 'AutoManifest|ChangelogEntry|Release'` passed in 26.869 seconds.
- `gofmt -l internal/finalization` printed nothing.

Focused tests passed on first try: yes, after the fix.

Red-green evidence:

- `TestFinalizeAutoManifestRefusesDirectoryOrSymlinkEmitBeforeWrites/root` reported `got FINALIZATION-EMIT` and detected writes to both scratch locations. After the fix: `--- PASS: TestFinalizeAutoManifestRefusesDirectoryOrSymlinkEmitBeforeWrites/root (0.06s)`.
- The dot case failed with `expected FINALIZATION-AUTO-INPUT naming ".", got FINALIZATION-AUTO-RELEASE-ENTRY`. After the fix: `--- PASS: TestFinalizeAutoManifestRefusesDirectoryOrSymlinkEmitBeforeWrites/dot (0.05s)`.
- The symlink cases produced `live symlink target changed (read error <nil>)` and `dangling symlink target no longer absent (stat error <nil>)`. After the fix: `--- PASS: TestFinalizeAutoManifestRefusesDirectoryOrSymlinkEmitBeforeWrites/live_symlink (0.05s)` and `--- PASS: TestFinalizeAutoManifestRefusesDirectoryOrSymlinkEmitBeforeWrites/dangling_symlink (0.06s)`.

## Decisions

D-01 — DECIDE & STATE. Scope the guard to `--changelog-entry`. This route creates the release payload folder beside the emitted manifest. Hand-built manifests use caller-supplied payloads.

D-02 — DECIDE & STATE. Resolve symlinks and compare filesystem identities when checking containment. Alternate capitalization can address the same repository on macOS.

D-03 — DECIDE & STATE. Set the release parent and private planner scratch directory to a fixed past modification time in the regression test. Creating and removing a temporary directory changes that time, so cleanup cannot hide a write.

## Discovered Tasks

None.

## Lessons read

- `_dev/primes/lessons-releases.md`
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (scoped command contracts)

## Checks

1. Planned the refusal and the before-write checks before editing.
2. Kept the fix and tests in the two finalization files.
3. Ran `git diff --stat main...HEAD` and `git diff --check main...HEAD`. Reread both files. Checked for debug output and unfinished markers. The worktree was clean.
