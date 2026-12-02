---
id: REQ-766
title: 'Exit summary rows for outside-scope and capacity pause, and a periodic-check test'
status: claimed
created_at: 2026-12-02T12:29:01Z
user_request: UR-196
depends_on: [REQ-765]
related: [REQ-765]
batch: fan-out-run-scope-repair
domain: general
prime_files: [_dev/primes/prime-action-files.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: false
maintenance: false
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-02T13:17:29Z
  basis:
    - Route A
    - 2-file write set
    - 2 subsystems involved
    - 3 acceptance criteria
claimed_at: 2026-12-02T13:16:28Z
route: A
dispatch_at: 2026-12-02T13:17:31Z
builder_handback_at: 2026-12-02T13:19:32Z
---

# Exit summary rows for outside-scope and capacity pause, and a periodic-check test

## What

Add rows to the composed exit summary for requests left outside a run's scope and for a capacity pause, and add a test for the coordinator's periodic check.

## Detailed Requirements

- The Composed Exit Summary (Step 1) in `skills/do-work/actions/work-reference.md` gains a row that lists `queue_advance.outside_scope` (requests that are ready but were not members of the run), and a row for a run that stopped on `stop_reason: capacity-paused`, naming the unfinished claims.
- The rows cover every stop reason that exists after REQ-765, including the one REQ-765 adds for members still in flight.
- A test covers the coordinator's periodic check: it replays the run's continuation in the states the check can meet (builds still running, a freed slot, a request captured mid-run) and asserts that nothing outside the run is claimed and that a run with builds in flight is not reported as finished.

## Constraints

- Runs after REQ-765.
- Do not build with `do-work run --coordinate --fan-out`; use the serial run.

## Dependencies

Depends on REQ-765: the rows and the test use the stop reason that REQ-765 introduces.

## Builder Guidance

The exit-summary rows are instruction text; the periodic check itself is instruction text in `skills/do-work/actions/fan-out-reference.md`, not code. Where the test lives is the builder's choice.

## Open Questions

- [~] The coordinator's periodic check is a rule for the agent, not a command. What should "a coordinator periodic-check test" exercise? → **D-01**: Builder chose: the Recommended option, one Go test in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/` that replays the continuation through the states a periodic check can meet. Reasoning: the replay is the only part of the check a program can run, and the two real failures it pins both happened there (a check that widened the run in 0.334.0, and a check that would have ended it during the builds). No contract check on the wording of the fan-out reference: a grep on prose fails on any honest rewording and passes on a wrong rule that keeps the words. Value: the test fails if a later change lets a periodic replay claim outside the run or report the end during a build. Risk: if the prose in the fan-out reference is later changed to tell the agent to run a fresh selection at a check, no test notices; the command still refuses that call while claims are unfinished. Reversible: a contract check can be added later.
  Recommended: a Go test in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/` that replays the continuation in each state the check can meet, because that is the only part a program can run.
  Also: add a contract check in `_dev/tests/` that `fan-out-reference.md` still says the check replays the continuation and never runs a fresh selection; or both.

<!-- D-XX counter: last used D-01. Next decision: D-02. -->

## Red-Green Proof

**RED prompt/case:** Read the Composed Exit Summary rows in `skills/do-work/actions/work-reference.md` and search them for `outside_scope` and `capacity-paused`.
**Why RED now:** Neither term appears in that table at `539af142`, so a run that leaves requests outside its scope, or stops on a full ceiling, has no prescribed line in its exit summary.
**GREEN when:** Both rows exist and name the result fields they read, and the periodic-check test passes.
**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 25701 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes `do-work-cli` queue code; its newest bullet, family `per-call-counter-for-a-standing-limit`, records the 0.334.0 change this REQ repairs.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Addendum (2026-12-02)

The independent review of REQ-765 (the four fan-out run scope fixes) added one item for this REQ, because it sits in the section this REQ already edits:

- `skills/do-work/actions/work-reference.md`, Composed Exit Summary (Step 1), says "the only path that continues is one whose typed queue result contains a committed claim". That is no longer true: a pass that reports `capacity-paused` or `members-in-flight` claims nothing and the run continues. Correct that sentence together with the new rows.
- The stop reason REQ-765 added is `members-in-flight`, with the finding `QUEUE-MEMBERS-IN-FLIGHT`. It names the claims the run waits for: its own members still being built, and any claim of this checkout that an unclaimed member depends on.

Source: `do-work/runs/work-2026-12-02-123244/REQ-765-review.md`, finding F5.

## Full Context

See `do-work/user-requests/UR-196/input.md` for complete verbatim input.

*Source: do-work capture-request: fix F1 to F4 from the 0.334.0 code review of queue_commands.go as one REQ, and add exit-summary rows for outside_scope and capacity pause plus a coordinator periodic-check test as a second REQ*

## Triage

**Route: A** - Simple

**Reasoning:** Two known places: the Composed Exit Summary table in the work reference gets rows and one corrected sentence, and the run-scope test file gets one test that uses its existing helpers. No pattern has to be found and no production code changes. The capture-time estimate of substantive effort came from the open question, which is now decided.

**Planning:** Not required

## Plan

**Planning not required** - Route B: exploration-guided implementation.

*Skipped by work action*
