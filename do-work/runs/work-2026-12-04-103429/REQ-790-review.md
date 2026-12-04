# Review: REQ-790 (auto-manifest checks provenance before its dry run)

**Approve** — `finalize --auto-manifest` now validates provenance and earlier merges before its dry run through one shared function, and all three requested tests pass.
Route B | `6c3dc20e..dd364ee9` (RED `dc7a61dc`, GREEN `291173bc`, merge `dd364ee9`)

## What's built
- `validateProvenance` in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go:92-115` holds the provenance switch moved unchanged out of `validateManifest`.
- `handleAutoManifest` in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:191-193` calls `validateProvenance` before the first dry run and refuses bad inputs as `FINALIZATION-AUTO-INPUT`.
- Three tests cover the guarded auto-manifest refusal, the valid-hex unresolved-commit branch, and a version-only `package.json` edit in a listed earlier merge with a functional control.

## Decisions / risks for you
- None. Decisions D-01 through D-08 in REQ-790 (auto-manifest checks provenance before its dry run) and the builder hand-back are clear and reversible. Running `validateProvenance` before the dry run also moves unknown `provenance_mode` and bad `implementation_hash` inputs to `FINALIZATION-AUTO-INPUT`, and no caller or doc depended on the old codes.

## Required Checks (a–f)

- **(a) One provenance validator:** Confirmed. `validateProvenance` (`finalization_journal.go:92-115`) is the only provenance switch in production code under `skills/do-work/tools/do-work-cli/`. `validateManifest` calls it at `finalization_journal.go:75`, and `handleAutoManifest` calls it at `finalization_auto_manifest.go:191`. `validateSuppliedCommit` (`finalization_journal.go:285`) and `validateEarlierMergeHashes` (`finalization_journal.go:299`) have no other callers. `judgedInputProblem` (`finalization_auto_manifest.go:80-104`) is unchanged and checks flag presence only.
- **(b) Entry-path sweep:** Every entry path reaches `validateProvenance` with identical messages:
  1. Manual `finalize --manifest`: `handleFinalize` (`finalization_commands.go:42`) -> `prepareJournal` (`finalization_prepare.go:76`) -> `prepareBoundJournal` (`:81`) -> `decodeManifest` (`finalization_journal.go:40`) -> `validateManifest` (`:75`) -> `validateProvenance`.
  2. `advance --finalization-manifest`: `internal/lifecycleadvance/finalization_gate.go:35` -> `FinalizeBound` (`finalization_commands.go:54`) -> `prepareBoundJournal` (`finalization_prepare.go:81`) -> `decodeManifest` -> `validateManifest` -> `validateProvenance`.
  3. `finalize --auto-manifest`: `handleFinalize` (`finalization_commands.go:36`) -> `handleAutoManifest` (`finalization_auto_manifest.go:191`) calls `validateProvenance` early, then calls `validateManifest` (`:203`) after the dry run fills `commit_paths`.
  4. Journal resume and recovery via `readJournal` (`finalization_journal.go:202`) -> `validateManifest` -> `validateProvenance`: reached by `prepareManifestJournal` (`finalization_prepare.go:119`), `listJournals` (`finalization_journal.go:265`), `handleRecoverFinalization` (`finalization_commands.go:79,91`, also invoked by `internal/lifecycleadvance/recovery_commands.go:49`), `discardPreparedJournal` (`finalization_commands.go:147`), and peer-journal inspection (`finalization_apply.go:491-493`).
  5. Legacy discovery (`finalization_discovery.go:1525-1545`) constructs a `primary_commit` manifest in memory with empty hashes.
  - **Double-check judgment on `--auto-manifest`:** Not a problem. `validateProvenance` is purely read-only (in-memory checks for `primary_commit`, and a few local `git rev-parse`/`merge-base`/`rev-list` calls for `supplied_commit`). Keeping `validateProvenance` inside `validateManifest` guarantees no caller of `validateManifest` can skip provenance, which is safer than adding a skip flag to save milliseconds on a once-per-REQ command.
- **(c) Red-green proof and test precision:** Confirmed.
  - `TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun` (`finalization_auto_manifest_test.go:196-228`, RED commit `dc7a61dc`) pins REQ-784 (release guard judges every merge of a REQ) review finding M1 in a `suite/modules.tsv` fixture with `--release-manifest`. All three subtests (`non-hex earlier merge`, `valid-hex earlier merge that names no commit`, `primary_commit provenance with an earlier merge`) failed at base with `FINALIZATION-PREPARE-REFUSED` and now pass with one `FINALIZATION-AUTO-INPUT` finding naming `earlier_merge_hashes` and the exact reason, plus `assertNothingWritten`.
  - `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine` (`finalization_release_guard_test.go:356-386`) adds the `"valid-hex entry that names no commit"` row and a `wantReason` assertion (`"does not resolve to a commit"`), pinning `finalization_journal.go:324`. It is a coverage test that passes at base (D-05).
  - `TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata` (`finalization_release_guard_test.go:392-429`) pairs a version-only `skills/do-work/package.json` edit in an earlier merge (refused `RELEASE-WITHOUT-SHIPPED-CHANGE`) with a dependency-change control (accepted). It is a coverage test that passes at base (D-05).
