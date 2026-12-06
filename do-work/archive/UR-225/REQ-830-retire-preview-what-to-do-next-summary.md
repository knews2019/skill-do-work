---
id: REQ-830
title: 'Addendum: the retire preview ends with a computed what-to-do-next summary'
status: completed
kb_status: pending
route: B
created_at: 2026-12-06T20:23:15Z
user_request: UR-225
addendum_to: REQ-776
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go, docs/product-requirements/core-cli.md, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go, skills/do-work/actions/retire.md]
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-06T20:25:27Z
  basis:
    - Route B
    - 5-file write set
    - 2 subsystems involved
    - 9 acceptance criteria
claimed_at: 2026-12-06T20:27:28Z
dispatch_at: 2026-12-06T20:31:20Z
builder_handback_at: 2026-12-06T20:35:11Z
integration_at: 2026-12-06T20:35:11Z
review_at: 2026-12-06T20:37:49Z
commit: fb1750f760bde40b2abac82b8c18f033bdefafca
heavy_verified_at: 2026-12-06T20:41:51Z
heavy_verified_revision: fb1750f760bde40b2abac82b8c18f033bdefafca
completed_at: 2026-12-06T20:41:51Z
release_at: 2026-12-06T20:41:51Z
---
# Addendum: The Retire Preview Ends With a Computed What-to-Do-Next Summary

## What

This REQ extends REQ-776 (Retire command removes old covered archived URs). It adds a summary to the end of the preview and changes no eligibility rule.

The request, in the maintainer's words, verbatim:

> the retire preview ends with a computed "what to do next" summary. It covers three steps, ordered by requests touched: assign work items that have no area (grouped by the guide they cite), finish a baseline that has open questions, create a missing baseline. Each step shows how many requests it frees alone and how many more it blocks with other holds. The program emits counts, the action file speaks them, and ids go at the end.

## Why

The maintainer's first wording of the idea, verbatim, from earlier in the same session:

> part of the do-work retire you should also tell me what areas are good candidates to create `do-work-knowledge baseline <area>`

The preview answers "what can go now" and stops. On 2026-12-06 the answer was "nothing", and the maintainer had to ask several more times to learn what work would change that. The preview already holds the answer, spread over about 400 kilobytes of findings that an agent cannot total reliably by reading.

Numbers from the dry run of 2026-12-06, for scale:

- 191 user requests are held.
- 474 work items belong to no feature area. They hold 147 user requests, and for 46 of those it is the only hold.
- Of the 474, 221 cite `_dev/primes/prime-action-files.md` and 153 cite `_dev/primes/prime-shell-commands.md`. No row of the area map lists either guide. 158 cite no guide.
- 21 user requests are held only because an area is not covered: 15 need `kanban-board`, 1 needs `suite-releases`, and 5 need both.
- `kanban-board` has a requirements file with two open pending questions. `suite-releases` has a guide and no requirements file.

A summary that named only baselines would describe 21 of the 191 held requests and hide the largest blocker.

## Prior Implementation

