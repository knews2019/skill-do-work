---
id: REQ-769
title: '[impact-critical] Cleanup Pass 5: keep a checkout with hidden tracked edits, read request state from the invoking checkout, and pass an offline locked worktree'
status: completed
created_at: 2026-12-03T16:30:00Z
user_request: UR-199
related: [REQ-770]
batch: external-review-0-335-1
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-critical
effort_estimate: effort-substantive
tdd: true
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go]
maintenance: false
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-03T16:34:26Z
  basis:
    - Route B
    - 4-file write set
    - 5 acceptance criteria
claimed_at: 2026-12-03T16:31:08Z
dispatch_at: 2026-12-03T16:38:16Z
builder_handback_at: 2026-12-03T16:44:15Z
integration_at: 2026-12-03T16:45:32Z
review_at: 2026-12-03T17:14:34Z
kb_status: pending
commit: 78664bf34fd06d6fa65f37f0c10b99d6ceb32c00
heavy_verified_at: 2026-12-03T17:21:38Z
heavy_verified_revision: 78664bf34fd06d6fa65f37f0c10b99d6ceb32c00
completed_at: 2026-12-03T17:22:32Z
release_at: 2026-12-03T17:22:32Z
---
# Cleanup Pass 5: Three Fixes From the External Review of 0.335.1

## What

Fix three accepted review findings in cleanup Pass 5, the pass that removes stale linked Git worktrees and builder branches. A checkout with a tracked edit that Git status hides is kept. A builder lane is kept when the checkout that runs cleanup holds its request as claimed. A locked worktree whose folder is missing no longer stops cleanup for every other candidate.

## Why

Pass 5 deletes directories, so a wrong "safe to remove" answer cannot be undone. The triage of 2026-12-03 reproduced all three findings with a scratch build of the CLI at `6fa86cf8` (release 0.335.1). F1 is a data-loss case, which is why this request is `impact-critical`.

## Review Evidence

The codes are the ones the triage used. The review comments cite `/Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/tools/do-work-cli/...`; those files are byte-identical to `skills/do-work/tools/do-work-cli/...` here. Source of every finding: pasted text, triaged by `do-work validate-feedback` on 2026-12-03.

### F1 · P1 · Accept

Verbatim claim:

> ```
> [P1] Protect tracked edits that Git status does not report — /Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go:206-210
>
> Cleanup can delete the only copy of a local edit in an ordinary linked checkout. I verified that after modifying a tracked file marked skip-worktree, both worktreeDirtyPaths and the ignored-file query reported nothing, and non-forced git worktree remove deleted the directory. Before treating a checkout as disposable, verify or retain tracked entries whose index flags suppress change detection, including assume-unchanged. This is required by the Pass 5 clean-checkout rule.
> ```

- **Evidence:** `internal/cleanup/cleanup_linked_worktrees.go:206`, function `safeCheckout`, and `worktreeDirtyPaths` in `internal/cleanup/worktree_lifecycle.go:520`. Reproduced: a linked worktree on branch `feature-x` at the tip of `main`; `git update-index --skip-worktree tracked.txt`; one line appended to `tracked.txt`. `git status --porcelain` printed nothing. `cleanup --dry-run` reported `planned removal of feature-x (already merged)`, and `cleanup` without `--dry-run` removed the directory. With `git update-index --assume-unchanged` the dry-run gave the same plan.
- **Surface-cost:** Earned. The incident is the reproduced deletion. The loss cannot be undone, and the added check is one Git listing per candidate.
- **Remedy:** List the flagged index entries with `git ls-files -v`. Keep the checkout when a flagged file that exists on disk differs from its index entry.

### F3 · P1 · Accept

Verbatim claim:

> ```
> [P1] Check the invoking checkout before deleting a builder lane — /Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go:231-232
>
> A linked coordinator can have a claimed REQ while the primary checkout still has the same REQ pending. By reading request state only from mainRoot, cleanup classifies that builder as settled. I reproduced this by claiming a request in a linked checkout: cleanup --dry-run there proposed removing its clean, merged builder lane. Check the invoking checkout’s request evidence as well, and retain the lane if either checkout shows it is active, as required by Pass 5.
> ```

