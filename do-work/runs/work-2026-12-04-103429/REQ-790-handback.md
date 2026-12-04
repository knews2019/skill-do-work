# REQ-790 hand-back: auto-manifest checks provenance and earlier merges before its dry run

Branch `worktree-agent-REQ-790-auto-manifest-checks-provenance-before-dry-run`, tip `291173bc`, base main `2031ca3c`. Not pushed. Worktree `git status --short` is clean.

## Commits

- `dc7a61dc` [REQ-790] RED: pin auto-manifest provenance refusal before the dry run
- `291173bc` [REQ-790] GREEN: one provenance validator runs before the auto-manifest dry run

Both end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Files

All under `skills/do-work/tools/do-work-cli/internal/finalization/`:

- `finalization_journal.go` (GREEN) — the provenance switch moved out of validateManifest, byte-identical, into the new validateProvenance placed right after validateManifest. validateManifest calls it in the same position (after the commit_paths check, before the release pair checks).
- `finalization_auto_manifest.go` (GREEN, +3 lines) — handleAutoManifest calls validateProvenance after the draft manifest is built and before "Preflight (c)", refusing with FINALIZATION-AUTO-INPUT and the validator's message.
- `finalization_auto_manifest_test.go` (RED) — new TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun, three subtests (D-03), leading comment names review M1 of REQ-784.
- `finalization_release_guard_test.go` (RED) — new TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata (D-04, comment names review M2); the existing validator table gains a wantReason field and the row "valid-hex entry that names no commit" (D-06).

## Scope changes

none. The test bodies are the pre-dispatch drafts (`../predispatch-REQ-790/draft_req790_test.go`, `draft_req790_guard_test.go`) appended to the two Scope test files, plus the leading comments the brief asked for. The production change is the pre-dispatch `draft-journal.diff` and `draft-auto.diff`, applied with `patch` (clean, no fuzz).

## Red-green evidence

RED (probe against `dc7a61dc`, exit 1, 3 s):

```
finalization_auto_manifest_test.go:220: expected one FINALIZATION-AUTO-INPUT refusal, got FINALIZATION-PREPARE-REFUSED
    RELEASE-SHIPPED-CHANGE-UNVERIFIABLE: list implementation paths of not-a-hash: exit status 128
finalization_auto_manifest_test.go:220: expected one FINALIZATION-AUTO-INPUT refusal, got FINALIZATION-PREPARE-REFUSED
    RELEASE-SHIPPED-CHANGE-UNVERIFIABLE: list implementation paths of deadbeefdeadbeefdeadbeefdeadbeefdeadbeef: exit status 128
finalization_auto_manifest_test.go:220: expected one FINALIZATION-AUTO-INPUT refusal, got FINALIZATION-PREPARE-REFUSED
    RELEASE-WITHOUT-SHIPPED-CHANGE: the implementation changes no path under a shipped root (...) other than release metadata; ...
--- FAIL: TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun (0.67s)
    --- FAIL: .../non-hex_earlier_merge
    --- FAIL: .../valid-hex_earlier_merge_that_names_no_commit
    --- FAIL: .../primary_commit_provenance_with_an_earlier_merge
```

At RED the two coverage tests already passed, as D-05 expects (they pin REQ-784 behavior, not a defect): TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine with all 7 subtests including valid-hex_entry_that_names_no_commit, and TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata with both subtests.

GREEN (probe against `291173bc`, exit 0, 2 s): `REQ-790 probe PASS (9 named PASS lines, one provenance validator)`. Verbose run of the three tests:

```
--- PASS: TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun (0.48s)
    --- PASS: .../non-hex_earlier_merge (0.17s)
    --- PASS: .../valid-hex_earlier_merge_that_names_no_commit (0.18s)
    --- PASS: .../primary_commit_provenance_with_an_earlier_merge (0.14s)
--- PASS: TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine (0.47s)
    --- PASS: .../valid-hex_entry_that_names_no_commit (0.03s)
--- PASS: TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata (0.56s)
    --- PASS: .../version-only_package.json_edit (0.30s)
    --- PASS: .../dependency_change_in_package.json (0.26s)
```

## Verification

All from the worktree, at `291173bc`. No retries were needed; no 30-second budget failed.

| Command | Result | Time |
| --- | --- | --- |
| `go test -count=1 ./internal/finalization/...` (from `skills/do-work/tools/do-work-cli`) | ok | 52.3 s package (52 s wall), logged in the progress log |
| `go vet ./internal/finalization/...` | clean | — |
| `gofmt -l` on the four Scope files | printed nothing | — |
| `bash .../REQ-790-probe.sh` | PASS line above, exit 0 | 2 s |
| REQ-789 seam tests (`-run` both, `-v`) | both PASS | 1.6 s |
| `bash _dev/tests/contract-regressions.sh` | "Contract regression checks passed.", exit 0 | 23 s |
| `bash _dev/tests/quiet-grep-pipeline-audit.sh` | passed (149 tracked shell files), exit 0 | 2 s |
| `git diff --check main...HEAD` | exit 0, no output | — |
| `git diff --stat main...HEAD` | exactly the four Scope files, 110 insertions, 11 deletions | — |

