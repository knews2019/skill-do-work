---
id: REQ-841
title: '[impact-critical] Review fix: Keep protected paths out of finalization preparation'
status: completed
builder_handback_at: 2026-12-07T14:20:45Z
dispatch_at: 2026-12-07T14:01:51Z
route: A
domain: backend
created_at: 2026-12-07T13:59:29Z
user_request: UR-229
addendum_to: REQ-838
review_generated: true
impact: impact-critical
effort_estimate: effort-substantive
prime_files: [_dev/primes/prime-shell-commands.md]
tdd: true
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-07T14:01:26Z
  basis:
    - Route A
    - 4-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-07T14:00:46Z
integration_at: 2026-12-07T14:22:35Z
review_at: 2026-12-07T14:44:11Z
kb_status: pending
commit: 4d0c5d89677917683e79f052b719b742a3e02cd7
heavy_verified_at: 2026-12-07T15:04:16Z
heavy_verified_revision: 3d1fab4b4dce9cdefd1ebb9b67db79a628c81403
completed_at: 2026-12-07T15:04:31Z
release_at: 2026-12-07T15:04:31Z
---

# Keep Protected Paths Out of Finalization Preparation

## What

Reject protected manifest paths before finalization reads or stages their contents. A refusal must leave no new object containing the protected bytes in the repository.

## Context

Independent review of REQ-838 confirmed that finalization can refuse an explicitly declared protected path and still leave a plaintext Git blob behind after rollback. Preparation reads declared preimages and calculates a prospective commit in a temporary index that writes to the repository's object store. The commit-safety check runs after those operations. See F1 in the [review record](../../runs/work-2026-12-07-133239/REQ-838-review.md).

The relevant preparation and safety checks are in `finalization_prepare.go`, `finalization_apply.go` and `finalization_discovery.go` under `skills/do-work/tools/do-work-cli/internal/finalization/`. The fold-first scan found no pending candidate in any UR with this root cause.

## Requirements

- Apply the established protected inventory to the exact declared paths before reading their preimages or preparing commit content. Cover explicit protected paths and additions the existing ambiguity rule excludes, including when a lifecycle step creates a new addition.
- Refuse with typed evidence and preserve existing rollback and legitimately resumable journal behavior. Keep the existing secret-origin checks and the valid request-record exception.
- Verify that a refusal leaves the real index and HEAD unchanged and leaves no object containing the synthetic protected bytes. Keep legitimate known-safe exact-path finalization working.

## Red-Green Proof

**RED prompt/case:** Add a finalization regression using a synthetic protected fixture declared in a manifest. Check that the refused operation leaves the fixture outside the repository object store. Include an ambiguity-promoted addition in the protected-path coverage.

**Why RED now:** The independent review found a persisted synthetic blob even though finalization refused and rolled back.

**GREEN when:** Both protected cases refuse before content can enter the repository object store. Ordinary finalization and journal-resume regression checks pass.

