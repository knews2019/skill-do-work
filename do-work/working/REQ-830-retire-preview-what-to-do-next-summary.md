---
id: REQ-830
title: 'Addendum: the retire preview ends with a computed what-to-do-next summary'
status: claimed
created_at: 2026-12-06T20:23:15Z
user_request: UR-225
addendum_to: REQ-776
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go, skills/do-work/actions/retire.md]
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: the maintainer's capture request of 2026-12-06, quoted in full under What.*