- **Evidence:** `internal/cleanup/cleanup_git.go:231-232`, function `ApplyWorktreeRepairs`: `repositorymodel.DiscoverRepository(mainRoot)` is the only request snapshot. Reproduced: `advance REQ-001` in a linked checkout on branch `coord`, so the request is in `do-work/working/` there and in `do-work/queue/` in the primary checkout. A lane `worktree-agent-REQ-001-sample` created from `main`. `cleanup --dry-run` in the linked checkout reported `planned removal of worktree-agent-REQ-001-sample (already merged)`.
- **Exposure:** narrower than the P1 label suggests. The same lane created from the `coord` tip was kept (`WORKTREE-REQUIRES-CONSENT`), because the merge check refused it. Only a lane whose tip is already in the integration branch is hit.
- **Surface-cost:** N/A. A direct fix: the existing check reads the wrong checkout.
- **Remedy:** Read request state from the invoking checkout too. Keep the lane when either checkout shows the request in `do-work/working/`.

### F8 · P2 · Accept

Verbatim claim:

> ```
> [P2] Allow cleanup to proceed past an offline locked worktree — /Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go:28-30
>
> Git lists a locked worktree on an unmounted volume as locked, not prunable. tree.gitDir consequently tries git -C on the missing directory, and this early return aborts enumeration of every other candidate. Read the locked tree’s administrative metadata from the common Git directory, or retain it without requiring its checkout to be mounted, so unrelated stale worktrees can still be cleaned.
> ```

- **Evidence:** `internal/cleanup/cleanup_linked_worktrees.go:28-30`, function `cleanupCandidates`, and `gitDir` at line 165. Reproduced: `git worktree add`, `git worktree lock`, then the folder moved away. `git worktree list --porcelain` showed `locked` and no `prunable` line. With a second, stale worktree present, `cleanup --dry-run` returned one finding, `WORKTREE-ENUMERATION-FAILED`, and no plan for any candidate.
- **Surface-cost:** N/A. A direct fix.
- **Remedy:** In `gitDir`, use the lookup in the common Git directory whenever the checkout path is missing, not only when Git marks the worktree prunable.

## Detailed Requirements

- **F1, hidden tracked edits keep the checkout.** A linked checkout with a tracked file whose index flag hides its change (skip-worktree and assume-unchanged are the two flags Git has today) is not a safe checkout when that file's content on disk differs from the index. Cleanup keeps it and reports it like any other checkout with local changes. The recheck inside `removeCleanupCandidate` gives the same answer, because it calls the same `safeCheckout`.
- **F1, a flag alone is not dirt.** A flagged file that is absent from disk, or equal to its index entry, does not keep the checkout. A sparse checkout sets skip-worktree on every file it leaves out, and it must stay removable when it is otherwise clean.
- **F3, both checkouts are asked.** For a `worktree-agent-*` lane, cleanup reads the request state from the primary checkout and from the checkout that runs cleanup. The lane is protected when either state protects it. When both are the same checkout, one read is enough.
- **F8, a missing locked worktree does not stop enumeration.** `cleanupCandidates` returns the other candidates when a locked worktree's folder is missing. The locked worktree itself is kept and reported as retained, as a locked worktree is today.
- **F8, in-progress markers are still read where they can be.** When the administrative folder of the missing worktree is found in the common Git directory, its rebase and bisect markers are read as for any other worktree.

## Constraints

- No force is added anywhere, and no new flag. `--discard-worktree` keeps its meaning.
- The merge proof, the ignored-file check and the owned-links handling stay as they are.
- A locked worktree is never removed.
- Pass 5 in `skills/do-work/actions/cleanup.md` already requires a clean checkout and protects a lane whose request is in progress. Change its text only if a sentence becomes false.
- This changes shipped files, so it carries a version and a changelog entry.

## Dependencies

None. REQ-770 (four fixes in queue-mode `advance` from the same review) is related only by its source; the two share no file.

## Builder Guidance

- The three changes are in `internal/cleanup/`: `cleanup_linked_worktrees.go` (`cleanupCandidates`, `gitDir`, `safeCheckout`) and `cleanup_git.go` (`ApplyWorktreeRepairs`, `worktreeRequestState`).
- For F1, `git ls-files -v` marks skip-worktree entries with `S` and assume-unchanged entries with a lower-case letter. How to compare a flagged file with the index is the builder's choice.
- For F3, "either state protects it" means the lane is blocked when either state is neither `settled` nor `absent`, which is the test `ApplyWorktreeRepairs` applies today to one state.
- For F8, the prunable branch of `gitDir` already finds the administrative folder by its `gitdir` file. Reusing it for a missing path is one way.
- Every new test names the failure it pins. The three reproductions above are the three failures.

