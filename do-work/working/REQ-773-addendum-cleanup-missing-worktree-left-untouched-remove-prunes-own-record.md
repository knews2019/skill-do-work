---
id: REQ-773
title: 'Addendum: cleanup leaves a missing worktree it cannot read untouched, and worktree remove prunes only its own record'
status: claimed
created_at: 2026-12-03T21:47:58Z
user_request: UR-201
addendum_to: REQ-772
related: [REQ-772]
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
claimed_at: 2026-12-03T23:00:48Z
---
# Addendum: Cleanup Leaves a Missing Worktree It Cannot Read Untouched

## What

A linked worktree whose folder is missing, and whose Git records cleanup cannot find, is left untouched. It does not stop cleanup of the other worktrees. Also, `do-work-cli worktree remove` removes only the record of the worktree it removes, not the records of every missing worktree.

## Why

Cleanup Pass 5 removes stale linked worktrees. Today one unreadable missing worktree makes the whole pass return `WORKTREE-ENUMERATION-FAILED`, so no other worktree is cleaned. This is the failure REQ-769 F8 fixed for a locked worktree, reached by a different cause. Separately, `worktree remove` deletes the Git records of unrelated missing worktrees, for example one on an unmounted disk that was never locked.

This REQ extends REQ-772 (cleanup decides hidden edits by index flag, now in progress). It does not change anything REQ-772 changes.

## Prior Implementation

REQ-769 (cleanup keeps a checkout with hidden edits, reads the invoking checkout, passes an offline locked worktree) shipped as 0.335.2 at `75c70dde`. Archived at `do-work/archive/UR-199/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md`.

- `gitDir` in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` finds a missing worktree's records under `<git-common-dir>/worktrees/*/gitdir`. It compares each `gitdir` file with `filepath.Join(tree.Path, ".git")`.
- `cleanupCandidates` in the same file skips the records error only when the tree is locked, not prunable, and its folder is missing. Any other `gitDir` error returns, and `ApplyWorktreeRepairs` turns it into `WORKTREE-ENUMERATION-FAILED`.
- `worktree remove` (`internal/cleanup/worktree_lifecycle.go`, the `steps` list near the end of the remove run) always runs `git worktree prune`.

## Review Evidence

### R1 · code review of UR-199 · P2

Verbatim claim:

> ```
> do-work capture-request: addendum to REQ-772: R1 cleanup stops with WORKTREE-ENUMERATION-FAILED when it cannot find the records for a moved worktree created with --relative-paths. Make sure a missing worktree whose records cannot be found is left untouched and does not prevent cleanup of other worktrees. Prefer a simple fix, and add a test that verifies both outcomes.
> ```

- **Evidence:** Git 2.50.1, CLI built at `483159e7`. `git worktree add --relative-paths ../d-wt -b feature-d`, a second clean worktree `../d-wt2`, then `mv ../d-wt ../d-moved`. The records file `.git/worktrees/d-wt/gitdir` holds `../../../../d-wt/.git`, so the comparison in `gitDir` never matches. `cleanup --dry-run` returned only `WORKTREE-ENUMERATION-FAILED` and no plan for `feature-d2`. The same setup with `git worktree lock` passes today, but only through the locked-only skip. That skip does not read the rebase and bisect markers.
- **Cause class:** any missing worktree whose records cannot be matched. Relative paths are the case found. The requirement is keyed on the condition, not on relative paths.

### Sibling path · found during capture · scope confirmed by the user

- **Evidence:** `git worktree prune` with two moved worktrees removed both records (`git worktree list` went from 3 lines to 1). `git worktree remove <missing path>` removed only that one record and left the other listed as `prunable`, with exit 0 on Git 2.50.1.
- **Clarification:** asked through the ask tool during capture, answer "Include in REQ-773". Validation: User confirmed.

## Detailed Requirements

- **Condition:** a linked worktree's folder is missing and cleanup cannot find its records. **Safe outcome:** cleanup leaves it untouched, reports it as retained, and plans the other candidates as usual. This holds whether or not the worktree is locked.
- Its branch stays protected as a checked-out branch. It is not offered as an unattached builder branch.
- `--discard-worktree` keeps its meaning. Without it naming this worktree, cleanup never removes or prunes it.
- **Condition:** `worktree remove` removes a builder worktree whose folder is missing. **Safe outcome:** only that worktree's record is removed. The records of other missing worktrees stay.
- Each outcome above has a Go test that fails on the code at `483159e7`.

## Constraints

- Prefer a simple fix (user's words).
- A locked worktree is never removed (REQ-769 constraint, unchanged).
- No new flag.
- This changes shipped files, so it carries a version and a changelog entry.

## Dependencies

None in frontmatter. REQ-772 is in progress in `internal/cleanup/`, but its write set does not name `cleanup_linked_worktrees.go`. Shared files alone imply no ordering.

## Builder Guidance

- The smallest fix for the first requirement: drop the locked-only test around the skip in `cleanupCandidates`, so any missing folder with unfound records is skipped there. `safeCheckout` then fails on the same `gitDir` error, and the existing retain path reports it.
- Resolving a relative `gitdir` against its records folder is an optional extra. It also lets cleanup read the rebase markers. It is not required.
- For `worktree remove`, `git worktree remove <path>` on the missing path removed only its own record in the capture test. The builder picks the command.
- Each new test names the failure it pins.

## Red-Green Proof

**RED prompt/case:** (1) Two linked worktrees. Create one with `git worktree add --relative-paths` and move its folder away, without a lock. Run `cleanup --dry-run`. (2) Two linked worktrees with missing folders. Run `worktree remove` for one of them.

**Why RED now:** (1) The result is `WORKTREE-ENUMERATION-FAILED` and no plan for the other worktree. (2) `git worktree list` no longer shows the other missing worktree.

**GREEN when:** Go tests in `internal/cleanup/` assert: (1) the other worktree is planned for removal, and the unreadable one is reported as retained with its record still listed; (2) after `worktree remove`, the other missing worktree is still listed.

**Validation:** Inferred during capture; the prune scope is User confirmed.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27233 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes deletion checks in do-work-cli internals; family `guard-on-one-entry-path` is the closest.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-201/input.md` for complete verbatim input.

*Source: do-work capture-request (line 1 of the input, plus the prune scope confirmed during capture)*
