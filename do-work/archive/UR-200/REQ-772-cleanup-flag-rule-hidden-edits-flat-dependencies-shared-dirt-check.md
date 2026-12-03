---
id: REQ-772
title: 'Addendum: cleanup decides hidden edits by index flag, drops its general dependency resolver, and shares one dirt check with the handoff survey'
status: completed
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
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go, skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go, skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go, skills/do-work/actions/cleanup.md, skills/do-work/docs/cleanup-guide.md, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go, skills/do-work/actions/restart-with-parallel-handoff.md]
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-03T21:34:03Z
  basis:
    - Route B
    - 8-file write set
    - 3 subsystems involved
    - 7 acceptance criteria
claimed_at: 2026-12-03T21:33:50Z
route: B
dispatch_at: 2026-12-03T21:38:29Z
builder_handback_at: 2026-12-03T21:52:30Z
integration_at: 2026-12-03T21:53:00Z
review_at: 2026-12-03T22:07:44Z
kb_status: pending
commit: 39ae0bbbc0faaf3b724ed1dc5275eeff0cbd2375
heavy_verified_at: 2026-12-03T22:13:36Z
heavy_verified_revision: 39ae0bbbc0faaf3b724ed1dc5275eeff0cbd2375
completed_at: 2026-12-03T22:13:55Z
release_at: 2026-12-03T22:13:55Z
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
- [x] **[PLAN]:** Confirmed C1 (one RequiredGroupCodes producer, one level), C3 (OwnedWorktreeLinks had one caller) and C4 (parseWorktrees and recoverGitContent each one caller) before deleting; plan: RED tests, flag rule, exported reader, C4/C1 deletions, integration branch, prose (builder hand-back).
- [x] **[APPLY]:** RED 87ff4c9e, GREEN c09ca4bd; only the planned files plus cleanup-guide.md (D-08); every item the Constraints keep is untouched; worktree cleanup keeps its narrower rule (D3).
- [x] **[UNIFY]:** Builder read every hunk of b36afb3a..c09ca4bd (10 files): no debug output or leftover imports, go vet and gofmt clean, reference contract, reading-volume and contract-regressions pass, git diff --check clean; 6 of 6 mutations killed.

## Full Context

See `do-work/user-requests/UR-200/input.md` for complete verbatim input.

*Source: REQ B of the UR-200 input (flag rule closing F3, F4, F5; C1; C3; C4; integration branch; C5).*

## Triage

**Route: B** - Medium

The REQ names the functions and outcomes, but it touches three packages (`internal/cleanup/`, `internal/corehelpers/`) and `cleanup.md`, and the flag rule changes what `cleanup`, `worktree remove`, `worktree status` and the handoff survey report. The builder must trace each reader of the shared dirt check before swapping its rule, so exploration comes first. No separate planning phase: the requirements fix the approach.

**Planning:** Skip the separate planning phase.

## Plan

**Planning not required** - Route B: Exploration-guided implementation.

*Skipped by work action*

## Exploration

