---
id: REQ-773
title: 'Addendum: cleanup leaves a missing worktree it cannot read untouched, and worktree remove prunes only its own record'
status: completed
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
dispatch_at: 2026-12-03T23:11:20Z
builder_handback_at: 2026-12-03T23:14:02Z
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go, skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go, skills/do-work/actions/fan-out-reference.md, skills/do-work/actions/work-reference.md]
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-03T23:07:12Z
  basis:
    - Route B
    - 6-file write set
    - 5 acceptance criteria
integration_at: 2026-12-03T23:58:33Z
review_at: 2026-12-04T00:08:55Z
heavy_verified_at: 2026-12-04T00:16:05Z
heavy_verified_revision: 670d3fadca77625b6717dae47b13bb158b0294eb
kb_status: pending
commit: 670d3fadca77625b6717dae47b13bb158b0294eb
completed_at: 2026-12-04T00:16:32Z
release_at: 2026-12-04T00:16:32Z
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

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27553 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes worktree cleanup and deletion checks in do-work-cli internals; families `guard-on-one-entry-path`, `canonical-worktree-cleanup`, `closed-enumeration-for-a-condition`, `ignored-path-is-expendable`, and `fixture-cost-is-subprocess-spawning` are the closest.
- `_dev/primes/lessons-action-files.md` — 8851 tokens, over the budget, and `slugged: partial`, so no targeted entry is legal. It matches because D-04 trims stale `git worktree prune` restatements in `fan-out-reference.md` and `work-reference.md` (family `restated-mechanism-unchecked`).

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** followed D-01 to D-06 (builder hand-back).
- [x] **[APPLY]:** RED tests first (`5ddb9988`), then the two Go edits and two prose edits (`2c60999f`) (builder hand-back).
- [x] **[UNIFY]:** checked the diff stat (6 files, 260+/12-), no debug leftovers, no REQ-781/782 file touched; gofmt, go vet and `go test ./internal/cleanup/...` clean (builder hand-back).

## Full Context

See `do-work/user-requests/UR-201/input.md` for complete verbatim input.

*Source: do-work capture-request (line 1 of the input, plus the prune scope confirmed during capture)*

---

## Triage

**Route: B** - Medium

**Reasoning:** The two failure modes and owning functions are known (`cleanupCandidates` in `cleanup_linked_worktrees.go` and `removeBuilderWorktree` in `worktree_lifecycle.go`), but this addendum to REQ-772 spans Pass 5 retention, the `worktree cleanup` subcommand (called `worktree remove` in capture), and action prose restatements, so exploration is needed to verify exact behavior on Git 2.50.1 and check shared seams before building.

**Planning:** Not required

## Open Questions

