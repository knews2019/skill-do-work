# Builder brief for REQ-790 — auto-manifest checks provenance and earlier merges before its dry run

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases.

- Operative name and branch — `worktree-agent-REQ-790-auto-manifest-checks-provenance-before-dry-run`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-790-auto-manifest-checks-provenance-before-dry-run`. The coordinator creates it from main HEAD (after REQ-789 released as 0.335.21) immediately before dispatch. Do not create it yourself.
- Read the current request, including D-01–D-07, Exploration and Scope, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-790-auto-manifest-checks-provenance-before-dry-run.md`. The verbatim source is `do-work/user-requests/UR-208/input.md`; the evidence is findings M1 and M2 in `do-work/runs/work-2026-12-04-091316/REQ-784-review.md`.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/REQ-790-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/REQ-790-progress.log`. Append a `<UTC> <phase> <command>` line (take the time with `date -u`) before and after each command expected to run for more than a minute.
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and your commits.
- Plain shell, git and file edits are enough. No agent-specific tool is needed.

## Read first

1. `CLAUDE.md` and `skills/do-work/crew-members/{general,coding-guardrails,shared-principles,communication-style,testing}.md`.
2. The REQ's Exploration (file:line pointers at main `2031ca3c`) and Scope.
3. Lessons: the bullet tagged `[family: manifest-ownership-vs-edit-content]` in `_dev/primes/lessons-releases.md` (pair a version-only edit with a functional control). In `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, read only the bullets tagged `[family: guard-on-one-entry-path]` dated 0.335.5 (REQ-772), 0.335.17 (REQ-784), 0.305.104 (REQ-658), and the `[family: commit-preflight-before-side-effect]` bullets dated 0.303.5 and 0.309.2. Find them with `grep -nF '[family: guard-on-one-entry-path]'`.
4. The Lessons Learned of archived REQ-784 (`do-work/archive/UR-205/REQ-784-release-guard-judges-every-merge-of-a-req.md`): its What didn't line says Scope and Implementation Summary bullets must write identifiers (function names, field names, flags) without backticks, because the qualify and scope-drift classifiers read every backticked word as a path. Backtick paths only.

## Commit 1 — RED, tests only

All test edits are under `skills/do-work/tools/do-work-cli/internal/finalization/`. Use exactly these names (D-01). Give each new top-level test a leading comment naming the failure it pins (review M1 or M2 of REQ-784).

| Test | File | Subtests (exact `t.Run` names) | At base |
| --- | --- | --- | --- |
| `TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun` (new) | `finalization_auto_manifest_test.go` | `non-hex earlier merge`, `valid-hex earlier merge that names no commit`, `primary_commit provenance with an earlier merge` | FAILS (all three) |
| `TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata` (new) | `finalization_release_guard_test.go` | `version-only package.json edit`, `dependency change in package.json` | passes (D-05) |
| `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine` (existing) | `finalization_release_guard_test.go` | add `valid-hex entry that names no commit` | passes (D-05) |

**Auto-manifest test (D-03).** Table-driven; each subtest builds its own fixture:

- `repositoryRoot, messagePath, releasePath, emitPath := autoManifestFixture(t)`, then `seedMaintainerSuite(t, repositoryRoot)` (adds `suite/modules.tsv` and `skills/do-work/VERSION`, which arms the release guard), then `first := commitTouching(t, repositoryRoot, "_dev/tests/first.sh")` and `last := commitTouching(t, repositoryRoot, "_dev/tests/last.sh")`.
- Arguments: `--auto-manifest REQ-760 --transition complete --terminal-status completed --message-file <messagePath> --provenance <mode> --release-manifest <releasePath> --emit <emitPath>`. For supplied_commit add `--implementation-hash <last>` and `--earlier-merge-hash` with `not-a-hash` or `strings.Repeat("deadbeef", 5)`. For primary_commit add `--earlier-merge-hash <first>` and no implementation hash.
- Assert: `result.Outcome == resultmodel.OutcomeRefused`, exactly one finding, `result.Findings[0].Code == "FINALIZATION-AUTO-INPUT"`; `findingText(result)` contains `earlier_merge_hashes` and the validator's reason (`not a 7-40 lowercase hex`, `does not resolve to a commit`, `primary_commit provenance forbids earlier_merge_hashes`); then `assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)`.
- The code assertion is required: the base refusal RELEASE-WITHOUT-SHIPPED-CHANGE already contains the word earlier_merge_hashes in its hint, so a text-only check would pass the primary_commit row at base.

