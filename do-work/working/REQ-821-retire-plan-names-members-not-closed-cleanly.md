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
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/actions/retire.md]
dispatch_at: 2026-12-06T12:40:39Z
route: B
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-06T12:41:12Z
  basis:
    - Route B
    - 3-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-06T12:39:41Z
gate_deferred: 'true'
depends_on: [REQ-829]
status_changed_at: 2026-12-06T13:02:32Z
builder_handback_at: 2026-12-06T13:09:01Z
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
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: request 1 of `docs/run-prompts/2026-12-06-retire-follow-ups.md`, captured by "do-work capture-request: capture the five requests in docs/run-prompts/2026-12-06-retire-follow-ups.md, following its "How to run this prompt" section"*

## Triage

Route B. One existing reporting loop, one CLI regression test, and one action step.

D-01. Use one `member_status=ID | title | status` evidence line per exceptional member on its existing eligible finding, using the normalized typed status.
D-02. GREEN probe runs `TestRetireDryRunReportsNonCompletedMemberDetails` against mixed and all-completed URs.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- `retire_plan.go:358` collects typed members and checks terminal resolution at line 379. The existing member slice carries ID, title and status.
- `retire_commands.go:83` assembles findings after eligibility is determined. Add evidence there.
- `retire.md:26` reports eligible findings before consent.
- Consulted the CLI prime and destructive-next-argv lesson. Reporting uses the existing finding and read-only argv.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modify) — append dry-run member evidence.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify) — exercise mixed and all-completed requests.
- `skills/do-work/actions/retire.md` (modify) — report member evidence before consent.

**Acceptance criteria (restated from REQ):**
- [ ] Dry-run evidence includes the ID, title and status of each eligible member with status other than completed.
- [ ] An all-completed UR carries no added evidence.
- [ ] Eligibility and commit behavior stay the same.

## Pre-Flight

- Git: baseline revision `461befda`; no code delta to main HEAD at pre-flight.
- Tests baseline: `bash _dev/tests/maintainer-verify.sh` exited 1 in 84s on `461befda`. The queue-kanban Go lane failed before REQ-821 changes. See `/tmp/work-2026-12-06-123947/baseline.log`. The focused retire baseline probe passed. Advance recorded the baseline and returned `GATE-EVIDENCE-NOT-GREEN` for the repo gate.
- Dependencies: none. REQ-822 owns lookup changes and REQ-823 also edits the retire action.
- Checked by: work action (plan-and-build agent)

## Implementation Summary

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modified) — dry-run findings carry exceptional member details.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified) — checks both exceptional statuses and omits the completed members.
- `skills/do-work/actions/retire.md` (modified) — Step 2 surfaces the evidence before confirmation.

## Verification

- Reviewed the diff and checked formatting. The command gates added evidence on dry-run and leaves eligibility checks in the planner.
- Confirmed the test failed for missing evidence at RED and passed at GREEN. Uncached cleanup tests and vet passed.
- Checked the retire action's Step 2 and ran the shipped package reference and quiet-grep contracts. Both passed.

## Repository Gate Deferral

- **Gate command (argv JSON):** ["bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:54a612b5a62f8ecc0acb5d80d2ccb27f18be4a73db09658044054089f81c5b2e
- **Repair dependency:** REQ-829
- **Diagnostic evidence:** "TestLiveArchiveDurationsMatchTheCalibratedFigures: 2026-08-15 should carry 25 completed REQs, got 22"
- **Diagnostic evidence:** "2026-08-15 should report a median of 19.6 min, got 19.8750"
