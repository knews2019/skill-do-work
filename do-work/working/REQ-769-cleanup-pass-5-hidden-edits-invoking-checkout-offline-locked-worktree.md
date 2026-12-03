---
id: REQ-769
title: '[impact-critical] Cleanup Pass 5: keep a checkout with hidden tracked edits, read request state from the invoking checkout, and pass an offline locked worktree'
status: claimed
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
maintenance: false
claimed_at: 2026-12-03T16:31:08Z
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

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-199/input.md` for complete verbatim input.

*Source: do-work capture-request: accepted findings F1, F3, F4, F5, F6, F8, F9 from this triage, each with its verbatim claim, severity, evidence, surface-cost and remedy (Findings 1, 3 and 8, source: pasted text)*
