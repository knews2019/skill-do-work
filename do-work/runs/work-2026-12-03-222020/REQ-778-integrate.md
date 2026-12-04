# REQ-778 integrator brief — run work-2026-12-03-222020

- REQ: REQ-778 (archive readers treat a retired id as resolved)
- REQ path: do-work/working/REQ-778-archive-readers-treat-retired-id-as-resolved.md
- UR: UR-202 (do-work/user-requests/UR-202/input.md)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-778-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-778-archive-readers-treat-retired-id-as-resolved (base 3300b78e, RED 47ab4c25, tip 8e30cbb9; 26 files)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-778-archive-readers-treat-retired-id-as-resolved
- Builder: GPT-6.2 Sol (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-03T23:50:10Z. `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: B · tdd: true · impact: impact-rule-change
- Closes UR-202: NO (REQ-776 and REQ-780 remain). Archive flat at `do-work/archive/REQ-778-archive-readers-treat-retired-id-as-resolved.md`. UR_CLOSES=0.
- Release: yes, patch. Re-read VERSION right before prep-payloads.
- Integration order: you integrate right after REQ-773, ahead of REQ-774, REQ-779 and REQ-782, because REQ-776 (retire command) cannot be claimed until you are archived. REQ-782 (claim and board shared rules) merges after you and also edits the board's `verify.go`; your line ranges in the hand-back let its integrator resolve a conflict.
- Members finalized before you: REQ-775 (0.335.6), REQ-777 (0.335.7), REQ-781 (0.335.8), REQ-773 (0.335.9 at `0b1ad1be`; UR-201 stays open until REQ-774). Members waiting beside you may leave dirty hand-back files; leave them alone.
- Last successful integration of the run: NO.
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-778-probe.sh` (18 named tests; it sets `QUEUE_KANBAN_JAVASCRIPT_PROBES=on` because the board JavaScript tests skip without it; a skip is not a pass).
2. Both Go modules and the board web UI changed (`web/board.js` and the board's JavaScript probes). Read `_dev/primes/prime-kanban-board.md` before review. The heavy browser lane must run, not report "skipped".
3. Reviewer: Gemini is fine (builder was GPT). Ask it to check by name: (a) the entry-path sweep: every reader in the REQ's reader table R1-R9 counts a retired id as resolved, each with a test, and no other code path that resolves `depends_on` or archive presence was missed (search, do not trust the table); (b) an unreadable `retired.md` resolves nothing in every reader (D-03), never "clean" or "met"; (c) a request file on disk always wins over a retired line (D-01); (d) commands that act on a named file still answer "not found" for a retired id (D-09).
4. Decisions: D-16 (coordinator: D-04 accepted; REQ-776 holds a UR whose cancelled member is still depended on) stands. Builder D-20 (ESCALATE: board JavaScript ids above 2^53 can round in labels) is accepted as report only; ids that large do not occur. Carry D-17 to D-20 into `## Decisions`.
5. Seams for REQ-776 (retire command) are in the hand-back's `## Integration seams`; copy them into your report so the coordinator can hand them to REQ-776's pre-dispatch.