- **(d) REQ-789 integration seam:** Confirmed. The diff for `finalization_auto_manifest.go` adds only lines 191-193. Both `withLifecycleRefusalPaths` wraps from REQ-789 (closing finalization names and accepts listed dirty linking documents) remain intact at lines 198 and 212, and both REQ-789 tests pass.
- **(e) Behavior widening:** Confirmed safe. `git grep -n "RELEASE-SHIPPED-CHANGE-UNVERIFIABLE\|FINALIZATION-PREPARE-REFUSED" skills/ _dev/` matches only the finalization implementation (`finalization_auto_manifest.go:170,198,212`, `finalization_release_guard.go:31,39,53,59`), the REQ-789 dirty-doc test (`finalization_closure_links_test.go:225`), and two test comments (`finalization_auto_manifest_test.go:195`, `finalization_release_guard_test.go:28`). No caller, action, script, or doc depended on the old codes for bad provenance inputs.
- **(f) Anti-bloat:** Zero bloat. 4/4 declared Scope files touched, 1 named production helper (`validateProvenance`), 0 new CLI flags/options/manifest fields, 0 new test helpers, 3 named tests, and 0 decorative tests.

## Restatement Sweep (Wave End: REQ-788, REQ-789, REQ-790)

- **Topic 1 (how `finalize --auto-manifest` validates a manifest or earlier merges):** none. Checked `skills/do-work/actions/work-finalization-reference.md:15`, `skills/do-work/actions/work-reference.md:730`, and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:197`. None states the old ordering or refusal codes.
- **Topic 2 (which record moves rewrite links — REQ-788, clarify answers and the defer gate rewrite links to moved records, 0.335.20):** 2 stale sentences found:
  - `_dev/primes/prime-releases.md:13`: says "Since 0.335.18 a lifecycle move (closing a UR included) rewrites relative and own-blob-URL links to the moved records in its own commit; any other move of a linked file → sweep canonical history links in the same change". Fix: include publication moves (clarify/stakeholder answers and gate deferrals, since 0.335.20) alongside lifecycle moves, reserving the manual sweep for moves outside those commands. Recorded as F1.
  - `skills/do-work/actions/stakeholder-answers.md:88`: says "`answer --commit` invocation stages only its declared paths". A terminal archive move now also stages rewritten linking documents and a refreshed `do-work/lessons-index.md` that the planner appends. Fix: change "its declared paths" to "its planned targets" to match "Verify the JSON target list" in the next sentence. Recorded as F2.
- **Topic 3 (when a closing finalization refuses a dirty document — REQ-789, closing finalization names and accepts listed dirty linking documents, 0.335.21):** none. `_dev/primes/lessons-releases.md:11` was already updated for 0.335.21 (REQ-789), and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:107`, `work-finalization-reference.md:14-15`, and `work-reference.md:730` are accurate.

## Findings

**Important:**
- None.

