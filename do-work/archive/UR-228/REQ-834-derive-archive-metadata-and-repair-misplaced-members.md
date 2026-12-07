---
id: REQ-834
title: 'Derive archive metadata and repair misplaced members'
status: completed
created_at: 2026-12-07T10:20:23Z
user_request: UR-228
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
related: [REQ-835, REQ-836]
batch: intelligent-archive-maintenance
depends_on: [REQ-837]
claimed_at: 2026-12-07T10:57:35Z
route: C
estimate:
  p50_active_minutes: 50
  confidence: medium
  calculated_at: 2026-12-07T10:58:26Z
  basis:
    - Route C
    - 8-file write set
    - 2 subsystems involved
    - 7 acceptance criteria
    - persistence changes
    - cross-route regression gates
    - full-suite verification
planning_at: 2026-12-07T11:00:27Z
gate_deferred: 'true'
status_changed_at: 2026-12-07T11:10:43Z
write_set: ["skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go", "skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go", "skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go", "skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata.go", "skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata_test.go", "skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan_test.go", "skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go", "skills/do-work/actions/cleanup.md", "skills/do-work/docs/cleanup-guide.md", "skills/do-work/actions/retire.md", "skills/do-work/actions/capture.md", "skills/do-work/actions/work-reference.md", "skills/do-work-toolbox/actions/tidy-repo.md", "docs/product-requirements/core-cli.md"]
dispatch_at: 2026-12-07T11:15:17Z
builder_handback_at: 2026-12-07T11:37:11Z
integration_at: 2026-12-07T11:37:14Z
review_at: 2026-12-07T11:41:15Z
remediation_at: 2026-12-07T11:42:12Z
kb_status: pending
re_review_at: 2026-12-07T11:43:26Z
commit: 8e47370b62e0084e5fd3f9cd1f506a5fcd51e8a6
heavy_verified_at: 2026-12-07T12:39:15Z
heavy_verified_revision: 6ce8194ab8dbf89b0a6248a2febb4a22de976ebe
completed_at: 2026-12-07T12:40:21Z
release_at: 2026-12-07T12:40:21Z
---
# Derive archive metadata and repair misplaced members

## What

Extend the existing cleanup workflow to repair older records using supported inferences and safe mechanical operations. Let the agent interpret history while code performs clear record and location changes.

## Detailed Requirements

- Derive missing metadata from request contents, related records and Git history when those sources reasonably support a value. A commit that completes the work may support an inferred completion date; do not make exact historical timestamps or one particular evidence source mandatory.
- Explain what was inferred and cite the evidence supporting it in existing records or the existing workflow's output. Preserve existing valid information rather than replacing it with a guess.
- Handle older request formats and misplaced members. Use existing ownership evidence, including explicit parent references, and do not invent parent requests for standalone work.
- Show proposed repairs and remaining holds clearly. When evidence conflicts or is unavailable, use judgment to determine whether it materially affects ownership, completion status or eligibility; ask only for material unresolved choices.
- Keep mechanical moves and edits guarded against ambiguous identity, collisions and unintended overwrites, reusing existing cleanup protections. Leave historical interpretation to the agent.
- Update the shipped instructions and affected archive-immutability guidance so supported metadata repairs are permitted consistently, without authorizing unrelated rewrites of historical intent.
- Identify linked evidence that must be preserved before removal and explain the required preservation or link repair in the repository's existing documentation structure.

## Constraints

- Extend the existing cleanup and retirement workflow using existing records and Git. Do not introduce a migration framework or database.
- Use code for clear mechanical operations and agent judgment for historical interpretation. Preserve existing valid information and original request content.
- A reasonable, supported inference is enough; do not require exact historical values. Explain inferred values and their supporting evidence.
- Ask the user only when conflicting evidence or uncertainty would materially change ownership, completion status or retirement eligibility. This does not remove retirement's separate approval requirement.
- Installation must not modify project archives. Keep retirement's requirements-coverage checks, preview, approval and recovery through Git.
- Work across repositories where the skill is installed; do not depend on this maintainer repository's IDs, archive contents or local history.

