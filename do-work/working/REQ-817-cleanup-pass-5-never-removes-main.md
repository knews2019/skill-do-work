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
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go]
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-05T10:54:58Z
  basis:
    - Route B
    - 2-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-05T10:52:35Z
dispatch_at: 2026-12-05T10:52:54Z
builder_handback_at: 2026-12-05T11:41:54Z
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

## Triage

**Route: B** - Exploration-guided

**Reasoning:** One condition in `cleanupCandidates` (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go`) and one new Go test in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go`. The REQ names the function, the failing setup and the test that must stay green. The change is small but impact-critical (a wrong candidate deletes the local main branch), so it gets the exploration and focused pre-flight of Route B. No design choice needs a Planning step.

**Planning:** Not required

## Decisions

- **D-01 (DECIDE & STATE, plan)** — Only the branch named `main` gains protection. The user named `main`; the comparison base stays the primary checkout's branch (REQ-772 D-10). Protecting the branch that `refs/remotes/origin/HEAD` names would add a Git read and a second rule for a case nobody reported. Value: the smallest change that closes G1. Risk: a repository whose default branch is `master` and whose primary checkout sits on another branch keeps the old exposure for a linked `master` worktree; it can become its own request if it is ever reported.
- **D-02 (DECIDE & STATE, plan)** — The fix removes the candidate in `cleanupCandidates`, beside the existing `tree.Name == baseName` skip, so a linked `main` worktree is treated exactly as a linked tree on the base branch was before REQ-772: not a candidate, no removal, no branch deletion. It gets no new finding. The capturer's note asks for "its usual report line", but a tree that is not a candidate (the primary checkout, the caller, the base branch tree) never had a report line, and a warning on every cleanup run for a kept `main` worktree would turn a clean run into outcome findings. Value: the constraint "fix by removing a candidate" holds, and the existing finding counts stay stable. Risk: Pass 5 is silent about the kept tree, which is how it treated `main` before 0.335.5.
- **D-03 (DECIDE & STATE, plan)** — The orphan-branch loop in `cleanupCandidates` reads only `refs/heads/t3/` and `refs/heads/worktree-agent-*`, so it can never list `main`; it gets no extra check.
- **D-04 (DECIDE & STATE, plan)** — The lock-in test is `TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch` in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go`. Setup from the REQ's Red-Green Proof: `main`, then `feature` one commit ahead, the primary checkout on `feature`, a clean linked worktree with `main` checked out. It runs `ApplyWorktreeRepairs` without a dry run and asserts the `main` worktree folder still exists, `refs/heads/main` still resolves, and no change names `main`. At base it fails because Pass 5 removes the folder and the branch. The GREEN probe names this test and `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree`.
- **D-05 (DECIDE & STATE, plan)** — Pre-flight is not recorded by this agent; the brief overrides PLAN-AND-BUILD-GUIDE step 7. The coordinator records it with `do-work/runs/work-2026-12-05-103058/REQ-817-preflight-probe.sh` against a green integrator gate.

<!-- D-XX counter: last used D-05. Next decision: D-06. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Checked at main HEAD `423b62c4`; the cleanup package is unchanged since the worktree base `b126b7c8`. Go paths are in `skills/do-work/tools/do-work-cli/internal/cleanup/` unless named in full.

**Required lessons consult.** `required_lessons` is absent; `do-work/lessons-index.md` matches only `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, which stays dropped for budget (the section above). The prime's trap `guard-on-one-entry-path` applies: `cleanupCandidates` is the one producer of Pass 5's removal set for both linked trees and unattached branches, so the check there covers every Pass 5 removal (D-03 for the branch loop).

**Candidate set (`cleanup_linked_worktrees.go`).**
- `:15-17` the comment already says "Keep the primary checkout, main, and the checkout running this command"; since REQ-772 the code keeps the base branch, not `main`.
- `:49-55` the linked-tree loop: it skips index 0, the caller, the current checkout, `tree.Name == baseName` and a branch attached twice. The fix adds the branch named `main` to this skip (D-02).
- `:56-65` the unattached-branch loop over `refs/heads/t3/` and `refs/heads/worktree-agent-*` (D-03).
- `:97` `removeCleanupCandidate` runs `git worktree remove`; `:147` the `update-ref` batch deletes the branch. Both only see what the candidate set holds.

**Caller (`cleanup_git.go`).**
- `:196` `baseName := mainTreeBranch(ctx, mainRoot)`; `:201` `cleanupCandidates`; `:204-211` the base checks run only when candidates exist; `:213-257` the per-candidate retain-or-remove loop. Nothing here changes.
- `:261` `worktreeRecord` carries `Name` (empty for a detached tree).
- `worktree_lifecycle.go:123` `mainTreeBranch` stays the comparison base.

**Tests.** `cleanup_git_test.go:579` `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` (must stay green); `:383` `TestCleanupIncludesUnprefixedWorktreesAndContentMergedT3Branches` checks exact change and finding counts with the primary checkout on `main`, so the fix must not add a finding. Fixture helpers: `cleanup_plan_test.go:228` `cleanupRepository`, `:239` `writeCleanupFile`, `:250` `commitCleanupFixture`, `:256` `runCleanupGit`; `cleanup_git.go:374` `gitExitSuccess`.

*Generated by plan-and-build agent (direct reads; no subagent)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` (modify) — the candidate set never holds a linked tree whose branch is main
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modify) — the lock-in test with the primary checkout on feature and main in a linked tree

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (the comparison base stays the primary checkout's branch), `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` (the narrower `worktree cleanup` rule, UR-200 D3), `docs/product-requirements/core-cli.md` and `docs/product-requirements/areas.md` (UR-219 lines), `VERSION` and changelogs (the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] With the primary checkout on feature and a clean linked worktree on main, a real cleanup leaves the main worktree folder in place.
- [ ] The same run leaves `refs/heads/main` in place.
- [ ] `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` still passes.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `029cbd4e` (main HEAD, REQ-809's finalization); only the claimed working files, `do-work/working/baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-05-103058/REQ-817-preflight-probe.sh`, run by `advance` pre-flight); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (171s) at `17dd008b` (REQ-809's merge, run by its integrator). Since then only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`) and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, after the builder's hand-back)*
