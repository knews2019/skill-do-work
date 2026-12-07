---
id: UR-234
title: 'Delete --fan-out and --coordinate parallel modes while keeping per-request worktrees'
created_at: 2026-12-07T19:37:58Z
requests: [REQ-850, REQ-851]
word_count: 123
---
## Summary

Delete do-work's two parallel build modes (`--fan-out` and `--coordinate`) and everything that only exists for them across shipped instructions, `_dev/coordinated-runs/`, and `do-work-cli`, while preserving per-request branch/worktree isolation, post-merge re-checking, cleanup, the "claim anywhere, one releaser" contract, and `actions/session-handoff.md` (trimmed of its `--fan-out` and `--coordinate` parts). Split into two ordered REQs: REQ-850 (Delete --fan-out and --coordinate from shipped actions, docs, and coordinated-runs guides) first (after REQ-849 (Rename handoff action to session-handoff and inspect commits in every linked worktree)), followed by REQ-851 (Delete --fan-out and --active-ceiling parallel limits from do-work-cli).

## Extracted Requests

| ID | Title | Depends On |
| --- | --- | --- |
| REQ-850 | Delete --fan-out and --coordinate from shipped actions, docs, and coordinated-runs guides | REQ-849 |
| REQ-851 | Delete --fan-out and --active-ceiling parallel limits from do-work-cli | REQ-850 |

## Batch Constraints

- Keep everything the normal serial run uses: each request built on its own branch or worktree, merged back, re-checked after the merge, and cleaned up; and the rule that any checkout may claim and build while only one releases.
- Move the kept worktree/merge sections out of `actions/fan-out-reference.md` into a reference file named for what it holds.
- Keep `actions/session-handoff.md`, trimming only its `--fan-out` and `--coordinate` parts.
- No switch to bring `--fan-out` or `--coordinate` back.

## Full Verbatim Input
> ```
> Delete do-work's two parallel options, --fan-out (several builders at once) and --coordinate (the main session hands merging to another agent), and everything that only exists for them: the fan-out dispatch, delegated integration, landed hand-back, dispatch timing and wave-end sections of actions/fan-out-reference.md, the fan-out limits in the CLI, and _dev/coordinated-runs/. Keep everything the normal run uses: each request built on its own branch or worktree, merged back, re-checked after the merge, and cleaned up; and the rule that any checkout may claim and build while only one releases. Move those kept sections into a reference file named for what it holds, since "fan-out" will no longer exist. Keep actions/session-handoff.md, trimming only its --fan-out and --coordinate parts. No switch to bring the parallel options back.
> ```
