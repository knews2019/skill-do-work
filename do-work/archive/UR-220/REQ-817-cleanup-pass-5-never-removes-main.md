---
id: REQ-817
title: '[impact-critical] Addendum: cleanup Pass 5 never removes the worktree or deletes the branch named main'
status: completed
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
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go, skills/do-work/actions/cleanup.md, skills/do-work/docs/cleanup-guide.md]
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
integration_at: 2026-12-05T11:42:11Z
heavy_verified_at: 2026-12-05T11:50:40Z
heavy_verified_revision: e239053829ddb7972b31f2318fc94da025519017
review_at: 2026-12-05T12:02:38Z
kb_status: pending
commit: e239053829ddb7972b31f2318fc94da025519017
completed_at: 2026-12-05T12:03:08Z
release_at: 2026-12-05T12:03:08Z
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
- [x] **[PLAN]:** Add the branch named `main` to the linked-tree skip in `cleanupCandidates` (`cleanup_linked_worktrees.go`), beside `tree.Name == baseName`; keep the comparison base as the primary checkout's branch; add one lock-in test with the primary checkout on `feature` and a clean linked worktree on `main` (D-01 to D-04).
- [x] **[APPLY]:** RED `9fab1854` adds `TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch`; GREEN `0b4a56f4` adds `tree.Name == "main"` to the skip and updates the function comment. Only the two Scope files changed.
- [x] **[UNIFY]:** Builder: `go test -count=1 ./internal/cleanup/` ok (37.4 s), `gofmt -l` and `go vet ./internal/cleanup/` clean, GREEN probe prints 2 tests passed, quiet-grep-pipeline audit passed. Integrator: `git diff b4be6bcf..bff0f5d4 --stat` shows the 2 Scope files only (+29/-2), no debug artifacts.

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

- **D-06 (DECIDE & STATE, integrator)** — The builder's proposed lesson (`guard-on-one-entry-path`) goes into `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`. The "Dropped for Budget" note above is about which lessons the builder had to read; the integrator guide allows a new entry, and the lesson names a cause the family does not hold yet (one variable did two jobs). Value: the next base-branch change sees it. Risk: the satellite grows by one bullet while over budget.
- **D-07 (DECIDE & STATE, integrator, review F1)** — The review's restatement sweep found that `skills/do-work/actions/cleanup.md:143` and `skills/do-work/docs/cleanup-guide.md:31` list Pass 5's protections without `main`. Both now name it. Fixed on the builder branch (`96302872`) and re-merged with the same `<pre>` (range `b4be6bcf..e2390538`). Value: the action an agent follows and the user guide state the new guarantee. Risk: none; prose only, Scope and `write_set` updated.
- **D-08 (DECIDE & STATE, integrator, review F2)** — Rejected F2 (assert `len(findings) == 0` in the new test). The test already asserts that no change names `main`; requiring zero findings would also fail on any unrelated finding in the fixture and pin output this REQ does not own. -> report only.

<!-- D-XX counter: last used D-08. Next decision: D-09. -->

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
- `skills/do-work/actions/cleanup.md` (modify, added at review, D-07) — Pass 5 names `main` among the protected checkouts
- `skills/do-work/docs/cleanup-guide.md` (modify, added at review, D-07) — the same sentence in the user guide

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (the comparison base stays the primary checkout's branch), `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` (the narrower `worktree cleanup` rule, UR-200 D3), `docs/product-requirements/core-cli.md` and `docs/product-requirements/areas.md` (UR-219 lines), `VERSION` and changelogs (the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [x] With the primary checkout on feature and a clean linked worktree on main, a real cleanup leaves the main worktree folder in place.
- [x] The same run leaves `refs/heads/main` in place.
- [x] `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` still passes.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `029cbd4e` (main HEAD, REQ-809's finalization); only the claimed working files, `do-work/working/baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-05-103058/REQ-817-preflight-probe.sh`, run by `advance` pre-flight); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (171s) at `17dd008b` (REQ-809's merge, run by its integrator). Since then only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`) and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, after the builder's hand-back)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` (modified) — `cleanupCandidates` skips a linked tree whose branch is `main`, beside the existing base-branch skip; the function comment says why.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modified) — new `TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch`.
- `skills/do-work/actions/cleanup.md` (modified, review fix D-07) — Pass 5's protection list names `main`.
- `skills/do-work/docs/cleanup-guide.md` (modified, review fix D-07) — the same in the user guide.

