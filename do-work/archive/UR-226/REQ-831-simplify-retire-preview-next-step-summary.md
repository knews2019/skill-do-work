---
id: REQ-831
title: 'Addendum: simplify the retire preview''s next-step summary'
status: completed
route: B
created_at: 2026-12-06T21:06:13Z
user_request: UR-226
addendum_to: REQ-830
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go, skills/do-work/actions/retire.md, docs/product-requirements/core-cli.md]
claimed_at: 2026-12-06T21:07:35Z
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-06T21:08:23Z
  basis:
    - Route B
    - 6-file write set
    - 2 subsystems involved
    - 7 acceptance criteria
gate_deferred: 'true'
depends_on: [REQ-832]
status_changed_at: 2026-12-06T21:25:24Z
dispatch_at: 2026-12-06T21:30:32Z
builder_handback_at: 2026-12-06T21:31:42Z
integration_at: 2026-12-06T21:31:42Z
review_at: 2026-12-06T21:33:46Z
remediation_at: 2026-12-06T21:34:16Z
re_review_at: 2026-12-06T21:40:14Z
kb_status: pending
commit: d706c7155793653cd1cce2ab3d2e308c8c0da3e8
heavy_verified_at: 2026-12-06T21:46:04Z
heavy_verified_revision: d706c7155793653cd1cce2ab3d2e308c8c0da3e8
completed_at: 2026-12-06T21:46:04Z
release_at: 2026-12-06T21:46:04Z
---
# Addendum: Simplify the Retire Preview's Next-Step Summary

## What

This REQ replaces three parts of REQ-830 (the retire preview ends with a computed what-to-do-next summary) with simpler ones, and adds two sentences to the retire action. The ranking and the other counts stay as they are.

The request, in the maintainer's words, verbatim:

> simplify the retire preview's next-step summary. Remove the open-question count: a baseline step says "create" when the area map names no rules file or the named file does not exist, and "finish" otherwise, and it carries the file path. Remove the id lists from next-step findings. For an assignment step, count a request as waiting only for assignment whenever missing areas are its only hold, even when its work items cite several guides. In the retire action, say that a shared guide can be fixed by listing it in one area row, and say where the member status entries live.

## Why

A code review of the shipped summary on 2026-12-06 found four problems. Each part of this request removes the cause of one or more of them.

- **The open-question count can give wrong advice.** The program counts `- [ ] ` lines under a `## Pending questions` heading. `skills/do-work-knowledge/actions/baseline.md` does not promise that format, so a rules file with questions written another way reports zero. When the area map names a rules file that no longer exists, the step still says "finish".
- **One assignment count is too low.** A request whose work items cite two different unlisted guides gets credit in no group. On 2026-12-06, 46 requests had the missing area as their only hold, and the three assignment steps reported 20, 7 and 17, which is 44.
- **The id lists are too long to use.** One step carries 319 ids, and the action is told to put ids in a spoken reference list. The held findings already carry every id. Two small defects exist only in the id handling: the spelling taken from a duplicate folder under `do-work/archive/hold/`, and ids sorted as text.
- **The rewritten action text lost a route.** Step 2 of the retire action tells the reader to assign work items with `do-work-knowledge baseline areas`. For a shared guide, listing that guide in one area row assigns all its work items at once. The text before REQ-830 pointed at the work item's `prime_files`. The new text also no longer says that `member_status` entries live in `observed_evidence`.

## Prior Implementation

