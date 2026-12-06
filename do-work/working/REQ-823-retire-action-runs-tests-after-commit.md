---
id: REQ-823
title: 'Addendum: the retire action runs the project''s tests after the commit'
status: claimed
created_at: 2026-12-06T12:01:44Z
user_request: UR-223
related: [REQ-821, REQ-822, REQ-824, REQ-825]
batch: retire-follow-ups
addendum_to: REQ-776
domain: general
prime_files: [_dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
route: A
tdd: false
maintenance: false
write_set: [skills/do-work/actions/retire.md]
dispatch_at: 2026-12-06T12:40:39Z
estimate:
  p50_active_minutes: 10
  confidence: high
  calculated_at: 2026-12-06T12:43:24Z
  basis:
    - Route A
    - 1-file write set
    - 2 acceptance criteria
claimed_at: 2026-12-06T12:39:42Z
builder_handback_at: 2026-12-06T13:03:13Z
---
# Addendum: The Retire Action Runs the Project's Tests After the Commit

## What

This REQ extends REQ-776 (Retire command removes old covered archived URs). It adds one prose step to the action file that REQ-776 created.

The request, verbatim from request 3 of the capture prompt `docs/run-prompts/2026-12-06-retire-follow-ups.md` (commit `4bdfb025`):

> Step 4 of `skills/do-work/actions/retire.md` gains one step after the commit. Run the project's own test command once. When a test fails because a removed path is missing, report the failure with the exact `git revert <commit>` command and ask the user whether to revert.

Its scope, verbatim:

> this is a prose step in the action file. It is not a new CLI feature and it does not name one fixed test command.

The sentence of the compared proposal that this request answers, verbatim: "In the other, an offline test reads an archived UR by a dynamically constructed path."

## Why

The reference scan of `retire` finds a consumer only when a tracked file contains the literal archive path. A test that builds the path from parts at run time is invisible to it, and no scan can find such a path reliably. A test run after the commit is the check that can.

On 2026-12-05 the retire commit `9ada6ea8` landed and no test ran after it.

## Context

Three statements of the capture prompt apply to this REQ, verbatim:

> The large action from the proposal is **not** wanted. Each request below asks for the smallest change that closes its gap.

> The five requests are the assistant's proposals from that comparison.

> Each request quotes the sentence of the compared proposal that it answers. Treat those quotes as the intent. Treat the rest as the assistant's notes.

## Prior Implementation

- REQ-776 shipped in commit `e1205c24` (version 0.335.14) and created `skills/do-work/actions/retire.md`.
- Step 4 of that file runs `retire --commit`, reports the `RETIRE-COMMITTED` commit and the batch heading, and explains which links were repointed. It ends there.
- The commit finding already carries the undo command as evidence: `undo: git revert <commit>`.
- Step 3 says an unattended run reports the plan and stops, so Step 4 only runs with a user present.

## Red-Green Proof

**RED prompt/case:** read Step 4 of `skills/do-work/actions/retire.md`.
**Why RED now:** the step ends after it reports the commit. Nothing tells the agent to run a test.
**GREEN when:** the action tells the agent to run the project's own test command once after the commit. For a failure caused by a missing removed path, it tells the agent to report the failure with the exact `git revert <commit>` command and to ask the user whether to revert.
**Validation:** Inferred during capture

## Capturer's notes, not the maintainer's words

- Read `_dev/primes/prime-action-files.md` before the edit.
- "The project's own test command" stays a condition. The step must not name a command of this repository.
- The ask goes through the ask-user tool, like Step 3 of the same file.
- A failure that has no link to a removed path is reported as it is, without the revert suggestion. This is the capturer's reading of "because a removed path is missing".
- REQ-825 (a mention that nothing reads stops blocking retirement) depends on this REQ.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — about 10,000 tokens and `slugged: partial`, over the 2000-token budget, so no targeted entry is legal. It matches a change to an action file's steps.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Decisions

- **D-01** Route A: single-file mechanical prose change in `skills/do-work/actions/retire.md` (`tdd: false`), naming the exact step and behavior. No pre-flight recorded (Route A). Estimate: 10 active minutes, high confidence (`Route A`, `1-file write set`, `2 acceptance criteria`).
- **D-02** Keep the post-commit test step as a second paragraph inside `### Step 4: Commit` (keeping `### Step 5: Read a retired file` unrenumbered) and add the post-commit test result to `## Output Format` so it stays aligned with Step 4. Verified in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go:124-128` that `RETIRE-COMMITTED` already emits `undo: git revert <commit>` in its evidence.
- **D-03** Handle two prose edge cases concisely without adding machinery: skip the test run when the project defines no test command, and report unrelated test failures as-is without suggesting a revert; never revert without the user's yes via the ask-user tool.
- **D-04** GREEN probe (`do-work/runs/work-2026-12-06-123947/REQ-823-probe.sh`) checks Step 4 of `skills/do-work/actions/retire.md` for running the project's own test command once, reporting missing-removed-path failures with `git revert <commit>`, routing the revert question through the ask-user tool, distinguishing unrelated test failures, and naming no repository-specific test command. Verified RED at base `461befda` (exit 1).

*Source: request 3 of `docs/run-prompts/2026-12-06-retire-follow-ups.md`, captured by "do-work capture-request: capture the five requests in docs/run-prompts/2026-12-06-retire-follow-ups.md, following its "How to run this prompt" section"*