**What was done:** Pass 5 no longer lists a linked worktree on `main` as a candidate, so cleanup never removes that folder and never deletes `refs/heads/main`, even when the primary checkout is on another branch that contains `main`. The comparison base stays the primary checkout's branch. Built on `worktree-agent-REQ-817-cleanup-pass-5-never-removes-main` (RED `9fab1854`, GREEN `0b4a56f4`), merged at `bff0f5d4`; the review fix (`96302872`) re-merged at `e2390538` (cumulative range `b4be6bcf..e2390538`).

**Builder decisions:** D-01 to D-05 are already in this file's `## Decisions` section (the builder wrote them there); the hand-back repeats them in short form and adds nothing new.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

**Passed** — `advance --diff-range b4be6bcf..bff0f5d4` recorded the `qualify` and `scope-drift` gate records as satisfied (provenance `merged_range`, no findings).

**Requirement trace against the diff** (`git diff b4be6bcf..bff0f5d4 --stat`: 2 files, +29/-2):
- "cleanup Pass 5 never removes the worktree ... named main" — `cleanup_linked_worktrees.go:54` adds `tree.Name == "main"` to the linked-tree skip in `cleanupCandidates`. A tree that is not a candidate never reaches `removeCleanupCandidate` (`git worktree remove`).
- "... or deletes the branch named main" — the `update-ref` delete batch only sees branches from the candidate set; the unattached-branch loop reads only `refs/heads/t3/` and `refs/heads/worktree-agent-*` (D-03), so `main` cannot enter it.
- "even when the primary checkout sits on another branch" — the new test puts the primary checkout on `feature` (one commit ahead of `main`) with a clean linked worktree on `main`, runs a real `ApplyWorktreeRepairs`, and asserts the folder, `refs/heads/main`, and no change naming `main`.
- Capturer's note "comparison base stays the primary checkout's branch" — `cleanup_git.go` is untouched; `baseName := mainTreeBranch(...)` stays.
- Constraint "do not change `worktree cleanup`'s narrower rule (UR-200 D3)" — `worktree_lifecycle.go` is untouched.
- Constraint "fix by removing a candidate, no new mode or flag" — met; no option, no finding added (D-02).

**Red-green check (integrator):** the RED test at `9fab1854` (extracted to scratch, code at base) fails with "Pass 5 removed the main worktree ... Detail:removed main at ...", the stated reason.

**Scope comparison:** declared = `cleanup_linked_worktrees.go`, `cleanup_git_test.go`; touched = the same two files. No drift, no debug artifacts.

**After the review fix (D-07):** `qualify --diff-range b4be6bcf..e2390538` and `scope-drift` both returned success. The two added files, `skills/do-work/actions/cleanup.md` and `skills/do-work/docs/cleanup-guide.md`, are now in Scope and `write_set`; each changes one sentence to name `main` among Pass 5's protections.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at the merge `bff0f5d4` (in the run's detached checkout, via `_dev/coordinated-runs/helpers/gate.sh`), then `advance --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-05-103058/REQ-817-probe.sh`.
**Result:** ✓ Gate exit 0 at `bff0f5d4`, wall 150 s, load average about 3.3 at the start. After the review fix, gate exit 0 again at `e2390538`, wall 169 s, load about 4.8 (recorded with `record-green-gate`); the probe passed again at `e2390538`. The focused probe passed (`REQ-817 probe: 2 tests passed`); the green-gate, scope-drift and run-blocked-check records are satisfied.

**Red-green validation (tdd):**
- `TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch` — before (RED `9fab1854`, code at base `b126b7c8`): FAIL, "Pass 5 removed the main worktree ... Detail:removed main at ..." (builder, and re-run by the integrator from an archive extract of `9fab1854`). After (GREEN `0b4a56f4`, merge `bff0f5d4`): PASS (probe).
- `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` — still PASS at the merge (probe); the comparison base stays the primary checkout's branch.

**New/updated tests:** `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` — one new test (above). No other test changed.

**Heavy verification plan:** range `b4be6bcf66f8d1c4813492509e45b5c81090f255..e239053829ddb7972b31f2318fc94da025519017` (first planned at `bff0f5d4`, same lanes); selected lanes `do-work-cli-integrations`, `staged-skills`, `updater`, `installer` (argv and reasons in `## Heavy Verification Plan`).

## Review

