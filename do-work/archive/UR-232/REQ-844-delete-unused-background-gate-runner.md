---
id: REQ-844
title: '[impact-negligible] Delete the unused background gate runner'
status: completed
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
review_at: 2026-12-07T19:35:25Z
kb_status: pending
commit: 9ac5b2ed7aeb719704b18a2ea4200a5028f9ee9d
heavy_verified_at: 2026-12-07T19:58:33Z
heavy_verified_revision: d17ff7f0245aa34b2a7c199d954fa332f6c14a2b
completed_at: 2026-12-07T19:58:38Z
release_at: 2026-12-07T19:58:38Z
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
- [x] **[PLAN]:** Remove the session hook's background launch and the script it starts. Keep the Go session-start call and its arguments.
- [x] **[APPLY]:** Removed the polling script and the shell block which created its PID file and launched it.
- [x] **[UNIFY]:** Reviewed both deletions, the hook's final exec, the session-start behavior probe and remaining references to the script.

*Source: follow-up request 2 of `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md` ("Delete the unused background gate runner"), captured on the user's answer "Capture all five follow-ups plus the tag fix".*

## Implementation Summary

Starting a session still displays the queue information. It no longer launches a background test run that could record a different commit from the one it tested.

- `_dev/tests/gate-runner.sh` (deleted)
- `skills/do-work/hooks/session-start.sh` (modified)

## Decisions

D-01. Kept the hook's existing Go launcher and removed its entire background startup block. The callback has no other caller.

## Qualification

The qualification check passed for the two-file merge. The hook still passes the project and skill paths to the Go session-start command. A search of the shipped packages and maintainer scripts found no active caller of the removed runner.

## Testing

The full repository check passed at `9ac5b2ed7aeb719704b18a2ea4200a5028f9ee9d` in its detached checkout. The session-start behavior probe passed from both the builder branch and the merged checkout. The old runner had active references before the deletion. A search after the deletion found no references in executable or shipped instructions.

## Heavy Verification Plan

Base `43609597a10399d7158ba487d71d172968324551`, target `9ac5b2ed7aeb719704b18a2ea4200a5028f9ee9d`.
- queue-kanban-javascript — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — _dev/tests/gate-runner.sh matched subtree _dev/tests
- queue-kanban-browser — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — _dev/tests/gate-runner.sh matched subtree _dev/tests
- do-work-cli-integrations — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — _dev/tests/gate-runner.sh matched subtree _dev/tests
- staged-skills — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — _dev/tests/gate-runner.sh matched subtree _dev/tests, skills/do-work/hooks/session-start.sh matched subtree skills
- updater — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — _dev/tests/gate-runner.sh matched subtree _dev/tests
- installer — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — _dev/tests/gate-runner.sh matched subtree _dev/tests

## Heavy Verification Result

Target `9ac5b2ed7aeb719704b18a2ea4200a5028f9ee9d` was included in the tested commit `d17ff7f0245aa34b2a7c199d954fa332f6c14a2b`.
- queue-kanban-javascript executed, exit 0, 8 seconds.
- queue-kanban-browser executed, exit 0, 55 seconds.
- do-work-cli-integrations executed, exit 0, 106 seconds.
- staged-skills executed, exit 0, 38 seconds.
- updater executed, exit 0, 75 seconds.
- installer executed, exit 0, 43 seconds.
