---
id: REQ-823
title: 'Addendum: the retire action runs the project''s tests after the commit'
status: completed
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
integration_at: 2026-12-06T13:03:21Z
commit: ca6f548c9657857c4c608a6b746a1adc0aed9cf9
review_at: 2026-12-06T13:06:05Z
kb_status: pending
heavy_verified_at: 2026-12-06T13:06:56Z
heavy_verified_revision: ca6f548c9657857c4c608a6b746a1adc0aed9cf9
completed_at: 2026-12-06T13:06:57Z
release_at: 2026-12-06T13:06:57Z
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

## Implementation Summary

- `skills/do-work/actions/retire.md` runs the project test command once after a successful retire commit and reports the result. A failure caused by a removed path prompts for permission to run the exact revert command from the commit finding.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

The qualification gate passed. The diff touches the single declared action file. Step 4 runs the project's configured test command once after commit, reports unrelated failures, and requires approval before reverting a missing-path failure using the undo command from the CLI finding. The output format reports the same result. REQ-821's Step 2 member-status reporting precedes approval and does not overlap this edit.

## Testing

- `bash _dev/tests/maintainer-verify.sh` passed on the implementation merge (exit 0, 140 seconds).
- `REQ-823-probe.sh` failed at `461befda` with “Step 4 does not tell the agent to run the project's own test command” (exit 1). The same probe passed on the implementation merge (exit 0), including through `advance`.
- `git diff --check` passed. The run probe covers the prose change. The heavy plan selected `staged-skills`.

## Heavy Verification Plan

- Base: `d94b721cff6a4d167f2ff030ec591b88dc2c54fc`
- Target: `ca6f548c9657857c4c608a6b746a1adc0aed9cf9`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. The action file matched the `skills/` subtree.

## Heavy Verification Result

Target and execution revision `ca6f548c9657857c4c608a6b746a1adc0aed9cf9`.

- `staged-skills` executed, exit 0, 40 seconds.

## Lessons Learned

The CLI already supplies the exact undo command. The action can report it directly after a missing-path test failure.

## Timing

Observed 2026-12-06T12:40:39Z to 2026-12-06T13:06:46Z: 26m 07s total, 28m 44s attributed across 5 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 22m 42s | 1 |
| verification-gate | 3m 26s | 2 |
| planning | 2m 36s | 1 |
| review | 0s | 1 |

Slowest stage: builder-work / builder worktree build, 22m 42s, outcome success.
Slowest command: verification-gate / maintainer verification (gate log: 140 seconds), 2m 46s, exit 0, .
