---
id: REQ-772
title: 'Addendum: cleanup decides hidden edits by index flag, drops its general dependency resolver, and shares one dirt check with the handoff survey'
status: claimed
created_at: 2026-12-03T20:36:56Z
user_request: UR-200
addendum_to: REQ-769
related: [REQ-771]
batch: review-0-335-3-simplify
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go, skills/do-work/tools/do-work-cli/internal/cleanup/*_test.go, skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go, skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go, skills/do-work/actions/cleanup.md]
claimed_at: 2026-12-03T21:33:50Z
---
# Addendum: Cleanup Decides Hidden Edits by Index Flag and Drops Unneeded Machinery

## What

Replace the hidden-edit check that REQ-769 (cleanup keeps a checkout with hidden edits, reads the invoking checkout, passes an offline locked worktree) added with a simpler rule based on the index flag. This closes three gaps the hashing left. Also remove a general dependency resolver that has one producer, make the handoff survey use the shared dirt check, parse the worktree list once, use one integration-branch rule, and trim `cleanup.md` prose that restates the command.

This addendum **corrects and replaces** part of REQ-769: it reverses the "a flagged file equal to its index entry is not dirt" half of REQ-769 F1.

## Why

REQ-769 compares each flagged file with its index blob through `git hash-object --stdin-paths`. That needs Git's clean filters, C-style path quoting and a count check, all to honor one case that rarely occurs in a builder checkout (a flagged file present on disk and unchanged). The hashing is also the source of F3, F4 and F5. Asking for consent once is cheaper than deleting the only copy of an edit.

## Prior Implementation

REQ-769 shipped as 0.335.2 (merged at `78664bf3`, finalized at `75c70dde`; archived at `do-work/archive/UR-199/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md`).

- `worktreeDirtyPaths` (`skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go`, about `:540-605`) reads `git ls-files -v -s -z`, skips a flagged entry missing from disk as sparse, counts a non-regular or non-100644/100755 entry as dirt, and hashes the rest with `git hash-object --stdin-paths` against the index blob (D-02, D-03 of REQ-769). `cleanup`, `worktree remove` and `worktree status` share it.
- `ApplyWorktreeRepairs` (`cleanup_git.go` about `:232-269`) reads request state from the primary checkout and from the invoking checkout.
- `gitDir` (`cleanup_linked_worktrees.go`) uses the common-directory lookup so a locked worktree whose folder is gone no longer stops cleanup.
- Tests in `cleanup_git_test.go`: the hidden-edit test with a real removal, and the clean sparse checkout control that commit `915db62a` extended with an assume-unchanged file equal to its index blob.
- Lesson recorded in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (family `guard-on-one-entry-path`): all dirt readers share one answer.

## Review Evidence

### F3 · code review · nit

`worktreeDirtyPaths` returns any `git hash-object` error as a hard error (`worktree_lifecycle.go:596`). A skip-worktree file with `filter=lfs` and no git-lfs installed, or a file that trips `core.safecrlf=true`, makes `worktree status` return `WORKTREE-GIT-FAILED` for the whole report. Before 0.335.2, status never ran filters.

### F4 · code review · nit

A change to only the executable bit of a flagged file is not dirt, because a blob comparison cannot see a mode change. REQ-769 recorded it as a known limit (D-03). `chmod +x` on an assume-unchanged file, then cleanup, removes the checkout and the mode change is lost.

### F5 · code review · nit

A flagged file missing from disk is always skipped as a sparse entry (`worktree_lifecycle.go:570`), even when its tag is `h` (assume-unchanged only). `git update-index --assume-unchanged a.txt && rm a.txt` hides the deletion from status, and cleanup removes the checkout without consent. Verified in the code at `483159e7`.

### C1, C3, C4, C5 · simplification review

- C1: `resolveGroupDependencies` (`cleanup_apply.go:194-253`, with state types near `:192-205`) is a recursive resolver with cycle detection. The only producer of `RequiredGroupCodes` is `cleanup_plan.go:175` (a `CLOSE-UR` group needs its archive groups), one level deep and built from a map in the same process. Verified at capture.
- C3: `corehelpers/handoff.go:91-113` parses `git status` itself and misses hidden edits, which contradicts the REQ-769 lesson that all readers share one answer. `cleanup.OwnedWorktreeLinks` (`worktree_lifecycle.go:511`) has this as its only caller (`handoff.go:106`).
- C4: `handleWorktree` slices the first worktree record by hand (`worktree_lifecycle.go:61`); `allWorktrees(listing)[0].Path` does the same. `parseWorktrees` (`cleanup_git.go:311`) and `recoverGitContent` (`cleanup_git.go:206`) each have one caller.
- Integration branch: Pass 5 uses "local `main`, else the main checkout's branch" (`cleanup_git.go:240-244`); the `worktree` commands use the branch checked out in the main tree (`cleanup_git.go:121-138`).
- C5: `skills/do-work/actions/cleanup.md` restates what the command enforces at `:136` (the `merge-tree` detail), `:284` ("Pass 5 stages nothing"), `:305` (a rationalization row), `:316` (a "Pass 5 was skipped" red flag) and `:330` (a checklist item). The command owns Passes 0 to 6 with no hand fallback.

## Detailed Requirements

- **Flag rule (closes F3, F4, F5).** Replace the `git hash-object` comparison in `worktreeDirtyPaths` with a rule on the `git ls-files -v` tag and presence on disk: a flagged file present on disk is dirt (cleanup asks for consent); a missing entry tagged `S` or `s` (skip-worktree) is a sparse entry and is skipped; a missing entry tagged `h` (assume-unchanged only) is dirt. Delete the hashing, the path quoting and the count check.
- **Resolved conflict (REQ-769 F1):** REQ-769 required that "a flagged file equal to its index entry does not keep the checkout". The maintainer reversed that half on 2026-12-03: a present flagged file now asks for consent. The clean sparse checkout control keeps its absent skip-worktree file (still removable); the `915db62a` assume-unchanged-equal-blob case changes to expect consent.
- **C1.** Replace `resolveGroupDependencies` and its state types with a flat check: each required code names exactly one directly eligible group. Trim the cycle and transitive cases in `cleanup_apply_test.go` (about `:291-350`) that the flat check makes unreachable, and keep the cases a real plan can produce.
- **C3.** The handoff survey in `corehelpers/handoff.go` uses `worktreeDirtyPaths` (export a reader if needed), so it reports hidden edits too. Drop `OwnedWorktreeLinks` if nothing else needs it. If the survey's evidence must keep the two-letter `git status` codes, keep that part and record why.
- **C4.** Parse the worktree list once through `allWorktrees`; inline `parseWorktrees` and `recoverGitContent`.
- **Integration branch.** Pass 5 picks the integration branch the same way the `worktree` commands do, and drops its own `show-ref` lookup and the matching sentence in `cleanup.md:136`.
- **C5.** Trim the `cleanup.md` lines that restate what the command enforces (`:136` detail, `:284`, `:305`, `:316`, `:330`). Keep `:134` (scope) and `:140` (ask before discarding).

## Constraints

- Fix by deleting branches, not by adding cases (batch constraint).
- `worktree cleanup` keeps its narrower safety rule: it does not start refusing ignored files or an in-progress merge or rebase (decision D3).
- Keep, as the simplification review found them needed: the rechecks in `removeCleanupCandidate` (`cleanup_linked_worktrees.go:98-122`), the `.git/worktrees` lookup in `gitDir`, the current-directory check in `cleanupCandidates`, the plain `git` call in `EnrichDocumentationLinks` (the shared helper adds `--literal-pathspecs`), and the `PostCommitVerify` test hook.
- Do not remove the second repository discovery in `ApplyWorktreeRepairs`: taking the snapshot earlier would keep a finished checkout for one extra run (coordinator decision).
- F6 (a stale invoking-checkout copy of `do-work/` keeps a finished lane) stays report-only.
- Shipped files change, so the integrator writes a version and a changelog entry, and updates the REQ-769 lesson entry if its "compares each flagged file with its index blob" sentence becomes false.

## Dependencies

None. REQ-771 (queue-mode advance simplification) touches other packages and runs independently.

## Builder Guidance

- The simplification review rated C1 and C4 as verified and C3 as likely. Confirm each against the code before deleting; if one turns out to be needed, keep it and record why.
- Expect a net deletion of roughly 100 lines of Go plus the prose lines. Report the real count.

## Red-Green Proof

**RED prompt/case:** In a linked builder worktree: (1) `git update-index --assume-unchanged a.txt && chmod +x a.txt`; (2) `git update-index --assume-unchanged b.txt && rm b.txt`; (3) a skip-worktree file whose path has `filter=lfs` with no `git-lfs` on `PATH`, plus a second, clean worktree; (4) a skip-worktree edit, then the handoff survey.
**Why RED now:** (1) and (2) are planned for removal with no consent; (3) `worktree status` fails the whole report with `WORKTREE-GIT-FAILED`; (4) the survey reports the worktree as clean.
**GREEN when:** Go tests in `internal/cleanup/` and `internal/corehelpers/` assert: (1) and (2) need consent and a real removal keeps the folder; (3) status lists both worktrees, with the flagged one as dirty; (4) the survey reports the hidden edit; the clean sparse checkout with an absent skip-worktree file is still planned for removal. Each test fails at `483159e7`. The deletions are proven by `grep` finding no `hash-object`, `resolveGroupDependencies`, `parseWorktrees` or `recoverGitContent` in non-test Go under `internal/cleanup/`.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 26970 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches cleanup worktree removal; families `canonical-worktree-cleanup`, `guard-on-one-entry-path` and `ignored-path-is-expendable` cover this code.
- `_dev/primes/lessons-action-files.md` — 8851 tokens, over the budget, and `slugged: partial`. It matches the `cleanup.md` trim (family `restated-mechanism-unchecked`).

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-200/input.md` for complete verbatim input.

*Source: REQ B of the UR-200 input (flag rule closing F3, F4, F5; C1; C3; C4; integration branch; C5).*
