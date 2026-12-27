---
id: REQ-925
title: '[impact-negligible] Review fix: the board warning keeps a lone slash'
status: completed
created_at: 2026-12-26T21:31:09Z
user_request: UR-261
addendum_to: REQ-902
domain: general
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
write_set: [skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/generate_test.go]
tdd: true
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
related: [REQ-922, REQ-923, REQ-924, REQ-926, REQ-927]
batch: run-follow-ups-2026-12-26
claimed_at: 2026-12-26T23:42:36Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-26T23:42:37Z
  basis:
    - trivial short-circuit
dispatch_at: 2026-12-26T23:43:08Z
builder_handback_at: 2026-12-26T23:44:09Z
integration_at: 2026-12-26T23:44:13Z
implementation_at: 2026-12-26T23:44:13Z
qualification_at: 2026-12-26T23:45:43Z
kb_status: skipped
testing_at: 2026-12-27T00:11:55Z
review_at: 2026-12-27T00:11:55Z
commit: 09e1d39659bff6a2e8619f1521a0279865c604ff
heavy_verified_at: 2026-12-27T00:15:20Z
heavy_verified_revision: 8706bd79899a811e4539f141e4169c94f786cf1c
completed_at: 2026-12-27T00:15:37Z
release_at: 2026-12-27T00:15:37Z
---
# Review Fix: The Board Warning Keeps a Lone Slash

## What

On the board page, the warning for a request with an unknown status shows "Needs input / Blocked" again. Today it shows "Needs input <path outside this repository> Blocked". This closes finding F4 of REQ-902 (Remove unused fields, checks and page code from the board).

## Prior Implementation

REQ-902 is archived in `do-work/archive/UR-254/` and was released in 0.377.0 (`7547c5d07`). Its repair of F2 sends every warning text through the filter for absolute paths, `remainingAbsolutePath` in `skills/do-work-board/tools/queue-kanban/generate.go`. That filter also takes a lone `/` for a path. The command line shows the right text. The release note of 0.377.0 lists this as a known defect.

## Requirements

- A lone `/` between two words stays as it is.
- A real absolute path outside the repository is still replaced, also a Windows path with either slash.

## Context

The review proposed one line: the pattern asks for at least one character after the slash. No queued candidate in any UR shares this root cause.

## Red-Green Proof

**RED prompt/case:** A test in `generate_test.go` that sends the text `Needs input / Blocked` through the filter.
**Why RED now:** The result is `Needs input <path outside this repository> Blocked`.
**GREEN when:** The text comes back unchanged, and the existing tests for absolute paths still pass.
**Validation:** Inferred during capture

## Finding Provenance

- **Finding:** point 5 of `do-work/runs/work-2026-12-26-203800/follow-ups.md`, first repair. It is F4 in the Review section of REQ-902.
- **Verbatim claim:** "The board shows a wrong phrase for a lone `/` (`remainingAbsolutePath` in `skills/do-work-board/tools/queue-kanban/generate.go`, REQ-902, F4)."
- **Verdict:** Accept. The user asked to capture this point.
- **Evidence:** The pattern was read on 0.385.1. The reviewer of REQ-902 saw the wrong phrase on the page.
- **Queue check:** REQ-918 (Capture the chosen Tinka prototype and its exact version) was queued at capture. It does not share this root cause.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-kanban-board.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers the text of finding details on the board.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. Its prime governs `generate.go`.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:**
- [x] **[APPLY]:**
- [x] **[UNIFY]:**
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*

## Implementation Summary

**Files changed:**
- `skills/do-work-board/tools/queue-kanban/generate.go` (modified)
- `skills/do-work-board/tools/queue-kanban/generate_test.go` (modified)

**What was done:** The board keeps the slash between two labels and still hides external paths.

## Decisions

- D-01: Require a path character only after the POSIX slash so Windows drive roots still stay private.

## Qualification

Passed on `e6aa7ed1a0c651eee02922710cb7de49df8be294..09e1d39659bff6a2e8619f1521a0279865c604ff`. The generated warning uses the tested filter. Both modified files match the declared scope.

## Testing

**Tests run:** Go tests TestReduceAbsolutePathsLeavesRelativePathsIntact and TestGeneratedVerifyPayloadCarriesNoAbsolutePaths, go vet and static generation with an unknown status.

**Result:** Passed. The shared gate `bash _dev/tests/maintainer-verify.sh` exited 0 at `8706bd79899a811e4539f141e4169c94f786cf1c`.

**Red-green validation:** The old filter replaced the slash. The new status-label case and the generated warning preserve it. Added a Windows drive-root check alongside the POSIX and both Windows path checks from REQ-285.

**Earlier attempts:** Shared gate at add9551c6 exited 1 on four time limits. All four isolated runs exited 0. At fb616a86d the hook-retry test exited 1 both in the suite and alone. After the repair the test and the full run at d2c2726ff exited 0. The final gate used GOFLAGS=-p=3 with the same limits. REQ-922 has the test names.

**Heavy verification plan:** See the selected lanes and commands below. The first run at add9551c6 returned 1 for a browser skip. With the Chrome path supplied, the browser group returned 0. The final run checks all selected groups again.

## Heavy Verification Plan

- Base revision: `e6aa7ed1a0c651eee02922710cb7de49df8be294`
- Target revision: `09e1d39659bff6a2e8619f1521a0279865c604ff`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 2 matching paths. skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 2 matching paths. skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills/do-work-board/tools/queue-kanban
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 2 matching paths. skills/do-work-board/tools/queue-kanban/generate.go matched subtree skills

## Heavy Verification Result

- **Target revision:** `09e1d39659bff6a2e8619f1521a0279865c604ff`
- **Execution revision:** `8706bd79899a811e4539f141e4169c94f786cf1c`
- `queue-kanban-javascript` — exit 0, not skipped, 7 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 59 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 35 s, disposition `executed`.

## Timing

Observed 2026-12-26T23:43:08Z to 2026-12-26T23:44:13Z: 1m 05s total, 1m 05s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1m 05s | 1 |

Slowest stage: builder-work / builder worktree build, 1m 05s, outcome success.
