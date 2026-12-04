# REQ-782 integrator brief — run work-2026-12-03-222020

- REQ: REQ-782 (claim holds a gate-deferred parent behind its repair, and the board reads hidden edits by the cleanup rule)
- REQ path: do-work/working/REQ-782-claim-and-board-use-shared-rules.md
- UR: UR-203 (do-work/user-requests/UR-203/input.md; REQ-782 is its only member)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-782-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-782-claim-and-board-use-shared-rules (base 96acfe95, RED 1bdc16db, tip 83f736d9)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-782-claim-and-board-use-shared-rules
- Builder: GPT-6.2 Sol (high), T3 delegate. Pre-dispatch also by GPT-6.2 Sol.
- Dispatch instant (for the builder-work timing event): 2026-12-03T23:10:30Z. `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible
- Closes UR-203: YES (its only member). UR_CLOSES=1: use the guide's closing-UR archive path under `do-work/archive/UR-203/`.
- Release: yes, patch. Re-read VERSION right before prep-payloads.
- Members finalized before you: REQ-775 (0.335.6), REQ-777 (0.335.7), REQ-781 (0.335.8), REQ-773 (0.335.9), REQ-778 (0.335.10; it edited the board's `verify.go` and the dependency graph before you; expect a textual conflict in `verify.go` and keep both changes), REQ-774 (0.335.11), REQ-779 (0.335.12). REQ-776 (retire command) is building beside you; its run files may be dirty; leave them alone. A gate failure in a file outside your range while the machine is busy is rerun once on a quiet machine.
- Last successful integration of the run: NO (REQ-778, REQ-776, REQ-780 follow).
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-782-probe.sh` (about 6 s; four named tests and the byte-identical `hidden-flag-fixture` blocks).
2. Both Go modules changed (CLI and `skills/do-work-board/tools/queue-kanban`). Read `_dev/primes/prime-kanban-board.md` before review (no build outputs committed; write-surface count unchanged: verify reads only). The heavy browser lane must not report "skipped" if the plan selects it.
3. After merging, rerun the cleanup package tests on the combined revision: REQ-773 and REQ-781 changed `internal/cleanup/` before you, and this REQ adds `worktree_dirty_parity_test.go` beside them.
4. Reviewer: Gemini is fine (builder was GPT). Ask it to check by name: (a) `DependenciesBinding` on `requestmodel.RequestRecord` is the one rule both selection and claim call, with no second copy left in `next_selection.go` or `state_plan.go`; (b) the board twin's flag split (present `h`/`S`/`s` dirty, missing `h` dirty, missing `S`/`s` a sparse gap) matches cleanup's `WorktreeDirtyPaths` and an unreadable index is reported as unknown, never clean (lesson family `unknown-reads-as-clean`); (c) restatement sweep for prose that says explicit claim bypasses dependencies.
5. Seam for REQ-778 (next): it also edits next selection; keep retired-id resolution separate from claim binding.
