# Review: REQ-784 (release guard judges every listed merge of a REQ)

**Approve** — The release guard now reads every listed merge of a REQ by its own first-parent diff, refuses invalid earlier hashes in one shared validator, and keeps single-merge and `primary_commit` behavior unchanged.
Route B | `7c9755f2..42198437` (merge `42198437`)

## What's built
- `Manifest` gains optional `earlier_merge_hashes` (`omitempty`), and `finalize --auto-manifest` gains repeatable `--earlier-merge-hash`.
- `releaseShippedChangeError` checks each listed earlier merge and `implementation_hash` by its own first-parent diff through the existing single-commit readers, so other work between merges never counts.
- `validateManifest` bounds `earlier_merge_hashes` to distinct commits on `implementation_hash`'s first-parent line and refuses the field under `primary_commit`; the two integrator docs describe the field and flag.

## Decisions / risks for you
- None requiring a maintainer call. Decisions D-01 through D-12 are documented in REQ-784 (release guard judges every merge of a REQ) and the builder hand-back. The one minor ordering quirk on `finalize --auto-manifest` (M1) fails closed and never emits an invalid manifest.

## Required Checks (a–f)

- **(a) Entry-path sweep:**
  - Callers of `releaseShippedChangeError`: one production caller at `finalization_prepare.go:154` inside `prepareManifestJournal` (reached by `finalize --manifest` and `FinalizeBound`/`advance` via `prepareBoundJournal` at `finalization_prepare.go:50`, and by `finalize --auto-manifest` dry-runs at `finalization_auto_manifest.go:193` and `:208`).
  - Callers of `validateManifest`: three production callers sharing one validation path (`decodeManifest` at `finalization_journal.go:40`, `readJournal` at `finalization_journal.go:192`, and `handleAutoManifest` at `finalization_auto_manifest.go:200`). Confirmed D-12: `validateManifest` is the single validator; `prepareManifestJournal` does not duplicate it (see M1 on dry-run ordering at `finalization_auto_manifest.go:193` vs `:200`).
  - Places a `Manifest` is built or read:
    1. Manifest file reader `decodeManifest` (`finalization_journal.go:18-44`) decodes with `DisallowUnknownFields()` and calls `validateManifest`; handles manifests with or without `earlier_merge_hashes`.
    2. Auto-manifest builder `handleAutoManifest` (`finalization_auto_manifest.go:179-214`) copies repeatable `--earlier-merge-hash` values into `Manifest.EarlierMergeHashes`, validates via `validateManifest`, marshals with `omitempty`, and re-checks via `prepareManifestJournal` before emitting.
    3. Journal write, resume, and recovery: `prepareManifestJournal` (`finalization_prepare.go:78,206-217`) writes `Journal.Manifest` via `writeJournal` (`finalization_journal.go:123-164`); `readJournal` (`finalization_journal.go:166-216`) decodes with `DisallowUnknownFields()` and runs `validateManifest` (used by resume, `recover-finalization` at `finalization_commands.go:90`, `--discard-journal` at `:146`, `listJournals` at `finalization_journal.go:255`, and peer-journal inspection at `finalization_apply.go:489`). Legacy discovery (`finalization_discovery.go:1525-1545`) builds a `primary_commit` manifest without `earlier_merge_hashes`. Confirmed by overlay test: a pre-REQ-784 journal written without `earlier_merge_hashes` decodes and validates cleanly, and `journalImageDigest` (`finalization_journal.go:218-226`) hashes only file image sets.
    4. Consumers comparing `ImplementationHash`: `finalization_prepare.go:106`, `finalization_apply.go:157-161,184,271,620-626`, and `internal/lifecycleadvance/finalization_gate_test.go:73,291` continue to record and verify `commit:` against `implementation_hash` (the last merge), which is the required provenance behavior.
