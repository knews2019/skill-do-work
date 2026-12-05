---
id: REQ-817
title: '[impact-critical] Addendum: cleanup Pass 5 never removes the worktree or deletes the branch named main'
status: claimed
created_at: 2026-12-05T10:24:24Z
user_request: UR-220
addendum_to: REQ-772
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-critical
effort_estimate: effort-mechanical
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go]
claimed_at: 2026-12-05T10:52:35Z
---
# Addendum: Cleanup Pass 5 Never Removes the Worktree or Deletes the Branch Named Main

## What

The user's rule, verbatim: "cleanup Pass 5 never removes the worktree or deletes the branch named main, even when the primary checkout sits on another branch (cleanup_git.go:196, cleanup_linked_worktrees.go:53)."

This addendum **corrects** REQ-772 (cleanup decides hidden edits by index flag, drops its general dependency resolver, and shares one dirt check with the handoff survey). REQ-772 changed how Pass 5 picks its integration branch, and that change removed the protection `main` had before.

## Why

Pass 5 deletes directories and branch refs, so a wrong candidate cannot be undone. Deleting the local `main` branch is data loss in the repository's own integration branch, which is why this request is `impact-critical`.

## Prior Implementation

REQ-772 shipped as 0.335.5 (merged at `39ae0bbb`, finalized at `3bfb43e2`; archived at `do-work/archive/UR-200/REQ-772-cleanup-flag-rule-hidden-edits-flat-dependencies-shared-dirt-check.md`).

- Before REQ-772, `ApplyWorktreeRepairs` set `baseName := "main"` whenever `refs/heads/main` existed, and used the primary checkout's branch only otherwise. `cleanupCandidates` skips the tree whose branch equals `baseName`, so a linked worktree on `main` was never a candidate.
- REQ-772 (its "Integration branch" requirement, then review decision D-10) made Pass 5 and the `worktree` commands share `mainTreeBranch` (`cleanup/worktree_lifecycle.go:123`): the branch checked out in the primary checkout. `baseName := mainTreeBranch(ctx, mainRoot)` is at `cleanup/cleanup_git.go:196`.
- `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` pins that Pass 5 compares with the primary checkout's branch, with a main tree on `develop`, a bare layout and a detached main tree.
- REQ-773 (UR-201, cleanup leaves a missing worktree it cannot read untouched) later changed `cleanupCandidates` too; read it at HEAD before editing.

## Review Evidence

### G1 · code review of 0.335.5 · important · verified at `2c32a47f`

`cleanupCandidates` (`cleanup/cleanup_linked_worktrees.go:53`) skips a linked tree only when `tree.Name == baseName`, among other checks, and any linked tree whose branch is not `baseName` is a candidate whatever its branch name. When the primary checkout is on `feature` and a clean linked worktree has `main` checked out, that worktree is a candidate. If `main` is an ancestor of `feature`, the merge proof says it is merged, `removeCleanupCandidate` (`cleanup_linked_worktrees.go:97`) runs `git worktree remove` on it, and the `update-ref` batch (`:147`) deletes `refs/heads/main`. The review that found it ran on the range `c2ec56ec^..3bfb43e2` on 2026-12-05.

## Detailed Requirements

- "cleanup Pass 5 never removes the worktree or deletes the branch named main, even when the primary checkout sits on another branch (cleanup_git.go:196, cleanup_linked_worktrees.go:53)."

Capturer's notes, not the user's words:

- The comparison base stays the primary checkout's branch, as REQ-772 D-10 and `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` pin it. Only the candidate set changes.
- The user named the branch `main`. Whether to also protect another default branch (for example the one `refs/remotes/origin/HEAD` names) is left to the builder; record the choice as a decision.
- A retained `main` worktree should still get its usual report line, so Pass 5 does not look skipped.

## Constraints

- Fix by removing a candidate, not by adding a new mode or flag.
- Do not change `worktree cleanup`'s narrower safety rule (UR-200 decision D3).
- G2 to G7 from the 0.335.5 code review stay report-only (user decision): the gate-deferred dependency binding, the targeted-run filter freeze, the work-tree-column rename in the dirt reader, the continuation wording, the empty worktree list crash, and the run-flag prose.
- Shipped files change, so the integrator writes a version and a changelog entry.

## Dependencies

None.

## Red-Green Proof

**RED prompt/case:** A repository with `main` and `feature` (branched from `main`, one commit ahead). The primary checkout is on `feature`. A clean linked worktree has `main` checked out. Run `do-work-cli cleanup` (not a dry run).
**Why RED now:** Pass 5 lists the `main` worktree as a candidate, removes its folder and deletes `refs/heads/main`.
**GREEN when:** A Go test in `internal/cleanup/` (for example in `cleanup_git_test.go`) runs a real cleanup on that setup and asserts that the `main` worktree folder still exists and `git show-ref --verify refs/heads/main` still succeeds. The test fails at `2c32a47f`. `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` still passes.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — over the 2000-token budget and `slugged: partial`, so no targeted entry is legal. It matches cleanup worktree removal (families `canonical-worktree-cleanup` and `guard-on-one-entry-path`).

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-220/input.md` for complete verbatim input.

*Source: do-work capture-request: addendum to REQ-772 from the code review of 0.335.5 (G1).*