**Validation:** Independent review F1. Apply the Finding-Closure Ratchet in `skills/do-work/actions/work-reference.md`.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Trace F1 through manifest preimages, lifecycle-generated additions, prospective staging and interrupted-commit recognition. Pin object IDs, index and HEAD on the baseline before implementing.
- [x] **[APPLY]:** Check exact paths against the canonical inventory before content reads and prospective staging. Give the temporary index its own object destination. Preserve the final staging gate and matching-commit recovery.
- [x] **[UNIFY]:** Review all entry points and the complete diff. Run focused package suites with the per-file budget, module vet, formatting checks and the exact nine-test probe on the committed tip.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go` (new)
- `skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go` (modified)

**What was done:** Fresh manifests receive `FINALIZATION-PROTECTED-DECLARED-PATH` with the request ID and blocked paths before finalization digests files or saves a journal. Auto-manifest checks extra paths before repository discovery. The planner hashes only declared, modified tracked files from the checked inventory.

Finalization checks the live inventory again before computing the prospective diff, after lifecycle or release writes can create ambiguous additions. A new exclusion at this phase uses the existing rollback. The temporary index reads committed objects through Git alternates and writes prospective objects to a disposable directory. An interrupted journal with a recorded identity still recognizes its existing primary commit before checking whether a new commit is safe.

## Decisions

*(From the builder hand-back.)*

- **D-01.** Apply the canonical name rule even when status omits a clean or ignored declared path, and honor the inventory's origin and ambiguity classifications. A directory pathspec can select a protected descendant. The existing matcher remains the sole owner of patterns and the request-record exception.
- **D-02.** Refuse a fresh protected declaration before a journal exists. Recheck after lifecycle writes so an addition that first becomes excluded then follows normal journal rollback and recovery.
- **D-03.** Keep prospective objects private for both manifest and discovery callers. Preserve the final check immediately before real staging and the existing recognition of a commit that already landed.

## Discovered Tasks

*(From the builder hand-back.)*

None for the queue.

## Qualification

`advance` satisfied qualification on `55d2ea088396d1cce3912691759fd560c1c26d07..4d0c5d89677917683e79f052b719b742a3e02cd7`. The sole warning was `QUALIFY-NEW-FILE-UNWIRED` for a Go `_test.go` file. Go discovers its tests through the package harness, and the explicit probe names both new tests.

The nine paths match the hand-back manifest. Six production files handle the shared protected inventory, manifest and auto-manifest entry points, prospective identity, and typed rollback. The three test paths pin early refusal, the private object store, interrupted primary commit recognition, and legitimate credential-named request finalization. The estimate anticipated four paths. The implementation and tests address the same captured defect across its distinct entry points.

The diff puts the normalized-path check before declared preimage hashing and repeats inventory classification before prospective staging after lifecycle writes. The temporary index writes to a disposable object directory while reading existing objects through alternates. The existing journal identity recognition still precedes real commit safety on resume, and the shared matcher retains the record-name exception, origin checks, and ambiguity promotion.

## Testing

**Repository gate** `bash _dev/tests/maintainer-verify.sh` passed at `4d0c5d89677917683e79f052b719b742a3e02cd7` in 245 s. The exact-revision receipt matched in `advance`. The retry started with one-minute load 11.66 and no competing gate and passed 1,169 CLI and 447 board tests, both vet checks, and the fast contracts. The first run started at load 9.71 and exited 1 in 273 s because `report_second_opinion_test.go` exceeded its 30 s file budget at 37.41 s. All 31 tests in that file passed when isolated at 28.09 s, and the full retry measured 21.34 s.

**Focused probe** `bash do-work/runs/work-2026-12-07-133239/REQ-841-probe.sh` passed through `advance` in 6 s wall time. The probe requires nine named tests to execute and pass.

**Red-green validation**

- `TestFinalizationRefusesProtectedPreimages` at `a9685600b2f82cce4ddfd33bfa38d3d32132dde9` found the synthetic blob after explicit and ambiguity-promoted refusals. The ignored protected declaration also reached completion on RED. GREEN returns the typed refusal and verifies the whole object inventory, exact index bytes, HEAD, and absent journal.
- `TestFinalizationPreservesExcludedSecretBesideArchiveAddition` failed when an excluded archive addition left new objects. GREEN verifies rollback and an identical object inventory.
- `TestReviewPreparedIdentityIncludesAdditionsAndDeletionsWithoutChangingIndex` failed when prospective staging wrote repository objects. GREEN verifies that private preparation leaves the object inventory intact and matches the eventual real commit.
- The supplemental tests in `2f652721e5d7f7c863236c0d216526cefaaa800d` replayed baseline production through a Go source overlay. `TestAutoManifestRefusesProtectedExtraPath` failed on RED and passes on GREEN with no manifest, payload, or journal written. `TestReviewRecoveryRecognizesTrackedAndNewFilesBeforePrimaryPhasePersisted` passed before and after the fix in both provenance modes. The supplied-commit case recognizes a landed primary with foreign staged work.
- Builder GREEN is `6c811e6ac42f6edf7175c082faed2df8a436cbd4`. The committed probe at the integration merge exercises the above plus the credential-named record, follow-on request, and inventory origin/ambiguity controls.

**New tests**

- `finalization_req841_test.go` covers explicit, ambiguity-promoted, ignored, and auto-manifest protected declarations.

**Existing tests updated**

- `finalization_req838_test.go` now compares the complete object inventory around a rolled-back lifecycle-created addition.
- `review_regressions_test.go` checks prospective object isolation and recognizes interrupted primaries in both provenance modes.

**Heavy verification plan**

- Range: `55d2ea088396d1cce3912691759fd560c1c26d07..4d0c5d89677917683e79f052b719b742a3e02cd7`
- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go matched subtree skills
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go matched subtree skills/do-work/tools/do-work-cli
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go matched subtree skills/do-work/tools/do-work-cli

*Verified by work action*

## Review

**Overall: 98%** | 2026-12-07T14:44:11Z

Gemini 4 Neon high independently approved the exact merge. See the [independent review](../../runs/work-2026-12-07-133239/REQ-841-review.md) for entry paths, the anti-bloat count, and the full wave sweep.

| Dimension | Score |
| --- | --- |
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:**
- Fold REQ-841's early protected-declared-path refusal before preimage reads and private prospective object-store isolation (with its proof tests) into `docs/product-requirements/work-pipeline.md:117-121` alongside REQ-838's pending baseline patch during Step 8/9 finalization — `impact-rule-change` → report only
- Nit: `withPrepareRefusal` (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go:342-352`) leaves `AutomationStopReason` empty on pre-journal `FINALIZATION-PROTECTED-DECLARED-PATH` findings unlike sibling refusal builders — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and Integration verified via exact-merge full gate (`GATE-EXIT=0`, 245 s at `4d0c5d89`), committed nine-test probe, verified RED/overlay-supplement/GREEN ratchet logs closing REQ-838 F1, and read-only synthetic CLI probes covering directory pathspecs, `FinalizeBound`, `--no-optional-locks`, and linked worktrees. Deployment and Live acceptance remain unassessed.
**Restatement sweep:** redefined early protected-declared-path preimage refusal (including clean/ignored paths and directory descendants) and private object-store isolation for prospective finalization staging; wave-end sweep also checked REQ-838 (strict record-name exemption, hidden secret-file retention, F2 lesson annotation) and REQ-840 (unfiltered Calendar retired REQ count) across live docs and both pending baseline patches
**Disposition:** Applied the product-rule update in this finalization. The empty `AutomationStopReason` field is report only. The wave sweep accepted all three members with zero open critical findings.