- **(b) Validation refusals:** Confirmed in `finalization_journal.go:80-82` and `:289-328`, with every refusal naming `earlier_merge_hashes`: off first-parent line (merged side-branch tip and unreachable commit, `:322-324`), duplicate including short vs full form (compared by resolved full hash, `:320-321`), same commit as `implementation_hash` (`:318-319`), non-hex entry (`:309-311`), unresolved commit hash (`:312-315`), and any use under `primary_commit` (`:80-82`). All six requested cases are pinned in `finalization_release_guard_test.go:359-378`.
- **(c) Intervening commits never count (mutation proof):** `releaseJudgedImplementations` (`finalization_release_guard.go:81-94`) yields one single-commit manifest per listed merge plus `implementation_hash`, and `implementationPathsForRelease` (`:126-143`) diffs each by `<hash>^1..<hash>`. Proven with `go test -overlay` replacing the loop with a plain `EarlierMergeHashes[0]^1..ImplementationHash` range diff: `shipped-first-merge-then-maintainer-only`, `all-merges-maintainer-only`, and `single-merge-unchanged` all pass, while `other-work-shipped-between-merges` fails at `finalization_release_guard_test.go:314` (`expected RELEASE-WITHOUT-SHIPPED-CHANGE, got <nil>`).
- **(d) Single-merge and `primary_commit` byte-identical:** `EarlierMergeHashes` uses `json:"earlier_merge_hashes,omitempty"` (`finalization_types.go:47`), so single-merge and `primary_commit` manifests and journals omit the key (verified by overlay test). `validateEarlierMergeHashes` returns `nil` immediately when empty (`finalization_journal.go:290-292`). `releaseJudgedImplementations` returns `[]Manifest{last}` (the manifest itself with `EarlierMergeHashes: nil`, `finalization_release_guard.go:81-94`), and both single-commit reader bodies are unchanged.
- **(e) Doc edits and grep sweep:** `skills/do-work/actions/work-reference.md:730` (Commit & Metadata-Commit Procedure) documents `earlier_merge_hashes`, `--earlier-merge-hash`, and the per-merge first-parent reading; `skills/do-work/actions/work-finalization-reference.md:15` adds `--earlier-merge-hash` to the step 5 flag list. Grep across `skills/`, `docs/`, and `_dev/primes/` for `implementation_hash`, `first-parent`, `RELEASE-WITHOUT-SHIPPED-CHANGE`, `release guard`, `--auto-manifest`, and `supplied_commit` found no other live doc restating the old one-commit rule (only historical `skills/do-work/CHANGELOG.md:1487` from 0.305.31 describes the prior release).
- **(f) Anti-bloat:** Exact 8 Scope files touched (0 unplanned files). Added 2 production helpers (`releaseJudgedImplementations`, `validateEarlierMergeHashes`), 1 CLI flag (`--earlier-merge-hash`), 1 manifest field (`EarlierMergeHashes`) plus 1 options field, 1 test helper (`mergeBranchTouching`), and 3 named tests (D-09). Zero speculative options, unused abstractions, or decorative tests.

## Findings

**Important:**
- None.

**Minor:**
- **M1** (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:193-202`): `handleAutoManifest` runs the first dry-run `prepareManifestJournal` (`:193`, calling `releaseShippedChangeError` at `finalization_prepare.go:154`) before `validateManifest` (`:200`). In a guarded suite repo with `--release-manifest`, a non-hex or unresolved `--earlier-merge-hash` fails inside `git diff-tree` with `FINALIZATION-PREPARE-REFUSED` / `RELEASE-SHIPPED-CHANGE-UNVERIFIABLE: list implementation paths of <value>: exit status 128` instead of `FINALIZATION-AUTO-INPUT` naming `earlier_merge_hashes`, and `--provenance primary_commit --earlier-merge-hash <h>` with a maintainer-only diff surfaces `RELEASE-WITHOUT-SHIPPED-CHANGE` before `primary_commit provenance forbids earlier_merge_hashes`. Validation is never bypassed (any passing dry-run still hits `validateManifest` at `:200`, confirmed by overlay) — `impact-user-visible` -> report only.
- **M2** (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go:169-190`, `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go:359-378`): `TestFinalizeAutoManifestEmitsEarlierMergeHashes` passes one `--earlier-merge-hash` in a fixture without `suite/modules.tsv` and does not run `finalize --manifest` on the emitted file or invalid `--earlier-merge-hash` inputs through `--auto-manifest`. `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine` omits a valid-hex unresolved-commit subtest (`finalization_journal.go:313-315`) and an earlier-merge `package.json` release-metadata-only subtest (both exercised by reviewer overlay) — `impact-negligible` -> report only.

**Nit:**
- None.

## Requirements Checklist

- [x] Release guard counts changes of every listed merge of a REQ up to the supplied last merge — delivered (`finalization_release_guard.go:50-94`)
- [x] Release allowed when any listed merge changes a shipped path other than release metadata — delivered (`finalization_release_guard.go:55-70`)
- [x] Release still refused with `RELEASE-WITHOUT-SHIPPED-CHANGE` (and hints `earlier_merge_hashes`) when no merge changes a shipped path — delivered (`finalization_release_guard.go:72`)
- [x] Intervening commits from other work never count — delivered and mutation-proven (`finalization_release_guard_test.go:292`)
- [x] Archived `commit:` records the supplied last merge — delivered and verified end-to-end (`finalization_apply.go:157,271,620`)
- [x] Single-merge and `primary_commit` behave identically; earlier merges off the first-parent line are refused — delivered (`finalization_types.go:47`, `finalization_journal.go:80-92,289-328`)
- [x] Repeatable `--earlier-merge-hash` on `finalize --auto-manifest` and integrator doc updates — delivered (`finalization_auto_manifest.go:53,64-67`, `work-reference.md:730`, `work-finalization-reference.md:15`)