The starting revision is `b36afb3a` (the REQ-772 claim commit, after REQ-771's release 0.335.4 at `ccace7bc`). REQ-771 touched no file in `internal/cleanup/` or `internal/corehelpers/`. The REQ has no `required_lessons` list; both lessons-index matches are over the budget with partial family coverage, so the captured `## Required Lessons — Dropped for Budget` section still holds. The builder reads the archived REQ-769 (`do-work/archive/UR-199/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md`), Decisions D-02 and D-03 in particular, and the `lessons-do-work-cli.md` bullets of the families `canonical-worktree-cleanup`, `guard-on-one-entry-path` and `ignored-path-is-expendable`.

Every site the REQ names exists at this revision (paths relative to `skills/do-work/tools/do-work-cli/internal/`):

- **Flag rule.** `worktreeDirtyPaths` (`cleanup/worktree_lifecycle.go:522`) reads `git ls-files -v -s -z` at `:546` and hashes flagged entries with `git hash-object --stdin-paths` at `:590-600`. `OwnedWorktreeLinks` is at `:511`.
- **C1.** `resolveGroupDependencies` and its state types (`groupDependencyState`, `groupDependencyBlocker`) are at `cleanup/cleanup_apply.go:192-253`; `dependencyRefusedGroupFinding` (`:651`) formats the blocker and stays in some form. The only producer of `RequiredGroupCodes` is `cleanup/cleanup_plan.go` (a `CLOSE-UR` group needs its archive groups).
- **C3.** `corehelpers/handoff.go:92-126` runs `git status --porcelain=v1 -z` per worktree, parses it with `parseHandoffStatus` and calls `cleanup.OwnedWorktreeLinks` at `:106`. Its findings carry `xy=<status>` evidence; `TestHandoffStatusRowsAreTypedPerPathAndPreserveHostileNames` (`corehelpers/handoff_test.go:44`) pins the two-letter codes and hostile names.
- **C4.** `handleWorktree` slices the first porcelain record by hand at `cleanup/worktree_lifecycle.go:61`; `parseWorktrees` (`cleanup/cleanup_git.go:311`) and `allWorktrees` (`:321`) parse the same listing; `recoverGitContent` (`:206`) is called once at `:129`, beside the exported `RecoverGitContent` (`:183`).
- **Integration branch.** Pass 5 in `ApplyWorktreeRepairs` (`cleanup/cleanup_git.go:240-244`) picks local `main`, else the main checkout's branch; the `worktree` commands use `run.integrationBranch` (the branch checked out in the main tree). `skills/do-work/actions/cleanup.md:136` states the Pass 5 rule.
- **C5.** `skills/do-work/actions/cleanup.md` lines `:136` (merge-tree detail and the `main` sentence), `:284`, `:305`, `:316`, `:330` match the REQ; keep `:134` and `:140`.
- **Tests.** `cleanup/cleanup_git_test.go` holds the hidden-edit removal test and the clean sparse checkout control (extended by `915db62a` with an assume-unchanged file equal to its index blob, which now expects consent). `cleanup/worktree_lifecycle_test.go` holds the `worktree status` tests. `cleanup/cleanup_apply_test.go:291-350` holds the cycle and transitive dependency cases.
- **Lesson.** The REQ-769 bullet in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (family `guard-on-one-entry-path`) says the reader compares each flagged file with its index blob; the integrator updates it at finalization.

*Exploration by the orchestrator (every site checked with grep and read at this revision)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` (modify) — flag rule in the shared dirt reader, export it for the survey, parse the worktree list once.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modify) — flat check of required group codes in place of the recursive resolver.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (modify) — inline the one-caller helpers; Pass 5 takes the integration branch the way the worktree commands do.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modify) — RED cases for a flagged mode change and a deleted assume-unchanged file; the equal-blob control now expects consent.
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go` (modify) — RED case for status with a filter that cannot run.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modify) — trim the cycle and transitive cases the flat check makes unreachable.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go` (modify) — the survey reads the shared dirt reader.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` (modify) — RED case for a hidden edit in the survey.
- `skills/do-work/actions/cleanup.md` (modify) — trim the restated mechanics.
- `skills/do-work/docs/cleanup-guide.md` (modify, added at hand-back: D-08) — drop the stale local-main sentence.
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` (modify, added at review: D-10) — read the flag the dirt reader now returns.
- `skills/do-work/actions/restart-with-parallel-handoff.md` (modify, added at review: D-10) — the survey description names flagged files.

**Acceptance criteria (restated from REQ):**
- [ ] A flagged file present on disk is dirt (cleanup asks for consent); a missing skip-worktree entry is a sparse entry and is skipped; a missing assume-unchanged-only entry is dirt. No hashing, path quoting or count check remains.
- [ ] A chmod on an assume-unchanged file and a deleted assume-unchanged file both need consent, and a real removal keeps the folder; the clean sparse checkout with an absent skip-worktree file is still removable.
- [ ] `worktree status` with an unrunnable filter on a flagged file lists every worktree, the flagged one as dirty, instead of failing the whole report.
- [ ] The required-group check is flat; the recursive resolver and its state types are gone, and the test cases a real plan cannot produce are trimmed.
- [ ] The handoff survey reports a hidden edit through the shared dirt reader.
- [ ] The worktree list is parsed once; the one-caller helpers are inlined; Pass 5 picks the integration branch the same way the worktree commands do.
- [ ] `cleanup.md` no longer restates what the command enforces; scope (`:134`) and ask-before-discarding (`:140`) stay.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `b36afb3a`; only the claimed working file, `baseline.json`, the run directory and another session's untracked `do-work/inbox/` note are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-204029/REQ-772-preflight-probe.sh`, 18 existing cleanup, worktree and handoff tests by name, 11s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (170s) at `b36afb3a`, from the detached checkout `.git/work-run-2026-12-03-204029/drain-head` (stage reuse off)
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*

