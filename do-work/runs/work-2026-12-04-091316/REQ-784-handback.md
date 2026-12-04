# REQ-784 hand-back — the release guard judges every listed merge of a REQ

Branch `worktree-agent-REQ-784-release-guard-judges-every-merge-of-a-req`, tip `7a042b7c42443013a85945b838c535a359274775`, two commits on main `f692b31f`. Not pushed.

## Commits

- `aebae4e4575e7d721e61c6b709982e27c57c12bf` — `[REQ-784] RED: pin the release guard reading every listed merge of a REQ` (three tests plus the bare `EarlierMergeHashes` field, D-08).
- `7a042b7c42443013a85945b838c535a359274775` — `[REQ-784] GREEN: the release guard judges every listed merge of a REQ`.

## Files

All Go paths under `skills/do-work/tools/do-work-cli/internal/finalization/`.

- `finalization_types.go` — `Manifest.EarlierMergeHashes []string` with JSON key `earlier_merge_hashes,omitempty`, next to `ImplementationHash` (RED commit). Existing manifests and journals stay byte-identical because of `omitempty`.
- `finalization_release_guard.go` — new `releaseJudgedImplementations(manifest)` splits a `supplied_commit` manifest into single-commit manifests: each earlier merge (oldest first), then the supplied hash. The guard loops over them and calls the unchanged `implementationPathsForRelease` and `implementationIsReleaseMetadataOnly` once per commit. One guard, one shipped-root computation, no range diff. The refusal text keeps its code word and old text and adds: `; if the REQ reached main in more than one merge, name its earlier merges in earlier_merge_hashes`. Header comments of `implementationPathsForRelease` and `implementationIsReleaseMetadataOnly` updated.
- `finalization_journal.go` — `validateManifest`: `primary_commit` refuses `earlier_merge_hashes`. `supplied_commit` calls new `validateEarlierMergeHashes`, which runs `git rev-list --first-parent <implementation_hash>` once and refuses an entry that is not 7-40 lowercase hex, does not resolve to a commit, resolves to `implementation_hash` itself (compared as full hashes), repeats an earlier entry (compared as full hashes), or is not on that first-parent line. Every message names `earlier_merge_hashes`.
- `finalization_auto_manifest.go` — repeatable `--earlier-merge-hash <hash>`, parsed like `--extra-path`, fills `EarlierMergeHashes`. No second validation; the existing `validateManifest` call validates it.
- `finalization_release_guard_test.go` — helper `mergeBranchTouching` plus `TestReleaseGuardCountsEveryListedMergeOfTheRequest` and `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine`.
- `finalization_auto_manifest_test.go` — `TestFinalizeAutoManifestEmitsEarlierMergeHashes`.
- `skills/do-work/actions/work-reference.md` — Commit & Metadata-Commit Procedure gains one sentence: a REQ that reached main in more than one merge supplies its last merge and lists its earlier merges, oldest first, in `earlier_merge_hashes` (auto-manifest: one `--earlier-merge-hash` each); the guard reads each by its own first-parent diff, so other work in between never counts.
- `skills/do-work/actions/work-finalization-reference.md` — step 5 flag list gains `one --earlier-merge-hash per earlier merge of the REQ (supplied_commit only)`.

## Scope changes

none. The eight Scope files only. The auto-manifest fixture took `supplied_commit` without change: the test adds two plain commits on HEAD's first-parent line (the fixture declares no module, so the guard does not apply there; the test pins the flag and emission, the guard tests pin the reading).

## Red-green evidence

RED, at `aebae4e4` (`REQ-784-probe.sh`, exit 1, all failures are assertions, the package compiles):

- `TestReleaseGuardCountsEveryListedMergeOfTheRequest/shipped-first-merge-then-maintainer-only`: `the REQ's first merge shipped a change, but the release was refused: RELEASE-WITHOUT-SHIPPED-CHANGE: the implementation changes no path under a shipped root (skills/do-work, skills/do-work-board, suite) ...`
- Same test, `all-merges-maintainer-only`, `other-work-shipped-between-merges`, `single-merge-unchanged`: refused as expected, then `refusal does not name earlier_merge_hashes` (the D-06 clause assertion).
- `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine`: all six refusal subtests `expected a refusal naming earlier_merge_hashes, got <nil>`.
- `TestFinalizeAutoManifestEmitsEarlierMergeHashes`: `FINALIZATION-USAGE` / `unknown finalize option "--earlier-merge-hash"`.

GREEN, at `7a042b7c`: `REQ-784 probe PASS (3 new tests)` (the probe requires `--- PASS:` for each of the three names).

## Verification

Run in the worktree, quiet machine apart from the two sibling builders.

| Command | Result | Time |
| --- | --- | --- |
| `go test -count=1 ./internal/finalization/...` | `ok` | 53.3s package time, one run, no retry |
| `go vet ./internal/finalization/...` | clean | — |
| `gofmt -l internal/finalization/` | no output | — |
| `bash .../REQ-784-probe.sh` | `REQ-784 probe PASS (3 new tests)` | 4.1s wall |
| `bash .../REQ-784-preflight-probe.sh` | `REQ-784 pre-flight probe PASS (12 existing tests)` | 8.0s wall |
| `bash _dev/tests/contract-regressions.sh` | exit 0, `Contract regression checks passed.` | 28s |
| `bash _dev/tests/shipped-package-reference-contract.sh` | exit 0, `PASS` | 1s |
| `bash _dev/tests/quiet-grep-pipeline-audit.sh` | exit 0 (132 tracked shell files) | 1s |
| `git diff --check main...HEAD` | clean | — |