**Minor:**
- **F1** (`_dev/primes/prime-releases.md:13`): Restatement sweep (Topic 2). The `canonical-link-outlives-its-target` trap bullet names only lifecycle moves (0.335.18) as rewriting links and puts every other move on the manual-sweep path, omitting the publication moves (clarify/stakeholder answers and gate deferrals) covered since 0.335.20 by REQ-788 (clarify answers and the defer gate rewrite links to moved records). Update the bullet to include publication moves. — `impact-negligible` -> report only
- **F2** (`skills/do-work/actions/stakeholder-answers.md:88`): Restatement sweep (Topic 2). Step 7 says `answer --commit` stages "only its declared paths", while since 0.335.20 (REQ-788, clarify answers and the defer gate rewrite links to moved records) a terminal archive move also stages planner-added link rewrites and `do-work/lessons-index.md`. Change "its declared paths" to "its planned targets". — `impact-negligible` -> report only
- **F3** (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go:196-228`): `TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun` pins the three earlier-merge and `primary_commit` cases, but does not directly test an unknown `--provenance` or bad `--implementation-hash` through `--auto-manifest` in the guarded fixture (both share the same `validateProvenance` switch). — `impact-negligible` -> report only

**Nit:**
- None.

## Requirements Checklist

- [x] Provenance switch lifted into one shared function called by `validateManifest` and `handleAutoManifest` before the first dry run, with no copied check — delivered (`finalization_journal.go:75,92-115`, `finalization_auto_manifest.go:191-193`)
- [x] Early refusal returns `FINALIZATION-AUTO-INPUT` with the validator's message — delivered (`finalization_auto_manifest.go:191-193`)
- [x] Validator subtest for a valid-hex `earlier_merge_hashes` entry naming no commit — delivered (`finalization_release_guard_test.go:369,379-384`)
- [x] Release-guard test refusing a version-only `package.json` edit in an earlier merge with `RELEASE-WITHOUT-SHIPPED-CHANGE` — delivered (`finalization_release_guard_test.go:392-429`)
- [x] Guarded auto-manifest test with `suite/modules.tsv` and `--release-manifest` refusing an invalid `--earlier-merge-hash` with `FINALIZATION-AUTO-INPUT` and writing nothing — delivered (`finalization_auto_manifest_test.go:196-228`)

## Acceptance Testing

**Result: Pass** (stages exercised: Implementation, Integration)
- `cd skills/do-work/tools/do-work-cli && go test -v -count=1 -run 'TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun|TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine|TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata|TestFinalizeAutoManifestEmitsEarlierMergeHashes|TestClosingFinalization' ./internal/finalization/` -> PASS (all named tests and subtests, 5.359s, exit 0).
- `cd skills/do-work/tools/do-work-cli && go test -count=1 ./internal/finalization/... && go vet ./internal/finalization/...` -> PASS (`ok`, 69.886s, exit 0).
- Verified `git show --stat dc7a61dc` (RED test-only commit) and `git show --stat 291173bc` (GREEN production-only commit), and confirmed `git diff 291173bc..dd364ee9 -- skills/do-work/tools/do-work-cli/` is empty.

## Suggested Additional Testing

- **Deployment / Live acceptance (unassessed):** Run `_dev/tests/maintainer-verify.sh` and the selected heavy lanes at merge `dd364ee9` to confirm the full suite and installed skill copy pass.
- **Edge case:** Optional future coverage for unknown `--provenance` and bad `--implementation-hash` through `finalize --auto-manifest` in the guarded fixture (F3).

## Scores (on the record — not the headline)

**Overall: 98%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All 5 acceptance criteria, D-01..D-08, and P-A-U checkboxes delivered |
| Code Quality | 98% | One provenance validator (`finalization_journal.go:92`), 3-line call (`finalization_auto_manifest.go:191`), REQ-789 wraps untouched |
| Test Adequacy | 96% | Honest RED-before-GREEN for M1, exact branch pin for unresolved hex, functional control for metadata edit; minor widened-case gap (F3) |
| Scope | 100% | Exact 4/4 declared Scope files, zero bloat |
| Risk | Low | Fails closed earlier with clearer input code; full package green |
| Acceptance | Pass | Implementation and Integration stages verified |

## Follow-ups created
- None (3 findings report only)

---

## Review

**Overall: 98%** | 2026-12-04T11:46:10Z | **Verdict:** Approve

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 98% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None

**Minor findings:**
- F1 (`_dev/primes/prime-releases.md:13`): `canonical-link-outlives-its-target` trap bullet names only lifecycle moves (0.335.18) and omits publication moves (clarify/stakeholder answers and gate deferrals) covered since 0.335.20 by REQ-788 (clarify answers and the defer gate rewrite links to moved records) — `impact-negligible` -> report only
- F2 (`skills/do-work/actions/stakeholder-answers.md:88`): Step 7 says `answer --commit` stages "only its declared paths" instead of "its planned targets" (planner-added link rewrites and `do-work/lessons-index.md` since 0.335.20, REQ-788: clarify answers and the defer gate rewrite links to moved records) — `impact-negligible` -> report only
- F3 (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go:196-228`): `TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun` does not directly assert unknown `--provenance` or bad `--implementation-hash` in the guarded fixture — `impact-negligible` -> report only

**Acceptance:** Pass — Implementation and Integration verified (`go test -count=1 ./internal/finalization/...` ok in 69.886s, `go vet` clean, targeted tests and REQ-789 seam tests pass)
**Restatement sweep:** redefined `finalize --auto-manifest` pre-dry-run provenance refusal (Topic 1 clean); unread for the sweep: REQ-788 (clarify and defer-gate link rewrites), REQ-789 (closing finalization dirty-doc acceptance) — wave-end sweep checked both: F1 and F2 found for REQ-788, REQ-789 clean
**Suggested testing:** 2 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