## Decisions

- **D-01** (from the builder hand-back, DECIDE & STATE) The survey drops its `xy=` and `origin=` evidence and reads only `cleanup.WorktreeDirtyPaths`. Reason: nothing reads the two-letter codes; `grep` finds only the producer and its parser test. `restart-with-parallel-handoff.md` Step 3 asks for uncommitted files by name. Keeping a second status parser would contradict the REQ-769 lesson that all dirt readers share one answer. I deleted `TestHandoffStatusRowsAreTypedPerPathAndPreserveHostileNames` with its parser. This is an intentional cross-REQ change. Hostile names stay safe through `-z` and `strconv.Quote`. Cost: a staged rename now names only its new path in the survey, not its origin.
- **D-02** (from the builder hand-back, DECIDE & STATE) The flat check is a comma-ok lookup (`!found || !directlyEligible[index]`) instead of `count != 1`. A duplicated code is already refused at direct preflight, so it is never directly eligible, and the count arm added nothing. The mutation check showed the missing-code arm was unpinned, because fixture group 0 was ineligible. `SAFE` now sits at index 0 with a one-line comment.
- **D-03** (from the builder hand-back, DECIDE & STATE) I trimmed `TRANSITIVE`, `CYCLE-A`, `CYCLE-B` and `REPEATED`. A real plan cannot produce them: the plan is one level deep, and required codes are map keys, so they never repeat. Under the flat check, `REPEATED` would now pass. I kept `MIDDLE` and `DUPLICATE-DEPENDENT`, because a real plan can produce both (a dirty or colliding archive group, or two files with one request id). I also kept `MISSING` and `EMPTY-REQUIRED`. A real plan cannot produce them, but they are the only pin on the `!found` arm and cost no production code.
- **D-04** (from the builder hand-back, DECIDE & STATE) Pass 5 takes `trees[0].Name` from the listing it already parses. This is the same answer as the worktree commands' `symbolic-ref` in the main tree, without a second git call or a `lifecycleRun` dependency. Behavior change 1: a main checkout on another branch while `main` exists now compares candidates with the checked-out branch. Behavior change 2: a detached main checkout gives `WORKTREE-BASE-UNAVAILABLE` when candidates exist. The worktree commands refuse that state with `WORKTREE-DETACHED-HEAD`. I added no detached special case (batch rule), and the comment states this.
- **D-05** (from the builder hand-back, DECIDE & STATE) `handleWorktree` reads `trees[0]` with no empty check. On success, `git worktree list` always prints the main worktree (a bare repository prints its own directory). A failed call already stops with `WORKTREE-GIT-FAILED`.
- **D-06** (from the builder hand-back, DECIDE & STATE) `WorktreeDirtyPaths` ignores the error and invalid-line returns of `readWorktreeLinkConfig`. That function already returns nil paths in both cases, which keeps the deleted `OwnedWorktreeLinks` behavior: own nothing, so every link is dirt (fail toward consent).
- **D-07** (from the builder hand-back, DECIDE & STATE) The flag rule reads only the tags `S`, `s` and `h`, as the REQ states. Status already reports unmerged entries (`M`/`m`) and ordinary entries (`H`). A path that status already listed is not added twice.

