---
id: REQ-844
title: '[impact-negligible] Delete the unused background gate runner'
status: claimed
created_at: 2026-12-07T19:12:00Z
user_request: UR-232
domain: general
prime_files: [_dev/primes/prime-shell-commands.md]
impact: impact-negligible
effort_estimate: effort-mechanical
tdd: false
maintenance: false
related: [REQ-843, REQ-845, REQ-846, REQ-847, REQ-848]
batch: test-gate-cost
write_set: [skills/do-work/hooks/session-start.sh, _dev/tests/gate-runner.sh]
estimate:
  p50_active_minutes: 10
  confidence: high
  calculated_at: 2026-12-07T19:30:28Z
  basis:
    - Route A
    - 2-file write set
    - 2 acceptance criteria
claimed_at: 2026-12-07T19:30:16Z
route: A
---
# Delete the Unused Background Gate Runner

## What

Delete the block in the shipped SessionStart hook that launches `_dev/tests/gate-runner.sh`, and delete that script. Do not repair its defects.

## Why

The feedback sentence this answers, verbatim: "The tested identity is the exact integration commit SHA, not whichever commit happens to be HEAD later."

The runner records whatever HEAD is when its run ends, not the commit it tested. REQ-848 (the last green commit becomes findable with plain git) depends on this deletion, because a runner that records the wrong commit would move that pointer to an untested commit.

## Detailed Requirements

From the user's feedback, verbatim:

> The tested identity is the exact integration commit SHA, not whichever commit happens to be HEAD later.

### Capturer's notes, not the user's words

Copied from the committed capture prompt `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`, request 2, which the user approved for capture.

- **Problem:** the shipped SessionStart hook starts a background script when the project has a file at `_dev/tests/gate-runner.sh` (`skills/do-work/hooks/session-start.sh`, lines 14 to 33). That script runs the full gate in the live checkout once for each new HEAD and records a green result. It has three defects:
  - It records whatever HEAD is when the run ends, not the commit it tested.
  - Its `trap` removes the pid file on `INT` and `TERM` but does not exit, so the loop keeps running and a second runner can start.
  - It runs in the live checkout, beside any integrator.
- **Evidence:** the runner is not in use. This repository registers no do-work SessionStart hook, no `do-work-gate-runs` folder exists in the temp directory, and no consumer project ships a file at that path. Its only purpose was to pre-record a green branch tip for the pre-build check that REQ-843 (an ordinary request does not run the full gate before building) removes.
- **Wanted:** delete the launch block from `skills/do-work/hooks/session-start.sh` and delete `_dev/tests/gate-runner.sh`. Do not repair the three defects.
- **Session note (2026-12-07):** in the validate-feedback triage that produced REQ-848, the user asked for "an app that triggers these tests, exactly when the files change". That finding was pushed back because this runner is that app and its shape caused the incident; the user accepted the triage and chose to capture this deletion in the same batch.

## Constraints

- Batch-wide, not wanted in any request of this batch: a test scheduler, a machine-wide lock or a lock daemon; a receipt for every tested commit; a separate integration branch or batch merges; a rule that every commit under `do-work/` is safe for tests.

## Dependencies

None. REQ-848 depends on this request.

## Builder Guidance

Pure deletion. Do not add a replacement watcher, a warning or a compatibility shim.

## Red-Green Proof

**RED prompt/case:** `grep -rn gate-runner skills _dev` outside changelog and history files.
**Why RED now:** the hook launch block and the script exist.
**GREEN when:** `_dev/tests/session-start-hook-behavior.sh` still passes, and a plain-text search for `gate-runner` finds only changelog and history files.
**Validation:** Inferred during capture (from the approved capture prompt's Proof line)

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-shell-commands.md` — cost 10,000 tokens, over the 2,000 budget; `slugged: partial`, so no targeted entry is allowed. Matched because the request changes shipped hook shell.

## Full Context

See `do-work/user-requests/UR-232/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: follow-up request 2 of `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md` ("Delete the unused background gate runner"), captured on the user's answer "Capture all five follow-ups plus the tag fix".*
