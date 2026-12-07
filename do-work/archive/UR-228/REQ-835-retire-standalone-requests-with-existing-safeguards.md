---
id: REQ-835
title: 'Addendum: retire standalone requests with existing safeguards'
status: completed
created_at: 2026-12-07T10:20:23Z
user_request: UR-228
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
related: [REQ-834, REQ-836]
batch: intelligent-archive-maintenance
depends_on: []
addendum_to: REQ-776
claimed_at: 2026-12-07T11:46:22Z
route: C
estimate:
  p50_active_minutes: 50
  confidence: medium
  calculated_at: 2026-12-07T11:46:34Z
  basis:
    - Route C
    - 8-file write set
    - 2 subsystems involved
    - 6 acceptance criteria
    - persistence changes
    - cross-route regression gates
    - full-suite verification
planning_at: 2026-12-07T11:49:35Z
write_set: ["skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go", "skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go", "skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go", "skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go", "skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go", "skills/do-work/actions/retire.md", "skills/do-work/actions/help.md", "docs/product-requirements/core-cli.md"]
dispatch_at: 2026-12-07T11:53:10Z
builder_handback_at: 2026-12-07T12:03:12Z
integration_at: 2026-12-07T12:03:13Z
review_at: 2026-12-07T12:07:24Z
remediation_at: 2026-12-07T12:07:25Z
re_review_at: 2026-12-07T12:07:32Z
kb_status: pending
commit: 5e238843ab4b2314cbe66346609f55dd6f9331d1
heavy_verified_at: 2026-12-07T12:39:15Z
heavy_verified_revision: 6ce8194ab8dbf89b0a6248a2febb4a22de976ebe
completed_at: 2026-12-07T12:40:23Z
release_at: 2026-12-07T12:40:23Z
---
# Addendum: retire standalone requests with existing safeguards

## What

Extend retirement to account for and retire eligible standalone archived requests without inventing parent requests. Explain remaining holds and linked evidence while preserving the existing eligibility, approval and Git recovery behavior.

## Prior Implementation

REQ-776 (retire old covered archived parent requests), committed as `e1205c24e5057b47e48e4fdc613446d9a70a152b`, implemented retirement in the CLI's existing `internal/cleanup` package. The planner, apply step and command live in `retire_plan.go`, `retire_apply.go` and `retire_commands.go`, with the shared lookup and area map in `internal/repositorymodel` and the shipped `skills/do-work/actions/retire.md` instructions. It plans before deleting and commits the retirement transaction with Git recovery. This addendum deliberately extends the original parent-folder-only candidate scope to standalone requests, as explicitly requested, while retaining its safeguards. Read the current implementation and later retirement refinements rather than copying the original specification's superseded details.

## Detailed Requirements

- Include standalone archived requests in retirement discovery and preview. Make the counts distinguish parent request groups and individual work items so older records are not silently omitted.
- Retire eligible parentless requests directly. Keep members of a known parent governed by that parent's complete membership rather than treating misplaced members as independent work.
- Apply the existing completion, age, requirements-coverage, reference, preview, approval and Git-recovery safeguards to standalone candidates as appropriate. Supported metadata repairs from the cleanup workflow must be usable by retirement without demanding exact historical values.
- Explain remaining holds and proposed repair steps clearly, including linked evidence that must be preserved before its containing record or folder can be removed.
- Preserve the existing retirement lookup and ID behavior so removed records remain recoverable from Git and retired IDs are not reused.
- Keep the installed workflow portable and reuse the existing planner, checks and records. Do not add a migration framework, database or invented parent requests.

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

**RED prompt/case:** An old completed standalone request under archive/legacy has requirements coverage and no blocking references. A second standalone request lacks coverage, and a third has linked evidence requiring preservation.

**Why RED now:** The retirement candidate scan currently selects UR folders, so parentless legacy requests never become candidates.

**GREEN when:** Extend the existing retirement tests: the preview accounts for all three records, selects only the eligible one, and explains the others. Approved retirement writes the existing lookup, preserves IDs and recovers original bytes through show; Git revert restores the batch. A request explicitly naming a parent does not escape that group through the standalone path.

**Validation:** Inferred during capture; the user explicitly requested representative consumer tests with sufficient, conflicting and unavailable evidence.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches candidate discovery completeness, deletion boundaries and existing reader contracts. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches retirement reporting and cross-action rules. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Read rules and primes; reuse candidate evaluator and transaction.
- [x] **[APPLY]:** Implemented all eight scoped files with exact-file standalone boundaries.
- [x] **[UNIFY]:** Reviewed all eight manifest paths; focused tests, gofmt, go vet and shipped-reference check passed.

## Full Context

See `do-work/user-requests/UR-228/input.md` for the complete verbatim request and shared constraints.

*Source: Explicit user capture of intelligent archive cleanup and retirement across installed repositories.*

## Triage

**Route: C** — Extends retirement discovery and candidate accounting while retaining deletion, coverage, lookup and Git recovery contracts. Plan how standalone candidates share the existing evaluator and reference boundaries before implementation.