## Acceptance Testing

**Result: Pass** (stages exercised: Implementation, Integration)
- `cd skills/do-work/tools/do-work-cli && go test -count=1 ./internal/finalization/...` -> `ok github.com/knews2019/skill-do-work/do-work-cli/internal/finalization 66.882s` (exit 0).
- Plain-range mutation overlay (`go test -overlay` diffing `EarlierMergeHashes[0]^1..ImplementationHash`) -> `TestReleaseGuardCountsEveryListedMergeOfTheRequest/other-work-shipped-between-merges` failed with `expected RELEASE-WITHOUT-SHIPPED-CHANGE, got <nil>` while the other three subtests passed.
- End-to-end overlay test (`go test -overlay`, 4.482s): verified full `finalize --auto-manifest` (two `--earlier-merge-hash` flags) -> `finalize --manifest` in a guarded `suite/modules.tsv` repo archiving `commit: <lastMerge>`; verified pre-REQ-784 journal decode under `DisallowUnknownFields` and `omitempty`; verified per-merge `package.json` version-only refusal vs dependency-change acceptance on an earlier merge; reproduced M1 ordering on invalid `--earlier-merge-hash` + `--release-manifest`.

## Suggested Additional Testing

- **Deployment / Live acceptance (unassessed):** Run a real two-merge REQ through the full `work` pipeline (or repository gate `_dev/tests/maintainer-verify.sh` after integration) and confirm `finalize --auto-manifest --earlier-merge-hash <first> --implementation-hash <last>` completes archival with `commit: <last>`.
- **Edge case:** Add a test pinning two `--earlier-merge-hash` flags plus invalid `--earlier-merge-hash` inputs through `finalize --auto-manifest` in a `suite/modules.tsv` fixture, and a valid-hex unresolved commit hash in `validateManifest`.

## Scores (on the record — not the headline)

**Overall: 96%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All 6 acceptance criteria and D-01..D-12 delivered |
| Code Quality | 93% | Clean single-guard/single-validator design; minor dry-run ordering quirk (M1) |
| Test Adequacy | 90% | RED-before-GREEN and mutation-proven guard; minor coverage gaps (M2) |
| Scope | 100% | Exact 8 Scope files, zero bloat, all decisions recorded |
| Risk | Low | Fails closed on all paths; no regression risk |
| Acceptance | Pass | Implementation and Integration stages verified |

## Follow-ups created
- None (2 findings report only)

---

## Review

**Overall: 96%** | 2026-12-04T09:42:58Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 93% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None

**Minor findings:**
- M1 (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go:193-202`): `handleAutoManifest` runs dry-run `prepareManifestJournal` (and `releaseShippedChangeError`) before `validateManifest`, so an invalid `--earlier-merge-hash` with `--release-manifest` in a guarded repo fails closed with `RELEASE-SHIPPED-CHANGE-UNVERIFIABLE` or `RELEASE-WITHOUT-SHIPPED-CHANGE` instead of `FINALIZATION-AUTO-INPUT` naming `earlier_merge_hashes` — `impact-user-visible` -> report only
- M2 (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go:169-190`, `finalization_release_guard_test.go:359-378`): auto-manifest test passes one `--earlier-merge-hash` without `suite/modules.tsv` or `finalize --manifest` round-trip, and validation test omits an unresolved-hex subtest and an earlier-merge `package.json` metadata-only subtest — `impact-negligible` -> report only

**Acceptance:** Pass — Implementation and Integration verified (`go test -count=1 ./internal/finalization/...` ok in 66.882s; plain-range mutation overlay killed `other-work-shipped-between-merges`; e2e guarded auto-manifest -> finalize overlay passed)
**Entry-path sweep:** 1 `releaseShippedChangeError` caller (`finalization_prepare.go:154`), 3 `validateManifest` callers (`decodeManifest`, `readJournal`, `handleAutoManifest`), single validation path confirmed (D-12), all `Manifest` builders/readers and pre-REQ-784 journals (`DisallowUnknownFields` + `omitempty`) verified
**Anti-bloat:** 8/8 Scope files, 2 production helpers, 1 CLI flag, 1 manifest field, 1 test helper, 3 named tests; 0 decorative tests or unrequested options
**Restatement sweep:** nothing redefined (not wave end)
**Suggested testing:** 2 items
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