- REQ-830 shipped in version 0.336.0. The builder commits are `69d448c6` and `cfd987df`, merged in `fb1750f7`.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` builds the `RETIRE-NEXT-STEP` findings. It chooses "create" when `AreaRequirements(area)` is `none` and "finish" otherwise (near line 55). It reads the rules file with `ReadAreaRequirements` and counts unchecked items under "Pending questions" (near line 114). It gives an assignment group the only-hold credit only when the group holds every unmapped member of the request (near line 75). It fills `AffectedIDs` with request ids and work item ids (near lines 93 and 108).
- `AreaRequirements` and `ReadAreaRequirements` live in `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go`. `retire_next_steps.go` is the only caller of `ReadAreaRequirements`.
- Tests in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`: `TestRetirePreviewRanksNextSteps` pins `open_questions=` and requires "finish" after the rules file is removed. `TestRetirePreviewGroupsOverlappingGuidesAndUncitedItems` pins the group credit. `TestRetirePreviewCountsAliasedUserRequestOnce` pins that two spellings of one request count once. `TestRetirePreviewWithOnlyAnAgeHold` pins the empty case.
- Step 2 of `skills/do-work/actions/retire.md` speaks the findings. It says: "Say a baseline has open questions only when its `open_questions` count is positive. Otherwise describe it as incomplete."
- `docs/product-requirements/core-cli.md`, rule "The retirement preview ranks the next steps", says: "A finish step mentions open questions only when the requirements file records them." and "followed by id references".

## How This Relates to REQ-830

This REQ replaces three statements of REQ-830 and keeps the rest.

- Replaced: "Attribute a baseline hold to open questions only when its requirements file records an unresolved question." The program no longer reads questions.
- Replaced for next-step findings only: "Ids go at the end." The spoken report still ends with a reference list for the eligible and held requests, from their own findings.
- Replaced for assignment steps: the meaning of the only-hold count, as the request above states it.
- The step name "finish a baseline that has open questions" in REQ-830 named an example. The general condition is a rules file that exists for an area that is not covered.

## Detailed Requirements

- Remove the open-question count from the next-step findings.
- A baseline step says "create" when the area map names no rules file or the named file does not exist, and "finish" otherwise.
- A baseline step carries the file path.
- Remove the id lists from next-step findings.
- For an assignment step, count a request as waiting only for assignment whenever missing areas are its only hold, even when its work items cite several guides.
- In the retire action, say that a shared guide can be fixed by listing it in one area row.
- In the retire action, say where the member status entries live.

## Constraints

- The ranking, the count of requests touched, the distinct count of one request with two spellings, and the empty case keep their behavior.
- The summary still changes no eligibility rule, no exit status and no part of the `--commit` path.
- No new question format, no list of accepted checkbox spellings and no "unknown count" state. The maintainer chose deletion over a wider parser.
- Delete code that the change leaves without a caller.

## Dependencies

None.

## Builder Guidance

- Certainty: firm on all five parts.
- Scope: the smallest change. Most of it is deletion.
- The rule baseline step of the review applies: the rule "The retirement preview ranks the next steps" in `docs/product-requirements/core-cli.md` changes with this REQ, and its Proof line must name the tests that pin it.

## Red-Green Proof

**RED prompt/case:** three cases through `retire --dry-run` on a test repository.

1. The area map names a rules file for an uncovered area, and the file does not exist.
2. One old request has two work items with no area. Each cites a different guide that no area lists. The request has no other hold.
3. Any preview that emits a next step.

**Why RED now:** in case 1 the step says `action=finish`. In case 2 both assignment steps report `only_hold=0`. In case 3 the step carries ids, and a "finish" step for a readable file carries `open_questions=`.
**GREEN when:** in case 1 the step says `action=create` and carries the named path. In case 2 both assignment steps report `only_hold=1`. In case 3 the step carries no ids and no `open_questions=` entry, and a "finish" step carries the path of its rules file.
**Validation:** Inferred during capture

## Capturer's notes, not the maintainer's words

