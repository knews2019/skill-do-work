---
id: REQ-821
title: 'Addendum: the retire plan names each member that did not close cleanly'
status: claimed
created_at: 2026-12-06T12:01:44Z
user_request: UR-223
related: [REQ-822, REQ-823, REQ-824, REQ-825]
batch: retire-follow-ups
addendum_to: REQ-776
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/actions/retire.md]
dispatch_at: 2026-12-06T12:40:39Z
claimed_at: 2026-12-06T12:39:41Z
---
# Addendum: The Retire Plan Names Each Member That Did Not Close Cleanly

## What

This REQ extends REQ-776 (Retire command removes old covered archived URs). It adds information to the plan and changes no eligibility rule.

The request, verbatim from request 1 of the capture prompt `docs/run-prompts/2026-12-06-retire-follow-ups.md` (commit `4bdfb025`):

> the dry-run plan names each eligible member whose status is not plain `completed`, with its id, title and status. Step 2 of `skills/do-work/actions/retire.md` shows these to the user before the question. They stay eligible. This is not a new hold reason.

The sentence of the compared proposal that this request answers, verbatim: "Explain ambiguous dates, missing members, and completed-with-issues cases individually."

## Why

`retire` counts the statuses `completed-with-issues` and `cancelled` as finished. The plan lists such a member like any other, so the user says yes to the deletion without seeing it.

The first real run shows the gap. On 2026-12-05 commit `9ada6ea8` removed 30 user requests. Two removed members had `completed-with-issues`: REQ-333 (Keep the timeline pointer and keyboard paths alive) and REQ-452 (Refuse ambiguous explicit request IDs). Six removed members were cancelled. The plan did not point at any of the eight.

## Context

Three statements of the capture prompt apply to this REQ, verbatim:

> The large action from the proposal is **not** wanted. Each request below asks for the smallest change that closes its gap.

> The five requests are the assistant's proposals from that comparison.

> Each request quotes the sentence of the compared proposal that it answers. Treat those quotes as the intent. Treat the rest as the assistant's notes.

## Prior Implementation

- REQ-776 shipped in commit `e1205c24` (version 0.335.14).
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go`: `evaluateRetireCandidate` (near line 318) decides membership and holds. A member counts as finished through `schemanormalization.IsTerminalResolved` (near line 379), which is true for `completed`, `completed-with-issues` and `cancelled`.
- The plan output is built by `planResult` in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (near line 83). Its `RETIRE-ELIGIBLE` finding carries the UR id, the member ids and this evidence: `newest_completed_at`, `age_days`, `areas`, `files`. It carries no member status.
- `skills/do-work/actions/retire.md` Step 2 tells the agent to list each eligible UR with its REQs, age and areas.
- Tests live in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`.

## Red-Green Proof

**RED prompt/case:** the proof from the capture prompt, verbatim: "a retire test with one eligible user request that has a `completed-with-issues` member. The plan output names that member and its status."
**Why RED now:** the dry-run output for an eligible UR names its members by id only. No part of the output carries a member's status or title.
**GREEN when:** the dry-run output names that member with its id, title and status, and the UR is still `RETIRE-ELIGIBLE`.
**Validation:** Inferred during capture

## Capturer's notes, not the maintainer's words

- The session proposed the proof above in the capture prompt. The maintainer ran the prompt and did not confirm the proof separately.
- "Not plain `completed`" covers `completed-with-issues` and `cancelled` today. Key the code on the condition (status is not `completed`), not on a list of two names.
- A UR whose members are all `completed` gets no extra line. A second test case can pin that.
- How the plan carries the information is the builder's choice: more evidence on the eligible finding, or one info finding per member. It must not change the exit status, the eligibility or the `--commit` path.
- If the change adds or changes a rule in force, the rule baseline step of the review applies (`docs/product-requirements/core-cli.md`).

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — about 10,000 tokens and `slugged: partial`, over the 2000-token budget, so no targeted entry is legal. Its owning prime governs the retire code this REQ changes, and its family `destructive-next-argv` matches a plan finding that precedes a deleting command.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: request 1 of `docs/run-prompts/2026-12-06-retire-follow-ups.md`, captured by "do-work capture-request: capture the five requests in docs/run-prompts/2026-12-06-retire-follow-ups.md, following its "How to run this prompt" section"*
