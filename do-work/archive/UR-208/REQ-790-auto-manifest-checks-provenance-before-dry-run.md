---
id: REQ-790
title: 'Auto-manifest checks provenance and earlier merges before its dry run'
status: completed
created_at: 2026-12-04T10:36:00Z
user_request: UR-208
addendum_to: REQ-784
related: [REQ-788, REQ-789]
depends_on: [REQ-789]
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
required_lessons: [_dev/primes/lessons-releases.md#manifest-ownership-vs-edit-content]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go]
claimed_at: 2026-12-04T11:27:28Z
route: B
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-04T11:30:28Z
  basis:
    - Route B
    - 4-file write set
    - 4 acceptance criteria
dispatch_at: 2026-12-04T11:33:26Z
builder_handback_at: 2026-12-04T11:37:36Z
integration_at: 2026-12-04T11:37:51Z
review_at: 2026-12-04T11:46:10Z
kb_status: pending
commit: dd364ee9c6c09692289d47cd03c7409a1b4d3374
heavy_verified_at: 2026-12-04T11:46:38Z
heavy_verified_revision: dd364ee9c6c09692289d47cd03c7409a1b4d3374
completed_at: 2026-12-04T11:47:07Z
release_at: 2026-12-04T11:47:07Z
---
# Auto-Manifest Checks Provenance and Earlier Merges Before Its Dry Run

## What

`finalize --auto-manifest` must refuse a bad `--earlier-merge-hash` (or a provenance mismatch) with `FINALIZATION-AUTO-INPUT` naming `earlier_merge_hashes`, not with a release-guard refusal from its dry run. The fix moves the provenance check in front of the dry run through one shared function, and adds the three tests the REQ-784 review (release guard judges every merge of a REQ) found missing.

## Prior Implementation

REQ-784 (release guard judges every merge of a REQ), archived at `do-work/archive/UR-205/REQ-784-release-guard-judges-every-merge-of-a-req.md`, merged as `42198437` and released as 0.335.17. It added the optional manifest field `earlier_merge_hashes`, the repeatable `finalize --auto-manifest --earlier-merge-hash` flag, and `validateEarlierMergeHashes` (7 to 40 lowercase hex, resolves to a commit, not `implementation_hash`, listed once, on the first-parent line of `implementation_hash`; refused under `primary_commit`). The release guard reads each listed merge by its own first-parent diff. Its decision D-12 kept one validator, `validateManifest`, for both the manifest reader and the auto-manifest handler. Its tests: `TestReleaseGuardCountsEveryListedMergeOfTheRequest` and `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine` in `finalization_release_guard_test.go`, and `TestFinalizeAutoManifestEmitsEarlierMergeHashes` in `finalization_auto_manifest_test.go`.

## Context

Verified at capture against `main` at `8e684fdb`, all under `skills/do-work/tools/do-work-cli/internal/finalization/`:

- `finalization_auto_manifest.go:193`: `handleAutoManifest` runs the dry `prepareManifestJournal` first. With a release manifest, that reaches `releaseShippedChangeError` (`finalization_prepare.go:154`). `validateManifest` runs only after it, at `finalization_auto_manifest.go:200`. So in a repository with `suite/modules.tsv`, a non-hex or unresolved `--earlier-merge-hash` fails in `git diff-tree` as `FINALIZATION-PREPARE-REFUSED` / `RELEASE-SHIPPED-CHANGE-UNVERIFIABLE`, and `--provenance primary_commit --earlier-merge-hash <h>` with a maintainer-only diff fails as `RELEASE-WITHOUT-SHIPPED-CHANGE` before the "primary_commit provenance forbids earlier_merge_hashes" check. Validation is never bypassed: any dry run that passes still meets `validateManifest`. Only the refusal code and message are wrong.
- The whole `validateManifest` cannot move before the dry run, because `commit_paths` is filled from the dry run's required paths (`finalization_auto_manifest.go:197`) and `validateManifest` refuses an empty `commit_paths`.
- `finalization_journal.go:75-95` is the provenance switch inside `validateManifest`: `primary_commit` forbids `implementation_hash` and `earlier_merge_hashes`; `supplied_commit` checks the hash shape, calls `validateSuppliedCommit` (`:275`) and `validateEarlierMergeHashes` (`:289`).
- `finalization_journal.go:314` is the "does not resolve to a commit" refusal for a valid-hex earlier merge that names no commit. No test reaches it: the subtests at `finalization_release_guard_test.go:361-366` cover side-branch, unreachable, same-as-implementation, duplicate, non-hex and `primary_commit`.
- The release-metadata-only case (`package.json` with only the version changed) is tested only for a single commit (`finalization_release_guard_test.go:177-180`), never for an earlier merge.
- `TestFinalizeAutoManifestEmitsEarlierMergeHashes` (`finalization_auto_manifest_test.go:169`) uses `autoManifestFixture`, which has no `suite/modules.tsv`, so the release guard never runs there and the M1 ordering is invisible to it.

## Detailed Requirements

- Lift the provenance switch out of `validateManifest` into one function (for example `validateProvenance`). `validateManifest` calls it, and `handleAutoManifest` calls it before the first dry `prepareManifestJournal`. There stays one validation path for provenance and earlier merges; do not copy any check.
- A refusal from that early call is `FINALIZATION-AUTO-INPUT` with the validator's message, so a bad earlier merge names `earlier_merge_hashes` and a `primary_commit` mismatch names the forbidden field.
- Add a subtest to `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine` for a valid-hex `earlier_merge_hashes` entry that names no commit; it must refuse naming `earlier_merge_hashes`.
- Add a release-guard test where the only shipped-root change in a listed earlier merge is a release-metadata-only `package.json` edit (version only) and the last merge changes only maintainer files; the release must be refused with `RELEASE-WITHOUT-SHIPPED-CHANGE`, the same answer the single-commit case gives today.
- Add an auto-manifest test in a fixture with `suite/modules.tsv` and `--release-manifest`: an invalid `--earlier-merge-hash` must refuse with `FINALIZATION-AUTO-INPUT` naming `earlier_merge_hashes`, and nothing is written (no journal, no emitted manifest).

## Red-Green Proof

**RED prompt/case:** In a test repository that declares a versioned module in `suite/modules.tsv`, run `finalize --auto-manifest` with `--provenance supplied_commit`, a valid `--implementation-hash`, `--earlier-merge-hash not-a-hash` (and once with a valid-hex hash that names no commit), and `--release-manifest`.
**Why RED now:** the dry run reaches the release guard first, so the refusal is `FINALIZATION-PREPARE-REFUSED` carrying `RELEASE-SHIPPED-CHANGE-UNVERIFIABLE`, and the text does not name `earlier_merge_hashes`.
**GREEN when:** the new auto-manifest test sees `FINALIZATION-AUTO-INPUT` naming `earlier_merge_hashes` and no journal or emitted file. The two new validator and guard tests pass as described above, and every existing test in `internal/finalization` still passes.
**Validation:** Inferred during capture

## Constraints

- One provenance validator for both entry paths (lesson family `guard-on-one-entry-path`). The early call and `validateManifest` must call the same function.
- Do not move the whole `validateManifest` before the dry run; `commit_paths` does not exist yet at that point.
- Leave `judgedInputProblem` (flag presence checks) as it is; its comment already leaves hash checks to the validator.

## Dependencies

`depends_on: [REQ-789]` (a closing finalization names every dirty linking document and accepts the ones it commits). Both REQs edit `finalization_auto_manifest.go`, around the same dry-run refusal at lines 193-196, and the requester asked for a dependency edge exactly when the write sets share a file. REQ-789 itself depends on REQ-788 (clarify and the defer gate rewrite links to moved records), so this REQ runs third in that chain.

## Builder Guidance

- Capture decision (addendum): this REQ carries `addendum_to: REQ-784` because it corrects REQ-784's own validation order and fills its test gaps, which is the review-remediation use of that field.
- Capture decision (dependency): `actions/capture-reference.md` says shared files alone never imply an edge. The edge is here because the requester explicitly asked for serial ordering whenever this REQ and REQ-789 edit the same file, which counts as requested serial ordering. To drop it, remove `depends_on`; nothing else in this REQ needs REQ-789's output.
- Capture decision (one REQ): the two parts (validation order and three tests) are one root cause, the missing pre-dry-run provenance check, plus the tests that pin it, so they stay in one REQ.
- Capture decision (fold-first): no queued REQ shares this root cause. REQ-788 and REQ-789 are about link rewrites on record moves, not provenance validation.
- Capture decision (effort): `effort-substantive` because the work spans four files and needs a new guarded fixture in the auto-manifest tests. `TestFinalizeAutoManifestRefusesAStaleReleaseVersionBeforeWriting` (`finalization_auto_manifest_test.go:151`) is the nearest release-manifest pattern; `assertNothingWritten` covers the no-write check.
- The review also noted that the auto-manifest emit test does not run `finalize --manifest` on the emitted file. That round trip is optional; add it only if it fits the new fixture cheaply.

## Required Lessons — Dropped for Budget

Claim-time refresh (pre-dispatch, 2026-12-04): the captured entry `_dev/primes/lessons-releases.md#manifest-ownership-vs-edit-content` (one bullet, `slugged: full`) is kept and read. Two matching rows are dropped because they are `slugged: partial` and over the 2000-token budget, so they cannot be narrowed:

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 29262 tokens — matched families `guard-on-one-entry-path` (the REQ-772 and REQ-784 entries: give the same answer as the other entry path by calling its helper; REQ-658: auto-manifest runs the real planner dry) and `commit-preflight-before-side-effect` (a refusal the later step can hit must move into the earlier check; the 0.303.5 entry: split caller-input validation into a function that does no I/O beyond reads and call it from both paths).
- `_dev/primes/lessons-shell-commands.md` — 9341 tokens — matched family `guard-on-one-entry-path` by name only; its bullets are about shell guards, not this Go path.

Pre-dispatch read the matching bullets of the first file by grep (lines 9-11, 72, 79-80, 90, 138 at main `2031ca3c`) and quotes them in the builder brief.

## Full Context

See `do-work/user-requests/UR-208/input.md` for complete verbatim input. Source evidence: `do-work/runs/work-2026-12-04-091316/REQ-784-review.md` findings M1 and M2.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Follow D-01 to D-07 as written. RED: append the two pre-dispatch draft tests into the Scope test files with M1/M2 comments, add the validator row with wantReason. GREEN: apply the pre-dispatch journal and auto-manifest diffs.
- [x] **[APPLY]:** Done as planned in two commits (RED dc7a61dc, GREEN 291173bc). The switch body is unchanged; the new call sits at finalization_auto_manifest.go:191, above the first dry prepareManifestJournal; validateManifest stays at :203.
- [x] **[UNIFY]:** git diff --stat main...HEAD lists only the four Scope files; git diff --check is clean; status empty; every hunk read; no debug prints or stray files; judgedInputProblem untouched.
*Source: F3: M1 and M2 from the REQ-784 review: provenance is checked after the auto-manifest dry run, and three tests are missing.*

---

## Triage

**Route: B** - Medium

**Reasoning:** The outcome and the code location are clear (lift the provenance switch, call it before the dry run, add three tests), but the guarded auto-manifest fixture and the earlier-merge release-metadata fixture need the existing test patterns. Pre-dispatch reproduced the RED and proved a draft GREEN with `go test -overlay`, so no plan is needed.

**Planning:** Not required

## Open Questions

None at capture. Pre-dispatch choices are recorded below as DECIDE & STATE decisions.

- [~] Exact test names → **D-01**: Builder chose: `TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun` (new, `finalization_auto_manifest_test.go`; subtests "non-hex earlier merge", "valid-hex earlier merge that names no commit", "primary_commit provenance with an earlier merge"), `TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata` (new, `finalization_release_guard_test.go`; subtests "version-only package.json edit", "dependency change in package.json"), and the new subtest "valid-hex entry that names no commit" in the existing `TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine`. Reasoning: the GREEN probe names them, so they are fixed before dispatch. Value: the probe and the brief agree. Risk: none; renaming needs a matching probe edit.
- [~] Where the shared function lives and where the early call goes → **D-02**: Builder chose: `validateProvenance(repositoryRoot string, manifest Manifest) error` in `finalization_journal.go`, directly after `validateManifest`, holding the whole provenance switch (primary_commit, supplied_commit and the default refusal) unchanged; `validateManifest` calls it where the switch was; `handleAutoManifest` calls it right after the draft manifest is built and before the "Preflight (c)" dry `prepareManifestJournal`, refusing with `FINALIZATION-AUTO-INPUT` and `err.Error()`. Reasoning: the switch reads only provenance fields, so it runs before `commit_paths` exists; one function, two callers (lesson family guard-on-one-entry-path). Value: correct refusal code with no copied check. Risk: none; `validateManifest` still runs it after the dry run, so no input path loses a check.
- [~] Cases in the auto-manifest test → **D-03**: Builder chose: three subtests (non-hex, valid hex naming no commit, and `--provenance primary_commit` with an `--earlier-merge-hash`), each asserting exactly one finding with code `FINALIZATION-AUTO-INPUT`, the text `earlier_merge_hashes` plus the validator's own reason, and `assertNothingWritten`. Reasoning: the What section names both the bad hash and the primary_commit mismatch; the RELEASE-WITHOUT-SHIPPED-CHANGE message already contains the word earlier_merge_hashes, so the code assertion is what makes the primary_commit case RED at base. Value: pins M1 for every shape the review named. Risk: none.
- [~] Shape of the release-metadata test → **D-04**: Builder chose: a new top-level test with a functional control: the earlier merge edits a seeded `skills/do-work/package.json` version-only (refused with RELEASE-WITHOUT-SHIPPED-CHANGE) or also changes a dependency (accepted); the last merge adds only `_dev/tests/last-merge.sh`. Reasoning: required lesson manifest-ownership-vs-edit-content says pair a version-only edit with a functional control, so a guard that skipped earlier merges entirely cannot pass. Value: the test fails if the per-merge metadata reader is bypassed in either direction. Risk: none.
- [~] RED scope → **D-05**: Builder chose: the RED commit holds all three test changes, but only the auto-manifest test fails at base. The validator subtest and the release-metadata test pin behavior REQ-784 already shipped (review M2 is a coverage gap, not a defect); pre-dispatch confirmed both pass at base with `go test -overlay`. Reasoning: honest red-green; the M1 fix is the only behavior change. Value: the hand-back cannot claim RED for coverage tests. Risk: none.
- [~] Precision of the new validator subtest → **D-06**: Builder chose: add an optional `wantReason string` field to the subtest table, set only on the new row to "does not resolve to a commit", and assert it when non-empty. Reasoning: the existing loop checks only the word earlier_merge_hashes, which the non-hex branch also prints, so without it the row would not prove it reaches the unresolved-commit branch (`finalization_journal.go:313-315`). Value: pins that exact branch. Risk: none.
- [~] Optional round trip (`finalize --manifest` on the emitted file in the guarded fixture) → **D-07**: Builder chose: skip it. Reasoning: the new guarded fixture refuses before emitting, and a successful guarded emit needs a release manifest owned by the suite's module, which the REQ-760 fixture does not have; the REQ makes it optional ("only if it fits cheaply"). Value: no new fixture. Risk: low; `TestFinalizeAutoManifestEmitsAManifestFinalizeAccepts` already pins the unguarded round trip.

<!-- D-XX counter: last used D-10. Next decision: D-11. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

All paths are under `skills/do-work/tools/do-work-cli/internal/finalization/` at main `2031ca3c` (REQ-789 released as 0.335.21; its only edits to the auto-manifest handler are the two `withLifecycleRefusalPaths` wraps at `finalization_auto_manifest.go:195` and `:209`, and its line numbers did not shift the REQ's capture-time pointers).

- `finalization_auto_manifest.go:179-189` builds the draft manifest (provenance, implementation hash and earlier merge hashes are copied from the flags). `:191-196` is "Preflight (c)", the first dry `prepareManifestJournal`; `:200-202` is the only `validateManifest` call in this handler. The early provenance call goes between `:189` and `:191`.
- `finalization_prepare.go:178-199`: with a release manifest, the dry run adopts payloads and then calls `releaseShippedChangeError` at `:196`; that is where the M1 refusal comes from.
- `finalization_release_guard.go:50-73`: the guard walks `releaseJudgedImplementations` (`:81-94`, earlier merges first) and `implementationPathsForRelease` runs `git diff-tree` on each hash (`:126-165`); a non-commit hash fails there as RELEASE-SHIPPED-CHANGE-UNVERIFIABLE. Under primary_commit with no commit paths the guard sees no shipped path and refuses RELEASE-WITHOUT-SHIPPED-CHANGE, whose text already contains the word earlier_merge_hashes (so a test must assert the finding code, D-03).
- `finalization_journal.go:46-104` is `validateManifest`; the provenance switch is `:75-95`. It reads only `ProvenanceMode`, `ImplementationHash` and `EarlierMergeHashes`, and calls `validateSuppliedCommit` (`:275-283`) and `validateEarlierMergeHashes` (`:289-328`). The release-pair checks `:96-103` stay in `validateManifest`.
- Callers of `validateManifest` (all keep working unchanged): `decodeManifest` (`finalization_journal.go:40`), `readJournal` (`:192`), `handleAutoManifest` (`finalization_auto_manifest.go:200`).
- Test helpers: `autoManifestFixture`, `runAutoManifest`, `assertNothingWritten` and `findingText` (`finalization_auto_manifest_test.go:18-66`); `seedMaintainerSuite`, `commitTouching`, `mergeBranchTouching` (`finalization_release_guard_test.go:12-36`, `:269-280`); `seedPlannedReleaseFinalization` (`finalization_req499_test.go:639`). The validator test table is `finalization_release_guard_test.go:353-378`; the package.json single-commit pattern is `TestReleaseGuardDistinguishesFunctionalManifestEdits` (`:177-227`).
- Pre-dispatch proof with `go test -overlay` (no tree writes): at base the three auto-manifest subtests fail with FINALIZATION-PREPARE-REFUSED (RELEASE-SHIPPED-CHANGE-UNVERIFIABLE twice, RELEASE-WITHOUT-SHIPPED-CHANGE once), which reproduces review M1; the validator subtest and the release-metadata test pass at base (D-05). With the D-02 draft fix all three named tests pass and `go test -count=1 ./internal/finalization/...` passes (51.2 s).
- Prior work on these files: REQ-658 (finalize --auto-manifest, `09e6f186`, `e09c25d8`), REQ-784 (`aebae4e4`, `7a042b7c`), REQ-789 (`66f82722`). Their Lessons Learned are read; REQ-784's says Scope and Implementation Summary lines should write identifiers without backticks, because the classifiers read backticked words as paths.

*Explored by the pre-dispatch agent (no subagent; the run forbids them)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go` (modify) — lift the provenance switch into validateProvenance, called from validateManifest
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modify) — call validateProvenance before the first dry run, refusing as FINALIZATION-AUTO-INPUT
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modify) — new guarded auto-manifest refusal test
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go` (modify) — unresolved-hex validator subtest and the earlier-merge release-metadata test

**Files I will NOT touch:** finalization_prepare.go, finalization_release_guard.go, finalization_types.go, any action doc, VERSION, CHANGELOG.md, judgedInputProblem.

**Acceptance criteria (restated from REQ):**
- [ ] The provenance switch lives in one function; validateManifest calls it, and handleAutoManifest calls it before the first dry prepareManifestJournal; no check is copied.
- [ ] A refusal from the early call is FINALIZATION-AUTO-INPUT with the validator's message, naming earlier_merge_hashes for a bad earlier merge and the forbidden field for a primary_commit mismatch.
- [ ] The validator test gains a subtest for a valid-hex earlier merge that names no commit, refused naming earlier_merge_hashes.
- [ ] A release-guard test refuses with RELEASE-WITHOUT-SHIPPED-CHANGE when the only shipped-root change of a listed earlier merge is a version-only package.json edit and the last merge is maintainer-only.
- [ ] A guarded auto-manifest test with suite/modules.tsv and a release manifest refuses an invalid earlier merge hash with FINALIZATION-AUTO-INPUT naming earlier_merge_hashes, and writes nothing.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `2031ca3c` (main HEAD, the REQ-790 claim commit, after REQ-789 released as 0.335.21); only the claimed working file, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-103429/REQ-790-preflight-probe.sh`, 5.9s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (161s) at `e86f3dde` (REQ-789's merge, run by its integrator from `.git/work-run-2026-12-04-103429/drain-head`, stage reuse off). Since that merge only release files, lesson files and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Decisions

*(from the builder hand-back, verbatim)*

- **D-08 (DECIDE & STATE):** Used the pre-dispatch drafts verbatim instead of retyping them. Value: the tests and fix are exactly what pre-dispatch proved under `-overlay`. Risk: none; the RED and GREEN runs here reproduce that proof on real files.
- **D-09 (DECIDE & STATE, integrator):** The behavior widening is intended. Because the whole provenance switch moved, an unknown provenance mode or a bad implementation hash on `finalize --auto-manifest` now also returns FINALIZATION-AUTO-INPUT before the dry run, where before some reached the release guard as FINALIZATION-PREPARE-REFUSED. The REQ asks for the provenance check before the dry run, and `git grep` finds no caller or document that depended on the old code for these inputs. The auto-manifest path now runs the check twice (early, then inside validateManifest after the dry run), which is the D-02 design: same function, same messages. Value: one refusal code for every provenance input problem. Risk: low; a few extra git calls on the auto-manifest path.
- **D-10 (DECIDE & STATE, integrator):** Restatement Sweep results. Review F1 (`_dev/primes/prime-releases.md` trap bullet named only lifecycle moves as rewriting links) is fixed in the finalization commit, because the file is maintainer-only and needs no re-merge. Review F2 (stakeholder-answers Step 7 says the answer command stages "only its declared paths") is rejected: the command's JSON target list carries the rewrite targets and the same step tells the reader to verify it. Value: no shipped-file re-merge and no second gate for a sentence that is still true. Risk: low; the wording could be sharper, kept as a report-only discovered task.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go` (modified)

**What was done:** The provenance switch (provenance_mode, implementation_hash, earlier_merge_hashes) moved out of validateManifest, unchanged, into a new function validateProvenance. validateManifest calls it at the same spot, and handleAutoManifest calls it after the draft manifest is built and before the first dry run, refusing with FINALIZATION-AUTO-INPUT and the validator's message. New tests: a guarded auto-manifest test with three refusal cases, a release-guard test for a version-only package.json edit in an earlier merge with a functional control, and a validator subtest for a valid-hex earlier merge that names no commit.

## Discovered Tasks

*(from the builder hand-back)* none

*(from the review, integrator-judged)*
- Review F2: sharpen `skills/do-work/actions/stakeholder-answers.md` Step 7 to say the answer command stages its planned targets, which include link rewrites since 0.335.20 -> report only
- Review F3: a guarded-fixture auto-manifest subtest for an unknown provenance mode and a bad implementation hash, the two inputs D-09 widened -> report only

## Qualification

**Gate records:** `advance --diff-range 6c3dc20e..dd364ee9` reached the qualify phase with both records satisfied: no debug artifacts, and no scope drift (the four touched files are exactly the four Scope files).

**RED re-check (integrator):** I exported RED `dc7a61dc` and ran the three named tests. The package compiled. TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun failed in all three subtests at `finalization_auto_manifest_test.go:220` with FINALIZATION-PREPARE-REFUSED instead of FINALIZATION-AUTO-INPUT. The validator subtest and the release-metadata test passed, as D-05 expects for coverage tests.

**Requirement trace (diff `6c3dc20e..dd364ee9`, 4 files, 110 insertions, 11 deletions):**
- One provenance function, two callers, no copy: validateProvenance in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go` holds the whole switch, byte-identical to the old body. validateManifest calls it after the commit_paths check. handleAutoManifest calls it at `finalization_auto_manifest.go:191`, before the first dry prepareManifestJournal. The string "primary_commit provenance forbids earlier_merge_hashes" exists once in production code. Met.
- Early refusal code and text: the early call returns autoManifestRefusal with FINALIZATION-AUTO-INPUT and the validator's own message, so a bad earlier merge names earlier_merge_hashes and a primary_commit mismatch names the forbidden field. Met.
- Validator subtest for a valid-hex earlier merge naming no commit: new table row with wantReason "does not resolve to a commit", which pins that exact branch. Met.
- Release-guard test for a version-only package.json edit in an earlier merge: refused with RELEASE-WITHOUT-SHIPPED-CHANGE; the dependency-change control is accepted. Met.
- Guarded auto-manifest test with suite/modules.tsv and a release manifest: three cases refuse with one FINALIZATION-AUTO-INPUT finding naming earlier_merge_hashes, and assertNothingWritten passes. Met.

**Scope:** declared four files, touched the same four. judgedInputProblem, the release guard and the prepare code are untouched. REQ-789's two withLifecycleRefusalPaths wraps are unchanged (now at lines 198 and 212).

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at merge `dd364ee9c6c09692289d47cd03c7409a1b4d3374`, run in the shared detached checkout with stage reuse off: exit 0, 163 s, first run. The 1-minute load was 2.39 before the start, and no other gate ran.
- GREEN probe `bash do-work/runs/work-2026-12-04-103429/REQ-790-probe.sh` (9 named PASS lines plus the one-validator check), run by `advance` with the gate input: the probe passed and the green-gate record holds the merge revision.

**Result:** ✓ All passing.

**Red-green validation (tdd: true):** I re-ran the three named tests from a clean export of the RED commit `dc7a61dc`. The package compiled.
- TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun: before, all three subtests failed at `finalization_auto_manifest_test.go:220` with FINALIZATION-PREPARE-REFUSED instead of FINALIZATION-AUTO-INPUT (the builder's RED log shows the inner RELEASE-SHIPPED-CHANGE-UNVERIFIABLE twice and RELEASE-WITHOUT-SHIPPED-CHANGE once). After, it passes.
- The validator subtest "valid-hex entry that names no commit" and TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata passed before and after. They are coverage tests for behavior REQ-784 (release guard judges every merge of a REQ) already shipped, as D-05 records.

**New tests:** the three above, in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` and `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go`. REQ-789's two closing-finalization tests pass unchanged inside the gate.

**Heavy verification plan** (`6c3dc20eb32e3434f056e410c3d8b5cc4a36d8ed..dd364ee9c6c09692289d47cd03c7409a1b4d3374`; no uncovered paths):
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Reason: all four changed files sit under the do-work-cli subtree.
- staged-skills: same argv with `--heavy-lane staged-skills`. Reason: the changed files sit under `skills/`.
- updater: same argv with `--heavy-lane updater`. Reason: the do-work-cli subtree.
- installer: same argv with `--heavy-lane installer`. Reason: the do-work-cli subtree.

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

**Reviewer:** Gemini 4 Neon (thought level high), T3 async delegate, report `do-work/runs/work-2026-12-04-103429/REQ-790-review.md`. Standard review (Route B), with the entry-path sweep and the run-wide Restatement Sweep.

**Integrator verification of findings:**
- F1: confirmed against the file. The trap bullet named only lifecycle moves, so a reader would sweep links by hand after a clarify answer or a gate deferral, which the tool now does. Fixed in the finalization commit (maintainer-only file `_dev/primes/prime-releases.md`, listed in commit_paths), see D-10.
- F2: rejected as stale. The answer command's JSON target list carries the planner's rewrite targets, and the same Step 7 tells the reader to verify that list and not stage again, so "its declared paths" stays true. Report only, see D-10.
- F3: agreed. The widened cases (unknown provenance mode, bad implementation hash) run through the same validateProvenance whose messages the manifest tests already pin; a guarded-fixture subtest for them is report only.
- Entry paths: the reviewer checked manual finalize --manifest (decodeManifest), advance --finalization-manifest, journal resume (readJournal) and finalize --auto-manifest; all call the one function. I confirmed the grep: no caller or doc depended on FINALIZATION-PREPARE-REFUSED for these inputs.

*Reviewed by review-work action*

## Heavy Verification Plan

Base `6c3dc20eb32e3434f056e410c3d8b5cc4a36d8ed`, target `dd364ee9c6c09692289d47cd03c7409a1b4d3374` (`plan-heavy-verification`; no uncovered paths, not forced).
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Reason: all four changed files sit under the do-work-cli subtree.
- staged-skills: same argv with `--heavy-lane staged-skills`. Reason: the changed files sit under `skills/`.
- updater: same argv with `--heavy-lane updater`. Reason: the do-work-cli subtree.
- installer: same argv with `--heavy-lane installer`. Reason: the do-work-cli subtree.

## Heavy Verification Result

Target `dd364ee9c6c09692289d47cd03c7409a1b4d3374`, execution revision `dd364ee9c6c09692289d47cd03c7409a1b4d3374` (shared detached checkout, browser variable set, no HEAVY-RUN-LANE-SKIPPED line).
- do-work-cli-integrations: executed, exit 0, 73 s
- staged-skills: executed, exit 0, 33 s
- updater: executed, exit 0, 71 s
- installer: executed, exit 0, 30 s

## Lessons Learned

**What worked:** Pre-dispatch proved the RED and the GREEN with `go test -overlay` before the build, and the builder applied those drafts verbatim, so the build took minutes and the RED re-check matched the pre-dispatch evidence exactly. Asserting the finding code (not only the field name) is what made the primary_commit case RED, because the release-guard message already contains `earlier_merge_hashes`.

**What didn't:** Nothing failed in this REQ. The run-wide Restatement Sweep found one stale trap bullet in a maintainer prime from REQ-788 (clarify answers and the defer gate rewrite links), which the REQ-788 integration did not sweep.

**Worth knowing:** When a validator needs a value only the dry run produces, split off the input-only part and run it before the dry run from the same function; moving the whole switch also moves its other refusals to the early code (D-09), so say that in the changelog.

## Orientation

Finalization (do-work-cli `internal/finalization`): provenance and earlier-merge validation is one function, validateProvenance in `finalization_journal.go`, called by validateManifest and early by the auto-manifest handler before its dry run. No map change.

## Timing

Observed 2026-12-04T11:27:41Z to 2026-12-04T11:46:39Z: 18m 58s total, 23m 50s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 7m 34s | 1 |
| verification-gate | 7m 31s | 2 |
| builder-work | 4m 10s | 1 |
| planning | 3m 04s | 1 |
| exploration-preflight | 1m 15s | 1 |
| handback-merge | 16s | 1 |

Slowest stage: review / Gemini review, 7m 34s, outcome success.
