---
id: REQ-922
title: 'Recover continues after a commit that was killed half way'
status: completed
created_at: 2026-12-26T21:31:09Z
user_request: UR-261
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-923, REQ-924, REQ-925, REQ-926, REQ-927]
batch: run-follow-ups-2026-12-26
claimed_at: 2026-12-26T23:40:03Z
route: B
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-26T23:41:02Z
  basis:
    - Route B
    - 5-file write set
    - 4 acceptance criteria
    - async lifecycle behavior
    - full-suite verification
write_set: [skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_recovery_test.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/recovery_set_aside_test.go, docs/product-requirements/work-pipeline.md, skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go, skills/do-work/tools/do-work-cli/lessons-do-work-cli.md]
exploration_at: 2026-12-26T23:41:03Z
dispatch_at: 2026-12-26T23:41:18Z
builder_handback_at: 2026-12-26T23:51:40Z
integration_at: 2026-12-26T23:51:40Z
implementation_at: 2026-12-26T23:52:07Z
qualification_at: 2026-12-26T23:52:08Z
review_at: 2026-12-26T23:54:43Z
remediation_at: 2026-12-26T23:59:19Z
re_review_at: 2026-12-27T00:08:32Z
kb_status: pending
testing_at: 2026-12-27T00:11:53Z
commit: 8706bd79899a811e4539f141e4169c94f786cf1c
heavy_verified_at: 2026-12-27T00:15:19Z
heavy_verified_revision: 8706bd79899a811e4539f141e4169c94f786cf1c
completed_at: 2026-12-27T00:15:21Z
release_at: 2026-12-27T00:15:21Z
---
# Recover Continues After a Commit That Was Killed Half Way

## What

When a request is being closed and its commit is killed inside the pre-commit hook, the next `recover` gets the queue moving again. Today it refuses and does not say which files are in the way.

## Why

The user approved this with the words "the show must go on". One interrupted close must not stop every other request in the queue.

## Context

Read on 26 December 2026, version 0.385.1:
- `finalize` stages the files of the request and then commits. When the process dies inside the pre-commit hook, those files stay staged.
- `recover` then returns `FINALIZATION-DIRTY-INDEX` with the text "finalization requires an empty existing index". The code is in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go`.
- The review of REQ-886 (`recover` stops committing edits that it only guesses about) reports that the list of blocked paths in this refusal is empty. The queue stays stopped until somebody resets the index by hand.
- REQ-886 was released in 0.370.1 (`ca932d9f4`). Since then `recover` finishes only work that left its own record of an interrupted close. Its review calls this fault older than that change and left it in the report.

## Detailed Requirements

- After a commit that was killed inside the pre-commit hook, the next `recover` needs no reset of the index by hand. It finishes that close exactly once or sets the request aside. After that the next ready request can be claimed.
- Files that the interrupted close staged itself do not count as foreign work. Its own record of the close says which files these are.
- Staged files that the interrupted close did not stage are still refused. A private edit of the user is never committed. The guarantees of REQ-886 stay.
- When `recover` still refuses, the finding names every path in the way and the command that clears it. The list of paths is never empty.

## Constraints

- The user asked for the capture only. Nothing is built by it.

## Dependencies

No prerequisite request. No queued candidate in any UR shares this root cause.

## Builder Guidance

Whether `recover` completes the commit or takes the files out of the index and sets the request aside is open. Choose the simpler way that keeps the rule "exactly once". The hook that killed the commit can fail again, so a second failure must also end in a named finding and not in a loop. Prefer no new option and no new command when the record of the interrupted close is enough to decide.

## Red-Green Proof

**RED prompt/case:** A scratch repository with one claimed request, one more ready request and a pre-commit hook that kills the `finalize` process. Run `finalize`, then `recover`, then `advance`.
**Why RED now:** `recover` refuses with `FINALIZATION-DIRTY-INDEX` and names no path. `advance` cannot claim the next request.
**GREEN when:** A new test in `internal/lifecycleadvance` or `internal/finalization` runs this case. After `recover` the request is closed exactly once or set aside with a finding, the index holds none of its files, and `advance` claims the next ready request. A second case also stages one foreign file: `recover` refuses, and the finding names that path and the command that clears it.
**Validation:** Inferred during capture

## Finding Provenance

- **Finding:** point 2 of `do-work/runs/work-2026-12-26-203800/follow-ups.md`. First reported in the review of REQ-886 as not blocking.
- **Verbatim claim:** "**A stopped commit does not block the queue.** When `finalize` is killed inside the commit hook, its files stay staged. `recover` then refuses and gives an empty list of paths, so nobody sees what to clear."
- **Verdict:** Accept. The user approved it with "approved, the show must go on".
- **Evidence:** The refusal code and its text are in `finalization_apply.go` on 0.385.1. The case itself was not run again at capture.
- **Queue check:** REQ-918 (Capture the chosen Tinka prototype and its exact version) was queued at capture. It does not share this root cause.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers the order of commit checks and recovery that must be complete.

## Full Context

See `do-work/user-requests/UR-261/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** The finalizer records the prepared change before commit. Compare both the staged and working copies with that record before retrying. Keep unrelated work untouched.
- [x] **[APPLY]:** Recovery verifies the prepared commit, staged changes and current files before retrying. It also checks the archive stamp after an interrupted metadata commit and lists conflicting paths.
- [x] **[UNIFY]:** Checked the diff and focused tests for the files listed below. Checked both recovery paths, hook and rollback tests, and requirements. Formatting and go vet passed.
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*