**Overall: 98%** | 2026-12-05T12:02:38Z | Reviewer: Gemini 4 Neon (thought level high), through `delegate_task` (another model family than the Claude builder). Full report: `do-work/runs/work-2026-12-05-103058/REQ-817-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Verdict:** Approve.

**Asked checks:**
- Entry-path sweep: `cleanupCandidates` is the only producer of Pass 5's removal set, and `removeCleanupCandidate` (`git worktree remove` and the `update-ref` delete batch) has one caller, `cleanup_git.go:247`. The unattached-branch loop reads only `t3/` and `worktree-agent-*` refs. `worktree cleanup` removes only the REQ's operative branch and its worktree (`worktree_lifecycle.go:410`). The second-opinion worktree removal in `toolboxcommands` touches only its own scratch tree. The integrator confirmed each of these by grep and read.
- (a) With the primary checkout on another branch, a linked worktree on `main` and `refs/heads/main` are safe on every path. (b) `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` still pins the primary checkout's branch as the base and passes. (c) `worktree cleanup`'s narrower rule (UR-200 D3) is unchanged. (d) D-02 hides nothing a user needs: a kept `main` tree is not a candidate, as before 0.335.5.
- Anti-bloat count: 0 helpers, options, files or decorative tests beyond the REQ.
- Restatement sweep (UR-220, no siblings): every requirement and constraint met; it found stale prose (F1).

**Findings:**
- F1 (minor): `skills/do-work/actions/cleanup.md:143` and `skills/do-work/docs/cleanup-guide.md:31` listed Pass 5's protections without `main`. Verified and fixed (D-07): builder-branch commit `96302872`, re-merged at `e2390538`, gate and all four heavy lanes re-run green. Delta re-review by the integrator: two sentences, prose only, both now match the code.
- F2 (minor): the new test does not assert zero findings. Rejected (D-08): it already asserts no change names `main`, and zero findings would pin output this REQ does not own -> report only.

**Hand-back check:** both claimed tests exist and pass at `e2390538` (probe); the RED commit `9fab1854` fails for the stated reason (integrator re-run).

## Heavy Verification Plan

Base `b4be6bcf66f8d1c4813492509e45b5c81090f255`, target `e239053829ddb7972b31f2318fc94da025519017` (re-planned after the review fix; the first plan at `bff0f5d4` selected the same lanes) (`plan-heavy-verification`, manifest `_dev/tests/heavy-lanes.json`, not forced, not uncertain, no uncovered paths).

- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the changed Go files matched subtree `skills/do-work/tools/do-work-cli`.
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the changed Go files matched subtree `skills`.
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the changed Go files matched subtree `skills/do-work/tools/do-work-cli`.
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the changed Go files matched subtree `skills/do-work/tools/do-work-cli`.

## Heavy Verification Result

Target `e239053829ddb7972b31f2318fc94da025519017`; execution revision `e239053829ddb7972b31f2318fc94da025519017` (the run's detached checkout, `QUEUE_KANBAN_BROWSER` set by `heavy.sh`). Drain 2026-12-05T11:58:06Z to 12:02:09Z, `HEAVY-EXIT=0`, no `HEAVY-RUN-LANE-SKIPPED`.

- `do-work-cli-integrations` — executed, exit 0, 90 s
- `staged-skills` — executed, exit 0, 38 s
- `updater` — executed, exit 0, 76 s
- `installer` — executed, exit 0, 36 s

The first drain at `bff0f5d4` (before the review fix) also passed all four lanes: 102 s, 38 s, 77 s, 39 s.

## Lessons Learned

**What worked:** the REQ named the exact function and the failing setup, so the fix was one condition and one real (not dry-run) cleanup test. Checking the RED commit from an archive extract kept every checkout untouched.

**What didn't:** the first merge left the action file and the user guide listing Pass 5's protections without `main`; only the review's restatement sweep caught it, which cost one re-merge, one gate and one heavy drain.

**Worth knowing:** one variable did two jobs. `baseName` was both the comparison base and the protected branch, so REQ-772 moving the base silently moved the protection. When a refactor changes which branch counts as the base, check every guard that read the old base, and keep a protection as its own condition. When a safety rule changes, grep the prose that lists that rule's protections in the same change.

## Orientation

Cleanup Pass 5 (`skills/do-work/tools/do-work-cli/internal/cleanup/`): `cleanupCandidates` in `cleanup_linked_worktrees.go` is the one gate for every worktree removal and branch deletion; it now keeps the primary and invoking checkouts, the base branch and `main`. The comparison base is still `mainTreeBranch` (`worktree_lifecycle.go`).

## Timing

Observed 2026-12-05T10:53:00Z to 2026-12-05T12:02:39Z: 1h 09m 39s total, 1h 22m 49s attributed across 9 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 48m 25s | 1 |
| review | 16m 23s | 1 |
| verification-gate | 14m 48s | 4 |
| planning | 2m 37s | 1 |
| handback-merge | 26s | 1 |
| exploration-preflight | 10s | 1 |

Slowest stage: builder-work / builder worktree build, 48m 25s, outcome success.
Slowest command: verification-gate / heavy drain (re-merge), 4m 33s, exit 0, .