- [~] Should `gitDir` also resolve relative `gitdir` paths against the administrative directory, or keep the smallest fix by dropping the locked-only guard in `cleanupCandidates`? → **D-01**: Builder chose: drop only the `tree.Locked && !tree.Prunable` guard in `cleanupCandidates` (`cleanup_linked_worktrees.go:32-39`), keeping `gitDir` unchanged. Reasoning: the user asked for a simple fix and keyed the requirement on the condition ("folder is missing and cleanup cannot find its records"), not on relative paths; resolving relative `gitdir` in `gitDir` would make a moved `--relative-paths` worktree readable and therefore planned for removal when its index is clean, contradicting the Red-Green Proof ("the unreadable one is reported as retained with its record still listed"). Value: smallest fix, handles every unfound-records cause class (not just relative paths), and satisfies the Red-Green Proof verbatim. Risk: rebase/bisect markers inside a moved `--relative-paths` worktree are not read (same trade-off REQ-769 D-05 accepted for an unreadable offline locked worktree), and an unlocked missing relative-paths worktree stays retained instead of auto-pruned; easy to revisit if relative-path cleanup is ever requested.
- [~] What is the exact command and step sequence for the `worktree remove` requirement? → **D-02**: Builder chose: update `removeBuilderWorktree` (`worktree_lifecycle.go:364-420`), which implements the registered `do-work-cli worktree cleanup` subcommand (same subcommand naming as REQ-769 D-08), replacing `steps` (`:407-413`) with `git worktree remove -- <worktreePath>` (whenever `worktreePath != ""`, whether the folder exists or is missing) followed by `git branch -d <operativeName>`, with no `git worktree prune` on any branch. Reasoning: previously all three branches (existing folder, missing folder, branch-only) ran repository-wide `git worktree prune`, deleting unrelated missing worktree records; verified on Git 2.50.1 (and already relied on by `removeCleanupCandidate` at `cleanup_linked_worktrees.go:130`) that `git worktree remove -- <path>` removes only that worktree's own directory and `.git/worktrees/<name>` record (including for missing and `--relative-paths` worktrees), refuses locked worktrees without `--force`, and leaves unrelated missing worktrees intact. Value: eliminates unrelated record deletion across all three `worktree cleanup` paths while deleting code. Risk: older Git versions where `git worktree remove` could not remove a missing worktree would fail; already mitigated because Pass 5's `removeCleanupCandidate` relies on the same command and passes the full suite.
- [~] How should Pass 5 report an unreadable missing `worktree-agent-*` lane versus a non-builder or locked worktree, and how is its branch protected? → **D-03**: Builder chose: keep `ApplyWorktreeRepairs`'s existing retention split (`cleanup_git.go:274-284`) and `cleanupCandidates`'s existing `attached[tree.Name]++` (`cleanup_linked_worktrees.go:27`) before `tree.gitDir`. Non-builder and locked worktrees emit `WORKTREE-RETAINED` (`safe_checkout=false`); unlocked `worktree-agent-*` lanes emit `WORKTREE-REQUIRES-CONSENT` (`safe_checkout=false`) without `--discard-worktree` and remain removable only when `--discard-worktree <name>` explicitly names them (locked lanes are never removed). Reasoning: satisfies all three Detailed Requirements (retained/untouched without discard, branch protected from unattached-branch enumeration at `:64`, `--discard-worktree` keeps its meaning) with zero new finding codes or branches. Value: reuses existing typed contracts and preserves explicit consent. Risk: none; fully reversible.
- [~] Which shipped prose files need updates for removing `git worktree prune`? → **D-04**: Builder chose: trim the stale `git worktree prune` clauses from `skills/do-work/actions/fan-out-reference.md:101` (both the by-hand sequence and the `do-work-cli worktree cleanup` summary) and `skills/do-work/actions/work-reference.md:362` (late-attribution cleanup sequence); leave `skills/do-work/actions/cleanup.md` and `skills/do-work/docs/cleanup-guide.md` unchanged (no sentence becomes false). The integrator updates the REQ-693 lesson bullet (`skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:50`) at finalization. Reasoning: prevents restated-mechanism drift (REQ-693 review F1, REQ-772 review F4/F6) where prose claims `worktree cleanup` runs `git worktree prune`. Value: shipped docs match the command and by-hand cleanup stops pruning unrelated worktrees too. Risk: none; net token reduction.
- [~] What are the exact new test names for the GREEN probe? → **D-05**: Builder chose: `TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers` (with subtests `relative-paths` and `unmatched-gitdir`) in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go`, and `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` in `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go`. Reasoning: fixing the exact names before build lets the GREEN probe assert PASS lines for every named test and subtest, pinning both the `--relative-paths` RED case, the condition-keyed unmatched-`gitdir` case, and both missing-folder and existing-folder `worktree cleanup` paths. Value: deterministic probe and complete RED-to-GREEN proof. Risk: none.
- [~] How should tests handle Git versions that lack `git worktree add --relative-paths`? → **D-06**: Builder chose: the `relative-paths` subtest checks `git worktree add -h` for `--relative-paths` and calls `t.Skip` with a clear message only when Git lacks the flag (added in Git 2.48; Git 2.50.1 is installed here). The `unmatched-gitdir` subtest and `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` do not use `--relative-paths` and never skip. The GREEN probe asserts PASS lines for both top-level tests AND the `relative-paths` subtest so a skip on this machine is never mistaken for a pass. Reasoning: keeps tests portable on older Git installations while guaranteeing the real `--relative-paths` RED case executes on this machine without network or user git config. Value: portable test suite with an honest non-skip probe. Risk: none.


## Decisions

D-01 to D-06 are recorded under `## Open Questions` above.