## Red-Green Proof

**RED prompt/case:** (1) A linked worktree at the tip of the integration branch, one tracked file marked skip-worktree and then edited; run `cleanup --dry-run`. Repeat with assume-unchanged. (2) A request claimed in a linked checkout, a clean lane `worktree-agent-REQ-NNN-*` at the tip of the integration branch; run `cleanup --dry-run` in the linked checkout. (3) A locked worktree whose folder was moved away, plus one stale worktree; run `cleanup --dry-run`.

**Why RED now:** (1) The plan removes the checkout, and the real run deletes the edit. (2) The plan removes the lane of a claimed request. (3) The result is `WORKTREE-ENUMERATION-FAILED` and nothing else.

**GREEN when:** Go tests in `internal/cleanup/` assert: (1) the checkout with the hidden edit is retained for both flags, and a clean sparse checkout is still planned for removal; (2) the lane is retained with a request state other than `settled` when cleanup runs from the linked checkout; (3) the stale worktree is planned for removal and the locked one is reported as retained. Each test fails on the code at `6fa86cf8`.

**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 26545 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes deletion checks in do-work-cli internals; its family `canonical-worktree-cleanup` is the closest.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Reproduce the three failures, then put the checks in the shared dirt reader, request-state selection, and worktree metadata lookup. (from the builder hand-back)
- [x] **[APPLY]:** Commit the failing tests first, then implement the fixes and run the Green probe and focused checks. (from the builder hand-back)
- [x] **[UNIFY]:** Reviewed `git diff --stat main...HEAD` for `cleanup_git.go`, `cleanup_git_test.go`, `cleanup_linked_worktrees.go`, and `worktree_lifecycle.go`. Verified a clean diff and worktree. `gofmt -l` printed nothing and `go vet ./internal/cleanup/` was clean. (from the builder hand-back)

## Full Context

See `do-work/user-requests/UR-199/input.md` for complete verbatim input.

*Source: do-work capture-request: accepted findings F1, F3, F4, F5, F6, F8, F9 from this triage, each with its verbatim claim, severity, evidence, surface-cost and remedy (Findings 1, 3 and 8, source: pasted text)*

---

## Triage

**Route: B** - Medium

**Reasoning:** The three outcomes and the owning functions are named (`safeCheckout`, `ApplyWorktreeRepairs`, `gitDir`/`cleanupCandidates` in `internal/cleanup/`), but the exact seam for each fix needs discovery: which shared dirt reader to extend, where the invoking checkout's root comes from, and how a missing locked worktree reaches `gitDir`.

**Planning:** Not required

## Open Questions