## Dependencies

No prerequisite within this batch.

## Builder Guidance

Choose the smallest change to existing commands and instructions that satisfies these outcomes. Leave implementation details to exploration. The local metadata repair in commit `2d7d6891` provides an example of documented inference and a dedicated legacy test fixture. It is not the installed workflow and must not become a required inference algorithm or maintainer-corpus dependency.

## Red-Green Proof

**RED prompt/case:** A consumer repository contains an older request without readable metadata, a completed member misplaced under legacy storage with an explicit existing parent, and history supporting an inferred completion date.

**Why RED now:** Cleanup currently consolidates archive-root members but leaves members under legacy storage misplaced, while missing metadata can keep retirement held without a guided inference path.

**GREEN when:** A regression in the existing cleanup tests fails for the misplaced member before the change and passes afterward. A repeatable agent walkthrough derives supported missing values, states the evidence, preserves valid values, reports proposed changes and holds, and escalates only material unresolved conflicts. Include a completing-commit inference example rather than requiring exact recorded completion metadata.

**Validation:** Inferred during capture; the user explicitly requested representative consumer tests with sufficient, conflicting and unavailable evidence.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches record writers, recovery completeness and guarded filesystem changes. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches cross-action exceptions and historical repair instructions. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Read rules and primes; planned evidence-bound repair through cleanup.
- [x] **[APPLY]:** Implemented all 14 declared paths; original content and valid values preserved.
- [x] **[UNIFY]:** Reviewed all 14 files in handback manifest; gofmt, go vet and shipped-reference check passed. No debug artifacts.

## Full Context

See `do-work/user-requests/UR-228/input.md` for the complete verbatim request and shared constraints.

*Source: Explicit user capture of intelligent archive cleanup and retirement across installed repositories.*

## Triage

**Route: C** — Complex

**Reasoning:** Coordinates mechanical archive repair, historical inference instructions and existing retirement safety across installed repositories. Plan the small shared changes before implementation.

## Plan

1. Extend cleanup consolidation to misplaced archived members with explicit existing parents, preserving hold, identity, collision, dependency and link-repoint protections. Leave parentless records standalone.
2. Add a transient agent-authored metadata-repair input to existing cleanup. Bind exact path, original digest, proposed fields and evidence. Use the existing lossless field writers and cleanup transaction. Preserve valid metadata and all original body bytes; initialize only genuinely missing frontmatter. Plan placement on repaired records but retain original guarded preimages. Preview each inference; apply with existing commit and rollback behavior.
3. Teach supported inference from contents, related records and Git in shipped instructions. Align cleanup, retire, capture, work-reference, tidy-repo and core-cli policy. Preserve linked evidence before removal and keep coverage, preview, approval and Git recovery. Do not infer metadata during installation or automatic hooks.

DECIDE & STATE: use cleanup's transaction rather than broadening active-only frontmatter set, which cannot initialize legacy metadata and would dirty records before consolidation. Historical interpretation remains with the agent; no Git-date heuristic in code.

Tests: RED/GREEN misplaced-member consolidation; missing metadata and legacy body; preserved valid values; stale preimages; collisions/hold/identity; read-only preview; atomic repair plus move and rollback. Repeatable agent evidence cases supplement mechanical tests.

Plan validation: three tasks cover all requirements; no unrelated feature. Repair input identity is exact record path plus expected digest; fields and evidence are agent-authored; output identifies every inferred value and remaining hold. No new persistent store or top-level command.

*Generated by Plan agent; validated by orchestrator.*

## Repository Gate Deferral