*D-07 to D-09 copied from the builder hand-back:*

- **D-07 (DECIDE & STATE)** — The brief's "`git worktree add -h` check" must run inside a repository (outside one it prints a "not a git repository" error and the test would skip falsely). The subtest runs it with `Dir` set to the fixture repo and looks for `relative-paths`.
- **D-08 (DECIDE & STATE)** — The lifecycle test gives each subtest (`missing-builder-folder`, `existing-builder-folder`) its own repository with its own `feature/other-missing`, so a prune in one cannot hide a failure in the other. Subtests are named `missing-builder-folder` and `existing-builder-folder`; the probe asserts only the top-level name.
- **D-09 (DECIDE & STATE)** — The unmatched-gitdir fixture writes `<path>/./.git` as a string concat, because `filepath.Join` would clean the `./` away and the records would match.

- **D-10 (DECIDE & STATE, integrator)** — No `builder-work` timing event. The builder's span ended at the hand-back (`builder_handback_at` 2026-12-03T23:14:02Z); `record-timing-event` ends a span when it is called, so recording it at integration (23:58Z) would add 44 minutes of queue wait. Value: honest timing. Risk: the builder's wall time shows only in the frontmatter stamps.

- **D-11 (DECIDE & STATE, integrator)** — Review findings F2 (stale `/prune` in `fan-out-reference.md:25`) and F3 (unused `addRelative` parameter) are fixed on the builder branch (`fdb69af1`) and re-merged with the same `pre`, before the heavy drain at the final merge. Both are inside the write set and cost one more gate. Value: the shipped prose no longer names a prune step that no cleanup runs. Risk: none.
- **D-12 (DECIDE & STATE, integrator)** — No timing events for the two gate runs or the review. Each span ended inside a background command or a delegate before an event could be recorded, and a later call would overstate it. The wall times (181 s, 164 s) are in `## Testing`. Value: honest timing. Risk: the timing summary undercounts verification and review.
- **D-13 (DECIDE & STATE, integrator)** — Review F1 is handled by editing the existing REQ-693 bullet in `lessons-do-work-cli.md` (family `ignored-path-is-expendable` kept), not by a new bullet: its last sentence prescribed `git worktree prune` before `git branch -d`. It now says to remove the one record with `git worktree remove -- <path>` and names why prune is wrong, with a link to this REQ. Value: one home for the fact, no stale rule. Risk: none.

- **D-14 (DECIDE & STATE, integrator)** — This REQ does not close UR-201: its other member, REQ-774 (triage remedies state a condition and a safe outcome), is still in `do-work/working/` at finalization. The REQ archives flat at `do-work/archive/REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record.md`, and REQ-774's finalization closes UR-201. Value: the brief's rule, applied at finalization time. Risk: none.

<!-- D-XX counter: last used D-14. Next decision: D-15. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

All file and line pointers below were verified at main HEAD `07599cda` (Git 2.50.1, Apple Git-155).

**Required-lessons consult and prior REQs.** `required_lessons` is empty; `do-work/lessons-index.md` matches two satellites, both `slugged: partial` and over the 2,000-token budget (`skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` at 27,553 tokens and `_dev/primes/lessons-action-files.md` at 8,851 tokens), so both stay recorded under `## Required Lessons — Dropped for Budget` with refreshed claim-time counts. Read the relevant CLI lesson bullets (`guard-on-one-entry-path`, `canonical-worktree-cleanup`, `closed-enumeration-for-a-condition`, `ignored-path-is-expendable`, `fixture-cost-is-subprocess-spawning`), `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, and the archived `## Lessons Learned` sections of REQ-772 (`do-work/archive/UR-200/REQ-772-cleanup-flag-rule-hidden-edits-flat-dependencies-shared-dirt-check.md`), REQ-769 (`do-work/archive/UR-199/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md`), and REQ-693 (`do-work/archive/UR-154/REQ-693-worktree-missing-folder-and-owned-link-dirt.md`). REQ-772 shipped as 0.335.5 (`3bfb43e2`) and did not alter `cleanupCandidates` or `gitDir` beyond reading the second return value of `worktreeDirtyPaths`.

