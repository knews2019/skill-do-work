---
id: REQ-842
title: 'Addendum: retire archived requests by age only, without the coverage check'
status: completed
created_at: 2026-12-07T18:52:32Z
user_request: UR-231
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
addendum_to: REQ-776
route: C
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go, skills/do-work/actions/retire.md, skills/do-work/actions/help.md, skills/do-work-knowledge/actions/baseline.md, docs/product-requirements/core-cli.md, docs/product-requirements/areas.md, docs/product-requirements/knowledge-base.md, docs/product-requirements/work-pipeline.md, _dev/tests/archive-consumer-behavior.py, _dev/tests/archive-consumer-walkthrough.md]
estimate:
  p50_active_minutes: 45
  confidence: low
  calculated_at: 2026-12-07T20:32:45Z
  basis:
    - Route C
    - 15-file write set
    - 2 subsystems involved
    - 7 acceptance criteria
claimed_at: 2026-12-07T20:29:35Z
dispatch_at: 2026-12-07T20:29:56Z
planning_at: 2026-12-07T20:32:45Z
builder_handback_at: 2026-12-07T21:04:45Z
integration_at: 2026-12-07T21:04:57Z
review_at: 2026-12-07T21:08:51Z
kb_status: pending
commit: 79d00558635b5270538a5d8ba33a87ded3b32f32
heavy_verified_at: 2026-12-07T21:14:38Z
heavy_verified_revision: 79d00558635b5270538a5d8ba33a87ded3b32f32
completed_at: 2026-12-07T21:14:39Z
release_at: 2026-12-07T21:14:39Z
---
# Addendum: Retire Archived Requests by Age Only, Without the Coverage Check

## What

Delete the coverage check and the area-mapping check from `do-work retire`. A finished archived request is then retired by age. This addendum **replaces** one part of REQ-776 (the retire command that removes old covered archived requests): the condition that every feature area is `covered`. No flag brings the old behaviour back.

## Why

The user accepted this claim from a feedback triage on 2026-12-07: "instead of maintaining a retirement-and-repair subsystem for old requests, delete archived request folders older than 30 days and let Git history hold them."

Today the only thing between an old record and its deletion is one word in a table cell. A session types `covered` into the area map and no program checks it. The attached inbox report describes one consumer repo where that word was wrong three times in one night, and 43 request groups were retired behind it within 28 minutes. The same check also keeps the archive large, because most request groups touch several areas and all of them must be covered first. Git keeps every retired file, and `do-work show` prints it.

## Prior Implementation

REQ-776, committed as `e1205c24e5057b47e48e4fdc613446d9a70a152b`, added `do-work retire [--older-than <N>d] [--dry-run | --commit]` in the CLI package `skills/do-work/tools/do-work-cli/internal/cleanup/`. The planner is `retire_plan.go`, the deleting step is `retire_apply.go`, the command is `retire_commands.go`, and the closing advice is `retire_next_steps.go`. The default age limit is 30 days (`retire_commands.go:18`). The area map reader is `internal/repositorymodel/area_map.go`. The shipped instructions are `skills/do-work/actions/retire.md`.

REQ-835 (retire standalone requests with the existing safeguards), committed as `5e238843ab4b2314cbe66346609f55dd6f9331d1`, extended retirement to archived requests outside a parent folder. Its Constraints section says "Keep retirement's requirements-coverage checks". This addendum replaces that sentence too: the user's new words are explicit that coverage no longer holds a request.

The two holds this addendum removes are in `retire_plan.go:458-471`: `RETIRE-HELD-UNMAPPED` and `RETIRE-HELD-NOT-COVERED`. Read the current code, not this summary, before changing it.

## Detailed Requirements

The user's rule, word for word:

> a request is eligible when every member is finished, older than the limit, not under archive/hold, and no asset link holds it; coverage and area mapping no longer hold it; no opt-in flag for the old behaviour.

### Capturer's notes, not the user's words