- REQ-776 shipped the command in commit `e1205c24` (version 0.335.14). REQ-821 (the retire plan names each member that did not close cleanly) and REQ-825 (a mention that nothing reads stops blocking retirement) later added `member_status` evidence and the `RETIRE-WARN-CODE-REFERENCE` warning to the preview.
- `evaluateRetireCandidate` in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` records every hold per user request. It maps a work item to its areas with `areaMap.AreasForRequest(memberID, prime_files)` and adds `RETIRE-HELD-UNMAPPED` or `RETIRE-HELD-NOT-COVERED`. Each candidate keeps its `holds` and its `areaNames`.
- `planResult` in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` turns the candidates into findings: one `RETIRE-ELIGIBLE` per eligible user request and one `RETIRE-HELD-*` per user request and reason.
- `AreaMap` in `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` keeps each area's state and its guides. It does not keep the `Requirements` cell today.
- Step 2 of `skills/do-work/actions/retire.md` tells the agent how to report eligible and held user requests.
- Tests live in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`.

## Detailed Requirements

- The retire preview ends with a computed "what to do next" summary.
- The summary covers three steps: assign work items that have no area, finish a baseline that has open questions, create a missing baseline.
- Work items that have no area are grouped by the guide they cite.
- The steps are ordered by requests touched.
- Each step shows how many requests it frees alone and how many more it blocks with other holds.
- The program emits counts. The action file speaks them.
- Ids go at the end.
- Attribute a baseline hold to open questions only when its requirements file records an unresolved question.
- When none of the three steps applies, close the preview with a sentence saying there is no assignment or baseline work to recommend.

## Constraints

- The summary changes no eligibility rule, no exit status and no part of the `--commit` path.
- `retire` still edits no baseline, no area map and no guide. It names the action that does: `do-work-knowledge baseline areas` or `do-work-knowledge baseline <area>`.
- The program does not promise a gain it cannot know. A work item with no area can land in a covered or an uncovered area, so the summary reports how many requests wait for an assignment and does not call them eligible.
- No sentence of the spoken report is written in Go. The program emits names and counts.

## Open Questions

- [~] How is a work item counted when it cites several guides, or none? → Builder decides. Recommended by the capturer: count it once under each guide it cites that no area lists, and put items that cite no guide in their own group.
- [~] What exactly is "requests touched"? → Builder decides. Recommended by the capturer: the requests a step frees alone plus the requests it blocks with other holds.

## Dependencies

None.

## Builder Guidance

- Certainty: firm on the three steps, the two numbers per step, and the split between program and action file.
- "Frees alone" means the step clears the last hold of a whole user request. A request that is also too recent, or held for any other reason, counts under "blocks with other holds". A request that needs two areas counts once, and no single area frees it alone.
- Use the area map to identify a missing baseline. For an existing baseline, check its Pending questions section before saying there are open questions. An uncovered area can still need rules even when every question is answered. In that case describe the baseline as incomplete.
- The spoken report in Step 2 of the action is prose or simple lists with no table. The maintainer listens to reports, and said in the session: "don't use tables, my TTS does not pick them up" and "keep ur/req numbers there only for reference, but don't assume I know what they are".

## Red-Green Proof

Run the dry-run preview with one covered area, an uncovered area A with an unchecked entry under Pending questions, an area B with no baseline, and an unmapped guide G. Give two user requests only the area A hold, one both area holds, one only the guide G hold, and one both the guide G hold and the age hold.

The current preview ends after the per-request findings. The passing summary orders the steps by distinct requests touched:

1. Finish area A's baseline with open questions. It frees two requests alone and shares a hold on one more.
2. Assign work citing guide G. One request waits only for assignment and one also has an age hold.
3. Create area B's baseline. It frees zero requests alone and shares a hold on one.

In the same fixture, mark the question answered and leave area A uncovered. Check that the summary stops attributing the hold to open questions. In a separate preview with only an age hold, check that the spoken report closes with the no-next-step sentence. In each case preserve the eligible list, held findings and exit status.

**Validation:** Inferred during capture and refined during verification.

## Capturer's notes, not the maintainer's words

- The maintainer's text names the three steps in one order and also says "ordered by requests touched". The capturer reads the second as the rule for the output and the first as a plain list of the three kinds.
- Whether the summary is one finding or one finding per step is the builder's choice. Keep ids in `affected_ids`, so the action can put them at the end.
- If the change adds a rule in force, the rule baseline step of the review applies (`docs/product-requirements/core-cli.md`, section "Retirement plans").
- Assigning the two shared guides to an area, or assigning the 474 work items, is not part of this REQ. It is a run of the existing `do-work-knowledge baseline areas` action and the maintainer's judgment.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — about 10,000 tokens and `slugged: partial`, over the 2000-token budget, so no targeted entry is legal. Its owning prime governs the retire code this REQ changes, and its families `destructive-next-argv` and `closed-enumeration-for-a-condition` match a summary finding that points at a next action.
- `_dev/primes/lessons-action-files.md` — about 10,000 tokens and `slugged: partial`, over budget. It matches a change to an action file's steps.

## Full Context
See `do-work/user-requests/UR-225/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Use the existing holds and area map to compute one row per suggested action.
- [x] **[APPLY]:** Implemented the preview in the scoped files and reproduced the missing summary before adding it.
- [x] **[UNIFY]:** Compared the merge to scope, reran the retirement tests, and verified the merged maintainer gate and live dry-run output.
*Source: the maintainer's capture request of 2026-12-06, quoted in full under What.*

