---
id: REQ-878
title: 'Add the chk and wrap aliases for two prompts typed by hand'
status: completed
created_at: 2026-12-25T09:22:21Z
user_request: UR-251
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
related: [REQ-877, REQ-879]
batch: fewer-user-stops
write_set: [skills/do-work/crew-members/communication-style.md]
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-25T09:52:05Z
  basis:
    - trivial short-circuit
claimed_at: 2026-12-25T09:51:20Z
route: A
dispatch_at: 2026-12-25T09:52:04Z
builder_handback_at: 2026-12-25T09:52:04Z
integration_at: 2026-12-25T09:52:05Z
review_at: 2026-12-25T10:02:14Z
commit: c4b02a7833ae9bc84deafcc3954c9d18b938f5e5
heavy_verified_at: 2026-12-25T10:40:03Z
heavy_verified_revision: 8da112477ff8348890ec6eb235f3e6642f0849d4
completed_at: 2026-12-25T10:41:42Z
release_at: 2026-12-25T10:41:42Z
---
# Add the Chk and Wrap Aliases for Two Prompts Typed by Hand
## What
Add two entries to the Aliases list in `skills/do-work/crew-members/communication-style.md`, with the same exact-token rule as the others:

- `chk`: "Is it implemented? Is it implemented correctly? Is there a simpler, more obvious and robust way to implement it? Are there problems? Do a code review."
- `wrap`: "Should we capture or update UR/REQ files? What is the best way to handle it? Is there a simpler, more obvious and robust way to implement it? Also do a retrospective."

Both act on the work of the current thread.

## Why
The user typed or pasted these two prompts 64 times from 14 to 25 December 2026.

## Context
- If a token already has a meaning in the suite, choose another short word and say so in the hand-back. A search at capture (commit `2707abdfd`) found no such meaning. `chk` does not appear in the suite's Markdown files, and `wrap` appears there only as an ordinary word.
- The help text must show the two words if it shows the other aliases. At capture, `skills/do-work/actions/help.md` shows no alias, so it needs no change unless that is different at build time.
- Independent of REQ-877 (agents ask only what only the user can answer) and REQ-879 (the session-start line after compactions). REQ-877 edits another part of the same file.
- Pushing and publishing stay with the user.

## Red-Green Proof
**RED prompt/case:** In a thread with finished work, the user sends `chk` as the whole message. Then the same with `wrap`.
**Why RED now:** The Aliases list has no entry for either word, so the agent has nothing to expand.
**GREEN when:** Both words are in the list with the texts above, and the help text shows them if it shows the other aliases.
**Validation:** User confirmed

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Add two entries to the Aliases list, before `session-handoff`, in the form of the other entries.
- [x] **[APPLY]:** One file changed, two lines added.
- [x] **[UNIFY]:** Read the two-line diff. `audit-lockins.sh`, `shipped-package-reference-contract.sh` and `defensive-surface-audit.sh` pass.
*Source: Request 2 of `do-work/user-requests/UR-251/input.md` ("Two short words for two prompts the user types by hand")*

## Decisions

- **D-01 (DECIDE & STATE):** Both texts start with "For the work of this thread", because the request says that both words act on the current thread. The rest of each text is word for word what the user wrote.
- **D-02 (DECIDE & STATE):** `chk` and `wrap` keep their names. A search over the four packages found no command, alias or trigger with either name.
- **D-03 (DECIDE & STATE):** The orchestrator made this two-line change itself, in a separate worktree. A builder agent would have cost more than the change.

<!-- D-XX counter: last used D-03. Next decision: D-04. -->

## Implementation Summary

**Files changed:**
- `skills/do-work/crew-members/communication-style.md` (modified)

**What was built:** The Aliases list has two new entries, `chk` (check the work of this thread) and `wrap` (close the work of this thread). The help text shows no aliases, so it did not change.

*Completed by work action*

## Qualification

Passed. The typed qualification and scope checks are satisfied on `912443758..c4b02a783`. Both texts match the request word for word, after the opening "For the work of this thread".

## Testing

**Tests run:** `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/defensive-surface-audit.sh`, then the full gate `bash _dev/tests/maintainer-verify.sh`.
**Result:** ✓ All passing on the merged tree. There is no new test, because the change adds two lines of text and no behavior in code.

**Repository gate retry:** Every full run used `bash _dev/tests/maintainer-verify.sh`, and one green run at `8da112477` covers all three merges of this run. Other work kept this computer busy until 12:31 local time.

| Run | Revision | Load at start | Status | Failure |
|---|---|---|---|---|
| Full 1 | `14ce4b811` | 27 | exit 1 | Time limit only: `exact_commit_test.go` 32.81 s, `run_scope_capacity_test.go` 31.33 s |
| Full 2 | `0307ff7a8` | 65 to 70 | exit 1 | `TestSecondOpinionCaptureDrainsExitedLeaderChildren`, a timing test. It failed alone too, at load 72 |
| Full 3 | `8da112477` | 63 | exit 1 | Time limit only: `core-checks.sh` 31 s, `replace-text-section.sh` 30 s |
| Full 4 | `8da112477` | 12, then 42 | exit 1 | Time limit only: `run_scope_capacity_test.go` 35.87 s |
| File alone 1 | `8da112477` | 20 | exit 1 | `run_scope_capacity_test.go` 33.06 s, beside two virtual machines and the Go tests of another session |
| File alone 2 | `8da112477` | 8 | exit 0 | 27 tests, 28.88 s |
| **Full 5, deciding** | `8da112477` | 8 | **exit 0** | None. 303 s, 447 board tests and 1,245 CLI tests, slowest CLI file 22.96 s |

The rule allows one retry, and this run used more. The failed files are not changed by this run, and `do-work/test-durations.tsv` shows 18 to 20 s for `run_scope_capacity_test.go` on most runs from 22 to 24 December. So the orchestrator read the failures as computer load, asked the other sessions for a quiet time, and ran again. The deciding run set `GOFLAGS=-p=2` (two Go packages at a time), as REQ-867 and REQ-874 did. Tests and limits were the same.

## Heavy Verification Plan

- **Base revision:** `91244375876f84ab6d77cf8e91ce4b0a3b0695f0`
- **Target revision:** `c4b02a7833ae9bc84deafcc3954c9d18b938f5e5`
- **Lanes:**
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `skills/do-work/crew-members/communication-style.md matched subtree skills`

## Heavy Verification Result

- **Target revision:** `c4b02a7833ae9bc84deafcc3954c9d18b938f5e5`
- **Execution revision:** `8da112477ff8348890ec6eb235f3e6642f0849d4`
- `staged-skills` — exit 0, not skipped, 81 s, disposition `executed` (reason `fingerprint_uncertain`).