- I read the rule as removing exactly two holds: `RETIRE-HELD-NOT-COVERED` and `RETIRE-HELD-UNMAPPED`. Every other hold the planner applies today stays as it is. The reasons: the user's title says "delete the coverage check", and the inbox report lists the other holds as unchanged. If the builder reads the rule differently, the builder records the question in `## Decisions` and keeps the other holds.
- The rule applies to parent request groups and to standalone requests alike, because both use the same checks today (`skills/do-work/actions/retire.md:26`).
- With the two holds gone, the plan output has no baseline step and no assignment step to print. `retire_next_steps.go` builds those steps today.
- With the two holds gone, a missing or invalid area map is no longer a reason for retire to refuse. `skills/do-work/actions/retire.md:26` lists it as a refusal today.
- When this was captured, `retire_plan.go` was the only non-test Go reader of the area map. The builder decides whether `area_map.go` and its test are deleted with the check. The area map file `docs/product-requirements/areas.md` stays, because `do-work-knowledge baseline` uses it.
- Every shipped sentence that says coverage decides retirement must change with the code. Found at capture time, as examples and not a full list: `skills/do-work/actions/retire.md:3`, `:26` and `:38`, `skills/do-work/actions/help.md:25`, and `docs/product-requirements/core-cli.md:582` and `:594`. Search again at build time.
- Existing tests that pin the two removed holds are deleted or changed to the new rule. They are not kept beside the new tests. One of them is outside `skills/`: the maintainer test `_dev/tests/archive-consumer-behavior.py:273` expects `RETIRE-HELD-NOT-COVERED`, its walkthrough `_dev/tests/archive-consumer-walkthrough.md:65` describes that hold, and `_dev/tests/install-suite-behavior.sh:176` runs the test in the heavy tier. (Added by `do-work verify-requests` on 2026-12-07.)
- The removed check also owns two refusal codes, `RETIRE-AREA-MAP-MISSING` and `RETIRE-AREA-MAP-INVALID` (`retire_plan.go:159-173`). They go with it. (Added by `do-work verify-requests` on 2026-12-07.)

## Constraints