- **Gate command (argv JSON):** ["env","PATH=/Library/Developer/CommandLineTools/usr/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.bun/bin:/Users/t2/.antigravity/antigravity/bin:/usr/local/bin:/System/Cryptexes/App/usr/bin:/usr/bin:/bin:/usr/sbin:/sbin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/local/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/bin:/var/run/com.apple.security.cryptexd/codex.system/bootstrap/usr/appleinternal/bin:/pkg/env/global/bin:/opt/homebrew/bin:/Users/t2/.local/bin:/Users/t2/.bun/bin:/Users/t2/.codex/tmp/arg0-macos/codex-arg07WS24B:/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/codex-path:/Users/t2/.antigravity-ide/antigravity-ide/bin:/Users/t2/.antigravity/antigravity/bin","GOFLAGS=-p=2","GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:b872a124119ced264f811a8139b30ef04570386597de6908aab2605559110c8e
- **Repair dependency:** REQ-837
- **Diagnostic evidence:** "FAIL: skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md:16: same-package citation does not resolve in source and installed topology: prompts/"
- **Diagnostic evidence:** "FAIL: skills/do-work/tools/do-work-cli/internal/repositorymodel/testdata/legacy-archive-input.md:29: same-package citation does not resolve in source and installed topology: prompts/"

## Exploration

The existing cleanup Pass 2 only consolidates archive-root REQs. Extend it to explicitly parented misplaced archived members while keeping holds, missing/duplicate parent identity, canonical request identity, standalone and collision cases safe. Duplicate UR identities require inspection beyond REQ CollisionEntries.

For metadata repair, clone/reparse original records before projection; bind original bytes/digest separately. Attach repaired content to the existing move so refusing its destination cannot leave a partial repair. Check the original preimage again at transaction execution before writes. Use requestmodel lossless field writers and distinguish missing from malformed/unclosed frontmatter. Preserve every body byte; do not infer headers for empty/truncated records or compete with blanked-record restoration. Retain the existing link-repoint operation.

Use a transient cleanup input for exact path, expected digest, proposed fields and evidence; no new top-level command or automatic date algorithm. Align timestamp and archive-immutability statements. Existing retirement asset-link holds already identify evidence to preserve.

Required lessons consult: no fitting additional entry; the two matching partial satellites each cost 10,000 tokens and remain explicitly dropped for budget. Touch-conditional prime lessons still apply to the builder.

*Generated by Explore agent; no edits during exploration.*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata_test.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modify)
- `skills/do-work/actions/cleanup.md` (modify)
- `skills/do-work/docs/cleanup-guide.md` (modify)
- `skills/do-work/actions/retire.md` (modify)
- `skills/do-work/actions/capture.md` (modify)
- `skills/do-work/actions/work-reference.md` (modify)
- `skills/do-work-toolbox/actions/tidy-repo.md` (modify)
- `docs/product-requirements/core-cli.md` (modify)

**Files I will NOT touch:** standalone retirement implementation (separate request), installers, active project archives and unrelated queue records.

**Acceptance criteria (restated from REQ):**
- [ ] Supported historical inference, with evidence, without demanding exact values.
- [ ] Preserve valid metadata and original text; clarify only materially unresolved conflicts.
- [ ] Safely repair misplaced members and older formats without invented parents.
- [ ] Clearly preview repairs and remaining holds, including linked evidence.
- [ ] Use existing commands/records/Git with no installation archive mutation.
- [ ] Preserve retirement coverage, preview, approval and Git recovery.
- [ ] Focused mechanical RED/GREEN tests plus repeatable judgment cases.

## Pre-Flight

Canonical preflight and green-gate records both satisfied for the exact request path. Cleanup/requestmodel focused tests pass. Canonical maintainer gate passed at bfd15dccacb11533fc2f4587f8c7b1d138fc9e1b: 448 board and 1,146 CLI tests in 174s. Existing inbox and this run scratch are unrelated and preserved; the active repair metadata is orchestrator-owned. No failed test baseline exclusions.

## Implementation Summary

Cleanup accepts transient evidence-bound metadata proposals, preserves original bytes and valid fields, previews holds, and consolidates explicitly parented misplaced archived members. Repair plus move uses the existing transaction; original digests and parent prerequisites guard application. Shipped instructions now permit narrow supported historical inference while preserving retirement approval and installer immutability.

