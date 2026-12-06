---
id: REQ-821
title: 'Addendum: the retire plan names each member that did not close cleanly'
status: completed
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
integration_at: 2026-12-06T13:09:25Z
review_at: 2026-12-06T13:13:33Z
kb_status: pending
commit: c37346e4dad0242432588155ebcd91974291f9e4
heavy_verified_at: 2026-12-06T13:17:15Z
heavy_verified_revision: c37346e4dad0242432588155ebcd91974291f9e4
completed_at: 2026-12-06T13:17:16Z
release_at: 2026-12-06T13:17:16Z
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
- [x] **[PLAN]:** Reuse typed member records and append dry-run evidence to the eligible finding.
- [x] **[APPLY]:** Added member evidence, one regression test, and the Step 2 reporting instruction.
- [x] **[UNIFY]:** Verified the three-file diff, cleanup tests and vet, and the shipped reference and quiet-grep contracts.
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
- [x] Dry-run evidence includes the ID, title and status of each eligible member with status other than completed.
- [x] An all-completed UR carries no added evidence.
- [x] Eligibility and commit behavior stay the same.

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

## Decisions

(from the builder hand-back)

- Added one `member_status` evidence line per exceptional member to the eligible finding in dry-run output. Status uses the normalized request record.
- REQ-822 owns lookup formatting. Preserve the Step 2 reporting instruction when integrating REQ-823's action edits.

## Discovered Tasks

(from the builder hand-back)

None.

## Qualification

The qualification and scope gates passed for `02edbf0d..c37346e4`. The diff matches all three declared paths and passes `git diff --check`. The eligible dry-run finding lists ID, title and status for the two exceptional members in the regression fixture and omits completed members, including the all-completed UR. The planner and commit path are unchanged. Step 2 surfaces the evidence before consent, and the merge retains Step 4's post-commit test instructions.

## Testing

- Baseline on current main: `e99354f8` exited 0 in 130 seconds. The older baseline at `461befda` failed the August archive count and median assertions in `TestLiveArchiveDurationsMatchTheCalibratedFigures`. Neither assertion failed on current main after REQ-829.
- The maintainer gate on integration merge `c37346e4` exited 0 in 127 seconds.
- `TestRetireDryRunReportsNonCompletedMemberDetails` failed at `e94ae714` with empty member evidence. The same test passed through the run's GREEN probe on the merge. It covers both exceptional statuses and an all-completed UR.
- `git diff --check` passed. The heavy plan selected CLI integrations, staged skills, updater and installer.

## Review

**Overall: 100%** | 2026-12-06T13:13:33Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None.
**Minor findings:** None.
**Acceptance:** Pass. Local CLI regression and repository verification cover the reporting change. The action presents the fields before consent and retains Step 4.
**Entry-path sweep.** The CLI registry maps `retire` to `handleRetire`, the sole caller of `planResult`. Default planning, explicit dry-run and custom age use the same eligible finding. The commit case omits the added evidence and continues through the existing transaction. Held findings and `show` use their existing paths.
**Scope check:** One evidence branch, one fixture-based regression and one prose edit. No new helper, flag or project file.
**Restatement sweep:** Nothing redefined.
**Suggested testing:** 0 items.
**Follow-ups created:** None.

*Reviewed by the integrator.*

## Heavy Verification Plan

- Base: `02edbf0db9b1ea4c4116f19e74773ba8065f2f31`
- Target: `c37346e4dad0242432588155ebcd91974291f9e4`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli.
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work/actions/retire.md matched subtree skills and skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills and skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills.
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli.
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli.

## Heavy Verification Result

Target and execution revision `c37346e4dad0242432588155ebcd91974291f9e4`.

- `do-work-cli-integrations` executed, exit 0, 79 seconds.
- `staged-skills` executed, exit 0, 36 seconds.
- `updater` executed, exit 0, 71 seconds.
- `installer` executed, exit 0, 30 seconds.

## Lessons Learned

Reporting from the existing typed member records keeps the eligibility calculation in the planner and leaves the commit path intact.

## Orientation

The retire CLI decides eligibility in retire_plan.go and renders dry-run findings in retire_commands.go. The retire action presents those findings before consent.

## Timing

Observed 2026-12-06T12:40:39Z to 2026-12-06T13:17:16Z: 36m 37s total, 35m 41s attributed across 6 events, 56s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 28m 23s | 1 |
| verification-gate | 6m 20s | 2 |
| exploration-preflight | 56s | 1 |
| handback-merge | 2s | 1 |
| review | 0s | 1 |

Slowest stage: builder-work / builder worktree build, 28m 23s, outcome success.
Slowest command: verification-gate / heavy drain, 3m 42s, exit 0, .