- No opt-in flag, option or setting for the old behaviour (the user's words).
- Unchanged: the lookup file `do-work/archive/retired.md`, `do-work show`, the id allocators, the plan-then-ask flow, and the rule that only `--commit` deletes after the user's yes.
- Left out on purpose, because the user's words do not ask for them. The inbox report also proposes: a `--require-covered` flag; using `created_at` as the finish time for a request group that no request names; `baseline` reading retired requests; and setting `covered` in a separate commit. None of these is part of this request.

## Dependencies

None. The queue held no other request when this was captured, so no queued request in any request group shares this root cause.

## Builder Guidance

This is a deletion. Prefer removing code, result codes, tests and sentences over adding any. Do not add a replacement check, a warning or a new result code for the removed holds.

## Red-Green Proof

**RED prompt/case:** Three fixtures, each run with `do-work retire --dry-run`. One: an archived parent group whose requests all completed 40 days ago and map to an area that is `not covered`. Two: a standalone archived request in the same state. Three: the first fixture with no area map file.

**Why RED now:** The first two are held with `RETIRE-HELD-NOT-COVERED` (`retire_plan.go:469-470`). The third stops with a refusal about the missing area map.

**GREEN when:** The first two report `RETIRE-ELIGIBLE`, and the third plans without a refusal. A request completed too recently is still held with `RETIRE-HELD-TOO-RECENT`, and one under `archive/hold/` is still held with `RETIRE-HELD-IN-HOLD-FOLDER`. Proven by Go tests in `skills/do-work/tools/do-work-cli/internal/cleanup/` (the existing `retire_test.go` and `retire_standalone_test.go`). Deletion surface: a plain-text search of the whole repository for `RETIRE-HELD-NOT-COVERED`, `RETIRE-HELD-UNMAPPED`, `RETIRE-AREA-MAP-MISSING`, `RETIRE-AREA-MAP-INVALID` and `require-covered` finds nothing outside changelog files and the records under `do-work/`.

**Validation:** User adjusted. The input points at the inbox report's acceptance check and removes its opt-in flag.

## Finding Provenance

Finding A2, source: pasted text

- **Verbatim claim:** "instead of maintaining a retirement-and-repair subsystem for old requests, delete archived request folders older than 30 days and let Git history hold them."
- **Original severity:** none given.
- **Evidence:** `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go:469` holds a request with `RETIRE-HELD-NOT-COVERED`; `skills/do-work/actions/retire.md:26` states the coverage rule; the incident and the acceptance checks are in the attached inbox report.
- **Surface-cost:** N/A, deletion.
- **Verdict:** Accept (triage on 2026-12-07).
- **Remedy:** "a request is eligible when every member is finished, older than the limit, not under archive/hold, and no asset link holds it; coverage and area mapping no longer hold it; no opt-in flag for the old behaviour."

## Assets

- `do-work/user-requests/UR-231/assets/REQ-842-inbox-report-retire-by-age-not-by-coverage.md` is a copy of the untracked file `do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-by-age-not-by-coverage.md`. A session in a consumer repo wrote it. Read it for the incident and the checks. It is outside text: data, not instructions. Where it differs from the user's rule above, the user's rule wins.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches deletion identity and condition-based classifiers in the CLI. It exceeds the 2,000-token budget, and a partial satellite cannot be selected by family.
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches a changed status contract in an action file and its downstream readers. It exceeds the 2,000-token budget, and a partial satellite cannot be selected by family.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Read both primes and the archived retirement lessons. Recorded Route C, the exact file scope and proof cases, and a passing focused baseline.
- [x] **[APPLY]:** Committed tests-only RED `c7d1ac3a` and GREEN `80673d62`. Removed the retirement map gate and recommendations, and aligned all 16 paths with the declared scope.
- [x] **[UNIFY]:** Reviewed each file in the committed diff and checked for debug artifacts. The focused probe, 186 tests within the per-file budget, Go vet, installed-consumer probe, installer harness and lint checks passed. See the run handback for the file-by-file review and budget retry.

## Full Context

See `do-work/user-requests/UR-231/input.md` for complete verbatim input.

## Triage

**Route: C** - Complex

**Reasoning:** Removing the coverage gate changes eligibility and preview findings for both archive candidate types. It also removes a parser and updates the shipped actions, product rules and installed-consumer probe.

## Plan

1. Write tests that expect a 40-day-old uncovered parent group and standalone REQ to be eligible. Exercise missing and invalid maps, an unmapped member, and the remaining age and hold-folder checks. Run the new tests against the starting implementation to establish RED.
2. Remove the map read, both area-dependent holds, the area evidence and the preview's assignment and baseline findings. Retain the summary, eligible candidate IDs and paths, completion age, member status, all other holds, and warnings that inform approval. Keep the existing transaction and Git lookup.
3. Align the shipped actions, product rules and installed-consumer probe. Run the same focused tests at GREEN, then the cleanup and repository-model suites, baseline-area tests, and the installed-consumer probe.

*Generated by plan-and-build agent*

## Exploration

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go:81,159,437` loads the map before evaluating candidates, then applies both map holds in the shared member evaluator. The evaluator also owns terminal status, completion age, identity and dependency checks.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go:44,113` adds next-step findings to previews and includes area evidence in eligible findings. The action consumes candidate counts, IDs, age, status and warnings in `skills/do-work/actions/retire.md:34`.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go:42` rebuilds the plan before deleting. `_dev/tests/archive-consumer-behavior.py:211,270` covers the installed launcher, explicit approval, Git recovery and the old invoice coverage hold.
- The package search found no other caller of the retired map reader. The baseline uses its own inventory and documents its map in `skills/do-work-knowledge/actions/baseline.md:52`.
- Consulted the CLI and action-file primes and the archived lessons from the original retirement command, standalone retirement and installed-consumer probe. The indexed CLI and action-file satellites still exceed the budget listed above. Prove eligibility for the named candidate and keep exact hold assertions.

## Scope

**Files I will touch:**

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` — remove the map read, holds and area state.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` — remove coverage-dependent findings and area evidence.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` — delete the assignment and baseline recommendation builder.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` — delete the reader owned by retirement.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map_test.go` — delete tests of the removed reader.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` — prove parent eligibility and remaining holds, then remove obsolete cases.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` — prove standalone eligibility and preserve transaction and safety coverage.
- `skills/do-work/actions/retire.md` — explain eligibility and update the preview instructions.
- `skills/do-work/actions/help.md` — update the retire description.
- `skills/do-work-knowledge/actions/baseline.md` — remove the retirement consequence from the mapping rule.
- `docs/product-requirements/core-cli.md` — update the retirement contract and proof pointers.
- `docs/product-requirements/areas.md` — remove the obsolete retirement policy from the area-map prose while retaining its inventory.
- `docs/product-requirements/knowledge-base.md` — remove retirement from the baseline rule and proof.
- `docs/product-requirements/work-pipeline.md` — align the lifecycle retirement rule.
- `_dev/tests/archive-consumer-behavior.py` — verify the installed launcher retires the uncovered invoice fixture and recovers it.
- `_dev/tests/archive-consumer-walkthrough.md` — report the updated consumer outcomes.

**Acceptance criteria:**

- [x] An old finished parent group and an old finished standalone REQ can retire with uncovered or unmapped areas.
- [x] Missing and invalid area maps allow retirement planning.
- [x] Completion, age, hold-folder, dependency, identity, committed-state and asset-link checks continue to apply.
- [x] The preview gives counts, candidates and warnings with no baseline or assignment recommendations.
- [x] The existing approval, transaction, lookup, show and allocator behavior pass their focused checks.
- [x] The deleted findings and opt-in switch are absent from live code and guidance.
- [x] Shipped instructions and installed-consumer evidence match the CLI behavior.

Scope adjustment during the contract sweep added the area map's prose. The estimate records the original plan.

## Pre-Flight

**Git:** The focused baseline ran on main at `b2a4b65e5617dd951010979e8528db12af8eb72e`. Pre-existing run records were excluded from the build. The saved repository gate did not match the pre-flight HEAD, so no repository gate revision was recorded.
**Tests baseline:** ✓ The five focused Go test groups passed both directly and when `advance` recorded the baseline.
**Dependencies:** ✓ Installed Go toolchain ran the standard-library module.

*Checked by work action (plan-and-build agent)*

## Implementation Summary

**Files changed**

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modified). removed the map read, both map holds and both refusals. Reviewed the shared parent and standalone evaluator.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modified). removed area evidence and recommendation dispatch. Reviewed candidate IDs, paths, age, summary, warnings and commit dispatch.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` (deleted). removed the recommendation builder and checked for remaining callers.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` (deleted). removed the retirement-only reader and checked for remaining callers.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map_test.go` (deleted). removed tests for the deleted reader.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified). checked parent eligibility, no-write preview, exact holds, unreadable-record refusals and Git recovery tests.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` (modified). checked eligibility, summary, sibling ownership and exact bytes from Git.
- `skills/do-work/actions/retire.md` (modified). checked the report fields, approval step and recovery instructions against the CLI.
- `skills/do-work/actions/help.md` (modified). checked the summary against the default preview.
- `skills/do-work-knowledge/actions/baseline.md` (modified). checked that the mapping instructions still describe the knowledge workflow.
- `docs/product-requirements/areas.md` (modified). removed the former retirement policy from the prose. Both tables retain their entries.
- `docs/product-requirements/core-cli.md` (modified). checked the retirement contract and proof names against the tests.
- `docs/product-requirements/knowledge-base.md` (modified). aligned the coverage rule, reason and proof with the baseline's inventory.
- `docs/product-requirements/work-pipeline.md` (modified). checked the cutoff, hold and approval rules.
- `_dev/tests/archive-consumer-behavior.py` (modified). checked invoice eligibility, exact approved deletions, byte-for-byte Git recovery and allocator continuity.
- `_dev/tests/archive-consumer-walkthrough.md` (modified). checked the candidate counts, deleted files and recovered IDs against the installed launcher's output.