`_dev/tests/maintainer-verify.sh` was not run (integrator's job). Logs: scratch `build-REQ-790/{red-probe,green-probe,green-verbose,full-package,contract-regressions,quiet-grep}.log`.

## P-A-U

- **PLAN:** Follow D-01 to D-07 as written. RED: append the two pre-dispatch draft tests into the Scope test files with M1/M2 comments, add the validator row with wantReason. GREEN: apply the pre-dispatch journal and auto-manifest diffs.
- **APPLY:** Done as planned in two commits. The switch body is unchanged (the journal diff shows only the release-pair lines moving above the new function header). The new call sits at `finalization_auto_manifest.go:191`, above the first dry `prepareManifestJournal`; validateManifest stays at `:203`.
- **UNIFY:** `git diff --stat main...HEAD` lists only the four Scope files. `git diff --check main...HEAD` is clean. `git status --short` is empty. I read every hunk of the branch diff. There are no debug prints and no stray files. judgedInputProblem is untouched.

## Decisions

- **D-08 (DECIDE & STATE):** Used the pre-dispatch drafts verbatim instead of retyping them. Value: the tests and fix are exactly what pre-dispatch proved under `-overlay`. Risk: none; the RED and GREEN runs here reproduce that proof on real files.

## Discovered Tasks

none

## Integration seams

- **REQ-789 (0.335.21):** both `withLifecycleRefusalPaths` wraps are unchanged; they now sit at `finalization_auto_manifest.go:198` and `:212` (shifted by the 3 added lines), and the branch diff of that file contains no `withLifecycle` line. TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths and TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths pass, both in the full package run and in a named `-v` run.
- **REQ-784 (0.335.17):** one validator remains. The three validateManifest callers are unchanged: decodeManifest (`finalization_journal.go:40`), readJournal (`:202`) and handleAutoManifest (`finalization_auto_manifest.go:203`). The refusal text "primary_commit provenance forbids earlier_merge_hashes" exists once in production code (`finalization_journal.go`), which the probe checks.
- **REQ-788 (0.335.20):** no interaction. The full finalization package passes.
- **Behavior note for the integrator:** the early call also moves an unknown provenance_mode, a bad implementation_hash and an unresolved implementation commit to FINALIZATION-AUTO-INPUT before the dry run, because the whole switch moved. Before, those cases reached validateManifest after the dry run and were refused there. No existing test depended on the old code (the full package passes).

## Proposed CHANGELOG entry

**Auto-Manifest Refuses a Bad Earlier Merge Before Its Dry Run**

- What changes for an installed copy: `finalize --auto-manifest` now refuses an invalid `--earlier-merge-hash` or a provenance mismatch as FINALIZATION-AUTO-INPUT naming the field, instead of a release-guard refusal. Valid inputs behave as before.
- The provenance check (provenance_mode, implementation_hash, earlier_merge_hashes) is one function that both the manifest validator and the auto-manifest handler call before the dry run. New tests cover the unresolved-hex earlier merge and a version-only package.json edit in an earlier merge.

## Proposed lesson

- [family: commit-preflight-before-side-effect] REQ-790: **a validator that needs a value the dry run produces cannot all run before that dry run, so split off the part that does not.** validateManifest needs commit_paths from the auto-manifest dry run, so its provenance switch ran after the release guard and a bad earlier merge got a release-guard refusal. Lift the input-only part into its own function and call it from both places; assert the finding code in the test, because a release-guard hint can already contain the field name.

## Lessons read

- `_dev/primes/lessons-releases.md` line 13, `[family: manifest-ownership-vs-edit-content]` (REQ-615): pair a version-only edit with a functional control. Applied in D-04's dependency-change subtest.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, `[family: guard-on-one-entry-path]` bullets 0.335.5 (REQ-772, line 9), 0.335.17 (REQ-784, line 10) and 0.305.104 (REQ-658, line 80); `[family: commit-preflight-before-side-effect]` bullets 0.303.5 (line 90) and 0.309.2 (REQ-707, line 138).
- REQ-784 Lessons Learned "What didn't" (`do-work/archive/UR-205/REQ-784-release-guard-judges-every-merge-of-a-req.md:310`): identifiers stay unbackticked in Scope-like lines. I kept function and field names unbackticked in Files and P-A-U above.