The repository gate `_dev/tests/maintainer-verify.sh` was not run (integrator's).

## P-A-U

- **PLAN:** Give finalization the REQ's earlier merges as an explicit manifest list (D-01), read each by its first-parent diff through the existing single-commit reader (D-02), bound the list in `validateManifest` (D-03), expose it on `--auto-manifest` (D-05), name it in the refusal (D-06), document it (D-07).
- **APPLY:** RED commit with tests and the bare field; GREEN commit with the four Go files and two docs. The guard reuses `implementationPathsForRelease` and `implementationIsReleaseMetadataOnly` unchanged by handing them a single-commit manifest per listed merge (D-10).
- **UNIFY:** `git diff --stat main...HEAD` lists exactly the eight Scope files (8 files, 256 insertions, 27 deletions). `git status --short` in the worktree is empty after both commits. `git diff --check main...HEAD` is clean. No debug output, no new dependencies. Each Go file re-read after the edit; `go vet` and `gofmt` clean.

## Decisions

- D-10 (DECIDE & STATE): the guard passes each listed merge to the existing readers as a single-commit copy of the manifest (`implementation_hash` = that merge, no list), instead of adding a commit parameter to `implementationIsReleaseMetadataOnly`. The brief allowed "the commit, or an equivalent shape". Value: zero change to the two readers and to `TestReleaseGuardPreservesExactSuppliedCommitPaths`; the release-metadata check compares each path across the commit that changed it, by construction. Risk: none found; the copy carries the same provenance, so `primary_commit` takes today's path untouched.
- D-11 (DECIDE & STATE): the D-06 clause is pinned by the refused subtests of `TestReleaseGuardCountsEveryListedMergeOfTheRequest` (they assert the refusal contains `earlier_merge_hashes`). Value: the clause cannot be dropped silently. Risk: none; no other test matches the full refusal text.
- D-12 (DECIDE & STATE): the brief says the auto-manifest validation runs "through the same `prepareManifestJournal` core". In the code the field is validated by `validateManifest`, which both the manifest reader (`finalization_journal.go`) and `handleAutoManifest` (its existing call after the dry planner) already run; `prepareManifestJournal` does not call it. No second check was added either way. Value: one validator for both entry paths. Risk: none.

## Discovered Tasks

none

## Integration seams

- **REQ-785 (lifecycle moves rewrite links in the same commit):** under `supplied_commit` the guard reads only the committed first-parent diffs of the listed merges and the supplied hash, so finalization-time link rewrites never reach it. The `primary_commit` reading is unchanged by this REQ (`releaseJudgedImplementations` returns the manifest itself, and `implementationPathsForRelease` is byte-identical in its body). REQ-784 does not touch `finalization_apply.go`; no line is edited by both REQs. A textual conflict is possible only if REQ-785 also edits `finalization_types.go` `Manifest`, `validateManifest`, or the auto-manifest parser, which its brief does not list.
- **REQ-786 (second retire run appends):** none expected. This diff touches nothing under `internal/cleanup/`.

## Proposed CHANGELOG entry

**Finalizing a REQ that reached main in two merges**

What changes for an installed copy: integrators can finalize a REQ that reached main in more than one merge with its last merge, by listing the earlier merges in `earlier_merge_hashes` (or one `--earlier-merge-hash` each with `finalize --auto-manifest`).

- The release guard reads each listed merge by its own first-parent diff, so work that landed between the merges never counts toward the release.
- A listed merge must sit on the supplied hash's first-parent line; side-branch commits, duplicates, the supplied hash itself and lists under `primary_commit` are refused.
- The `RELEASE-WITHOUT-SHIPPED-CHANGE` refusal now names the field.

## Proposed lesson

- [family: guard-on-one-entry-path] (REQ-784): **a guard that reads one commit judges one merge, and a REQ can land in several.** REQ-782's re-merge added only a `_dev/` test, so the guard refused the last merge and the integrator archived an older commit than the heavy lanes verified. Widening to a `<base>..<last>` range would have credited other work that landed between the merges. Name the REQ's own merges and read each one the same way the single commit was read.

## Lessons read

- `_dev/primes/lessons-releases.md`, both families (`canonical-link-outlives-its-target`, `manifest-ownership-vs-edit-content`).
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, only the `family: guard-on-one-entry-path` bullets (lines 9, 23, 25, 77, 78, 175) and the `family: declared-module-is-shipped` bullet (line 64), by grep.
- `## Lessons Learned` of REQ-617 (`do-work/archive/UR-129/`), REQ-625 (`do-work/archive/UR-131/`), REQ-658 (`do-work/archive/UR-145/`). Applied: RED against a compiling stub (REQ-625), call the other path's helper instead of re-deriving (REQ-772 bullet), one validator for both entry paths (REQ-658).
