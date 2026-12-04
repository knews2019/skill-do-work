# REQ-788 integrator brief — run work-2026-12-04-103429

- REQ: REQ-788 (clarify answers and the defer gate rewrite links to the records they move, through one shared planner)
- REQ path: do-work/working/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md
- UR: UR-207 (do-work/user-requests/UR-207/input.md; members REQ-788, REQ-789). UR-208 (REQ-790) is also in this run.
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-103429/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-103429/REQ-788-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records (base 8bb3b002, RED 72ea2cc3, GREEN tip c26470a6; 6 files)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T10:42:13Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible
- Closes UR-205: NO (REQ-789 is still to come in UR-207). Flat archive path `do-work/archive/REQ-788-clarify-and-defer-gate-rewrite-links-to-moved-records.md`; UR_CLOSES=0.
- Release: yes, patch. VERSION is 0.335.19 at run start.
- Members finalized before you: none in this run (the previous run released 0.335.17 to 0.335.19). Members still in flight (claimed in do-work/working/, not set aside): none claimed. REQ-789 and REQ-790 wait in do-work/queue/ behind depends_on; the coordinator claims REQ-789 after you finish.. Never stage their files.
- Last successful integration of the run: NO. No Restatement Sweep.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-103429/REQ-788-probe.sh` (about 2 s; 3 new tests plus a one-planner check).
2. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Standard review. Ask it to check by name: (a) the entry-path sweep: every code path that moves a tracked do-work record (clarify answer finishing a REQ, clarify closing a UR, the defer gate, request-state transitions, cleanup, retire) reaches `markdownlinks.PlanMoveRewrites` or the rewriter, and there is no second planner (`git grep -n "func Plan.*Rewrite\|func planLinkRewrites"`); (b) each caller's dirty-document rule is right for that caller, and the publication call in `finalizePlan` runs only for plans that move a file; (c) a clarify answer or defer gate whose linking document is dirty refuses before any file changes, with a typed finding; (d) builder D-08: the refusal text says "the transition" even from clarify / defer gate; judge whether that misleads a user (report only unless wrong); (e) the per-move cost on publication commands (test time went 22.3 s to 23.7 s).
3. Seam for REQ-789 (next member, builds on your merge): the request-state dirt rule is an inline function inside `planLinkRewrites` (about `state_plan.go:498-511`). Do not change it; just confirm in your report that the hook is where the hand-back says.
4. Lesson: only if the builder proposed a real one; family `canonical-link-outlives-its-target` lives in `_dev/primes/lessons-releases.md`.