- `docs/product-requirements/core-cli.md` (modified).
- `skills/do-work-toolbox/actions/tidy-repo.md` (modified).
- `skills/do-work/actions/capture.md` (modified).
- `skills/do-work/actions/cleanup.md` (modified).
- `skills/do-work/actions/retire.md` (modified).
- `skills/do-work/actions/work-reference.md` (modified).
- `skills/do-work/docs/cleanup-guide.md` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata.go` (new).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata_test.go` (new).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan_test.go` (modified).

Review correction keeps legacy parent aliases and all members together; named regression failed before the correction and passes afterward.

Builder evidence: do-work/runs/work-2026-12-07-110027/REQ-834-handback.md.

## Decisions

- **D1:** Keep historical interpretation in the agent. Code accepts only explicit evidence-bound proposals; no Git-time heuristic or persistent repair store.
- **D2:** Preserve every existing nonempty value, including valid historical aliases. Conflicting values are held rather than guessed over. Newly supplied status values use the existing schema, and repaired archived REQs must have a stopped status.
- **D3:** Evidence remains visible in preview and apply change output. No body annotation is added, so original body bytes stay exact. The action tells the caller to retain the output in its maintenance report.
- **D4:** Reuse the transaction and one-level group prerequisites. The parent-repair prerequisite closes the concrete projection-versus-apply gap found during review.
- **D5:** Preserve the existing parent folder spelling for accepted numeric aliases. Duplicate canonical REQ/UR claims still hold every involved record.
- **D6:** Update the prior partial misplaced-UR collision fixture to collide on `notes.md` with one valid parent input. Its old pair of duplicate UR inputs conflicts with the newly required duplicate-identity hold. Independent nonconflicting moves remain tested, and duplicate-parent alias refusal has separate coverage.
- **D7:** Remove cleanup's broad manual staging/commit recipe because it contradicted the canonical transaction and could not safely express metadata repair. Keep the existing command as the sole mechanical owner.

## Remediation

Confirmed review finding: canonical member routing disagreed with the observed parent folder spelling in archive/user-requests. TestMisplacedParentAliasKeepsAllMembersTogether failed first with split destinations. Both planners now preserve the existing parent folder spelling; the test proves preview immutability and applied byte preservation for input, in-folder member and legacy member. Focused metadata/misplacement tests passed in 8.367s. No runtime change outside declared scope.

## Qualification

Requalification over the complete corrected range satisfied both qualification and scope gates. Static unwired-file warnings do not apply: cleanup_commands.go calls BuildMetadataPlan within the Go package, and go test discovers the test file. All 14 declared paths changed; review correction remains within the same two planner files. Valid metadata/body preservation, transaction preimages and coupled moves are covered; named alias regression passes.

## Testing

**Tests run:** 133 focused cleanup/requestmodel/repositorymodel tests in builder; metadata/misplacement focused gate on corrected merge; full canonical maintainer gate on corrected merge.
**Result:** Pass. Final gate185s: 448 board and1,156 CLI tests; slowest CLI test file13.70s. Independent focused recheck9.979s. gofmt, go vet and shipped-reference checks passed.
**Red-green validation:** TestBuildPlanConsolidatesExplicitLegacyMember failed before feature and passed after. Public metadata repair handler rejected the new input before implementation and passes now. TestMetadataRepairMemberWaitsForParentRepair failed before parent prerequisite fix. TestMisplacedParentAliasKeepsAllMembersTogether failed before review correction and now proves read-only preview and preserved committed bytes for all three records.
**Existing tests updated:** Prior misplaced-UR collision fixture now collides on notes rather than duplicating UR identity; duplicate-parent refusal has separate coverage. No original assertion was weakened.
**Walkthrough:** Source-CLI disposable consumer exercised supported body/related-record/Git completion-day inference; original bytes preserved; conflicting ownership and unavailable completion evidence held. Installed-consumer proof is REQ836.
**Heavy verification plan:** CLI integrations, staged-skills, updater and installer selected; held for final drain.

## Review

**Overall: 100%** | corrected candidate 8e47370b62e0084e5fd3f9cd1f506a5fcd51e8a6

Requirements 100%; Code quality 100%; Test adequacy 100%; Scope 100%; Risk Low.
**Important findings:** None remaining. Initial review found aliased parent-folder splitting; corrected within this request and independently rechecked.
**Minor findings:** None.
**Acceptance:** Pass for implementation and local integration. Parent input, inside member and legacy member now use the same observed parent folder; preview and applied bytes are preserved. Metadata and misplacement tests passed in 9.979s. Installed-consumer acceptance remains assigned to REQ-836.
**Restatement sweep:** Archive-edit exceptions, historical dates and recursive consolidation checked across cleanup, capture, retirement, tidy-repo and product rules. Correction restores the documented placement rule; no further stale statement.
**Suggested testing:** Installed-consumer exercise in REQ-836; full project gate parent-owned.
**Follow-ups created:** None (0 findings report only).

Reviewed by review-work action; independent initial review and correction recheck.

## Lessons Learned

**What worked:** Reused lossless metadata writers and the cleanup transaction. Exact original digests plus operation-group prerequisites prevent applying a repair after its evidence or parent has changed.
**What did not:** The first implementation normalized parent identity in the member planner while the misplaced-directory planner preserved folder spelling. Independent review reproduced a split group with a numeric alias.
**Worth knowing:** Identity comparison and physical destination are separate concerns. Test related records both inside and outside a misplaced parent folder; deriving their paths from the same observed parent fixed the defect. See TestMisplacedParentAliasKeepsAllMembersTogether.

## Orientation

[MAP CHANGED] Cleanup now accepts evidence-bound historical metadata proposals and consolidates explicitly parented members from older archive layouts. The agent interprets history; existing parser and transaction code guard the edits. Installer behavior and retirement approval remain unchanged. CLI/action prime paths still resolve; no new module or persistent store.

## Heavy Verification Plan

Range: bfd15dccacb11533fc2f4587f8c7b1d138fc9e1b..8e47370b62e0084e5fd3f9cd1f506a5fcd51e8a6

- do-work-cli-integrations: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "do-work-cli-integrations"] — skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan_test.go matched subtree skills/do-work/tools/do-work-cli
- staged-skills: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "staged-skills"] — skills/do-work-toolbox/actions/tidy-repo.md matched subtree skills; skills/do-work/actions/capture.md matched subtree skills; skills/do-work/actions/cleanup.md matched subtree skills; skills/do-work/actions/retire.md matched subtree skills; skills/do-work/actions/work-reference.md matched subtree skills; skills/do-work/docs/cleanup-guide.md matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata_test.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan_test.go matched subtree skills
- updater: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "updater"] — skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan_test.go matched subtree skills/do-work/tools/do-work-cli
- installer: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "installer"] — skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_metadata_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan_test.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

Target: 8e47370b62e0084e5fd3f9cd1f506a5fcd51e8a6
Execution: 6ce8194ab8dbf89b0a6248a2febb4a22de976ebe

- do-work-cli-integrations: executed, exit0, not skipped, 170s.
- staged-skills: executed, exit0, not skipped, 32s.
- updater: executed, exit0, not skipped, 71s.
- installer: executed, exit0, not skipped, 53s.

## Timing

Observed 2026-12-07T11:11:49Z to 2026-12-07T11:45:48Z: 33m 59s total, 31m 30s attributed across 4 events, 2m 29s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 21m 55s | 1 |
| verification-gate | 6m 41s | 2 |
| exploration-preflight | 2m 54s | 1 |

Slowest stage: builder-work / archive-repair-build, 21m 55s, outcome success.
Slowest command: verification-gate / final-project-gate, 3m 36s, exit 0, env (7 argv tokens).