- **D-08** (orchestrator, DECIDE & STATE) `skills/do-work/docs/cleanup-guide.md` joins `## Scope` and `write_set`: its one sentence stating the old "local `main`" Pass 5 rule became false with the integration-branch change, so the builder fixed it in place.
- **D-09** (orchestrator, DECIDE & STATE) The builder's three discovered tasks carried `impact-minor`, which is not an impact token; they are stamped `impact-user-visible` (the board's separate dirt reader in `verify.go`) and `impact-negligible` (the next-argv wording and the redundant link-config check) in `## Discovered Tasks`.

- **D-10** (orchestrator, from review) The review found that D-04's `trees[0].Name` is a path, not a branch, in a bare-repository layout, so Pass 5 refused where `worktree status` worked (F1), and a detached main checkout named a broken ref (F2); no test pinned D-04 (F5); the survey's verification argv printed nothing for a flagged path (F3); and the handoff action's survey description was stale (F6). The builder fixed all five on its branch in `7aeeec5e` before the second merge, with the same `<pre>`: Pass 5 and the `worktree` commands share one `mainTreeBranch` helper (the `symbolic-ref` read the worktree commands already did), a detached main tree gets a plain reason, `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` covers a main tree on `develop`, a bare layout and a detached main tree, and a flagged path carries `flag=<tag>` evidence with a `git ls-files -v` verification argv. `cleanup_linked_worktrees.go` and `restart-with-parallel-handoff.md` join `## Scope` and `write_set`.

