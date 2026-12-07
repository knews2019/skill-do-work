---
id: REQ-849
title: 'Rename handoff action to session-handoff and inspect commits in every linked worktree'
status: claimed
created_at: 2026-12-07T19:35:26Z
user_request: UR-233
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
required_lessons: ['_dev/primes/lessons-releases.md#canonical-link-outlives-its-target']
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-07T20:29:35Z
dispatch_at: 2026-12-07T20:30:32Z
---
# Rename Handoff Action to Session-Handoff and Inspect Commits in Every Linked Worktree

## What

Rename the core handoff action from `restart-with-parallel-handoff` to `session-handoff` (file, title, shorthand, routing, and shipped references), and update `handoff-state-survey` so it inspects unmerged commits in every linked Git worktree regardless of branch name, prints linked worktrees first, and warns instead of aborting when one worktree's status check fails.

## Why

The action is a general session-handoff tool rather than a parallel-only tool, and its survey currently misses committed-but-unmerged work in linked worktrees whose branch does not start with `worktree-agent-` (such as T3 Code worktrees or detached worktrees), buries linked worktrees behind main-repo output, and aborts the entire survey if one worktree fails `git status`.

## Detailed Requirements

1. **Rename to `session-handoff`:**
   - Rename `skills/do-work/actions/restart-with-parallel-handoff.md` to `skills/do-work/actions/session-handoff.md` with title `# Session Handoff Action`.
   - Keep `do-work handoff` as the main menu command (`skills/do-work/actions/help.md`, `skills/do-work/SKILL.md`).
   - Update the shorthand in `skills/do-work/crew-members/communication-style.md` to `session-handoff`.
   - Update every shipped reference to `actions/restart-with-parallel-handoff.md` across the repo — search the repo at build time outside changelogs and archived `do-work/` records (illustrative examples: `skills/do-work/SKILL.md`, `skills/do-work/actions/work-reference.md`, `skills/do-work/crew-members/communication-style.md`).
   - Keep `handoff`, `hand off`, `restart prompt`, and `session-handoff` in `skills/do-work/SKILL.md` routing, and drop the old `run-parallel-handoff`, `phandoff`, and `restart-with-parallel-handoff` names (the prompt's default, which the user submitted unchanged after being offered the option to keep legacy fallbacks).

2. **Inspect every linked worktree in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go`:**
   - For every linked worktree returned by `git worktree list`, report how many commits ahead of the integration branch its `HEAD` is and list those unmerged commits. This must work for any branch name and for detached `HEAD`, not only `worktree-agent-*` branches.
   - Keep the existing `worktree-agent-*` branch check for orphaned branches whose worktree folder is gone.
   - Print linked worktree findings before the 15 main-branch commits (`HANDOFF-RECENT-COMMIT`) and main-tree dirty files so linked worktrees are not buried at the end of the survey output.
   - If reading status fails on one worktree, emit a warning finding for that worktree and continue surveying the rest instead of aborting the whole command.

3. **Update handoff instructions and unit tests:**
   - Update `skills/do-work/actions/session-handoff.md` Step 2 and Step 3 to match the new survey output (including passing `--integration-branch <name>` when the repo does not use `main`, since `handoff.go` requires the flag rather than a positional branch name).
   - Add unit tests in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` covering:
     - a linked worktree on a non-`worktree-agent-*` branch with unmerged commits;
     - a detached worktree with unmerged commits;
     - a worktree whose status check fails without stopping the rest of the survey.

## Constraints

- Keep `do-work handoff` as the main menu command.
- Keep the existing `worktree-agent-*` branch check for orphaned branches whose worktree folder is gone.
- Do not scan outside `git worktree list` for separate clones.
- Leave changelogs, archived `do-work/` records, and historical narrative lessons (such as the historical `phandoff` entry in `_dev/primes/lessons-action-files.md`) untouched when updating references.

## Dependencies

None. Note: queued `REQ-845` (A stopped test command leaves no child process behind and is not reported as a code failure) also edits a line in the handoff action file (Step 0's `full-gate.lock` bullet); this is a shared-file overlap handled at merge time, not a prerequisite.

## Builder Guidance

- Check existing assertions in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` (for example line 34's `len(finding.Evidence) != 3` check on `HANDOFF-WORKTREE`): either emit separate structured findings for linked-worktree ahead counts / unmerged commits or update the assertion cleanly without weakening structured-record guarantees.
- Search the whole repo outside changelogs and archived `do-work/` records for `restart-with-parallel-handoff`, `run-parallel-handoff`, and `phandoff` so no live shipped reference or test breaks (including `_dev/tests/shipped-package-reference-contract.sh`).
- The prompt parenthetical "(drop the old `run-parallel-handoff`, `phandoff`, and `restart-with-parallel-handoff` names unless you want them kept as legacy fallbacks)" carries the user's chosen default to drop them — do not pause to ask.

## Red-Green Proof

**RED prompt/case:** Three fixtures against `handleHandoffSurvey` in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go`, plus a reference check:
1. A linked worktree on a branch not starting with `worktree-agent-` with unmerged commit(s) ahead of the integration branch, in a repo whose main tree also has dirty files.
2. A linked worktree on a detached `HEAD` with unmerged commit(s) ahead of the integration branch.
3. Two linked worktrees where reading status fails on the first while the second is valid.
4. A repository search outside changelogs and archived `do-work/` records for `restart-with-parallel-handoff`, `run-parallel-handoff`, and `phandoff`, and presence of `skills/do-work/actions/session-handoff.md`.

**Why RED now:** `handoff.go:56` checks merged/unmerged status only for `worktree-agent-*` branches and never reports ahead counts or unmerged commits for linked worktrees; `handoff.go:44-116` emits the 15 main-branch commits and main-tree dirty files before linked worktrees; `handoff.go:95-97` aborts the whole command when status fails on one worktree; and the action still lives at `skills/do-work/actions/restart-with-parallel-handoff.md` with old triggers in `SKILL.md` and `communication-style.md`.

**GREEN when:**
- `handleHandoffSurvey` reports the ahead count and unmerged commits for both the non-`worktree-agent-*` branch fixture and the detached-`HEAD` fixture while keeping the `worktree-agent-*` branch check for orphaned branches without a worktree.
- Linked worktree findings appear before `HANDOFF-RECENT-COMMIT` and main-tree `HANDOFF-WORKTREE-DIRTY` findings.
- Status failure on one worktree emits a warning finding for that worktree and still returns findings for the remaining worktrees with `OutcomeSuccess`.
- `skills/do-work/actions/session-handoff.md` exists (titled `# Session Handoff Action`, Step 2/3 updated including `--integration-branch <name>`), `skills/do-work/actions/restart-with-parallel-handoff.md` is removed, `SKILL.md` routes `handoff`, `hand off`, `restart prompt`, and `session-handoff`, `communication-style.md` uses `session-handoff`, and no live shipped reference to the old file path or dropped aliases remains.
- Proven by Go tests in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` and the shipped-package reference check.

**Validation:** User confirmed (test fixtures and requirements specified in the user's input).

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches structured evidence projection, read-only Git checks, and its owning prime governs `handoff.go`. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches changing action routing, renaming an action file, and updating downstream references. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-233/input.md` for complete verbatim input.