**Suggested testing:** The combined heavy verification is recorded below.
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*

## Heavy Verification Plan

- Range: `55d2ea088396d1cce3912691759fd560c1c26d07..4d0c5d89677917683e79f052b719b742a3e02cd7`
- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go matched subtree skills
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go matched subtree skills/do-work/tools/do-work-cli
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req841_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/review_regressions_test.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

- Target revision: `4d0c5d89677917683e79f052b719b742a3e02cd7`
- Execution revision: `3d1fab4b4dce9cdefd1ebb9b67db79a628c81403` (combined wave drain)
- `do-work-cli-integrations` — executed, exit 0, 176 s
- `staged-skills` — executed, exit 0, 41 s
- `updater` — executed, exit 0, 78 s
- `installer` — executed, exit 0, 47 s

## Lessons Learned

**What worked:** Compare the complete Git object inventory around a refusal. Cover fresh preparation, an addition excluded after lifecycle writes, and the already-landed primary commit in both provenance modes.

**Worth knowing:** A temporary Git index alone still writes prospective objects to the repository. Use a disposable object store that can read existing objects and repeat the protected-inventory check after lifecycle writes.

## Timing

Observed 2026-12-07T14:22:17Z to 2026-12-07T15:04:16Z: 41m 59s total, 38m 16s attributed across 7 events, 3m 43s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 27m 47s | 5 |
| review | 10m 09s | 1 |
| handback-merge | 20s | 1 |

Slowest stage: review / independent Gemini review and wave restatement sweep, 10m 09s, outcome success.
Slowest command: verification-gate / combined heavy verification, browser lane red, 7m 23s, exit 1, .