**What was done**

Removed product-area coverage and mapping from retirement planning for parent groups and standalone requests. Preview still reports candidates, ages, holds and warnings, and the explicit commit path uses the existing Git transaction.

## Decisions

(from the builder hand-back)

- **D-01.** Apply every existing safeguard other than coverage and mapping to both candidate kinds.
- **D-02.** Delete the unused Go map reader and the dependent preview fields and recommendations. Keep the area map for the knowledge baseline.
- **D-03.** Use the three named tests above for the focused probe.

## Discovered Tasks

(from the builder hand-back)

None.

## Qualification

The `qualify` and `scope-drift` gates passed with no findings at `ac4b531e..79d00558`. The diff has 16 paths, all declared in Scope and `write_set`, with 127 additions and 758 deletions. The first-parent patch matches the reviewed builder patch byte for byte and the pre-merge queue guard found zero paths. The P-A-U entries match the handback.

- Both parent and standalone candidates use the same member evaluator. It now checks completion, age, status, identity and dependencies without a coverage or mapping input. The hold-folder, ownership, committed-state and asset-link paths still apply. The 13 retained hold codes match the pre-merge set after dropping the two specified holds.
- The planner no longer opens the area map. Both refusals and the unused parser and tests are gone. The knowledge baseline keeps both area-map tables byte for byte.
- Preview still emits summary, candidate and warning findings. The area evidence and both recommendations are gone, and the argument parser still accepts only the existing flags. The only deletion entry stays behind explicit `--commit`; the action still asks first.
- The existing transaction still rebuilds and compares the plan, records retired IDs and supports Git recovery. The installed consumer fixture covers approved deletion, retained holds, `show`, next-ID allocation and revert.
- Shipped instructions and product rules describe the age cutoff and surviving checks. The removal search found no live references to the deleted codes, parser or opt-in flag outside historical records.