<!-- D-XX counter: last used D-10. Next decision: D-11. -->

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` (modified)
- `skills/do-work/actions/cleanup.md` (modified)
- `skills/do-work/docs/cleanup-guide.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` (modified)
- `skills/do-work/actions/restart-with-parallel-handoff.md` (modified)

**What was done:** The shared dirt reader (now exported as `cleanup.WorktreeDirtyPaths`) decides hidden edits by the `git ls-files -v` tag and presence on disk: a flagged file present on disk is dirt, a missing `S`/`s` entry is a sparse gap and is skipped, a missing `h` entry is dirt; the `git hash-object` comparison, its path quoting and its count check are gone. The handoff survey reads that reader instead of parsing `git status` itself, so it reports hidden edits; its two-letter status evidence and parser are gone (D-01), and `OwnedWorktreeLinks` folded into the reader. `resolveGroupDependencies` and its state types became a flat lookup of each required code (D-02, D-03). The worktree list is parsed once through `allWorktrees`; `parseWorktrees` and `recoverGitContent` are inlined. Pass 5 compares candidates with the branch checked out in the main tree through the same `mainTreeBranch` helper the `worktree` commands use, so a bare layout works and a detached main tree gets a plain reason (D-04, D-10); a flagged path in the survey carries `flag=<tag>` evidence and a `git ls-files -v` verification argv. `cleanup.md` lost five restatements of what the command enforces, and `cleanup-guide.md` its stale `main` sentence (D-08). Non-test Go: +47 −221 (net −174); test Go net +100; `cleanup.md` net −5.

## Discovered Tasks

- `impact-user-visible` (from the builder hand-back, D-09) The board's own worktree dirt read in `skills/do-work-board/tools/queue-kanban/verify.go` (`git status --porcelain -z`) does not see skip-worktree or assume-unchanged files, so the board can call a checkout with a hidden edit clean. It is a third reader beside the one this REQ made shared (family `guard-on-one-entry-path`). → report only
- `impact-negligible` (from the builder hand-back) The `WORKTREE-DIRTY` next argv (`git status --short`) prints nothing for a flagged path; `git ls-files -v -- <path>` would show it. REQ-769 already recorded this as report only; the survey half is addressed by review F3. → report only
- `impact-negligible` (from the builder hand-back) `ApplyWorktreeRepairs` clears `linkPaths` when `readWorktreeLinkConfig` reports an error or an invalid line, but that function already returns nil paths in both cases. → report only

## Qualification

**Gate records:** `advance REQ-772 --diff-range a529343b..f3358657` returned qualify and scope-drift `success`. The re-run on the cumulative range `a529343b..39ae0bbb` (after the review fixes, D-10) returned both `success`.

**Requirement trace against `git diff a529343b..39ae0bbb -- . ':!do-work/'` (12 project files, +282 −275; non-test Go net about −157):**
- **Flag rule (F3, F4, F5):** `worktreeDirtyPaths` in `cleanup/worktree_lifecycle.go` reads the `git ls-files -v` tag and presence on disk: a present flagged file is dirt, a missing `S`/`s` entry is skipped as sparse, a missing `h` entry is dirt; the `git hash-object` call, the path quoting and the count check are gone. `TestCleanupAsksConsentForEveryPresentOrDeletedAssumeUnchangedFile` (mode change, deleted file, equal to index), `TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty`, and the kept sparse control `TestCleanupKeepsCheckoutWithHiddenTrackedEdit`.
- **Resolved conflict (REQ-769 F1):** the equal-to-index case now expects consent; the clean sparse checkout with an absent skip-worktree file is still planned for removal.
- **C1:** `resolveGroupDependencies` and its state types are a flat lookup of each required code (D-02); the transitive, cycle and repeated-code cases are trimmed and the cases a real plan can produce are kept (D-03).
- **C3:** the handoff survey reads `cleanup.WorktreeDirtyPaths`; its own status parser and the `xy=`/`origin=` evidence are gone (D-01); a flagged path carries `flag=<tag>` and a `git ls-files -v` verification argv (D-10). `TestHandoffSurveyReportsHiddenEditInLinkedWorktree`.
- **C4:** the worktree list is parsed once through `allWorktrees`; `parseWorktrees` and `recoverGitContent` are inlined; the deletion grep finds neither, nor `hash-object` or `resolveGroupDependencies`, in non-test Go under `internal/cleanup/`.
- **Integration branch:** Pass 5 and the `worktree` commands share `mainTreeBranch` (D-04, D-10); `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` covers a main tree on `develop`, a bare layout and a detached main tree. `cleanup.md` no longer states its own `main` rule.
- **C5:** `cleanup.md` lines 136 (merge-tree detail and the `main` sentence), 284, 305, 316 and 330 are trimmed; scope (`:134`) and ask-before-discarding (`:140`) stay.
- **Constraints:** the `removeCleanupCandidate` rechecks, the `gitDir` lookup, the current-directory check in `cleanupCandidates`, the plain `git` call in `EnrichDocumentationLinks`, `PostCommitVerify` and the second discovery in `ApplyWorktreeRepairs` are untouched; `worktree cleanup` keeps its narrower rule (D3); F6 stays report only.

**Scope:** declared 12 files after D-08 and D-10; touched the same 12. No `VERSION`, `CHANGELOG`, lessons or `do-work/` path. No debug output in the added lines (qualify reports none).

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` (via the run's `gate.sh`, stage reuse off, detached checkout `.git/work-run-2026-12-03-204029/drain-head`) at both merges; GREEN probe `do-work/runs/work-2026-12-03-204029/REQ-772-probe.sh` (19 named tests) through `advance` at `39ae0bbb`.
**Result:** ✓ All passing at the final merge. Gate at `f3358657`: exit 1 on the 30-second per-file budget only (`internal/toolboxcommands/report_second_opinion_test.go` 32.8 s, a file this REQ does not touch, while the reviewer's Go tests ran beside it); the retry under **One retry before classification** ran at the post-review merge `39ae0bbb`: exit 0 in 158 s. Probe PASS through the `advance` test gate, green record re-recorded at `39ae0bbb`.

**Red-green validation:** (from the builder hand-back; RED commit `87ff4c9e`, GREEN `c09ca4bd`, review fixes `7aeeec5e`; traced to `## Red-Green Proof`)
- Cases 1 and 2, `TestCleanupAsksConsentForEveryPresentOrDeletedAssumeUnchangedFile` (mode change, deleted file, equal to index): ✗ each checkout removed with no `WORKTREE-REQUIRES-CONSENT` and the folder gone → ✓ consent required, folder kept
- Case 3, `TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty`: ✗ `WORKTREE-GIT-FAILED` from `git hash-object` running the lfs clean filter → ✓ both worktrees listed, the flagged one dirty
- Case 4, `TestHandoffSurveyReportsHiddenEditInLinkedWorktree`: ✗ no hidden-edit finding → ✓ one finding with `flag=S` and an `ls-files -v` verification argv (the flag assertion RED on `c09ca4bd`, review F3)
- `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` (review F5): bare layout and detached main tree ✗ on `c09ca4bd` (`WORKTREE-BASE-UNAVAILABLE` naming `refs/heads//<path>`) → ✓; main tree on `develop` ✗ under the old local-`main` rule → ✓
- Sparse control `TestCleanupKeepsCheckoutWithHiddenTrackedEdit`: ✓ on base and after (an absent skip-worktree file is still removable)
- Mutation check (builder): 6 of 6 rules pinned (present flagged file, missing `h`, missing `S`/`s`, survey reader, flat check eligibility, flat check missing code); the reviewer's local-`main` mutation is now pinned too

**New tests added:**
- `TestCleanupAsksConsentForEveryPresentOrDeletedAssumeUnchangedFile`, `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go`
- `TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty` in `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go`
- `TestHandoffSurveyReportsHiddenEditInLinkedWorktree` in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go`

**Existing tests updated (cross-REQ impact):**
- The `915db62a` equal-blob control (REQ-769) now expects consent (resolved conflict with REQ-769 F1).
- `TestHandoffStatusRowsAreTypedPerPathAndPreserveHostileNames` deleted with the survey's own status parser (D-01).
- `cleanup_apply_test.go`: transitive, cycle and repeated-code cases trimmed; `SAFE` moved to index 0 (D-02, D-03).

**Heavy verification plan:**
- Range: a529343b..39ae0bbb
- Lanes: see `## Heavy Verification Plan`.

*Verified by work action*

## Review

**Overall: 80%** | 2026-12-03T22:07:44Z

| Dimension | Score |
|-----------|-------|
| Requirements | 93% |
| Code Quality | 88% |
| Test Adequacy | 85% |
| Scope | 95% |
| Risk | Low |
| Acceptance | Partial |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1 `cleanup_git.go:238`: Pass 5 takes `trees[0].Name`. In a bare-repository layout the main record has no branch, so Pass 5 stops with `WORKTREE-BASE-UNAVAILABLE` while `worktree status` resolves `main`. Base `b36afb3a` worked there. Fix: share the worktree commands' `symbolic-ref` read. — impact-user-visible → report only. **Fixed** before the second merge in `7aeeec5e` (D-10).

**Minor findings:**
- F2 `cleanup_git.go:238`/`:250`: a detached main checkout gives `WORKTREE-BASE-UNAVAILABLE` with evidence naming `refs/heads//<abs path>` and a next argv that repeats the refusal. Fix: the F1 helper with a detached-head reason. — impact-user-visible → report only
- F3 `corehelpers/handoff.go:94`/`:108`: the survey reports an unchanged skip-worktree or assume-unchanged file in the primary checkout as dirty forever, and its next and verification argv print nothing. Fix: add `flag=` evidence and an `ls-files -v -- <path>` verification argv. — impact-user-visible → report only
- F4 `lessons-do-work-cli.md:19`: still says the reader compares flagged files with their index blob. Fix: apply the hand-back's replacement sentence at finalization. — impact-rule-change → report only
- F5 `cleanup_git_test.go`: no test pins D-04, and restoring the local-`main` rule passes every test. Fix: add a main-on-`develop` case and a bare-layout case. — impact-negligible → report only
- F6 (nit) `restart-with-parallel-handoff.md:51`: the survey description omits flagged entries and owned links. — impact-negligible → report only
- F7 (nit) D-09 points to a `## Discovered Tasks` section the REQ does not have. — impact-negligible → report only
**Resolution of the minor findings:** F2, F3, F5 and F6 fixed in `7aeeec5e` (D-10); F4 applied at finalization (the REQ-769 lesson sentence); F7 resolved by the `## Discovered Tasks` section.
**Acceptance:** Partial at the reviewed merge `f3358657`; the two failing scenarios (bare layout, detached main tree) pass at `39ae0bbb`. Implementation and integration stages: the Go tests pass, RED was reproduced at `b36afb3a`, and the CLI scenarios pass except the bare layout (F1) and the detached main checkout (F2).
**Restatement sweep:** redefined the dirt rule (flag rule), the Pass 5 integration branch, the survey's dirty evidence shape, and the `cleanup.md` restatements. Stale: `lessons-do-work-cli.md:19` (F4) and `restart-with-parallel-handoff.md:51` (F6). The board's `verify.go` reader is already a recorded discovered task.
**Suggested testing:** 4 items
**Follow-ups created:** None (7 findings report only)

Reviewed range `a529343b..f3358657`; the fixes in `a529343b..39ae0bbb` were checked by the orchestrator (qualify and scope-drift re-run, the 19-test probe) and by the repository gate at `39ae0bbb`. Full report: `do-work/runs/work-2026-12-03-204029/REQ-772-review.md`.

*Reviewed by review-work action*

## Heavy Verification Plan

Base `a529343b077f6e4a043daae93574720e5a1c7102`, target `39ae0bbbc0faaf3b724ed1dc5275eeff0cbd2375` (`plan-heavy-verification`). The project paths select the Go CLI and shipped-skill lanes; the cumulative range also holds another session's capture commit `dc406840` (UR-202 reservations under `do-work/.req-reservations/`) and this run's artifacts under `do-work/runs/`, which mark coverage uncertain and select all six lanes.

- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — coverage uncertain for the `do-work/` paths
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — coverage uncertain (same paths)
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `internal/cleanup/` and `internal/corehelpers/` matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the action, docs and Go files matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — Go files matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — Go files matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

Target `39ae0bbbc0faaf3b724ed1dc5275eeff0cbd2375`, execution revision `39ae0bbbc0faaf3b724ed1dc5275eeff0cbd2375` (detached drain-head checkout, `QUEUE_KANBAN_BROWSER` set), verified 2026-12-03T22:13:36Z.

- `queue-kanban-javascript`: executed, exit 0, 6 s
- `queue-kanban-browser`: executed, exit 0, 80 s
- `do-work-cli-integrations`: executed, exit 0, 118 s
- `staged-skills`: executed, exit 0, 43 s
- `updater`: executed, exit 0, 78 s
- `installer`: executed, exit 0, 37 s

## Lessons Learned

**What worked:**
- Deciding hidden edits by the index flag alone removed three failure modes at once (a filter error failing `worktree status`, a lost mode change, a lost deletion) and about 170 lines of Go: asking for consent once costs less than honoring a rare "flagged but unchanged" case.
- Routing the handoff survey through the shared dirt reader made all four readers give one answer, and the survey's own status parser went with it.

**What didn't:**
- "Use the same answer as the worktree commands" was first built as `trees[0].Name` from the porcelain listing. It equals the checked-out branch only for a non-bare main tree: in a bare layout it is a path, so Pass 5 refused where it had worked before. Sharing the helper (`mainTreeBranch`) rather than re-deriving the answer fixed it.
- No test pinned the integration-branch change, so restoring the old rule passed everything until the reviewer tried it.

**Worth knowing:**
- A present skip-worktree or assume-unchanged file now asks for consent even when it equals its index entry; a missing skip-worktree file is still a sparse gap.
- A detached main tree makes Pass 5 report `WORKTREE-BASE-UNAVAILABLE` with a plain reason when it has candidates, like the `worktree` commands refuse it.
- The board's `verify.go` still reads worktree dirt with its own `git status` (Discovered Tasks).

## Orientation

Cleanup's worktree handling in the do-work CLI (`skills/do-work/tools/do-work-cli/prime-do-work-cli.md`) now has one dirt rule based on the index flag, read by Pass 5, `worktree remove`, `worktree status` and the handoff survey alike, and one integration-branch rule (the branch checked out in the main tree) shared by Pass 5 and the `worktree` commands. The required-group check is flat. No subsystem boundary moved, so no `[MAP CHANGED]`; the prime's referenced paths still exist.
