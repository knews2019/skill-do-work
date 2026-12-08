# REQ-859 hand-back

Branch: `worktree-agent-REQ-859-auto-manifest-builds-release-from-changelog-entry`
Tip commit: 54704bfeadfc59265b8e21d38c3cda385b3ebb04

`finalize --auto-manifest` now takes `--changelog-entry <file>`. The first line of the file is `## X.Y.Z — Title (YYYY-MM-DD)`. The command builds the whole release part from it and points the emitted finalization manifest at it.

## Files
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified): new flag, mutual-exclusion check with `--release-manifest`, `buildReleaseFromChangelogEntry`, `isNextPatchOrMinor`, cleanup of the built folder on a later refusal.
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modified): four new tests (build and finalize, wrong versions, both flags, planner refusal cleanup).
- `skills/do-work/tools/do-work-cli/internal/publication/release_mirrors.go` (modified): exported `DiscoverReleaseMirrors` and `ReplaceMirrorVersion`, thin wrappers over the existing unexported rules.
- `skills/do-work/actions/work-finalization-reference.md` (modified): Step 8 items 4 and 5 name `--changelog-entry` as the normal path.
- `skills/do-work/actions/work-reference.md` (modified): Changelog Entry Procedure and Commit & Metadata-Commit Procedure reworded, no new paragraph.
- `_dev/tests/instruction-reading-volume.py` (modified): one allowed-line entry for the old text of Step 8 item 4 (see D-06).

## Tests
Run from `skills/do-work/tools/do-work-cli` unless noted.
- RED, before the Go change: `go test ./internal/finalization/ -run 'ChangelogEntry|BothReleaseFlags|WrongVersion'` failed (all new tests).
- `go build ./... && go vet ./internal/finalization/ ./internal/publication/`: pass.
- `go test ./internal/finalization/ -run 'ChangelogEntry|BothReleaseFlags|WrongVersion'`: ok (GREEN, 4.0s).
- `go test ./internal/publication/`: ok (58.9s for the whole package).
- `go test ./internal/finalization/ -run 'AutoManifest|Release'`: ok (39.5s).
- `go test ./internal/finalization/` (whole package, run once at the end): ok, 90.2s.
- From the repository root: `bash _dev/tests/shipped-package-reference-contract.sh`: PASS.
- `python3 _dev/tests/instruction-reading-volume.py`: passes after the D-06 change (it failed once before it).
- `bash _dev/tests/contracts/core-checks.sh`: passes (run because a token check reads the reworded section; see D-07).

Focused tests passed on first try: no. Two prose checks failed after I thought the prose was done: `instruction-reading-volume.py` pinned the old text of item 4, and `core-checks.sh` needs the phrase "exact payload bytes" in the changelog procedure. I fixed both (D-06, D-07). The Go tests passed on the first run of the finished code.

Red-green evidence: `TestFinalizeAutoManifestBuildsTheReleaseFromAChangelogEntry`.
- Before: `auto-manifest --changelog-entry result = FINALIZATION-USAGE  unknown finalize option "--changelog-entry"`.
- After: `ok  github.com/knews2019/skill-do-work/do-work-cli/internal/finalization  4.021s`. The test asserts every mirror and both changelogs with correct checksums, then finalizes with the emitted manifest and asserts the cleanup-complete phase.

## Decisions
- D-01 DECIDE & STATE: flag name is `--changelog-entry <file>`. It is refused together with `--release-manifest` as `FINALIZATION-AUTO-INPUT`.
- D-02 DECIDE & STATE: typed refusal codes are `FINALIZATION-AUTO-RELEASE-VERSION` (version not the next patch or minor, or live VERSION not plain semver), `FINALIZATION-AUTO-RELEASE-ENTRY` (bad heading, unreadable entry, no entry heading in CHANGELOG.md) and `FINALIZATION-AUTO-RELEASE-MIRRORS` (discovery failed or root files missing). The planner's own refusals (duplicate title, stale preimage, anchor) pass through the existing `FINALIZATION-PREPARE-REFUSED`.
- D-03 DECIDE & STATE: only a next patch (X.Y.Z+1) or next minor (X.Y+1.0) is built, as the brief says. A major bump is refused; the hand-built manifest still covers it.
- D-04 DECIDE & STATE: output goes into a folder `<emit file>.release/` beside the emit file (`release.json` plus numbered payload files with SHA-256). A refusal removes the folder, so nothing is left behind. A repeated run replaces it.
- D-05 DECIDE & STATE: ownership classification. Files in the repository root go to `project_owned_targets`; every other discovered mirror goes to `required_mirrors` with `maintainer_release: true`. The entry key is `## X.Y.Z ` (so an existing entry of that version is refused as a duplicate) and the anchor is the newest `## X.Y.Z` heading line of the root `CHANGELOG.md`. The root `VERSION` and `CHANGELOG.md` are the reference files; the command refuses if they are not discovered.
- D-06 DECIDE & STATE: edited a file outside the declared list, `_dev/tests/instruction-reading-volume.py`. It replays old action text and pinned the exact old text of Step 8 item 4, so I added the old line to its allowed set with a REQ-859 comment (the file's own pattern).
- D-07 DECIDE & STATE: I kept the phrase "exact payload bytes" in the reworded Changelog Entry Procedure, because `_dev/tests/contracts/core-checks.sh` requires it. I did not edit that test.
- D-08 DECIDE & STATE: no change to `prime-releases.md`; it only links the procedure and does not describe payload authoring.

## Discovered Tasks
- **impact-negligible** `skills/do-work/CHANGELOG.md` line 1438 (an old 0.335.x entry) still describes `--release-manifest` as the only release input; history entries are not rewritten → report only
- **impact-user-visible** The coordinator's own release for REQ-859 can now use `finalize --auto-manifest ... --changelog-entry <entry.md>` instead of hand-built payloads; the entry file must be written before the finalize call → report only

## Lessons read
- `_dev/primes/lessons-releases.md` (whole).
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`: only the entries that mention `--emit` or `auto-manifest` (families guard-on-one-entry-path, commit-preflight-before-side-effect and the auto-manifest line of the package summary).

## Checks
1. Planned before coding: yes (read the planner, mirror discovery, adoption code and fixtures; wrote the test first).
2. Stayed inside the request's scope: yes, plus the two items in D-06 (one extra test-file line) and a new helper pair in `release_mirrors.go`, which is declared. No release guard, finalizer apply or journal code, CHANGELOG, VERSION or `do-work/` file was touched.
3. Ran `git diff --stat main...HEAD` (6 files, 379 insertions, 5 deletions), re-read the changed files, and found no debug output or unfinished markers. `git status --short` in the worktree is empty.

## Fix Round 1 (after blind reviews)

**REQ-859 fix round: hand-back addendum**' in t and 'Branch tip:' in t: best=t
i=best.index('**REQ-859 fix round'); j=best.index('f414ab2eb538182ef7e3d41affab0033118f5edb'`
