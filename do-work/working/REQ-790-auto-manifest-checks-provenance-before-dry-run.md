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

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28933 tokens, `slugged: partial` so it cannot be narrowed — matched families `guard-on-one-entry-path` (the REQ-772 and REQ-784 entries: give the same answer as the other entry path by calling its helper) and `commit-preflight-before-side-effect` (a refusal the later step can hit must move into the earlier check).

## Full Context

See `do-work/user-requests/UR-208/input.md` for complete verbatim input. Source evidence: `do-work/runs/work-2026-12-04-091316/REQ-784-review.md` findings M1 and M2.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: F3: M1 and M2 from the REQ-784 review: provenance is checked after the auto-manifest dry run, and three tests are missing.*