## Plan

1. Discover archived work items through the existing snapshot and add exact-file standalone candidates. Explicit ownership or physical parent-folder membership keeps records governed by their parent; missing, active, retired or ambiguous parents remain held. Hold-folder and canonical-identity protections remain effective.
2. Share member eligibility (status/date/age/coverage/collision/dependencies/follow-up) and reference scanning between candidate kinds. A standalone inventory contains exactly its record, never the surrounding legacy folder or sibling evidence.
3. Carry UR and REQ candidates through preview, always-visible discovered/eligible/held counts and next-step ranking using kind-preserving identities. Replan before one atomic retirement transaction. Emit existing REQ lookup rows without synthetic UR rows; existing show and ID readers need no format changes.
4. Align retirement/help/product rules and prove primary three-record scenario, mixed summaries, known-parent protection, exact deletions, lookup/show/ID continuity/revert, stale plan and rollback.

DECIDE & STATE: one existing evaluator and transaction; no new database, schema or migration framework. Existing repaired date-only timestamps already parse.

Plan validation: each requirement maps to discovery, safeguards, report/apply or proof. Primary risk is folder-prefix reuse for a single-file boundary. Parent identity and observed path are distinct, as the preceding review showed.

## Exploration

Eight-file scope is sufficient; no reader/schema expansion. Extract shared per-member eligibility from evaluateRetireCandidate while keeping parent membership/location checks separate. Snapshot.RequestFiles supplies standalone discovery. Explicit parent references and UR-shaped ancestor folders (including missing input.md and archive/user-requests) must block standalone escape.

Folder-only assumptions are in holdUncommittedCandidate, holdLinkedCandidate, planChanges, verifyRetiredList, empty-directory removal and reporting. Single-record inventory and link containment must be exact-file; emit only existing REQ rows. Retired parser, show and max-ID readers already handle standalone rows. Kind-preserving numeric keys prevent UR/REQ collisions. Hold-folder members need counting before early exit.

Reuse retire_test.go helpers retireRequest(empty parent), installRetireClock, retireAreaMapText, runRetireCLI, retireFindingsFor, requireNoDeletingNextArgv, retireTreeBytes, requireSameTree, requireEmptyIndex, runCleanupGitBytes and retireBaseFixture. Existing beforeRetireDelete/afterRetirePlan seams prove rollback and stale plans. Existing tests filter findings, so an always-visible summary needs no renderer/schema change. Next-step findings remain last. No fitting additional required lessons; partial satellites remain dropped for budget, with touch-conditional reads still applicable.

Generated by Explore agent; read-only.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modify).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modify).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` (modify).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` (new).
- `skills/do-work/actions/retire.md` (modify).
- `skills/do-work/actions/help.md` (modify).
- `docs/product-requirements/core-cli.md` (modify).

**Files I will NOT touch:** Installer, real project archives, standalone lookup schema/readers, unrelated queue state and release metadata (parent finalization owns releases).

**Acceptance criteria:**
- [ ] Discover standalone archived work and explain every hold with separate parent/work-item counts.
- [ ] Preserve complete parent membership; no missing, ambiguous or physical parent can escape through standalone eligibility.
- [ ] Share age, status, coverage, dependency, committed-state and reference safeguards.
- [ ] Delete only an eligible standalone file; retain sibling evidence and do not invent a UR.
- [ ] Existing lookup/show/ID tracking and Git revert remain correct.
- [ ] Preview is read-only; commit approval and fresh-plan rollback stay effective.
- [ ] Focused RED/GREEN includes mixed candidates, all-held counts, alias identity, scope/dirty/reference refusals and recovery.

## Pre-Flight

Canonical preflight and green-gate records both satisfied for the exact request path. Focused cleanup/requestmodel tests pass. Canonical project gate passed at49e02744c8bc068ff49a1e95137ca41ea6d6a787:448 board and1,156 CLI tests,165s total, slowest CLI file14.38s. Inbox/run scratch preserved; other held request metadata remains orchestrator-owned. No failed test baseline exclusions.

## Implementation Summary

Standalone archived requests now share retirement eligibility, reference checks and atomic apply with parent groups. They own exactly one file, preserve siblings, produce existing REQ lookup rows and remain recoverable through show and Git revert. Unresolved explicit or physical parent ownership stays held. Preview always reports distinct candidate/work-item counts.

