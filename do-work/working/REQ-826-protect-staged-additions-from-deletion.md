---
id: REQ-826
title: '[impact-critical] Protect staged additions from deletion'
status: claimed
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