- [~] Where does the hidden-tracked-edit check live: only in `safeCheckout`, or in the shared dirt reader `worktreeDirtyPaths`? → **D-01**: Builder chose: in `worktreeDirtyPaths` (`internal/cleanup/worktree_lifecycle.go:520`), so Pass 5's `safeCheckout`, `worktree remove` and `worktree status` all see the hidden edit. Reasoning: `worktree remove` (`worktree_lifecycle.go:381-404`) also calls a non-forced `git worktree remove` after `worktreeDirtyPaths` says clean, so the same data loss exists there; a guard on one entry path is not a guard (lessons family `guard-on-one-entry-path`). Value: one reader, every non-forced removal protected. Risk: `worktree status` now reports `dirty` for a hidden edit and `worktree remove` refuses it with `WORKTREE-DIRTY`; both are the correct answer, and the change is one function, easy to revert.
- [~] Which index entries count as flagged? → **D-02**: Builder chose: every cached entry whose `git ls-files -v` tag is not exactly `H` (so `S`, `s` and `h` today). Reasoning: the rule is a condition ("Git may skip change detection for this entry"), not a list of two flags (lessons family `closed-enumeration-for-a-condition`). Value: a future Git flag letter fails toward keeping the checkout. Risk: a new tag that does not hide changes adds one hash comparison per entry; no false removal is possible.
- [~] How is a flagged file compared with its index entry? → **D-03**: Builder chose: one `git ls-files -v -s -z` call (tag, mode, blob, stage, path in one listing), then `git hash-object --stdin-paths` for the flagged entries that exist on disk (Lstat), compared with the index blob. A flagged entry absent from disk is not dirt. A hash failure, a symlink or a non-regular file where the index holds a regular file counts as dirt (fail toward keeping). Reasoning: no index mutation, no per-file process, and the clean filters match what `git status` would apply. Value: a sparse checkout stays removable. Risk: an executable-bit-only change on a flagged file is not detected; recorded as a known gap, not a deletion of content.
- [~] Which checkout is "the invoking checkout" for F3? → **D-04**: Builder chose: the `repositoryRoot` argument of `ApplyWorktreeRepairs` (the `--repo-root` / caller root that `handleCleanup` already discovered), read with `repositorymodel.DiscoverRepository` a second time only when `os.SameFile` says it differs from `trees[0].Path`. Reasoning: the same root is what `cleanupCandidates` protects as the caller; `os.SameFile` handles the macOS `/var` and `/private/var` spelling (lessons family `canonical-worktree-cleanup`). The lane is blocked when either state is neither `settled` nor `absent`; the finding's `request_state=` shows the protecting state. Value: a claimed request in a linked coordinator checkout protects its lane. Risk: an unreadable invoking snapshot reports `unreadable` and keeps every lane (fail toward keeping); `handleCleanup` already refuses before Pass 5 when that root cannot be discovered, so this does not happen in the CLI path.
- [~] What happens when a missing locked worktree's administrative folder cannot be found? → **D-05**: Builder chose: `gitDir` uses the common-Git-directory lookup whenever the checkout path is missing (Lstat IsNotExist), not only when Git marks it prunable; when that lookup still fails for a locked, missing worktree, `cleanupCandidates` skips that tree's in-progress markers and continues. A prunable worktree whose metadata cannot be found keeps today's enumeration error. Reasoning: the REQ requires that a missing locked worktree never stops enumeration, and a locked worktree is always retained. Value: unrelated stale worktrees still get cleaned. Risk: if that offline worktree was mid-rebase on another branch, that branch is not counted as attached and could be removed when it is also merged; its commits stay reachable from the integration branch, so no content is lost.
- [~] Does `skills/do-work/actions/cleanup.md` Pass 5 need new text? → **D-06**: Builder chose: no change. Reasoning: step 2 already requires a clean checkout including staged, unstaged, untracked and ignored files, protects locked checkouts, and protects lanes whose request is in progress; no sentence becomes false. Value: no prose churn. Risk: none.
- [~] What are the new test names? → **D-07**: Builder chose: `TestCleanupKeepsCheckoutWithHiddenTrackedEdit` (F1, both flags as subtests, plus a clean sparse checkout still planned), `TestCleanupReadsRequestStateFromInvokingCheckout` (F3), `TestCleanupPassesOfflineLockedWorktree` (F8), all in `internal/cleanup/cleanup_git_test.go`. Reasoning: the probe names them, so the builder must use exactly these names. Value: the GREEN probe is fixed before build. Risk: none.

<!-- D-XX counter: last used D-10. Next decision: D-11. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*


## Exploration

All line numbers are at main HEAD `0bbe5683` (code identical to `6fa86cf8`, release 0.335.1).