## Triage

**Route: B**. Extend the existing retirement planner and spoken preview. The data sources and intended behavior are known.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

The planner retains whole-request holds, including partially mapped members. The area parser already reads the requirements cell. Count after all holds have been collected. Use visible Markdown and repository-contained file access for optional baseline evidence.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go` (modify) — share visible-line handling for unanswered baseline questions.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` (modify)
- `skills/do-work/actions/retire.md` (modify)
- `docs/product-requirements/core-cli.md` (modify)

**Acceptance criteria:** Rank each assignment guide and baseline area by distinct requests, split exclusive and shared holds, preserve eligibility and commit behavior, report only evidenced open questions, and close even the empty preview with spoken guidance and references last.

## Pre-Flight

Focused retirement tests passed at 7910b367. The repository maintainer gate passed in 134 seconds. Both lifecycle gate records were satisfied. The integration checkout had no unrelated changes; the builder works in its isolated checkout.

## Decisions

- Count a request once per suggested action. A guide group can clear the assignment hold when it includes all its unmapped members. Overlapping groups are independent choices.
- Rank by exclusive plus shared requests, then action and subject for ties. Work items without a guide share a group.

## Implementation Summary

**Files changed:**
- `docs/product-requirements/core-cli.md` (modified)
- `skills/do-work/actions/retire.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go` (modified)

**What was done:** The preview appends ranked CLI findings after eligibility and hold classification. Visible pending-question checkboxes explain incomplete baselines. The action speaks the counts and groups reference IDs at the end. Added regression coverage for ordering, shared and exclusive dependencies, numeric aliases and the empty case.

## Qualification

Both gates passed on 7910b367..fb1750f7. All eight files match scope. The static new-file warning is cleared by handleRetire calling nextStepFindings in the same Go package. The commit branch of handleRetire returns the original planner result and never adds summary findings. The diff passed the whitespace check.

## Testing

- **Red-green validation:** Before implementation, the ranking and age-only tests saw only the existing findings. During alias validation the preview counted one logical user request twice. All four preview tests pass after implementation, including overlapping assignment groups and the alias regression.
- **Regression:** The focused retirement tests, cleanup, requestmodel, and repositorymodel tests passed. The merged maintainer gate passed (133 seconds). The live before/after dry runs produced identical 324 original findings, outcome and changes after normalizing the time-dependent age cutoff.
- **Heavy lanes selected:** CLI integrations, staged skills, updater and installer.

## Review

Acceptance passed. The independent reviewer reran all four preview tests uncached and checked the seven live summary rows. Requirements 100%, code 98%, testing 98%, scope 100%, overall 99%. The action keeps reference IDs after the spoken summary. Scope and requirement checks found no outstanding issues.

**Restatement sweep:** The CLI, retire action, area-map contract and core CLI retirement baseline agree on eligibility, evidence and output order.

## Lessons Learned

Assignment groups overlap. A guide that covers only some unmapped members cannot clear the whole request. Numeric aliases and duplicate folders must also count as one request. The regression fixtures exercise both cases.

## Orientation

The retirement planner now ranks the assignment and baseline work that would help held user requests. The retire action explains the counts before asking for a decision.

## Heavy Verification Plan

Range `7910b36719f6934f14547a44872d05360d539bb9..fb1750f760bde40b2abac82b8c18f033bdefafca`.

- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work/actions/retire.md matched subtree skills skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go matched subtree skills skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go matched subtree skills
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go matched subtree skills/do-work/tools/do-work-cli
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_next_steps.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go matched subtree skills/do-work/tools/do-work-cli skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

Target `fb1750f760bde40b2abac82b8c18f033bdefafca`, execution `fb1750f760bde40b2abac82b8c18f033bdefafca`.

- `do-work-cli-integrations` executed, exit 0, 78s.
- `staged-skills` executed, exit 0, 33s.
- `updater` executed, exit 0, 77s.
- `installer` executed, exit 0, 42s.

## Timing

Observed 2026-12-06T20:35:19Z to 2026-12-06T20:37:33Z: 2m 14s total, 2m 13s attributed across 1 events, 1s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 2m 13s | 1 |

Slowest command: verification-gate / merged maintainer gate, 2m 13s, exit 0, env (5 argv tokens).
