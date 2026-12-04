# REQ-799 integrator brief — run work-2026-12-04-145905

- REQ: REQ-799 (one shared, tracked folder `_dev/coordinated-runs/` of coordinator guides, helpers and dispatch prompts with no run name inside; per-run facts live only in each REQ's brief)
- REQ path: do-work/working/REQ-799-shared-coordinator-guide-folder.md
- UR: UR-214 (do-work/user-requests/UR-214/input.md; members REQ-798, REQ-799, REQ-800)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-145905/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-145905/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-145905/REQ-799-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-799-shared-coordinator-guide-folder (base e725151d, tip a0fd3db4; 1 commit, 14 paths: 4 guides, 9 helpers, one pointer sentence in CLAUDE.md)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-799-shared-coordinator-guide-folder
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-04T15:25:27Z. `dispatch_at` is already stamped in the REQ.
- Route: A (maintainer-run material; no pre-flight, by design) · tdd: false. Builder decisions D-01 to D-10 are in the REQ; D-03 (gate.sh and heavy.sh take the run id first) and D-07 (the backtick-trap note stays until REQ-800 ships) matter to you.
- Closes UR-214: NO (REQ-800 integrates after you and closes it). Flat archive path `do-work/archive/REQ-799-shared-coordinator-guide-folder.md`; UR_CLOSES=0.
- Release: no: nothing shipped changes (only `_dev/` and the maintainer-only CLAUDE.md), so finalize with `NO_RELEASE=1` as the guide describes. Re-read VERSION right before prep-payloads; other members of this run may release before you.
- Members finalized before you: REQ-796 (0.335.28, closed UR-212), REQ-798 (0.335.29; UR-214, flat archive). Read REQ-798's integration report. Members still in flight: REQ-800 (handed back; its integrator runs after you) and REQ-797 (its plan-and-build agent still runs: it writes only its REQ file, RUN/REQ-797-* files and its worktree, and may record pre-flight through advance, which rewrites do-work/working/baseline.json, inside the mkdir lock RUN/preflight.lock: wrap each of YOUR advance calls in it: `until mkdir do-work/runs/work-2026-12-04-145905/preflight.lock 2>/dev/null; do sleep 5; done; <advance ...>; rmdir do-work/runs/work-2026-12-04-145905/preflight.lock` (always remove it, even on failure)). Never stage their files.
- Last successful integration of UR-214: NO (REQ-800 runs the sweep). No Restatement Sweep.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-04-145905/REQ-799-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, one focused review. Route A quick scan, plus: (a) no run name, member list, version or REQ-specific line remains in `_dev/coordinated-runs/` (`git grep -n "work-2026\|REQ-7\|REQ-8\|0\.335" _dev/coordinated-runs/`); (b) the helpers take the run id as an argument and fail with a usage line without it; (c) the guides still carry every rule the run-5 copies held (compare with do-work/runs/work-2026-12-04-145905/); (d) nothing shipped under skills/ changed and CLAUDE.md gained only the one pointer; (e) anti-bloat: no setup script, total lines no larger than one run's copy.
4. D-07: if REQ-800 (the backtick-path rule) has already released (it has not: it integrates after you) when you merge, delete the two backtick-trap sentences (PREDISPATCH-GUIDE.md step 6, INTEGRATOR-GUIDE.md section 4) in the shared folder as part of your merge and record it; otherwise leave them for REQ-800's integrator.
5. Do not change any existing do-work/runs/ folder. Lesson: only if the builder proposed one.