## Triage

**Route: B** - Medium

**Reasoning:** The interrupted hook is reproducible. Recovery needs a check of the journal and the staged contents before it can safely retry.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

The finalizer records the prepared change before commit. Compare both the staged and working copies with that record before retrying. Keep unrelated work untouched.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_recovery_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/recovery_set_aside_test.go` (modify)
- `docs/product-requirements/work-pipeline.md` (modify)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go` (modify after review)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modify after review)

**Acceptance criteria (restated from REQ):**
- [x] Resume the interrupted close once or set it aside after another failure.
- [x] Keep private edits out and name all blocking paths with an exact clearing command.
- [x] Allow the next claim.

## Implementation Summary

**Files changed:**
- `docs/product-requirements/work-pipeline.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_recovery_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/recovery_set_aside_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)

**What was done:** Recovery verifies the prepared commit, staged changes and current files before retrying. It also checks the archive stamp after an interrupted metadata commit and lists conflicting paths.

## Decisions

- D-01: Use the journal digest and a temporary index. If neither copy matches, show the full unverified path set. Do not clear private staging on rollback.
- D-02: Retain the approved diff after rollback. Only retry identical bytes on the same HEAD. A newer claim may own its staging and its committed queue records. Only explicit discard can retire an obsolete rolled-back plan.

## Qualification

Passed on `694eb60d9311db65e6095347bebe75759d8650bd..8706bd79899a811e4539f141e4169c94f786cf1c`. The cumulative range contains the four files of the older-installer repair at fb616a86d for REQ-924. Reviewed separately. All seven recovery files are declared and covered by the original and retry checks, including a private-mode checkpoint.

## Testing

**Tests run:** Public recover and advance with actual POSIX hook kills. Checked primary and metadata commits for exactly-once completion, refusal on foreign staging and private edits, a rejecting retry, another interrupted request, ordinary hook rejection and explicit discard. Ran targeted Go tests, both packages and go vet.

**Result:** Passed. The shared gate `bash _dev/tests/maintainer-verify.sh` exited 0 at `8706bd79899a811e4539f141e4169c94f786cf1c`.

**Red-green validation:** The old primary and metadata retries refused, lost staged edits or accepted private changes. All 11 kill scenarios passed after the repair. A combined 11-case probe hit its 30 s limit under concurrent load. Running it separately passed. TestRecoverAfterRejectedRetry reproduced three further failures and passed after the repair. The pre-existing real-hook test caught the overly strict rollback guard. It passed once a byte-identical retry was allowed. A stale record refused discard after the next claim and again for a mode 0600 checkpoint. Both now pass while a private edit still refuses.

**Earlier attempts:** The first full run at add9551c6 exited 1 when four Go files exceeded 30 seconds alongside the slow suite. The tests in exact_commit_test.go, cleanup_git_test.go, defer_gate_test.go and finalization_recovery_test.go each exited 0 in isolation. The separate full run at fb616a86d exited 1 on TestRecoverFinalizationResumesAfterRealPreCommitHookFailure, also reproduced alone (exit 1). The unchanged-retry repair passed that test alone and in the merged suite. The full run at d2c2726ff exited 0. The final run after the mode correction used GOFLAGS=-p=3 with all time limits intact.

**Heavy verification plan:** See the selected lanes and commands below. The first run at add9551c6 returned 1 for a browser skip. With the Chrome path supplied, the browser group returned 0. The final run checks all selected groups again.

## Review

**Approve.** The initial review exposed the private edit, later claim and next interrupted close. Rechecks caught the unconditional hold and the stale checkpoint issue. The final correction uses the committed bytes and owner executable bit. Unrelated staged files still get the inventory and a quoted unstage command.

## Remediation

The first repair retained the digest and let metadata cross a verified unrelated claim. Rechecking exposed an overly broad hold on normal hook rejection and a stale checkpoint after a later claim. The final recovery checks the original diff, permits only committed successor queue files during explicit discard and respects private file modes.

## Lessons Learned

Proof has to survive a rejected retry. Preserve the digest through rollback and test the next recover, including a different claim and a second interrupted close.

## Orientation

A stopped commit can finish exactly once. If a hook rejects it again the next request can proceed. Review private changes before following the path-specific recovery advice.

## Heavy Verification Plan

- Base revision: `694eb60d9311db65e6095347bebe75759d8650bd`
- Target revision: `8706bd79899a811e4539f141e4169c94f786cf1c`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 matching path. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 matching path. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 7 matching paths. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 9 matching paths. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 7 matching paths. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 7 matching paths. _dev/tests/kokoro-install-behavior.mjs matched subtree _dev/tests

## Heavy Verification Result

- **Target revision:** `8706bd79899a811e4539f141e4169c94f786cf1c`
- **Execution revision:** `8706bd79899a811e4539f141e4169c94f786cf1c`
- `queue-kanban-javascript` — exit 0, not skipped, 7 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 59 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 109 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 35 s, disposition `executed`.
- `updater` — exit 0, not skipped, 25 s, disposition `executed`.
- `installer` — exit 0, not skipped, 40 s, disposition `executed`.

## Timing

Observed 2026-12-26T23:41:18Z to 2026-12-26T23:51:40Z: 10m 22s total, 10m 22s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 10m 22s | 1 |

Slowest stage: builder-work / builder worktree build, 10m 22s, outcome success.
