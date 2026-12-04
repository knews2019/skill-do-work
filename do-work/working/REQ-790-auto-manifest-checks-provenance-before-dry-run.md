---
id: REQ-790
title: 'Auto-manifest checks provenance and earlier merges before its dry run'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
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

<!-- D-XX counter: last used D-07. Next decision: D-08. -->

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