**Pass 5 missing-worktree enumeration and retention.**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go:17-69` (`cleanupCandidates`): records `!tree.Detached` branches in `attached[tree.Name]++` at `:26-28` before calling `tree.gitDir(ctx, root)` at `:31`. When `gitDir` returns an error (`:32-39`), the skip is currently gated by `if tree.Locked && !tree.Prunable` around `os.Lstat(tree.Path)` / `os.IsNotExist(statErr)`. Dropping only the `tree.Locked && !tree.Prunable` guard lets any missing worktree whose metadata cannot be located skip marker reading (`:40-48`) while keeping `attached[tree.Name]` incremented so `:64` never offers its branch as an unattached `t3/*` or `worktree-agent-*` branch. Existing checkouts whose folder is present on disk and whose `gitDir` fails still return an error (`WORKTREE-ENUMERATION-FAILED`).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go:169-192` (`gitDir`): for `tree.Prunable || os.IsNotExist(statErr)`, scans `<git-common-dir>/worktrees/*/gitdir` and compares each file against `filepath.Join(tree.Path, ".git")` (`:184`), returning `"could not locate Git metadata for %s"` (`:188`) when none matches (for example a relative `gitdir` created by `git worktree add --relative-paths` or an uncleaned/mismatched `gitdir` path). Keeping `gitDir` unchanged (D-01) preserves readable-`gitdir` missing worktrees (`feature/vanished`, `feature/vanished-staged`, and `offline` with a rebase marker) while ensuring unreadable missing worktrees fail closed in `safeCheckout` (`:194-201`).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go:212-299` (`ApplyWorktreeRepairs`): turns `cleanupCandidates` errors into `WORKTREE-ENUMERATION-FAILED` (`:242-245`), evaluates `clean := tree.safeCheckout(ctx, repositoryRoot, links)` (`:271`), and retains candidates where `tree.Locked || (!force && (!clean || !empty || blockedRequest))` (`:274-284`): `WORKTREE-RETAINED` for non-builder or locked trees, `WORKTREE-REQUIRES-CONSENT` for unlocked `worktree-agent-*` lanes unless explicitly named by `--discard-worktree`. When `--discard-worktree` names an unlocked `worktree-agent-*` lane, `removeCleanupCandidate` (`cleanup_linked_worktrees.go:117-132`) runs `git worktree remove --force -- <tree.Path>` and deletes the branch.