**Release-metadata test (D-04).** Per subtest: `newFinalizationRepository(t)`, `seedMaintainerSuite`, write and commit `skills/do-work/package.json` as `{"name":"demo","version":"1.0.0","dependencies":{"dep":"1.0.0"}}`. On branch `req-first`, rewrite it (version-only: version 1.0.1, same dependency; functional: version 1.0.1 and dep 2.0.0), commit, check out the main branch (read it first with `rev-parse --abbrev-ref HEAD`, as `mergeBranchTouching` does) and `merge -q --no-ff`. Take that merge as `firstMerge`. Then `lastMerge, _ := mergeBranchTouching(t, repositoryRoot, "req-again", "_dev/tests/last-merge.sh")`. Call `releaseShippedChangeError(repositoryRoot, Manifest{ProvenanceMode: ProvenanceSuppliedCommit, ImplementationHash: lastMerge, EarlierMergeHashes: []string{firstMerge}})`: version-only must return an error containing `RELEASE-WITHOUT-SHIPPED-CHANGE`; the dependency change must return nil.

**Validator subtest (D-06).** Add a `wantReason string` field to the existing case struct. New row: `{name: "valid-hex entry that names no commit", earlier: []string{strings.Repeat("deadbeef", 5)}, wantReason: "does not resolve to a commit"}`. After the existing earlier_merge_hashes check, assert `strings.Contains(err.Error(), testCase.wantReason)` (an empty wantReason always matches, so the other rows are unchanged).

Run the GREEN probe below against the RED commit and save its output: it must fail with the auto-manifest subtests reporting FINALIZATION-PREPARE-REFUSED (RELEASE-SHIPPED-CHANGE-UNVERIFIABLE for both hash rows, RELEASE-WITHOUT-SHIPPED-CHANGE for the primary_commit row). Pre-dispatch reproduced exactly that with `go test -overlay`. Also record that the two coverage tests pass at RED (D-05): this is expected, not a weak test.

## Commit 2 — GREEN, the shared provenance validator (D-02)

- In `finalization_journal.go`, move the whole `switch manifest.ProvenanceMode { ... }` block out of `validateManifest` unchanged into a new function placed right after `validateManifest`:

  ```go
  // validateProvenance is the one check of provenance_mode, implementation_hash and
  // earlier_merge_hashes. validateManifest calls it, and finalize --auto-manifest calls
  // it before its dry run so a bad hash is refused as input, not by the release guard.
  func validateProvenance(repositoryRoot string, manifest Manifest) error {
  	switch manifest.ProvenanceMode {
  	// ... the existing three branches, byte-identical ...
  	}
  	return nil
  }
  ```

  In `validateManifest`, replace the switch with `if err := validateProvenance(repositoryRoot, manifest); err != nil { return err }`, keeping it in the same position (after the commit_paths check, before the release pair checks).