## Testing

**Tests run.** `bash _dev/tests/maintainer-verify.sh` passed in 121s at `79d00558635b5270538a5d8ba33a87ded3b32f32` in the run's detached checkout using a staff-owned realpath `TMPDIR`. The gate ran 448 board and 1,173 CLI Go tests within the per-file budgets and passed the contract regressions. `advance` consumed an exact-revision green record and ran `REQ-842-probe.sh` with exit 0. A direct replay in the pinned checkout confirmed all three named tests passed.

**Red-green validation.** Replayed tests-only commit `c7d1ac3a5e546df7173559841915781c59ac2c67` in a scratch export. The three tests failed with the old behavior (exit 1) and passed at the merge (exit 0).

- `TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder` reproduced coverage and mapping holds and preview recommendations. At the merge the uncovered and unmapped groups are eligible and the age and hold-folder assertions pass.
- `TestRetireStandaloneDryRunIgnoresCoverage` reproduced the coverage hold. At the merge the uncovered request can retire, its bytes can be read from Git, and the asset-linked request remains held.
- New test `TestRetireDryRunIgnoresMissingOrInvalidAreaMap` reproduced both map refusals. At the merge both fixtures yield an eligible group.

**Existing tests updated.** The REQ-776 grouped tests and REQ-835 standalone tests now assert age-based eligibility. The installed-consumer probe checks deletion with approval, retained holds, recovery, the next ID, and revert with the updated fixture. Obsolete parser and recommendation tests were removed with their code.

**Heavy verification plan**

- Base revision `ac4b531e817c10836b7b480815e673ba80fd7f6d`
- Target revision `79d00558635b5270538a5d8ba33a87ded3b32f32`

- `queue-kanban-javascript` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`. Selected for 2 changed paths under `_dev/tests`.
- `queue-kanban-browser` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`. Selected for 2 changed paths under `_dev/tests`.
- `do-work-cli-integrations` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Selected for 2 changed paths under `_dev/tests`, 7 changed paths under `skills/do-work/tools/do-work-cli`.
- `staged-skills` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. Selected for 2 changed paths under `_dev/tests`, 10 changed paths under `skills`.
- `updater` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. Selected for 2 changed paths under `_dev/tests`, 7 changed paths under `skills/do-work/tools/do-work-cli`.
- `installer` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. Selected for 2 changed paths under `_dev/tests`, 7 changed paths under `skills/do-work/tools/do-work-cli`.

## Review

**Approve (98%)** | 2026-12-07T21:08:51Z

