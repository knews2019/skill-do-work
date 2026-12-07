---
id: UR-233
title: 'Rename handoff action to session-handoff and inspect commits in every linked worktree'
created_at: 2026-12-07T19:35:26Z
requests: [REQ-849]
word_count: 270
---
## Summary

Rename the core handoff action from `restart-with-parallel-handoff` to `session-handoff` (file, title, shorthand, routing, and shipped references) and improve `handoff-state-survey` in `handoff.go` so it inspects unmerged commits in every linked Git worktree regardless of branch name, prints linked worktrees first, and warns instead of aborting if one worktree's status fails. Captured as REQ-849 (Rename handoff action to session-handoff and inspect commits in every linked worktree).

## Extracted Requests

| ID | Title |
| --- | --- |
| REQ-849 | Rename handoff action to session-handoff and inspect commits in every linked worktree |

## Batch Constraints

- Keep `do-work handoff` as the main menu command.
- Keep the existing `worktree-agent-*` branch check for orphaned branches whose worktree folder is gone.
- Do not scan outside `git worktree list` for separate clones.

## Full Verbatim Input
> ```
> Rename the handoff action to session-handoff and make handoff-state-survey inspect commits in every linked Git worktree regardless of branch name.
> 
> 1. Rename to session-handoff: rename skills/do-work/actions/restart-with-parallel-handoff.md to skills/do-work/actions/session-handoff.md (title: Session Handoff Action). Keep `do-work handoff` as the main menu command. Update the shorthand in skills/do-work/crew-members/communication-style.md to `session-handoff` and update every shipped reference to actions/restart-with-parallel-handoff.md across the repo (search the repo outside changelogs and archived do-work records; examples include SKILL.md, actions/work-reference.md, and communication-style.md). Keep `handoff`, `hand off`, `restart prompt`, and `session-handoff` in SKILL.md routing (drop the old `run-parallel-handoff`, `phandoff`, and `restart-with-parallel-handoff` names unless you want them kept as legacy fallbacks).
> 
> 2. Inspect every linked worktree in skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go: (a) for every linked worktree returned by `git worktree list`, report how many commits ahead of the integration branch its HEAD is and list those unmerged commits (works for any branch name and detached HEAD, not only worktree-agent-*); keep the existing worktree-agent-* branch check for orphaned branches whose worktree folder is gone; (b) print linked worktree findings before the 15 main-branch commits and main-tree dirty files so they are not buried at the end; (c) if reading status fails on one worktree, emit a warning for that worktree and continue surveying the rest instead of aborting the whole command.
> 
> 3. Update actions/session-handoff.md Step 2 and Step 3 to match (including passing `--integration-branch <name>` when the repo does not use `main`) and add unit tests in handoff_test.go covering a linked worktree on a non-worktree-agent-* branch with unmerged commits, a detached worktree, and a worktree whose status check fails without stopping the rest of the survey. Do not scan outside `git worktree list` for separate clones.
> ```
