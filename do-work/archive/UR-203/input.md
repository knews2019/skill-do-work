---
id: UR-203
title: 'claim and the board use the shared rules: deferred parent waits for its repair, board sees hidden edits'
created_at: 2026-12-03T22:20:00Z
requests: [REQ-782]
word_count: 178
---
## Full Verbatim Input
> ```
> Answer to the question "UR-200 is done. Two small gaps are left as report-only: the manual `claim` command can start a request that waits on a repair (normal `do-work run` is safe), and the Kanban board's own folder-clean check misses hidden edits (display only; cleanup now asks before deleting). What should happen with them?": One combined request. One request makes `claim` and the board use the shared rules, so those copies disappear.
> 
> Quoted report-only finding lines:
> 
> - `impact-user-visible` (from the builder hand-back) The standalone `claim` command (`skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go`, `TransitionClaim`) still lets `--provenance explicit-req` bypass `depends_on` for a `gate_deferred` parent. Selection now holds such a parent (D-08); this second entry path does not (family `guard-on-one-entry-path`). The fix mirrors D-08 in one line. → report only
> - `impact-user-visible` (from the builder hand-back, D-09) The board's own worktree dirt read in `skills/do-work-board/tools/queue-kanban/verify.go` (`git status --porcelain -z`) does not see skip-worktree or assume-unchanged files, so the board can call a checkout with a hidden edit clean. It is a third reader beside the one this REQ made shared (family `guard-on-one-entry-path`). → report only
> ```

## Context

The maintainer chose this after UR-200 (simplifying queue-mode advance and cleanup, 0.335.4 and 0.335.5) closed with two report-only leftovers of the `guard-on-one-entry-path` family. The question asked whether to capture nothing, one combined request, or two requests. The maintainer picked one combined request, whose option said: "one request makes `claim` and the board use the shared rules, so those copies disappear."

## Batch Constraints

- Fix by removing the copied rule, not by adding a third copy that happens to agree.
- Findings of the same family at other sites stay report only. This request closes the two named entry points and nothing wider.