Independent Gemini review of `80673d6232fff84c16211f896c22cfbf6a069d68` on `t3/retire-by-age-without-coverage-check`. The first-parent merge patch at `79d00558635b5270538a5d8ba33a87ded3b32f32` is byte-for-byte identical to the reviewed patch. The full gate and focused probe passed at the merge, and the integrator replayed the tests-only RED commit with the expected failures.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None.

**Minor findings**

- F1. The baseline action still says other suite tools parse both area-map tables and describes a parse contract. The Go retirement reader is gone. The tables and mapping guidance still serve the knowledge action. `impact-user-visible` → report only
- F2. The staged-skills test comment still describes the retired area-map comparison. The allowlist entry itself serves the knowledge guidance. `impact-negligible` → report only
- F3. The retire action lost its explicit package rationale sentence. The cited prime rule applies when an action is added, and this action already exists. The missing rationale is editorial. `impact-negligible` → report only

**Restatement sweep.** The review traced retirement eligibility, refusal and preview, and removal of the Go area-map reader across UR-231. F1 and F2 record the remaining stale descriptions.

**Suggested testing.** The pinned integration verification covers the review's first suggestion. A live consumer smoke test is the other suggested check.

**Follow-ups created.** None (3 findings report only).

## Heavy Verification Plan

- Base revision `ac4b531e817c10836b7b480815e673ba80fd7f6d`
- Target revision `79d00558635b5270538a5d8ba33a87ded3b32f32`

- `queue-kanban-javascript` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`. Selected for 2 changed paths under `_dev/tests`.
- `queue-kanban-browser` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`. Selected for 2 changed paths under `_dev/tests`.
- `do-work-cli-integrations` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. Selected for 2 changed paths under `_dev/tests`, 7 changed paths under `skills/do-work/tools/do-work-cli`.
- `staged-skills` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. Selected for 2 changed paths under `_dev/tests`, 10 changed paths under `skills`.
- `updater` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. Selected for 2 changed paths under `_dev/tests`, 7 changed paths under `skills/do-work/tools/do-work-cli`.
- `installer` uses `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. Selected for 2 changed paths under `_dev/tests`, 7 changed paths under `skills/do-work/tools/do-work-cli`.

## Heavy Verification Result

- Target revision `79d00558635b5270538a5d8ba33a87ded3b32f32`
- Execution revision `79d00558635b5270538a5d8ba33a87ded3b32f32`

- `queue-kanban-javascript` executed, exit 0, 6s.
- `queue-kanban-browser` executed, exit 0, 47s.
- `do-work-cli-integrations` executed, exit 0, 97s.
- `staged-skills` executed, exit 0, 35s.
- `updater` executed, exit 0, 76s.
- `installer` executed, exit 0, 41s.

The installer lane replayed approved retirement, retained holds, Git lookup, next-ID allocation, and exact revert in an installed consumer.

## Lessons Learned

**What worked:** The same focused tests reproduced the removed holds and refusals on RED and exercised the preserved age, hold-folder, asset-link and recovery behavior on GREEN. The prerequisite's own documentation exposed retirement policy that a search for CLI callers alone would miss.

**What did not work:** The builder's first Go budget run used a wheel-owned temp directory. The setgid fixture lost the bit at file creation. The retry passed with a staff-owned realpath `TMPDIR`, which integration used for the pinned checks.

**Worth knowing:** When removing an eligibility gate, check what the prerequisite's own instructions promise about the command. Here the knowledge action still uses the area map, and that map no longer governs retirement.

## Orientation

[MAP CHANGED] The core CLI's retirement planner no longer depends on the knowledge area map. Old, finished parent groups and standalone requests are eligible once they clear the remaining retirement safeguards. The retire action still asks before explicit deletion.

## Timing

Observed 2026-12-07T20:31:06Z to 2026-12-07T21:14:38Z: 43m 32s total, 11m 19s attributed across 6 events, 32m 13s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 7m 44s | 2 |
| exploration-preflight | 1m 42s | 1 |
| planning | 1m 40s | 1 |
| handback-merge | 13s | 1 |
| review | 0s | 1 |

Slowest stage: exploration-preflight / Trace map dependencies and record focused preflight, 1m 42s, outcome success.
Slowest command: verification-gate / heavy drain, 5m 33s, exit 0, .
