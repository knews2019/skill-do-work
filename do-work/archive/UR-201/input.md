---
id: UR-201
title: 'Cleanup leaves a missing worktree it cannot read untouched, and triage remedies state their condition and safe outcome'
created_at: 2026-12-03T21:47:58Z
requests: [REQ-773, REQ-774]
word_count: 86
---

## Summary

Two requests from a code review of UR-199 (releases 0.335.2 and 0.335.3) and its retrospective, on 2026-12-03. The input is two answers given through the ask tool, one per line: the first is the capture command for review finding R1, the second is the wording of a retrospective lesson.

- **R1.** `cleanup` stops with `WORKTREE-ENUMERATION-FAILED` when a worktree created with `--relative-paths` has had its folder moved away. Reproduced with Git 2.50.1 on the CLI at `483159e7`. It is older than UR-199 and was not in UR-200's review.
- **R1 target.** The input says "addendum to REQ-772". REQ-772 was claimed (`do-work/working/`) before this capture, so by capture Step 2 it is not edited. REQ-773 is a new REQ with `addendum_to: REQ-772`.
- **Sibling path, scope confirmed.** During capture, `do-work-cli worktree remove` was found to run a repository-wide `git worktree prune`, which deletes the records of every missing worktree, not only its own. Through the ask tool the user chose to include it in REQ-773 ("Include in REQ-773").
- **Lesson.** The second line becomes REQ-774: a rule for how `validate-feedback` writes a remedy.

## Extracted Requests

| REQ | Part of the input |
| --- | --- |
| REQ-773 | Line 1: R1, a missing worktree whose records cannot be found is left untouched and does not stop cleanup of other worktrees; plus the confirmed `worktree remove` prune scope |
| REQ-774 | Line 2: a remedy states the condition it applies to and the safe outcome, and other modes or configurations that share the condition are checked |

## Batch Constraints

- Prefer a simple fix (the user's words for R1).
- Both REQs change shipped files, so each carries a version and a changelog entry.
- The two REQs touch different files and neither depends on the other.

## Full Verbatim Input
> ```
> do-work capture-request: addendum to REQ-772: R1 cleanup stops with WORKTREE-ENUMERATION-FAILED when it cannot find the records for a moved worktree created with --relative-paths. Make sure a missing worktree whose records cannot be found is left untouched and does not prevent cleanup of other worktrees. Prefer a simple fix, and add a test that verifies both outcomes.
> When describing a remedy, state the condition it applies to and the safe outcome. Check other relevant modes or configurations when there is reason to think they share that condition.
> ```
