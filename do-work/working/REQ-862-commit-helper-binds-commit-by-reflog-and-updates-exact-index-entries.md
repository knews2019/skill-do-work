---
id: REQ-862
title: '[impact-critical] Review fix: commit helper finds its commit by reflog action and updates exact index entries only'
status: claimed
domain: backend
created_at: 2026-12-08T13:41:44Z
user_request: UR-235
addendum_to: REQ-861
review_generated: true
impact: impact-critical
effort_estimate: effort-substantive
tdd: true
claimed_at: 2026-12-08T13:42:33Z
---

# Review Fix: Commit Helper Finds Its Commit by Reflog Action and Updates Exact Index Entries Only

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## What
The shared commit function `commitStagedPaths` in `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go` does two things after `git commit --only`: it finds the transaction's own commit id, and it brings the owned index entries in line with that commit. Three review rounds (REQ-852, REQ-861 and their fix rounds) each patched a case and opened another, because both steps guess: the id is guessed from history shape, message and paths, and the index step restores by pathspec and tries to predict what that restore will evict. This request replaces both guesses with a mechanism that cannot be wrong in these ways, and deletes the guessing code.

Still-open defects on main that this request must close (from `do-work/runs/work-2026-12-08-115857/REQ-861-recheck-sol.md`):
1. (critical) `git restore --staged -- <owned path>` removes foreign index entries below the owned path that the cached diff does not list (an intent-to-add file from `git add -N`, a staged submodule with `diff.ignoreSubmodules=all`), and the result is success.
2. (user-visible, common) The own commit is matched by its exact message. Git's default message cleanup, a `commit-msg` hook that adds a sign-off, or a `prepare-commit-msg` hook that adds a prefix makes a valid commit unidentifiable: the result is `committed_state_risk` with no id, and finalization goes into manual hold.
3. (critical) A second session that commits the same path with the same message can be named as the revert target.

## Context
Found during review of REQ-861, in Sol's check of that request's single fix round. REQ-861 was archived as `completed-with-issues`; this request carries its critical findings. Coordinator's design note (the builder may choose another mechanism only if it passes every case in the Red-Green Proof and is not larger):

- **Commit id:** run the `git commit` invocation with a unique `GIT_REFLOG_ACTION` value in its environment (for example `do-work-commit-<random>`). Git writes that action into the HEAD reflog entry of the commit it creates. Afterwards read the HEAD reflog (`git log -g` with an explicit UTF-8 output encoding, hash and reflog subject only) and take the OLDEST entry whose subject starts with that action: git creates the transaction's commit before any post-commit hook runs, and a hook's own commits inherit the variable but come later. No entry found (reflog disabled, entry gone): the existing unknown-id outcome with no revert command. The message-and-paths matching and the history-shape rule are deleted.
- **Index step:** never restore by pathspec. For each owned path, read the committed entry with `git ls-tree <own commit> -- <path>` and write exactly that entry with `git update-index --add --cacheinfo <mode>,<object>,<path>` (WITHOUT `--replace`), or remove exactly that entry with `git update-index --force-remove -- <path>` when the commit does not contain the path. Without `--replace`, git itself refuses to add an entry that conflicts with an existing entry at an ancestor or descendant path, so a foreign entry cannot be evicted. A refusal leaves the index as it is and gives the existing committed-state-risk outcome naming the path. The conflict-listing code is deleted.

## Requirements
- After the change, no code path in the two commit helpers can remove or change an index entry for a path the transaction does not own. This holds for ancestor files, descendants of an owned path (including a deleted owned path), intent-to-add entries and submodule entries.
- The transaction's own commit is identified without reading the commit message, the printed summary, or the shape of history. Ordinary message hooks and git's message cleanup do not disturb it. Another session's commit, before or after the own commit, with any message and any paths, is never returned as the own commit.
- When the own commit truly cannot be identified, the existing behaviour stays: say so, give no revert command.
- Ordinary commits stay plain success: formatter pre-commit hook, deletions, renames, multi-line and non-ASCII messages, root commit, detached HEAD, another session's unrelated staged files (which stay staged).
- Net code in `exact_commit.go` should shrink or stay about equal: the guessing code is removed, not kept beside the new mechanism.
- All existing tests in `internal/gittransaction`, `internal/cleanup`, `internal/toolboxcommands` and `internal/finalization` keep passing; where a test pinned the old guessing rule, change it and say so.

## Red-Green Proof
**RED prompt/case:** new tests in `internal/gittransaction`, each for both helpers: (a) owned path `reports/candidate` is edited, a post-commit hook stages a descendant entry that the cached diff omits (`git add -N reports/candidate/child`); (b) a `commit-msg` hook appends a sign-off line; (c) a `prepare-commit-msg` hook adds a prefix; (d) a message with inner blank-line runs and trailing spaces that git's cleanup rewrites; (e) another session commits the same path with the same message (`--no-verify`) between the helper's head read and its commit, combined with a sign-off hook.
**Why RED now:** (a) the foreign entry is gone and the result is success; (b) (c) (d) the result is `committed_state_risk` with an empty id although the commit is valid; (e) the foreign commit is named for revert.
**GREEN when:** (a) the foreign entry is still in the index and the result is not plain success and names the path; (b) (c) (d) plain success with the correct id; (e) the transaction's own id is returned. The earlier regression tests stay green: `TestFormatterHookKeepsOwnedIndexInSync`, `TestOwnedIndexResyncKeepsForeignStagedAncestorFile`, `TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath`, `TestCommitIdSurvivesUTF16LogOutputEncoding`, `TestRetireRevertAfterForeignCommit`, `TestRetireOmitsRevertForUnknownCommit`.
**Validation:** Review finding; apply `actions/work-reference.md` → **Finding-Closure Ratchet (Step 6.5)**.
