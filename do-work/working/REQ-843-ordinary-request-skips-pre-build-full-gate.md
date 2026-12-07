---
id: REQ-843
title: 'An ordinary request does not run the full gate before building'
status: claimed
created_at: 2026-12-07T19:12:00Z
user_request: UR-232
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
related: [REQ-844, REQ-845, REQ-846, REQ-847, REQ-848]
batch: test-gate-cost
estimate:
  p50_active_minutes: 40
  confidence: medium
  calculated_at: 2026-12-07T19:12:32Z
  basis:
    - Route C
    - 8-file write set
    - 2 subsystems involved
    - 6 acceptance criteria
    - full-suite verification
claimed_at: 2026-12-07T19:13:40Z
---
# An Ordinary Request Does Not Run the Full Gate Before Building

## What

For an ordinary Route B or Route C request, pre-flight stops demanding a green full-gate record at the current commit. It uses a matching green record when one exists and otherwise continues without a full gate run. The maintainer guides stop telling agents to write a green record for a commit that never ran the gate.

## Why

The feedback sentences this answers, verbatim: "Remove mandatory full-suite runs before implementation." and "Do not fabricate direct-command provenance, copy a passing label to another SHA, or disable meaningful checks."

In a consumer project with a 40-minute suite, every request paid one full gate run before any code was written. The workaround in the maintainer guides writes a record saying the current commit passed a run it never had. REQ-848 (the last green commit becomes findable with plain git) depends on this request, because a pointer to the last green commit is only trustworthy once no flow writes a green record for an untested commit.

## Detailed Requirements

From the user's feedback, verbatim:

> Remove mandatory full-suite runs before implementation.

> Do not fabricate direct-command provenance, copy a passing label to another SHA, or disable meaningful checks.

### Capturer's notes, not the user's words

Copied from the committed capture prompt `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`, request 1, which the user approved for capture.

- **Problem:** for a Route B or Route C request, the suite demands a green record of the full repository gate at the current commit before the builder starts. Claiming a request commits files under `do-work/`, and a green record survives only commits that touch `_dev/gate-runs/`. So the record from the last request never matches, and every request pays one full gate run before any code is written.
- **Evidence:**
  - The rule: `skills/do-work/actions/work-exploration-reference.md` → **Pre-Build Evidence Judgment** ("A matching green record authorizes dispatch; otherwise run that argv directly").
  - The enforcement: `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go`, the `CommandPreflight` case, which always adds `composeGreenGate`.
  - The workaround this cost produced: `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (Part 1, Step 7) and `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (final message) tell the agent to pass `--gate-exit-status 0` at pre-flight for a gate run that happened on an older commit. That writes a record saying the current commit passed a run it never had.
- **Wanted:**
  1. For an ordinary request, pre-flight uses a matching green record when one exists. When none matches, pre-flight continues without a full gate run. The focused baseline probe, the working-tree check and the dependency checks stay as they are.
  2. When the final gate is red and there is no pre-build green record, late attribution runs the gate once at the saved pre-build commit in a detached diagnostic worktree. `skills/do-work/actions/work-reference.md` → **Late attribution** already describes this run for worktree dispatch. It must work the same way in every dispatch mode.
  3. Delete the `--gate-exit-status 0` pre-flight instruction from both maintainer guides, together with the "gate evidence pre-flight cites" part of the brief.
- **Keep:** a request with `repository_gate_repair: true` still runs the gate before building, because proving the gate red or already green is that request's whole job. The rows for deferred parents in the branch table of **Repository Gate Deferral and Resumption** keep their current rule.
- **Cost to state in the REQ's Decisions:** the green path saves one full run per request. A red final gate costs one extra run at the pre-build commit. A repository that is already red is found after the build, not before it, and the built work is kept through the existing saved-range resume proof.

## Constraints

- The branch table row "Ordinary REQ, still non-zero after its one retry → Defer before source edits" no longer has a pre-build run to read. Update the table, `work-exploration-reference.md`, and the "skip pre-build evidence" row in `skills/do-work/actions/work.md` together, so no file still demands the run.
- No stored record changes format, so no migration is needed, and a request in progress keeps every record it already has.
- Batch-wide, not wanted in any request of this batch:
  - A separate integration branch, review before merge, or several requests merged into one test run. Serial integration is a kept decision (ADR-018).
  - A receipt for every tested commit with hashed logs, environment identity and queue-wait times (left out when REQ-833 was captured, UR-227).
  - A test scheduler, a machine-wide lock or a lock daemon.
  - A rule that every commit under `do-work/` is safe for tests. The Kanban board tests read files under `do-work/`.
- Seen but not captured, on purpose — leave it alone: `record-green-gate` trusts the caller's exit status and does not check for a dirty working tree. After this request the only callers run the gate themselves first. (Added by `do-work verify-requests` on 2026-12-07.)

## Dependencies

None. REQ-848 (the last green commit becomes findable with plain git) depends on this request. No queued request shares this root cause: the only other queued request at capture time was REQ-842 (retire archived requests by age only), which is unrelated.

## Builder Guidance

This mostly deletes things: a demand, an enforcement case and a workaround. Prefer removing rules and code over adding new ones.

## Red-Green Proof

**RED prompt/case:** A Go test on a small temporary Git repository with a fake gate command. An ordinary Route B request with no green record reaches pre-flight.
**Why RED now:** pre-flight always adds `composeGreenGate` for `CommandPreflight`, so it demands a full gate run.
**GREEN when:** the ordinary request passes pre-flight and no gate run is demanded, while a `repository_gate_repair: true` request in the same fixture still gets the demand. Each test names the real failure it pins.
**Validation:** Inferred during capture (from the approved capture prompt's Proof line)

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens, over the 2,000 budget; `slugged: partial`, so no targeted entry is allowed. Matched because this request changes a do-work-cli evidence gate (families such as `time-is-not-authorization`, `existence-is-not-identity`).
- `_dev/primes/lessons-action-files.md` — cost 10,000 tokens, over budget; `slugged: partial`. Matched because the request changes pipeline status contracts across several action files (family `cross-action-exception-closure`).

## Full Context

See `do-work/user-requests/UR-232/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: follow-up request 1 of `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md` ("An ordinary request does not run the full gate before building"), captured on the user's answer "Capture all five follow-ups plus the tag fix".*