- `docs/product-requirements/core-cli.md` (modified).
- `skills/do-work/actions/help.md` (modified).
- `skills/do-work/actions/retire.md` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modified).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` (new).

## Decisions

- Keep one member evaluator and transaction; no dependency, reader/schema,
  migration, database or inference algorithm changes.
- Counts describe physical candidate groups/files and distinct member paths.
  A standalone candidate is an archived file outside discovered parent groups;
  unresolved ownership can hold it. Next-step ranking deduplicates canonical
  IDs with their kind preserved.
- Keep canonical identity separate from physical path. Accept numeric aliases
  while holding multiple parent directory spellings, including missing inputs.
- Keep the handback in this commit body so no lifecycle metadata or ninth
  implementation file is needed in the isolated checkout.

## Remediation

Confirmed review finding: physical-parent guard was case-sensitive while cleanup accepted whole numeric case aliases. Added lowercase and mixed-case missing-input cases to TestRetireStandaloneNeverEscapesParentOwnership; both failed before change by retiring the fixture. Reused canonicalCleanupID for the ancestor check; all retirement tests passed13.840s. Correction stayed within the two declared retirement files.

## Qualification

Requalification over complete corrected range satisfied qualification and scope gates. New test-file warning is Go test-discovery convention. All eight scoped files changed. Case-varied parent folder guard now reuses existing canonical identity logic; both new regression cases failed before and pass after. Independent review/recheck found no remaining issue.

## Testing

**Tests run:** 141 focused builder tests, go vet, formatting and shipped-reference checks; full canonical maintainer gate after review correction; focused retirement probe.
**Result:** Pass. Corrected gate194s: 448 board and1,163 CLI tests; slowest CLI file17.77s. Canonical test-gate records scope, focused probe and exact green gate satisfied.
**Red-green validation:** Standalone candidate selection and exact-file retirement failed before implementation and pass afterward. Lowercase and mixed-case missing-parent-input fixtures reproduced ownership escape before the correction; all retirement tests passed afterward in13.840s. Independent correction recheck2.202s.
**Existing tests updated:** Ownership table extended; no assertion removed. Installed-consumer proof follows in REQ-836. Heavy integration lanes held for the final drain.

## Review

**Overall: 100%** | final corrected candidate

Requirements100%; Code quality100%; Test adequacy100%; Scope100%; RiskLow.
**Important findings:** None remaining. Initial review found lowercase/mixedcase parent-folder ownership escape; corrected in this request, reproduced RED/GREEN and independently rechecked.
**Minor findings:** None.
**Acceptance:** Pass for implementation/local integration. Original full review exercised retirement and disposable consumer preview; correction recheck verified ownership holds without eligibility/deletion/byte changes in2.202s. Existing filename/header conflict refusal, exact-file bounds, sibling preservation, lookup/show/max IDs, references and rollback checked. Installed-consumer proof remains REQ836.
**Restatement sweep:** Broadened standalone/parent scope, deletion boundary, counts, next-step identity, approval and recovery checked across action/help/product rules, CLI consumers and tests. Correction restores intended ownership rule; no further stale statement.
**Suggested testing:** Installed-consumer checks in REQ836 and final project gate.
**Follow-ups created:** None (0 findings report only).

Reviewed by review-work action; independent initial review and case correction recheck.

## Lessons Learned

**What worked:** Reused the existing candidate evaluator, transaction and lookup rows; standalone records delete only their own exact file.
**What did not:** A separate case-sensitive parent-folder matcher disagreed with the existing numeric identity rules.
**Worth knowing:** Ownership boundaries must use the same canonical identity parser as discovery, including older aliases and missing parent inputs. The named ownership table now covers lowercase and mixed-case folders.

## Orientation

[MAP CHANGED] Retirement discovers genuine standalone archived work items and parent groups through the same safeguards. Preview distinguishes candidate kinds, references use the exact deletion boundary, and recovery uses existing REQ lookup rows. Existing CLI/action prime paths still resolve; no new module or store.

## Heavy Verification Plan

Range: 49e02744c8bc068ff49a1e95137ca41ea6d6a787..5e238843ab4b2314cbe66346609f55dd6f9331d1

- do-work-cli-integrations: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "do-work-cli-integrations"] — skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go matched subtree skills/do-work/tools/do-work-cli
- staged-skills: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "staged-skills"] — skills/do-work/actions/help.md matched subtree skills; skills/do-work/actions/retire.md matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go matched subtree skills
- updater: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "updater"] — skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go matched subtree skills/do-work/tools/do-work-cli
- installer: ["env", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "bash", "_dev/tests/maintainer-verify.sh", "--heavy-lane", "installer"] — skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

Target: 5e238843ab4b2314cbe66346609f55dd6f9331d1
Execution: 6ce8194ab8dbf89b0a6248a2febb4a22de976ebe

- do-work-cli-integrations: executed, exit0, not skipped, 170s.
- staged-skills: executed, exit0, not skipped, 32s.
- updater: executed, exit0, not skipped, 71s.
- installer: executed, exit0, not skipped, 53s.

## Timing

Observed 2026-12-07T11:47:22Z to 2026-12-07T12:10:46Z: 23m 24s total, 18m 56s attributed across 4 events, 4m 28s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 10m 02s | 1 |
| verification-gate | 6m 09s | 2 |
| exploration-preflight | 2m 45s | 1 |

Slowest stage: builder-work / standalone-retirement-build, 10m 02s, outcome success.
Slowest command: verification-gate / corrected-project-gate, 3m 14s, exit 0, env (7 argv tokens).