**`worktree cleanup` (capture's `worktree remove`) record removal.**
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go:42-86` (`handleWorktree`) registers `worktree new|status|merge|cleanup` and routes `cleanup` to `removeBuilderWorktree` (`:364-420`).
- At `:407-413`, `steps` runs repository-wide `git worktree prune` on every branch: branch-only (`{"branch", "-d", operativeName}, {"worktree", "prune"}`), missing folder (`{"worktree", "prune"}, {"branch", "-d", operativeName}`), and existing folder (`{"worktree", "remove", worktreePath}` followed by `branch -d` and `worktree prune`).
- Scratch verification on Git 2.50.1 (`GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null`): `git worktree remove -- <path>` removes both the folder (when present) and its exact `.git/worktrees/<entry>` admin directory for existing worktrees, missing normal worktrees, and missing `--relative-paths` worktrees (exit 0), refuses locked missing worktrees without `--force` (exit 128), allows the following `git branch -d <operativeName>` to exit 0, and leaves unrelated missing worktrees (both `prunable` and `locked`) intact in `.git/worktrees/` and `git worktree list --porcelain`. `git worktree remove --force -- <path>` also exits 0 on a moved `--relative-paths` worktree. Rewriting `<admin>/gitdir` to `<path>/./.git` on a missing worktree yields a `prunable` listing whose `gitDir` lookup fails without requiring `--relative-paths`.

**Tests and prose restatements.**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go:354-433` (`TestCleanupIncludesUnprefixedWorktreesAndContentMergedT3Branches`), `:643-694` (`TestCleanupPassesOfflineLockedWorktree`), and fixture helpers in `cleanup_plan_test.go:220-264` (`cleanupRepository`, `writeCleanupFile`, `commitCleanupFixture`, `runCleanupGit`, `cleanupRequest`).
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go:23-42` (`lifecycleRepository` isolates git config and canonicalizes temp paths with `filepath.EvalSymlinks`), `:80-133` (`TestWorktreeLifecycleNewMergeCleanupLeavesNothingBehind`), `:253-285` (`TestWorktreeStatusAndCleanupSurviveMissingWorktreeFolder`).
- `skills/do-work/actions/fan-out-reference.md:101` and `skills/do-work/actions/work-reference.md:362` still prescribe or describe trailing `git worktree prune` (updated per D-04). `skills/do-work/actions/cleanup.md:132-141` and `skills/do-work/docs/cleanup-guide.md:28-29` remain accurate. `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:50` (REQ-693 bullet) still mentions `git worktree prune` for missing-folder cleanup; flagged for the integrator at finalization.

**Sibling overlap in this run.** REQ-781 edits `internal/cleanup/` (`cleanup_apply.go`, `cleanup_plan.go`, `cleanup_commands.go`, `cleanup_stale_runs.go`, `cleanup_stale_runs_test.go`), `internal/repositorymodel/repository_model.go`, `cleanup.md`, `cleanup-guide.md`, and `lessons-do-work-cli.md` — same Go package (`internal/cleanup/`), zero overlapping files with REQ-773. REQ-782 edits `internal/requeststate/state_plan.go` and `skills/do-work-board/tools/queue-kanban/verify.go` — zero overlapping files.

*Generated by pre-dispatch agent (direct exploration at main HEAD `07599cda`)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` (modify) — drop the locked-only guard around the missing-folder skip in cleanupCandidates so any missing worktree whose Git metadata lookup fails is skipped there and retained by safeCheckout (D-01, D-03).
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` (modify) — remove repository-wide git worktree prune from removeBuilderWorktree and remove only the target worktree's own record with git worktree remove before deleting the merged branch (D-02).
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modify) — add TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers covering relative-paths and unmatched-gitdir missing worktrees, branch protection, discard consent, and cleanup of clean siblings (D-05, D-06).
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go` (modify) — add TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord covering both missing-folder and existing-folder builder worktree cleanup beside an unrelated missing worktree (D-05).
- `skills/do-work/actions/fan-out-reference.md` (modify) — remove stale git worktree prune clauses from the happy-path cleanup sequence and worktree cleanup summary (D-04).
- `skills/do-work/actions/work-reference.md` (modify) — remove the stale trailing git worktree prune clause from the late-attribution cleanup sequence (D-04).

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go`, `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go`, `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go`, `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go`, `skills/do-work/actions/cleanup.md`, `skills/do-work/docs/cleanup-guide.md`, `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (integrator updates at finalization), and release files (`VERSION`, `CHANGELOG.md`, `skills/do-work/CHANGELOG.md`: integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] A linked worktree whose folder is missing and whose Git records cleanup cannot find is left untouched, reported as retained (or consent-required for an unlocked `worktree-agent-*` lane), and does not stop Pass 5 from planning or cleaning other candidates, whether or not the worktree is locked.
- [ ] The missing unreadable worktree's branch stays protected as a checked-out branch and is not offered as an unattached builder branch.
- [ ] `--discard-worktree` keeps its meaning: without it naming the worktree, cleanup never removes or prunes it; locked worktrees are never removed.
- [ ] `do-work-cli worktree cleanup` removes only the target builder worktree's own record (whether its folder exists or is missing) and leaves unrelated missing worktrees listed in `git worktree list`.
- [ ] Focused Go tests in `internal/cleanup/` fail before the fix (RED) and pass after (GREEN), creating real Git worktrees under a temp dir without depending on network or user git config.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `0641748e` (main HEAD; includes the REQ-777 merge `57c4ac71`, which its integrator is gating now); only claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-773-preflight-probe.sh`: six existing cleanup worktree tests); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (164s) at `792bc570` (REQ-775's final merge), from the detached checkout `.git/work-run-2026-12-03-222020/drain-head` (stage reuse off). HEAD moved after that gate by REQ-775's finalization, run records and REQ-777's merge; REQ-777's integrator gates that revision itself.
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go` (modified)
- `skills/do-work/actions/fan-out-reference.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)

**What was done:** `cleanupCandidates` no longer limits the missing-folder skip to locked worktrees: any linked worktree whose folder is missing and whose Git records cannot be matched is skipped during marker reading, keeps its branch counted as attached, and is retained by the existing `safeCheckout` path (`WORKTREE-RETAINED`, or `WORKTREE-REQUIRES-CONSENT` for an unlocked `worktree-agent-*` lane). `worktree cleanup` now runs `git worktree remove -- <path>` (present or missing folder) and then `git branch -d`, with no repository-wide `git worktree prune`; the two action files drop the trailing prune.

Builder: Claude Sonnet 5.5 (high), T3 delegate. RED commit `5ddb9988`, GREEN commit `2c60999f`, merged as `94378b3c`.

## Discovered Tasks

none (from the builder hand-back)

## Qualification

**Gate records:** `advance --diff-range 9b6a0e7a..94378b3c` → `qualify` satisfied, `scope-drift` satisfied (no debug artifacts, no undeclared paths). `git diff --stat 9b6a0e7a..94378b3c`: the 6 declared write-set files, +260/-12; no `do-work/`, `CHANGELOG.md` or `VERSION` hunks.

**Requirement trace (read against the merged files):**
- Missing folder + unmatched records is retained, locked or not, and the other candidates are planned: `cleanupCandidates` now skips any `gitDir` error whose folder is missing (`cleanup_linked_worktrees.go:31-38`) instead of returning it, so `ApplyWorktreeRepairs` no longer reaches `WORKTREE-ENUMERATION-FAILED` (`cleanup_git.go:244`). The tree stays a candidate; `safeCheckout` fails on the same `gitDir` error (`cleanup_linked_worktrees.go:194-201`), so the retain branch (`cleanup_git.go:274-284`) reports `WORKTREE-RETAINED` (non-builder or locked) or `WORKTREE-REQUIRES-CONSENT` (unlocked `worktree-agent-*`). A present folder with a `gitDir` error still returns the error, unchanged.
- Branch protected: `attached[tree.Name]++` runs before `gitDir` (`:26-28`), so the unattached-branch scan (`:64`) never offers it; the test checks the `t3/rel-missing` branch, which that scan would otherwise pick up.
- `--discard-worktree` keeps its meaning: removal needs `force := legacy && discard[name]` (`cleanup_git.go:257`), and `tree.Locked` retains first (`:274`). The test discards only the named builder lane and checks the other two stay listed.
- `worktree cleanup` removes only its own record: `steps` is `worktree remove -- <path>` (whenever a path is known) then `branch -d` (`worktree_lifecycle.go:407-413`); no `worktree prune` remains in the package except the read-only `--dry-run` hints in `corehelpers/commands.go:421` and `corehelpers/handoff.go:89`.
- Each outcome has a Go test that fails before the fix: I re-ran both new tests on an export of RED commit `5ddb9988`: both top-level tests and all four subtests FAIL; at the merge the probe passes (see Testing).
- Prose: `fan-out-reference.md:101` and `work-reference.md:362` no longer run `git worktree prune` after removing one worktree; `git grep "worktree prune" -- skills/` finds no other instruction.

**Scope:** declared write set = touched set (6 files). The REQ-693 lesson bullet (`lessons-do-work-cli.md:52`) is updated at finalization, as D-04 planned.

**Re-merge (review fixes):** builder branch `fdb69af1`, re-merged as `670d3fad` with the same `pre` `9b6a0e7a`. Cumulative project range: the same 6 write-set files, +258/-13. After the review phase `advance --diff-range` cannot re-derive the qualify phase, so I qualified the delta by reading it: `fan-out-reference.md:25` drops `/prune`, and `addRelative` loses its unused parameter. `gofmt` and `go vet ./internal/cleanup/` are clean, and the probe passes 4/4.

## Testing

**Tests run:** `bash do-work/runs/work-2026-12-03-222020/helpers/gate.sh <merge> <log>` (runs `bash _dev/tests/maintainer-verify.sh` with stage reuse off in the detached checkout `.git/work-run-2026-12-03-222020/drain-head`), at both merges. At the first merge, `advance REQ-773 --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-03-222020/REQ-773-probe.sh` recorded the green gate (probe `BLOCKED-PROBE-SUCCEEDED`). After the review phase `advance` takes no gate input, so `record-green-gate --gate-exit-status 0 -- bash _dev/tests/maintainer-verify.sh` recorded the second gate at HEAD `670d3fad`.
**Result:** ✓ All passing.
- First merge `94378b3c`: gate exit 0 in 181 s (1-minute load 4.71 at start); probe 4/4 PASS (the two top-level tests plus the `relative-paths` and `unmatched-gitdir` subtests; `relative-paths` ran, not skipped, on Git 2.50.1).
- Final merge `670d3fad` (with review fixes `fdb69af1`): gate exit 0 in 164 s (load 3.88); probe 4/4 PASS.

**Red-green validation (tdd: true, from the hand-back, re-checked by the integrator):**
- RED commit `5ddb9988` holds only the two test files. Re-run on an export of that commit: `TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers` (subtests `relative-paths`, `unmatched-gitdir`) and `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` (subtests `missing-builder-folder`, `existing-builder-folder`) all FAIL. Hand-back evidence: `an unreadable missing worktree stopped enumeration: [could not locate Git metadata for ...]` and `unrelated missing worktree record was pruned`.
- GREEN commit `2c60999f` and both merges: all pass.

**New tests added:** `TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers` in `internal/cleanup/cleanup_git_test.go`; `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` in `internal/cleanup/worktree_lifecycle_test.go` (D-05).

**Existing tests updated (cross-REQ impact):** none.

**Heavy verification plan:**
- Range: `9b6a0e7acc79b8a9f67e475a1e238a9b89106c54..670d3fadca77625b6717dae47b13bb158b0294eb` (not uncertain, no uncovered paths).
- do-work-cli-integrations, updater, installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>` — the CLI files matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills: the same argv — every `skills/` path matched subtree `skills`

**Timing:** `handback-merge` and both heavy drains recorded, each in the call that ended it. Not recorded: `builder-work` (D-10), both gate spans and the review span (D-12).

*Verified by work action*

## Review

**Overall: 97% (reviewer's score at `94378b3c`)** | 2026-12-04T00:08:55Z

Reviewer: Gemini 4 Neon (high), T3 delegate, read-only. Full report: `do-work/runs/work-2026-12-03-222020/REQ-773-review.md`. Range `9b6a0e7a..94378b3c`, Route B standard review.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Verdict:** Approve. Pass 5 retains an unreadable missing worktree and cleans its siblings; `worktree cleanup` removes only its own record.

**Findings, each checked against the code by the integrator:**
- **F1 (handled at finalization):** the REQ-693 bullet (`lessons-do-work-cli.md:52`) still says a missing-folder cleanup runs `git worktree prune` before `git branch -d`. True; D-04 planned this edit, and the finalization rewrites the bullet (D-13).
- **F2 (fixed, `fdb69af1`):** `fan-out-reference.md:25` still listed `git worktree add`/`remove`/`prune` as the spawned-worktree mechanics. True after this change: no cleanup step prunes any more. Now `add`/`remove`.
- **F3 (fixed, `fdb69af1`):** `addRelative` in `cleanup_git_test.go` had an unused `extra ...string` parameter and loop. True (no caller passes it); removed. The probe still passes 4/4.
- Re-merged as `670d3fad` with the same `pre` `9b6a0e7a`; I read the delta myself (2 files, +2/-5).

**Point 1 (consent):** confirmed by reading: an unlocked `worktree-agent-*` lane in this state gets `WORKTREE-REQUIRES-CONSENT`; removal needs `force := legacy && discard[name]` (`cleanup_git.go:257`), `tree.Locked` retains first (`:274`), and `attached[tree.Name]++` runs before `gitDir`, so its branch is never offered. **Point 2 (entry paths):** the paths that remove a worktree are `removeCleanupCandidate`, `removeBuilderWorktree` and the toolbox second-opinion scratch cleanup (its own detached worktree only); none runs a real `git worktree prune`. The only prune strings left are read-only `--dry-run` hints (`corehelpers/commands.go:421`, `corehelpers/handoff.go:89`, pre-existing). REQ-773 adds or changes no `next_argv`. **Point 3 (restatement sweep):** no other shipped file under `skills/` tells an agent to prune after removing one worktree; historical CHANGELOG entries stay. **Anti-bloat:** 0 new files, flags or production helpers; 0 decorative tests; the one dead test parameter (F3) is removed.

**Suggested testing (report only):** a branch-only subtest (folder deleted and record already pruned) and a test on the oldest supported Git; the reviewer ran the branch-only case end to end and it passed.

## Heavy Verification Plan

- Base `9b6a0e7acc79b8a9f67e475a1e238a9b89106c54`, target `670d3fadca77625b6717dae47b13bb158b0294eb`. Not uncertain; no uncovered paths.
- do-work-cli-integrations — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the CLI files matched subtree `skills/do-work/tools/do-work-cli`
- updater, installer — the same argv with that lane — the CLI files matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills — the same argv — every `skills/` path matched subtree `skills`

## Heavy Verification Result

- Target `670d3fadca77625b6717dae47b13bb158b0294eb`, execution revision `670d3fadca77625b6717dae47b13bb158b0294eb` (detached checkout `.git/work-run-2026-12-03-222020/drain-head`).
- do-work-cli-integrations: executed, exit 0, 98 s
- staged-skills: executed, exit 0, 35 s
- updater: executed, exit 0, 78 s
- installer: executed, exit 0, 32 s
- The same four lanes were also green at the first merge `94378b3c` (87 s, 37 s, 71 s, 31 s).

## Lessons Learned

**What worked:** the smallest fix the REQ suggested held: dropping one guard in `cleanupCandidates` let the existing `safeCheckout` retain path do the rest, with no new finding code. Checking real Git 2.50.1 behaviour before the build (pre-dispatch exploration) settled that `git worktree remove -- <path>` works on a missing folder and frees the branch for `git branch -d`.

**What didn't:** the builder's prose sweep caught the two cleanup sequences but missed a third mention of `prune` in a contrast bullet of the same file (`fan-out-reference.md:25`); the reviewer's grep found it.

**Worth knowing:** `git worktree prune` is repository-wide. It deletes the record of every missing unlocked worktree, including one on an unmounted disk, so code that means to remove one worktree must run `git worktree remove -- <path>`. A `gitdir` file written by `--relative-paths`, or any spelling that differs from `<path>/.git`, never matches an absolute comparison; cleanup treats that as "records not found" and keeps the worktree.

## Orientation

`internal/cleanup/` Pass 5 retains any missing worktree whose records it cannot match, and `worktree cleanup` removes one worktree by its own record only (`prime-do-work-cli.md` subsystem: cleanup and worktree lifecycle). Map unchanged.

## Timing

Observed 2026-12-03T23:02:19Z to 2026-12-04T00:15:47Z: 1h 13m 28s total, 15m 39s attributed across 5 events, 57m 49s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 7m 54s | 2 |
| planning | 5m 33s | 1 |
| exploration-preflight | 2m 07s | 1 |
| handback-merge | 5s | 1 |

Slowest stage: planning / pre-dispatch triage, decisions, estimate, plan skip, 5m 33s, outcome success.