- In `finalization_auto_manifest.go` `handleAutoManifest`, after the draft manifest is built (after the `if options.ReleaseManifest != ""` block that sets ReleaseAt) and before the "Preflight (c)" comment and its dry `prepareManifestJournal`, add `if err := validateProvenance(repositoryRoot, manifest); err != nil { return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-AUTO-INPUT", err.Error()) }`. Keep the later `validateManifest` call where it is: it still needs the filled commit_paths. Do not touch `judgedInputProblem`.
- That is the whole production change (two files, about 25 lines moved, 6 added). Pre-dispatch ran this exact shape under `go test -overlay`: the three named tests and the full `./internal/finalization/...` package passed (51.2 s).

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`: `go test -count=1 ./internal/finalization/...` (about 50–70 s; log it in the progress log), `go vet ./internal/finalization/...`, and `gofmt -l` on the four Scope files (must print nothing). Report package times. If a 30-second per-file budget fails once under load, rerun it once and record both runs.
2. With the worktree as CWD, run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/REQ-790-probe.sh`. It must print `REQ-790 probe PASS (9 named PASS lines, one provenance validator)` in under 30 seconds. Record runtime and output.
3. At the worktree root: `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, `git diff --check main...HEAD`. Confirm `git diff --stat main...HEAD` lists exactly the four Scope files and `git status --short` is clean after both commits.
4. Never run `_dev/tests/maintainer-verify.sh` (the repository gate); the integrator runs it.

Write only the four Scope files and the two main-tree notes above. Commit by exact path (`git add -- <path>`; never `git add -A` or `git commit -a`). Begin both subjects with `[REQ-790]` (RED: `[REQ-790] RED: ...`, GREEN: `[REQ-790] GREEN: ...`) and end both commit messages with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Keep the branch local; never push. Builders in this run are chained by depends_on, so you are the only builder now. Merge, `CHANGELOG.md`, `VERSION` and every other `do-work/` path belong to the integrator; nothing under `/Users/t2/.claude/` is ever edited. Record open choices as D-08 onward and continue unattended; never wait for a person.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — explain each change or write `none`.
- `## Red-green evidence` — the RED probe output (three FINALIZATION-PREPARE-REFUSED rows) and the GREEN PASS lines; state that the two coverage tests passed at RED (D-05).
- `## Verification` — commands, results, runtimes and retries.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the exact branch diff checks.
- `## Decisions` — D-08 onward, DECIDE & STATE or ESCALATE with Value and Risk.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title (for example "Auto-Manifest Refuses a Bad Earlier Merge Before Its Dry Run") and a short "What changes for an installed copy" line: `finalize --auto-manifest` now refuses an invalid `--earlier-merge-hash` or a provenance mismatch as FINALIZATION-AUTO-INPUT naming the field, instead of a release-guard refusal; valid inputs behave as before.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-789 (released 0.335.21) wrapped both dry-run refusals in `finalization_auto_manifest.go` (lines 195 and 209) in `withLifecycleRefusalPaths`. The new early call sits above line 191 and does not touch those wraps. | Confirm both wraps are unchanged in your diff and that `TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths` and `TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths` pass in the full package run. |
| REQ-784 (0.335.17) added `validateEarlierMergeHashes` and the earlier-merge release guard; D-12 there made `validateManifest` the single validator. | The lift keeps one validator: report that the three `validateManifest` callers (manifest reader, journal reader, auto-manifest handler) are unchanged and that the provenance refusal strings exist once in production code (the probe checks this). |
| REQ-788 (0.335.20) changed the publication and request-state link planners, not finalization validation. | None expected; the full finalization package run covers it. |

## Notes for the integrator

- Pre-flight: `REQ-790-preflight-probe.sh` (eight existing tests of the changed functions) passed on main `2031ca3c` in 5.9 s. The coordinator records it with the repository gate via `advance`.
- The GREEN probe failed on untouched main in 0.9 s with `Missing PASS for TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun`, as expected. With the draft fix applied by `GOFLAGS=-overlay=...`, every named PASS line was present; only the structural check failed, because the overlay does not change the files grep reads. Run it via `-- --probe-file` after the merge. Both probes passed the quiet-grep scanner function directly (the repository audit scans tracked files only, and these are untracked until the coordinator commits them).
- The integrator picks the patch version and writes the changelog, its mirror and version metadata.

Return the branch tip, RED and GREEN results, verification, and any decision the integrator needs to resolve.
