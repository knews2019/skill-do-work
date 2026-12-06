---
id: REQ-826
title: '[impact-critical] Protect staged additions from deletion'
status: claimed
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
dispatch_at: 2026-12-06T13:28:59Z
claimed_at: 2026-12-06T13:28:43Z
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

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` covers git prechecks and index preservation. Its 10,000-token entry exceeds the budget and is only partially indexed by family.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** Locate the relevant code and regression test.
- [ ] **[APPLY]:** Reproduce the failure, then make the correction.
- [ ] **[UNIFY]:** Run the regression and review the diff.

*Source: `do-work/user-requests/UR-224/input.md`.*