- "Carries the file path" applies to a "finish" step and to a "create" step whose rules file is named but missing. A "create" step for an area whose cell is `none` has no path to carry.
- After the change, one request can be counted as "waits only for assignment" in two overlapping assignment steps. The action text should say that such a request waits for all its assignments, so no step promises to free it alone.
- "Does not exist" is a file system check. A named path that exists and is not a regular file is the builder's call, and the smallest answer is to treat it like a missing file.
- Two cosmetic review notes are not part of the request: two tests have no comment that names the failure they guard, and ids are sorted as text. Removing the id lists removes the second. The first can be fixed when the tests are edited for this REQ.
- The retire action's Step 2 keeps its listening rule: prose or simple lists, no table.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — about 10,000 tokens and `slugged: partial`, over the 2000-token budget, so no targeted entry is legal. Its owning prime governs the retire code this REQ changes, and its families `assertion-passes-when-feature-is-dead` and `closed-enumeration-for-a-condition` match a test that pinned wrong advice and a parser that would grow by spelling.
- `_dev/primes/lessons-action-files.md` — about 10,000 tokens and `slugged: partial`, over budget. It matches a change to an action file's steps.

## Full Context
See `do-work/user-requests/UR-226/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Collect overlapping assignment counts, check each baseline path once and remove obsolete question parsing.
- [x] **[APPLY]:** Simplified the summary, updated the action and its product rule, and removed the unused parser counter.
- [x] **[UNIFY]:** Reviewed the merged file manifest, Go formatting, focused test evidence and diff hygiene.
*Source: the maintainer's capture request of 2026-12-06, quoted in full under What.*

## Triage

**Route: B**. Simplify the existing recommendations, their regression fixtures and the two documents defining the preview.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Only the next-step generator reads baseline contents and consumes the Markdown checkbox counter. The area map provides the configured path; the existing planner demonstrates contained filesystem checks. The action must preserve per-item assignment for guides spanning unrelated feature areas.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` (modify)
- `skills/do-work/actions/retire.md` (modify)
- `docs/product-requirements/core-cli.md` (modify)

**Acceptance criteria:** Emit create or finish with the configured file path, remove question counts and summary ID lists, count mapping-only requests in every applicable guide group, and retain ranking, identity deduplication, ordinary findings and commit behavior. Document the guide-mapping option and the member-status evidence location.

## Repository Gate Deferral

