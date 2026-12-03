# Builder brief for REQ-772 (cleanup: hidden edits by index flag, flat group check, shared dirt check)

You build this request in your assigned worktree. The orchestrator merges, runs the repository gate, reviews, and releases.

- Branch and operative name `worktree-agent-REQ-772-cleanup-flag-rule-hidden-edits-flat-dependencies-shared-dirt-check`.
- Worktree `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-772-cleanup-flag-rule-hidden-edits-flat-dependencies-shared-dirt-check` (created from main at `b36afb3a`).
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-772-cleanup-flag-rule-hidden-edits-flat-dependencies-shared-dirt-check.md`. Its Detailed Requirements, Constraints, Red-Green Proof, Exploration and Scope are the contract.
- Write your hand-back to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-204029/REQ-772-handback.md`.
- Before and after any command you expect to take over a minute, append a `<UTC> <phase> <command>` line to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-204029/REQ-772-progress.log` (`date -u`; the second line carries the result).
- Keep these files out of the index and your commits. They and the GREEN probe below are your only writable main-tree paths.

## Read first

1. `CLAUDE.md`, and under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, `testing.md`, `backend.md` (if present).
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` and `_dev/primes/prime-action-files.md`. Use the bug-fix checklist in `skills/do-work/specs/bug-fix.md`.
3. The archived REQ-769 at `do-work/archive/UR-199/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md`: Decisions (D-02 and D-03 above all) and Lessons Learned. This REQ reverses the "a flagged file equal to its index entry is not dirt" half of its F1 (maintainer decision, 2026-12-03).
4. In `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, read only the bullets tagged `[family: canonical-worktree-cleanup]`, `[family: guard-on-one-entry-path]` and `[family: ignored-path-is-expendable]`.

## The rule of this batch

Fix by deleting branches, not by adding cases. A new mode check, flag or special case needs a written reason as a decision in the hand-back. Confirm C1, C3 and C4 against the code before deleting; if one turns out to be needed, keep it and record why. Keep everything the Constraints list as needed (the rechecks in `removeCleanupCandidate`, the `.git/worktrees` lookup in `gitDir`, the current-directory check in `cleanupCandidates`, the plain `git` call in `EnrichDocumentationLinks`, the `PostCommitVerify` hook, and the second repository discovery in `ApplyWorktreeRepairs`). `worktree cleanup` keeps its narrower safety rule (D3).

## Commit 1 — RED, tests only

Add tests for the four Red-Green Proof cases in a linked builder worktree fixture, reusing the helpers already in `internal/cleanup/cleanup_git_test.go`, `internal/cleanup/worktree_lifecycle_test.go` and `internal/corehelpers/handoff_test.go` (paths under `internal/` are relative to `skills/do-work/tools/do-work-cli`). Assert on typed findings and on the folder still existing after a real removal attempt, not on an exit code alone. Choose descriptive names and list them in the hand-back.

1. `git update-index --assume-unchanged a.txt && chmod +x a.txt`: needs consent; a real cleanup keeps the folder.
2. `git update-index --assume-unchanged b.txt && rm b.txt`: needs consent; a real cleanup keeps the folder.
3. A skip-worktree file whose path has `filter=lfs` (via `.gitattributes`) with no `git-lfs` on `PATH`, plus a second clean worktree: `worktree status` lists both, the flagged one as dirty, instead of `WORKTREE-GIT-FAILED`. Control `PATH` in the test so the result does not depend on the machine.
4. A skip-worktree edit, then the handoff survey: the survey reports the hidden edit.

Also change the `915db62a` control (assume-unchanged file equal to its index blob) to expect consent, and keep the clean sparse checkout with an absent skip-worktree file planned for removal. Run on base and record each failure; a compile error or a setup refusal does not establish RED.

## Commit 2 — GREEN, code and prose

Do the flag rule, C1, C3, C4, the integration-branch rule and C5 as the request states them. Notes from exploration:

- C3: the survey's evidence today carries two-letter `git status` codes (`xy=`), pinned by `TestHandoffStatusRowsAreTypedPerPathAndPreserveHostileNames`. If the survey must keep them, keep that part, add the hidden edits from the shared reader, and record why. Drop `OwnedWorktreeLinks` only if nothing else needs it.
- C1: `dependencyRefusedGroupFinding` formats the blocker; keep a finding for a required code that names no directly eligible group. Trim only the test cases a real plan cannot produce, and keep the cases `cleanup_plan.go` can produce.
- Integration branch: after the change, `cleanup.md:136` must not state its own `main` rule.
- Do not edit `lessons-do-work-cli.md`, `VERSION`, changelogs or any `do-work/` path: the orchestrator updates the REQ-769 lesson at finalization.

Stay inside the Scope file list. A needed file outside it goes under `## Scope changes` with its reason.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`: `go test ./internal/cleanup/... ./internal/corehelpers/...`, `go vet` on the same packages, `gofmt -l` on the changed files.
2. From the worktree root: `bash _dev/tests/shipped-package-reference-contract.sh`, `python3 _dev/tests/instruction-reading-volume.py`, `bash _dev/tests/contract-regressions.sh`, `git diff --check`. Rerun a 30-second per-file budget failure once under load and record both runs.
3. Write a GREEN probe at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-204029/REQ-772-probe.sh` in the shape of `do-work/runs/work-2026-12-03-204029/REQ-771-probe.sh` (exec bash -s heredoc, `-timeout 25s` per package, a PASS line required per test) naming your new tests plus the REQ-769 tests that still apply. Keep it out of commits. Run it in the worktree.
4. Prove the deletions: `grep` finds no `hash-object`, `resolveGroupDependencies`, `parseWorktrees` or `recoverGitContent` in non-test Go under `internal/cleanup/`.
5. Mutation check: break each new rule one at a time (present flagged file is dirt; missing `h` entry is dirt; missing `S`/`s` entry is skipped; the survey reads the shared reader; the flat group check) and record which test fails. Run every mutation in the foreground, restore after each, and confirm the build compiles before calling a mutation a survivor. Do not end your turn while a mutation is applied or a background command is running.
6. Report the real net line count of Go (non-test and test separately) and of `cleanup.md`.

The repository gate `_dev/tests/maintainer-verify.sh` belongs to the orchestrator: do not run it. Commit by exact path, RED first, GREEN second. Subjects start with `[REQ-772]`; each message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push, merge or touch `/Users/t2/.claude/`. Record any open choice as a decision (D-01 onward) and continue.

## Hand-back headings

- `## Commits` — RED and GREEN hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — each named test's RED failure and GREEN pass, plus mutation results.
- `## Verification` — commands, results, runtimes, retries; the deletion grep; the net line counts.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in the branch diff).
- `## Decisions` — D-01 onward, each with its reason; mark DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`.
- `## Proposed CHANGELOG entry` — a descriptive title and a short "What changes for an installed copy" paragraph. Say that a present assume-unchanged or skip-worktree file now asks for consent even when it equals its index entry.
- `## Proposed lesson` — one bullet or `none`, plus the replacement wording for the REQ-769 lesson sentence that says the reader compares each flagged file with its index blob.
- `## Lessons read` — what you read, whole or by family.
