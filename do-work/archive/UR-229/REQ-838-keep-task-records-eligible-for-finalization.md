---
id: REQ-838
title: 'Keep task records with credential-related titles eligible for finalization'
status: completed
builder_handback_at: 2026-12-07T13:42:42Z
dispatch_at: 2026-12-07T13:33:12Z
route: A
created_at: 2026-12-07T12:31:45Z
user_request: UR-229
domain: backend
prime_files: [_dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-07T13:35:07Z
  basis:
    - Route A
    - 4-file write set
    - 9 acceptance criteria
    - cross-route regression gates
claimed_at: 2026-12-07T13:32:13Z
integration_at: 2026-12-07T13:45:22Z
review_at: 2026-12-07T13:57:55Z
kb_status: pending
commit: 90096f19df3b7ff1cef3b9118bbb87d0e5069097
heavy_verified_at: 2026-12-07T15:04:15Z
heavy_verified_revision: 3d1fab4b4dce9cdefd1ebb9b67db79a628c81403
completed_at: 2026-12-07T15:04:16Z
release_at: 2026-12-07T15:04:16Z
---
# Keep Task Records Eligible for Finalization

## What
Correct the filename check that treats a request record about credentials or secrets as a secret file. A strictly formed task record in the designated do-work record folders must remain eligible for normal classification and finalization without changing its filename. Preserve protection for real secret files and files derived from them.

## Why
The supplied consumer report describes a finished task that could not be committed because its record title contained credential. Leaving that excluded record modified also excluded new archive files for the next task. The reported two-hour stoppage was removed by manually renaming the first record; the implementation should remove the need for that workaround.

## Finding Provenance

- Finding: F1 / C1, accepted with the narrowing below.
- Input kind: file.
- Source: do-work/inbox/2026-12-07_do-work-upstream-suggestion-finalizer-refuses-request-record-by-name.md
- Original severity: not specified.
- Evidence: skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go:117-133, :160-177; skills/do-work/actions/capture.md:75; skills/do-work/docs/prescribed-shell-primitives.md:57, :67. secretPath is unchanged since bf739a0073f11ced4fd14b920484ca46c76eafb6, with no pending fix at triage.
- Surface-cost: N/A, direct bug fix correcting a false filename classification.
- Remedy: recognise strictly formed task records within the designated record roots before secret-name matching; preserve origin-based protection and verify ordinary finalization using the unchanged record name.
- Fold-first result: no pending or pending-answers queue candidate in any UR shares this root cause; the queue was empty at capture.

Verbatim claim:

> ```
> 1. **Inventory, secret-shaped matching** (`tools/do-work-cli/internal/corehelpers/inventory.go:168-177`,
>    `secretPath`): a pipeline record is never secret-shaped by name. Exempt `REQ-*.md` and `UR-*/input.md`
>    under `do-work/queue`, `do-work/working`, `do-work/archive` and `do-work/user-requests`.
> ```

## Detailed Requirements

- Recognise records with basename REQ-<digits>-<nonempty-slug>.md beneath do-work/queue/, do-work/working/, do-work/archive/ and do-work/user-requests/, including nested archived UR folders. Match the root and record shape strictly; unrelated paths and lookalike names gain no exemption.
- Such records are never secret-shaped by name merely because their slug contains credential or secret. A modified record classifies M, and moving it into the archive does not create an excluded XD origin solely from those words.
- Keep origin checks intact: copying or renaming an actual secret-shaped source into a record-shaped destination must not remove its existing protection.
- Do not add special handling for UR-<digits>/input.md: input.md already matches none of the secret-shaped basename patterns.
- Keep existing record filenames and titles. Older or manually authored valid records receive the same correction without renaming or migration.
- Update skills/do-work/docs/prescribed-shell-primitives.md, including the manual fallback, so the code and documented classification agree. Include the phrase "never secret-shaped by name" for the record-name exception, qualified by the strict path/shape and unchanged origin/ambiguity protections.
- Keep the maintainer pattern/documentation check valid. Its extraction from strings calls inside secretPath must not mistake record recognition for a new secret pattern; use the smallest necessary adjustment. Prefer runnable behavior checks over another duplicated pattern list.
- Prove finalization completes with the credential-named record and archives it under the same name. With an unrelated valid credential-named task record still modified after being set aside, prove the second task can finish while that first record stays untouched and unstaged.
- Real secret files such as credentials.json, .env, private.pem and an added do-work/archive/UR-<digits>/secret.env remain excluded, including inside record folders. They remain unread, unstaged and uncommitted by the protected flow, and still cause ambiguous additions to be excluded.

## Constraints

The exemption concerns filenames, not proof that record contents contain no secrets. Do not add content scanning, broaden the exception to every file under do-work/, alter the secret pattern list for ordinary files, introduce a slug-sanitising instruction, weaken the ambiguity rule, change recovery ownership, or change coordinator policy. The wider real-secret set-aside problem remains unresolved and is outside this request.

## Red-Green Proof

**RED prompt/case:** Add runnable tests to the existing Go harness using a synthetic modified do-work/working/REQ-123-rotate-the-api-credential.md and a secret-named equivalent. Assert ordinary M classification, then rename a record into a nested archive UR directory and assert no secret-origin exclusion. Exercise finalization with the unchanged record name, and a second task with the first valid record left modified.

**Why RED now:** secretPath matches credential or secret anywhere in the basename; the record becomes X, its rename can create XD, and additions become X whenever that excluded row remains. commitSafety then refuses the declared archive files.

**GREEN when:** Focused inventory tests in skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go and completion-path tests in skills/do-work/tools/do-work-cli/internal/finalization/*_test.go pass for those cases. Negative tests preserve exclusion for ordinary secret files, invalid/lookalike paths and genuine secret origins; real excluded files still block ambiguous additions. The documented manual procedure agrees with the code and the existing pattern/documentation audit passes.

**Validation:** Inferred during capture from the supplied acceptance checks, narrowed by triage. No implementation tests were run during capture.

## Builder Guidance

Use the smallest matcher correction shared by destination and origin classification. Inspect the pattern extractor in _dev/tests/audit-lockins.sh:662 before choosing helper placement. Implementation shape remains the builder's choice. Keep tests focused on the observed false refusal and the protections the exemption could accidentally bypass.

## Required Lessons — Dropped for Budget

- skills/do-work/tools/do-work-cli/lessons-do-work-cli.md — 10,000 tokens; matches condition-based classifiers, filename authority and final-boundary behavior. The index marks it partial, so targeted family entries are not eligible; exceeds the 2,000-token budget.
- _dev/primes/lessons-shell-commands.md — 10,000 tokens; relevant to the prescribed manual procedure and pattern-audit parity. Partial coverage prevents targeted selection; exceeds the 2,000-token budget.

- _dev/primes/lessons-action-files.md — 10,000 tokens; matches duplicated classification rules in downstream actions. Partial coverage prevents targeted index selection.

## Full Context

See do-work/user-requests/UR-229/input.md for the complete unchanged feedback and all three verdicts, including why the wider recovery proposal is not queued.

## Decisions

- D-01: Apply an anchored, case-sensitive REQ path and basename check in the shared secret-name matcher. Both destination and origin classification use it, and the maintainer audit can keep extracting the existing secret globs unchanged.
- D-02: Retain secret-shaped hidden files in the inventory so an untracked `.env` in a record folder carries the same protection as a visible secret-shaped file. Keep dropping ordinary untracked editor and OS metadata.
- D-03: The focused probe requires executed passes for `TestInventoryRequestRecordNames`, `TestFinalizationArchivesCredentialNamedRequest`, `TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside`, and `TestFinalizationPreservesExcludedSecretBesideArchiveAddition`. Inject a request-local lifecycle refusal to exercise a real set-aside independently of the filename bug.

- D-04: Remove the duplicated hidden-file rule from the commit and inspect actions. Their existing links lead to the canonical procedure. The two prose-only edits increase the original four-file estimate to a six-file delivery.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed prime_files and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run git diff --stat and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: Finding F1 from do-work/inbox/2026-12-07_do-work-upstream-suggestion-finalizer-refuses-request-record-by-name.md, validated and captured by the user's do-work validate-feedback --capture invocation.*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go` (new)
- `skills/do-work/docs/prescribed-shell-primitives.md` (modified)
- `skills/do-work/actions/commit.md` (modified)
- `skills/do-work-toolbox/actions/inspect.md` (modified)

**What was done:** The shared inventory classifier recognizes valid request filenames under their designated roots and still checks secret-shaped origins. Finalization tests cover unchanged archive names and set-aside isolation, and the manual inventory procedure applies the same path rules.

## Discovered Tasks

(from the builder hand-back)

- `impact-critical` — In the separate case of a manifest that explicitly declares a protected path, finalization's content preparation precedes its commit-safety check. The protection proof here covers unrelated excluded files beside the manifest's archive additions. Review the existing ordering separately. Independent review confirmed persistence of secret content after refusal. See Review F1 and follow-up REQ-841.

## Qualification

Passed the merged-range gate at `19f1b2136f88744e6b6265968c4a19863938f845..90096f19df3b7ff1cef3b9118bbb87d0e5069097`. The P-A-U checks passed, and `git diff --check` was clean. The only warning, `QUALIFY-NEW-FILE-UNWIRED`, names a Go test file discovered by the test runner.

- The case-sensitive pattern limits the exception to the four repository-relative roots and the required basename, including nested archive records. The shared matcher evaluates the destination and origin independently without renaming records or special-casing `input.md`.
- Ordinary secret patterns and ambiguity promotion retain their behavior. The hidden metadata filter now lets untracked secret-shaped files reach those checks. Inventory tests cover both secret-shaped origin forms and lookalike names.
- Finalization tests cover the original archive basename, a second request continuing while a set-aside record stays dirty, and rollback beside an excluded file.
- The prescribed manual fallback applies the same checks. Both action introductions use their existing reference to that procedure. The audit still extracts the original basename patterns.
- The six paths match the hand-back. The two action edits address duplicated guidance. The diff changes no recovery or coordinator code.

## Testing

- `bash _dev/tests/maintainer-verify.sh` passed on the first attempt at `90096f19df3b7ff1cef3b9118bbb87d0e5069097` in the detached diagnostic checkout. Exit 0 in 225 s. The contract suite passed, and both Go modules ran uncached. The slowest test files were 5.59 s for the Kanban board and 21.34 s for the CLI against the under-30-second budget. `advance` confirmed an exact-revision match for the persisted green gate.
- The focused `REQ-838-probe.sh` passed through `advance` in 3 s elapsed. All four named tests ran and passed, with no timeout.

- The shipped `protected-inventory.sh start` wrapper reported M for an edited request and its archive rename in a scratch repository. It reported X for a synthetic nested `.env` and an ambiguous addition, leaving both outside the index.

**Red-green validation**

- `TestInventoryRequestRecordNames` failed at `12c0f39ea1751b413c2822101e5ddf217662cebf` because valid records carried X or XD and the untracked nested `.env` row was absent. It passed at `3e3b6d41870d69cba5b0d83333a295509a8178a0` and at the merge.
- `TestFinalizationArchivesCredentialNamedRequest` and `TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside` failed at RED and passed at GREEN and the merge. They exercise the unchanged archive basename and preserve the first record's exact dirty bytes and empty index while the second request completes.
- `TestFinalizationPreservesExcludedSecretBesideArchiveAddition` passed at RED, GREEN and the merge. It verifies refusal, rollback, and unchanged HEAD and index beside an unrelated excluded file.
- The RED commit added one case to `inventory_test.go` and three transaction tests in `finalization_req838_test.go`.

**Heavy verification plan**

- Range: `19f1b2136f88744e6b6265968c4a19863938f845..90096f19df3b7ff1cef3b9118bbb87d0e5069097`
- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`
  - skills/do-work-toolbox/actions/inspect.md matched subtree skills
  - skills/do-work/actions/commit.md matched subtree skills
  - skills/do-work/docs/prescribed-shell-primitives.md matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli

## Review

**Acceptance:** Pass for Implementation and Integration. Gemini 4 Neon high reviewed the exact merge range, reran the focused probe, and exercised the protected inventory and finalization with synthetic files. All nine accepted requirements passed. No implementation corrections were needed.

**Overall:** 97% (requirements 100%, code quality 95%, tests 95%, scope 100%). Reviewed 2026-12-07T13:57:55Z.

- F1 `impact-critical` — Existing finalization preparation can read a manifest-declared protected path and persist its contents as a Git object before commit safety refuses it. The reviewer observed a synthetic secret object remaining after rollback. The preparation and rollback code predates this merge. The separate test with an undeclared excluded file verified that the file stayed outside the Git object store. Auto-queued as REQ-841.
- F2 `impact-negligible` — The historical 0.266.4 lesson describes the hidden-file filter before this change. → report only

**Restatement sweep:** Secret-shaped path classification now exempts strict request records. The untracked hidden-file filter under `do-work/` retains secret-shaped files. Carry both elements into the wave-end sweep for REQ-840.

**Follow-ups created:** REQ-841 (keep protected paths out of finalization preparation).

See the [independent review](../../runs/work-2026-12-07-133239/REQ-838-review.md) for entry paths, acceptance evidence and finding locations.

**Wave-end disposition:** Gemini 4 Neon high accepted the strict record-name exemption and hidden secret-file handling in the wave-end sweep. REQ-841 closed critical F1 under the Finding-Closure Ratchet. The historical 0.266.4 lesson received a brief annotation during finalization. F2 generated no follow-up. See `do-work/runs/work-2026-12-07-133239/REQ-841-review.md`.

## Heavy Verification Plan

- Range: `19f1b2136f88744e6b6265968c4a19863938f845..90096f19df3b7ff1cef3b9118bbb87d0e5069097`
- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`
  - skills/do-work-toolbox/actions/inspect.md matched subtree skills
  - skills/do-work/actions/commit.md matched subtree skills
  - skills/do-work/docs/prescribed-shell-primitives.md matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go matched subtree skills
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go matched subtree skills/do-work/tools/do-work-cli
  - skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

- Target revision: `90096f19df3b7ff1cef3b9118bbb87d0e5069097`
- Execution revision: `3d1fab4b4dce9cdefd1ebb9b67db79a628c81403` (combined wave drain)
- `do-work-cli-integrations` — executed, exit 0, 176 s
- `staged-skills` — executed, exit 0, 41 s
- `updater` — executed, exit 0, 78 s
- `installer` — executed, exit 0, 47 s

## Lessons Learned

**What worked:** Test both rename and copy origins when changing a shared secret-name check. Route hidden secret-shaped files through that check before dropping editor metadata.

**Worth knowing:** A clean real index after rollback does not establish that finalization kept protected bytes out of the Git object store. The independent review confirmed a pre-existing counterexample for declared paths.

## Timing

Observed 2026-12-07T13:33:12Z to 2026-12-07T13:59:29Z: 26m 17s total, 27m 20s attributed across 5 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 12m 09s | 1 |
| builder-work | 9m 30s | 1 |
| verification-gate | 4m 07s | 1 |
| planning | 1m 14s | 1 |
| handback-merge | 20s | 1 |

Slowest stage: review / independent Gemini review and disposition, 12m 09s, outcome success.
Slowest command: verification-gate / full maintainer gate, 4m 07s, exit 0, bash (2 argv tokens).