- **Gate command (argv JSON):** ["env","GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:6d7fb3828e8fcc27a2aea3d5e7da400bf492f875725199adc02ea514e1d3cd1f
- **Repair dependency:** REQ-832
- **Diagnostic evidence:** "Revision 7ac0db4ec24f8ff38c37f84c3ec537642edc5229"
- **Diagnostic evidence:** "FAIL: internal/toolboxcommands/report_second_opinion_test.go accumulated 44.96s; each test file must finish under 30s"
- **Diagnostic evidence:** "FAIL: internal/finalization/finalization_recovery_test.go accumulated 34.66s; each test file must finish under 30s"
- **Diagnostic evidence:** "FAIL: internal/publication/defer_gate_test.go accumulated 34.30s; each test file must finish under 30s"

## Pre-Flight

The focused retirement tests passed. The full maintainer check initially returned 1 twice on test-file wall times. Repair REQ-832 verified the same command with two concurrent Go packages and closed with an empty project diff. On resumption the exact gate returned 0 at the new claim revision with the same package limit and Git from Command Line Tools. Both request-bound preflight records are satisfied.

## Implementation Summary

**Files changed:**
- `docs/product-requirements/core-cli.md` (modified)
- `skills/do-work/actions/retire.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go` (modified)

**What was done:** The CLI ranks the summary using distinct requests, emits counts without ID lists, and classifies baselines using the configured path. The retire action describes overlapping assignment groups and locates member status details in the original findings. The product rule and dry-run regression tests cover the changed contract.

## Decisions

The baseline check uses metadata under an open repository root. A named nonregular entry (including a final symlink) yields create. If inspection cannot establish absence, the preview keeps finish and carries the path. Assignment counts are per guide. The same request can count in several groups.

## Initial Qualification

Passed the typed qualification and scope checks for `f690617b..b1f1d83e`. All six changed paths match the scope. The cleanup generator uses existing plan candidates, moves baseline inspection to row creation, and preserves rank and tie order. The area map and visible-section scanner drop the unused content reader and counter. The edited tests exercise the normal dry-run entry point. The action and product rule match the new finding shape. Before and after CLI runs on this repository had the same 326 ordinary findings after normalizing the age cutoff. All seven ranked steps matched independent counts derived from the per-request holds, including 25 assignment-only requests in the busiest guide group.

## Initial Review

First independent review of `f690617b..b1f1d83e` scored 84%, with partial acceptance. A disposable repository demonstrated one user-visible finding: if the path to the configured rules file traverses an ordinary file, the filesystem reports ENOTDIR and the preview says finish. The rules file cannot exist at that path. The other acceptance probes passed, including directories, symlinks, an empty cell, overlap, aliases, ranking and ordinary findings. The action and product rule had no stale consumer restatement. The builder is correcting this finding in the same request.

## Qualification

The remediated range `f690617b..d706c715` passed the typed qualification and scope checks. The change to baseline classification handles a non-directory ancestor as definite absence. The CLI regression recreates that condition with a regular file as a path component, and the product rule specifies how named nonregular entries are handled. The changed file manifest is identical to the first review.

## Testing

The original baseline gate exited 1 and its mandatory retry also exited 1. The repair and resumed baseline both passed with two Go packages at a time. The first integration gate was superseded by the review fix and stopped. The complete maintainer gate on the remediated merge passed, including shell lint, gofmt, CLI and board vet, contract tests and uncached Go tests. The final focused retirement probe and all three testing gate records passed.
- 447 uncached Go tests in 35s. Slowest test file generate_test.go:11.37s.
- 1144 uncached Go tests in 215s. Slowest test file internal/lifecycleadvance/run_scope_capacity_test.go:29.29s.

**Red-green validation**

- `TestRetirePreviewRanksNextSteps` failed against the former implementation on the action, path, question count and ID list, then passed. During review it also reproduced the incorrect finish when a regular file blocked the parent directory and passed after the correction.
- `TestRetirePreviewGroupsOverlappingGuidesAndUncitedItems` failed on each overlapping group before the change and passed afterward. These test updates intentionally replace the corresponding REQ-830 expectations. The existing alias and age-only regressions passed.

The heavy planner selected CLI integrations, staged skills, updater and installer. Commands and selection reasons are in the heavy plan.

## Review

**Approved, 100%.** Independent re-review of `f690617b..d706c715` passed requirements, code quality, test adequacy and scope. Risk low. Local acceptance passed. The reviewer reran all retirement and model tests and a seven-case public CLI fixture covering regular and missing files, nonregular entries, a regular file in place of a directory, and unnamed paths. The original issue is resolved. No residual findings or follow-ups. The action and product rule match the changed output.

## Lessons Learned

- Compare the new per-guide counts against the ordinary per-request holds. This checks overlapping groups against independent evidence on the live archive.
- Check a named path with a regular file in place of its parent directory. That condition reports ENOTDIR and is distinct from an indeterminate inspection error.

## Orientation

The retirement preview names the baseline file to create or finish. It now shows how many requests in each guide group wait only for area assignments, even when a request spans several guides.

## Heavy Verification Plan

Range `f690617beb9aa2cb00a370d12d9fcf68894a1b70..d706c7155793653cd1cce2ab3d2e308c8c0da3e8`.

- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work/actions/retire.md matched subtree skills skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go matched subtree skills skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go matched subtree skills
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go matched subtree skills/do-work/tools/do-work-cli
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

Target `d706c7155793653cd1cce2ab3d2e308c8c0da3e8`, execution `d706c7155793653cd1cce2ab3d2e308c8c0da3e8`.

- `do-work-cli-integrations` executed, exit 0, 168s.
- `staged-skills` executed, exit 0, 44s.
- `updater` executed, exit 0, 86s.
- `installer` executed, exit 0, 43s.

## Timing

Observed 2026-12-06T21:08:25Z to 2026-12-06T21:39:56Z: 31m 31s total, 18m 24s attributed across 4 events, 13m 07s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 18m 24s | 4 |

Slowest command: verification-gate / integrated maintainer gate, 5m 07s, exit 0, env (5 argv tokens).
