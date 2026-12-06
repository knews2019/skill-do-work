---
id: REQ-826
title: '[impact-critical] Protect staged additions from deletion'
status: completed
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go, skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go]
required_lessons: ["skills/do-work/tools/do-work-cli/lessons-do-work-cli.md#read-only-check-that-writes"]
created_at: 2026-12-06T12:19:15Z
user_request: UR-224
addendum_to: REQ-815
related: [REQ-827, REQ-828]
batch: core-cli-review-follow-ups
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
suggested_spec: bug-fix
impact: impact-critical
effort_estimate: effort-mechanical
tdd: true
maintenance: false
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-06T13:30:44Z
  basis:
    - Route B
    - 2-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-06T13:28:43Z
dispatch_at: 2026-12-06T13:28:59Z
builder_handback_at: 2026-12-06T13:44:33Z
integration_at: 2026-12-06T13:44:33Z
commit: 53edba4748be622deee9b9accdadb1d1d7e365c0
review_at: 2026-12-06T13:47:19Z
heavy_verified_at: 2026-12-06T13:51:04Z
heavy_verified_revision: 53edba4748be622deee9b9accdadb1d1d7e365c0
kb_status: pending
completed_at: 2026-12-06T13:51:05Z
release_at: 2026-12-06T13:51:05Z
---

# Protect staged additions from deletion

## What

Use the same precheck in dry-run and real mode. When a newly staged file disappears from the working tree, both calls must refuse and preserve its staged content. Ordinary tracked deletions and already-staged deletions must still succeed.

## Prior Implementation

REQ-815 (`620ec972`) added an exact working-tree deletion check in `internal/corehelpers/git_helpers.go` before `git rm --cached`. That check also accepts a staged addition whose working copy is missing.

## Red-Green Proof

**RED prompt/case:** Stage a new file containing known bytes, delete its working copy, and invoke `stage-exact-deletion` first with `--dry-run`, then without it.

**Why RED now:** The dry run reports success. The real call removes the index entry and then reports failure.

**GREEN when:** Both calls refuse. Read the file from the Git index after each call and compare it with the original staged bytes. Keep the existing success cases for ordinary and already-staged deletions.

**Validation:** The maintainer specified this regression check in the capture request.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Locate the relevant code and regression test.
- [x] **[APPLY]:** Reproduce the failure, then make the correction.
- [x] **[UNIFY]:** Run the regression and review the diff.

*Source: `do-work/user-requests/UR-224/input.md`.*

## Triage

Route B. Focused TDD change in one command package.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Both modes go through `handleStageDeletion` in `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go:109`. The worktree diff compares the working copy against the index, so a missing staged addition produces the same deletion record as a missing tracked file. The cached diff sees whether the index adds the path. The CLI lesson on read-only Git checks applies to the shared precheck.

## Scope

- `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go`
- `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go`

## Decisions

- D-01: Keep the cached-addition check inside the existing shared worktree precheck. Use a literal path and disable rename detection.
- D-02: Focused probe test is `TestStageExactDeletionPreservesMissingStagedAddition`. It runs dry-run before mutation on the same staged path and checks the indexed bytes after each call.

## Pre-Flight

- Git: builder base `3bc1facd`. Only release metadata, release instructions, and queue records changed from `43736577`.
- Tests baseline: focused package baseline passed. Coordinator reports canonical gate exit 0 at `43736577` in 141 seconds.
- Dependencies: existing Git commands and Go standard library.
- Checked by work action (plan-and-build agent) in private scratch.

## Implementation Summary

- Updated the shared deletion precheck in `git_helpers.go` to refuse cached additions at the validated literal path.
- Added regression coverage in `git_helpers_test.go` for index-byte preservation and already-staged deletions.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

The two changed files match the declared scope. Both command modes use the same path validation and precheck. The cached additions query disables rename detection, so it also catches staged rename destinations. The ordinary tracked deletion and already-staged deletion paths remain covered.

## Testing

The canonical maintainer gate, REQ-826 probe, focused Git helper tests, direct CLI checks, and diff whitespace check passed. GATE-EXIT=0 WALL=139s REV=53edba4748be622deee9b9accdadb1d1d7e365c0

The regression failed at 9df30cd05 with dry-run accepting the path and mutation losing the staged bytes. Both modes refused at 53edba4748be622deee9b9accdadb1d1d7e365c0 and preserved bytes including an embedded NUL. The direct CLI checks also covered a repository without HEAD, a staged rename destination, an ordinary tracked deletion, and an already-staged deletion.

The new test is `TestStageExactDeletionPreservesMissingStagedAddition`. The existing `TestStageExactDeletionStagesOnlyNamedPath` now tests already-staged deletion in both modes.

## Review

**Overall: 100%** | 2026-12-06T13:47:19Z

**Verdict:** Approve. **Acceptance:** Pass for the focused regression and local CLI behavior. **Risk:** Low.

The integrator reviewed the two-file merge. The CLI registration, shell launcher, and commit action all reach the same handler. Both modes use the validated literal path for the worktree and cached diffs, and the already-staged path returns before either mode can mutate. The patch adds no production helpers, options, or files. The focused tests and direct CLI checks cover index-byte preservation and both tracked deletion cases. No actionable findings.

**Restatement sweep:** No command signature redefined. **Follow-ups created:** None.

## Heavy Verification Plan

Range: edafab6c5a3a67b3ed4787c275e8747f9ee5364d..53edba4748be622deee9b9accdadb1d1d7e365c0
- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go matched subtree skills
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go matched subtree skills/do-work/tools/do-work-cli
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

Target and execution revision: 53edba4748be622deee9b9accdadb1d1d7e365c0

- do-work-cli-integrations passed (executed, 79s).
- staged-skills passed (executed, 34s).
- updater passed (executed, 71s).
- installer passed (executed, 32s).

## Lessons Learned

A missing worktree file can still be a staged addition. Check the cached additions for the same literal path before removing an index entry. With rename detection disabled, staged rename destinations also appear as additions.

## Orientation

The core CLI stages exact deletions through the shared Git helper used by the commit action and compatibility launcher. The CLI prime covers this subsystem.

## Timing

Observed 2026-12-06T13:28:59Z to 2026-12-06T13:51:05Z: 22m 06s total, 24m 02s attributed across 5 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 15m 54s | 1 |
| verification-gate | 6m 20s | 2 |
| review | 1m 28s | 1 |
| handback-merge | 20s | 1 |

Slowest stage: builder-work / builder worktree build, 15m 54s, outcome success.