**Required-lessons consult.** `required_lessons` is absent. The index matches one satellite, `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (26545 tokens, `slugged: partial`), which stays dropped for budget as recorded below; no targeted entry is legal. The pre-dispatch agent read the relevant family bullets by hand and the builder brief carries them: `guard-on-one-entry-path` (D-01), `closed-enumeration-for-a-condition` (D-02), `canonical-worktree-cleanup` (D-04, `os.SameFile` for `/var` vs `/private/var`), `ignored-path-is-expendable` (REQ-693: every non-forced `git worktree remove` needs the same dirt answer), `fixture-cost-is-subprocess-spawning` (30 s per-file budget). Archived REQ-693 (worktree missing folder and owned-link dirt) and REQ-527 (merged is not finished) touched the same functions.

**F1, hidden tracked edits.**
- `internal/cleanup/cleanup_linked_worktrees.go:189-220` `safeCheckout`: markers, then the prunable branch (line 202), then `worktreeDirtyPaths` (line 206), then the ignored-file listing (line 210). It is called twice: the plan at `internal/cleanup/cleanup_git.go:265` and the recheck inside `removeCleanupCandidate` at `cleanup_linked_worktrees.go:117`.
- `internal/cleanup/worktree_lifecycle.go:520-542` `worktreeDirtyPaths`: one `git status --porcelain=v1 -z` call. Status skips entries flagged skip-worktree or assume-unchanged, which is the hole. Two more callers: `worktree status` at `worktree_lifecycle.go:259` (row `Dirty`) and `worktree remove` at `worktree_lifecycle.go:381`, which then runs a non-forced `git worktree remove` (line 399). Same data loss there, hence D-01.
- Scratch proof (Git 2.50.1): after `--skip-worktree` plus an edit and `--assume-unchanged` plus an edit, `git status --porcelain` and `git diff-files --quiet` both report nothing. `git ls-files -v -s -z` prints `S 100644 <blob> 0<TAB>tracked.txt` and `h 100644 <blob> 0<TAB>other.txt`, and `git hash-object --stdin-paths` returns a different blob for each edited file. That pair is the D-03 comparison.

**F3, the invoking checkout.**
- `internal/cleanup/cleanup_git.go:231-232`: `mainRoot := trees[0].Path` and the only snapshot `repositorymodel.DiscoverRepository(mainRoot)`. Line 260 computes `state` from it; line 267 blocks when `state` is neither `settled` nor `absent`; line 269 prints `request_state=`.
- `internal/cleanup/cleanup_commands.go:30` and `:43`: `handleCleanup` discovers `executionContext.RepositoryRoot` (the invoking checkout) and passes `snapshot.RepositoryRoot` as `repositoryRoot`. `cleanupCandidates` (`cleanup_linked_worktrees.go:17-23`) already protects that same root as the caller.
- `worktreeRequestState` (`cleanup_git.go:366-401`) maps a snapshot to `working`, `settled`, `absent`, `ambiguous`, `malformed` or `unreadable`. It needs no change; it is called once per snapshot.

**F8, an offline locked worktree.**
- `internal/cleanup/cleanup_linked_worktrees.go:25-31`: the marker loop calls `tree.gitDir` for every listed tree and returns the error, which `ApplyWorktreeRepairs` turns into `WORKTREE-ENUMERATION-FAILED` (`cleanup_git.go:242-244`).
- `cleanup_linked_worktrees.go:165-187` `gitDir`: only a `Prunable` tree uses the common-directory lookup (`<common>/worktrees/*/gitdir` equal to `<path>/.git`); any other tree runs `git -C <path> rev-parse --absolute-git-dir`, which fails when the folder is gone. Git lists a locked missing worktree without `prunable` (`allWorktrees`, `cleanup_git.go:335-338`).
- Locked trees are already retained at `cleanup_git.go:268` (`WORKTREE-RETAINED`, never `REQUIRES-CONSENT`, line 271). `safeCheckout` on a missing non-prunable path returns false through the `worktreeDirtyPaths` error, which is fine because the tree is locked.

**Tests.** `internal/cleanup/cleanup_git_test.go` holds the Pass 5 tests (`TestCleanupIncludesUnprefixedWorktreesAndContentMergedT3Branches` at line 353 already builds a locked tree and runs from a linked caller; `TestCleanupRetainsActiveOrAmbiguousBuilderRequests` at line 202 asserts `request_state=`). Fixture helpers `cleanupRepository` (`cleanup_plan_test.go:228`), `writeCleanupFile`, `commitCleanupFixture`, `runCleanupGit`, `cleanupRequest`.

**Pass 5 prose.** `skills/do-work/actions/cleanup.md:132-141` stays true after the change (D-06).

*Generated by pre-dispatch agent (exploration done in-session, no subagent)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` (modify) — `worktreeDirtyPaths` also reports flagged index entries whose file on disk differs from the index (F1, D-01 to D-03)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` (modify) — `gitDir` uses the common-directory lookup for any missing checkout path; `cleanupCandidates` continues past a locked missing worktree whose metadata is not found (F8, D-05)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (modify) — `ApplyWorktreeRepairs` reads request state from the invoking checkout too and blocks the lane when either state protects it (F3, D-04)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modify) — the three named regression tests (D-07)

**Files I will NOT touch:** `skills/do-work/actions/cleanup.md` (D-06), `internal/lifecycleadvance/` (REQ-770's area), `internal/repositorymodel/`, release files (`VERSION`, `skills/do-work/CHANGELOG.md`: the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] A linked checkout with a skip-worktree or assume-unchanged file whose content differs from the index is retained by Pass 5 and reported like any checkout with local changes, in the plan and in the recheck before removal.
- [ ] A flagged file that is absent from disk or equal to its index entry does not keep the checkout; a clean sparse checkout is still planned for removal.
- [ ] A `worktree-agent-*` lane is protected when either the primary checkout or the invoking checkout holds its request in a protecting state; one read when both are the same checkout.
- [ ] A locked worktree whose folder is missing does not stop enumeration: the other candidates are planned, and the locked one is reported as retained.
- [ ] When the missing worktree's administrative folder is found in the common Git directory, its rebase and bisect markers are read as for any other worktree.
- [ ] No force, no new flag, merge proof, ignored-file check and owned-links handling unchanged, a locked worktree is never removed.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at 0bbe5683; only the two claimed working files, `baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-163126/REQ-769-preflight-probe.sh`, the existing cleanup Pass 5 tests by name); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 in 149s at 0bbe5683, from a detached checkout. The first gate run at the same revision went red only because the Go build cache was cleared outside this run while it ran ("could not import errors"); the rerun with a fresh cache was green.
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modified)

The shared dirt reader in the lifecycle file now lists index entries with their flag letters, and a flagged entry that exists on disk and hashes to a different blob counts as dirt; Pass 5, worktree remove and worktree status all read this answer. The request-state check reads the primary checkout and, when it differs, the invoking checkout, and protects a lane when either state protects it. The worktree metadata lookup uses the common Git directory for any missing checkout path, and enumeration skips the markers of a locked, missing worktree whose metadata is not found instead of failing. The test file adds the three named regression tests.

**What was done:** The builder (OpenAI Codex) committed the three failing tests at `924a8c68`, then the fixes at `51a30ebc`; the integrator merged the branch at `4cccab39` with no seams and no conflicts. After review, the integrator added a control to the hidden-edit test on the builder branch (`915db62a`: a flagged file equal to its index blob leaves the checkout removable) and re-merged at `78664bf3` with the same base `19eb9e1d`.

## Decisions

(from the builder hand-back)

- **D-08 DECIDE & STATE** — Verify the lifecycle removal path using the registered `worktree cleanup REQ-121 --name …` syntax. It reaches the `removeBuilderWorktree` code named by the brief.
- **D-09 DECIDE & STATE** — Quote paths for Git's line-based input so leading quotes and trailing carriage returns keep their literal meaning. A newline-containing path still counts as dirt.

(integrator)

- **D-10 DECIDE & STATE** — Keep the blob comparison as shipped: an executable-bit-only change on a skip-worktree or assume-unchanged file is not detected as dirt. Reasoning: the REQ and the F1 finding name content edits, and a removed checkout loses no file content in that case, because the blob in the index is the same. Value: no extra mode check and no new code path. Risk: a mode-only local change on a flagged file is lost on removal; recorded as a report-only discovered task.

## Discovered Tasks

(from the builder hand-back) None.

(integrator)

- Detect an executable-bit-only change on a skip-worktree or assume-unchanged file in `worktreeDirtyPaths` (compare the on-disk mode with the index mode for flagged regular files) → report only
- `worktree cleanup` refusing a hidden edit with `WORKTREE-DIRTY` suggests `git status --short`, which prints nothing for that edit; suggest `git ls-files -v` for a flagged path instead (review minor finding) → report only

## Qualification

**Gate record:** `advance REQ-769 --diff-range 19eb9e1d..4cccab39` (merged-range qualifier) returned four `SCOPE-DECLARED-NOT-TOUCHED` warnings and nothing else. Each warning names a function (ApplyWorktreeRepairs, cleanupCandidates, gitDir, worktreeDirtyPaths) that the Scope bullets mention in backticks, so the qualifier read it as a path. They are false positives: the four declared files are exactly the four changed files. No debug artifacts in the diff.

**Scope (Route B):** declared 4 files, touched the same 4 (`git diff 19eb9e1d..4cccab39 --stat`: 228 insertions, 8 deletions). No file outside `internal/cleanup/`, no VERSION or CHANGELOG hunk, no `do-work/` change on the branch.

**Requirement trace (against the merged files):**
- F1 hidden edits keep the checkout: `worktreeDirtyPaths` (worktree_lifecycle.go) hashes every flagged, present, regular entry and adds it to dirt when the blob differs. `safeCheckout` calls it for the plan and for the recheck in `removeCleanupCandidate`, so both answer the same. Test: TestCleanupKeepsCheckoutWithHiddenTrackedEdit, both flags, real (non-dry) run, edit survives.
- F1 a flag alone is not dirt: an absent flagged file is skipped (Lstat IsNotExist), and an equal blob is not added. Test: the clean sparse checkout subtest is still planned for removal.
- F3 both checkouts are asked: `ApplyWorktreeRepairs` reads the invoking checkout only when `os.SameFile` says it differs, and only when the primary state is settled or absent, so either protecting state blocks the lane. Test: TestCleanupReadsRequestStateFromInvokingCheckout (`request_state=working`, `WORKTREE-REQUIRES-CONSENT`).
- F8 a missing locked worktree does not stop enumeration: `cleanupCandidates` continues for a locked, non-prunable, missing tree whose metadata lookup fails; the branch is counted as attached before the lookup. Test: TestCleanupPassesOfflineLockedWorktree (stale tree planned, locked tree retained).
- F8 markers still read: `gitDir` uses the common-directory lookup for any missing path, so the rebase marker of the offline tree is read; the same test asserts its rebase branch is not planned for removal.
- Constraints: no force and no new flag in the diff; the merge proof, ignored-file check and owned-links code are untouched; locked trees still go to `WORKTREE-RETAINED`.

**RED check by the integrator:** the three tests run on an exported copy of `924a8c68` failed with the messages the hand-back quotes (hidden edit deleted for both flags, claimed lane planned for removal, enumeration stopped by `rev-parse --absolute-git-dir`).

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at first merge `4cccab39` (stage reuse off, detached drain checkout, 1-minute load 3.91 before start): exit 0, 167 s wall. Request-bound green record written by `advance --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0`; GREEN probe `do-work/runs/work-2026-12-03-163126/REQ-769-probe.sh` run by `advance`: status 0.
- After the review fix, the same gate at merge `78664bf3` (load 4.88 before start): exit 0, 169 s wall. Green record rewritten at that revision with `record-green-gate --gate-exit-status 0 -- bash _dev/tests/maintainer-verify.sh` (the phase had moved to review, so `advance` refused gate input). GREEN probe run by hand at `78664bf3`: "all three regression tests passed", 1.7 s.

**Result:** ✓ green.

**Red-green validation (tdd: true):**
- `TestCleanupKeepsCheckoutWithHiddenTrackedEdit` — RED at `924a8c68`: the real run deleted the hidden edit for both flags ("hidden edit did not survive", no such file). GREEN at `51a30ebc` and at the merge.
- `TestCleanupReadsRequestStateFromInvokingCheckout` — RED: "cleanup planned removal of the claimed lane … (already merged)". GREEN: `WORKTREE-REQUIRES-CONSENT` with `request_state=working`.
- `TestCleanupPassesOfflineLockedWorktree` — RED: "offline locked worktree stopped enumeration: git rev-parse --absolute-git-dir: exit status 128". GREEN: stale tree planned, locked tree retained, its rebase branch kept.
- The integrator re-ran the three tests on an exported copy of `924a8c68` and saw the same three failures.

**New/updated tests:** three new tests in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go`; each names the failure it pins in its comment. The clean sparse checkout subtest is the control that a flag alone is not dirt: it holds one skip-worktree file absent from disk and, since the review fix, one assume-unchanged file equal to its index blob. A mutation check (every present flagged file treated as dirty) makes that subtest fail.

**Heavy verification plan** (range `19eb9e1d4d506b4917ef6a41cf04f27be3058ec9..78664bf34fd06d6fa65f37f0c10b99d6ceb32c00`; the plan at `4cccab39` selected the same four lanes):
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the four changed files under `skills/do-work/tools/do-work-cli/internal/cleanup/` match the lane's subtree
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the four changed files under `skills/do-work/tools/do-work-cli/internal/cleanup/` match the lane's subtree
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the four changed files under `skills/do-work/tools/do-work-cli/internal/cleanup/` match the lane's subtree
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the four changed files under `skills/do-work/tools/do-work-cli/internal/cleanup/` match the lane's subtree

## Review

**Overall: 95%** | 2026-12-03T17:14:34Z

Reviewer: Gemini 4 Neon (antigravity, thought level high) via `delegate_task`, standard Route B review of `19eb9e1d..4cccab39`. Full report: `do-work/runs/work-2026-12-03-163126/REQ-769-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

The reviewer confirmed each of the three Review Evidence reproductions against the new tests and RED at the base, the sparse-checkout control, every caller of the shared dirt reader (Pass 5 plan and recheck, `worktree status`, `worktree cleanup`; `corehelpers/handoff.go` reads only `OwnedWorktreeLinks`), and the mode-only gap (acceptable, D-10). Anti-bloat count: 0 new files, flags, options, exported symbols or package helpers; one 4-line local struct; no decorative tests.

**Important findings:** None
**Minor findings:**
- `cleanup_git_test.go` hidden-edit test: no clean test had a present flagged file, so the hash comparison never ran on a clean checkout. Verified true; the REQ names "equal to its index entry" as a requirement. → fixed on the builder branch (`915db62a`), re-merged at `78664bf3`, re-gated and heavy lanes re-drained.
- `worktree_lifecycle.go` `worktree cleanup` refusal: `WORKTREE-DIRTY` for a hidden edit suggests `git -C <path> status --short`, which prints nothing for that edit. Verified true; the finding's affected paths still name the file. → report only

**Acceptance:** Pass — Implementation and Integration verified by `go test`, `go vet`, `gofmt`, the repository gate and the heavy lanes; Deployment and Live unassessed.
**Restatement sweep:** not run (not the wave's last integration; REQ-770 runs it)
**Follow-ups created:** None (one finding fixed, one report only)
**Verdict:** Approve

## Heavy Verification Plan

**Base:** `19eb9e1d4d506b4917ef6a41cf04f27be3058ec9`
**Target:** `78664bf34fd06d6fa65f37f0c10b99d6ceb32c00`

- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: the four changed files under `skills/do-work/tools/do-work-cli/internal/cleanup/` match the lane's subtree
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: the four changed files under `skills/do-work/tools/do-work-cli/internal/cleanup/` match the lane's subtree
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: the four changed files under `skills/do-work/tools/do-work-cli/internal/cleanup/` match the lane's subtree
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: the four changed files under `skills/do-work/tools/do-work-cli/internal/cleanup/` match the lane's subtree

## Heavy Verification Result

**Target revision:** `78664bf34fd06d6fa65f37f0c10b99d6ceb32c00`
**Execution revision:** `78664bf34fd06d6fa65f37f0c10b99d6ceb32c00` (detached drain checkout, `QUEUE_KANBAN_BROWSER` set, no lane skipped)

- `do-work-cli-integrations`: exit 0, executed, 82 s
- `staged-skills`: exit 0, executed, 35 s
- `updater`: exit 0, executed, 73 s
- `installer`: exit 0, executed, 30 s

The same four lanes also passed at the first merge `4cccab39` (78, 39, 70 and 35 s) before the review fix.

## Lessons Learned

**What worked:** RED commit first, then GREEN, made the integrator's RED check a one-command replay on an exported copy of `924a8c68`. Putting the F1 check in the shared dirt reader (D-01) closed the same data loss in `worktree remove` at no extra cost.

**What didn't:** The first test set had no clean case with a present flagged file, so the hash comparison was never exercised on a clean checkout; a reader that marked every flagged file dirty still passed. The cross-family review caught it, and a mutation check confirmed the new control fails on that bug.

**Worth knowing:** `git status` and `git diff-files` both skip entries flagged skip-worktree or assume-unchanged; `git ls-files -v -s -z` plus `git hash-object --stdin-paths` (which unquotes C-style paths and applies clean filters) is a no-index-mutation way to check them. The Implementation Summary file list must hold only paths in backticks: the qualifier reads every backticked word on those lines as a path.

## Orientation

Cleanup Pass 5 and the `worktree` lifecycle commands share one dirt answer (`worktreeDirtyPaths` in `internal/cleanup/worktree_lifecycle.go`); request state for builder lanes is read from both the primary and the invoking checkout in `ApplyWorktreeRepairs`.

## Timing

Observed 2026-12-03T16:38:16Z to 2026-12-03T17:21:37Z: 43m 21s total, 45m 15s attributed across 6 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 28m 38s | 1 |
| verification-gate | 9m 54s | 3 |
| builder-work | 6m 06s | 1 |
| handback-merge | 37s | 1 |

Slowest stage: review / Gemini 4 Neon review + review fix, 28m 38s, outcome success.
