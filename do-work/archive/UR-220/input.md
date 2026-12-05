---
id: UR-220
title: 'Cleanup Pass 5 never removes the worktree or deletes the branch named main'
created_at: 2026-12-05T10:24:24Z
requests: [REQ-817]
word_count: 43
---

## Summary

One addendum REQ from the code review of 0.335.4 and 0.335.5 on 2026-12-05 (range `c2ec56ec^..3bfb43e2`). The review found G1 to G7. G1 lands in REQ-817. G2 to G7 stay report-only by the user's choice:

- G2: naming a gate-deferred REQ enforces every `depends_on` entry for good (`requestmodel/request_model.go:98`).
- G3: a targeted run with `--simple`, `--wave` or `--skip-impact-negligible` still freezes the requests its filter excluded (`lifecycleadvance/queue_commands.go:632`).
- G4: the shared dirt reader reads a rename only in the index column (`cleanup/worktree_lifecycle.go:545`).
- G5: "replay until it comes back empty" next to a `done` pass with a non-empty continuation (`work-selection-reference.md:96`, `fan-out-reference.md:124`).
- G6: `trees[0]` without a length check in the worktree commands (`cleanup/worktree_lifecycle.go:60`).
- G7: run-shape prose leaves out `--simple` and `--continuous`.

## Full Verbatim Input
> ```
> do-work capture-request: addendum to REQ-772 from the code review of 0.335.5: cleanup Pass 5 never removes the worktree or deletes the branch named main, even when the primary checkout sits on another branch (cleanup_git.go:196, cleanup_linked_worktrees.go:53). G2 to G7 from that review stay report-only.
> ```
