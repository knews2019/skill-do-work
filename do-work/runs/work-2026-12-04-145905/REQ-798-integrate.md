# REQ-798 integrator brief — run work-2026-12-04-145905

- REQ: REQ-798 (report-only findings offered to the user default to "fix none"; "remove the rule that causes it" is offered when one small rule has spread into a third caller; stated once in review-work.md Step 10)
- REQ path: do-work/working/REQ-798-report-only-findings-default-fix-none.md
- UR: UR-214 (do-work/user-requests/UR-214/input.md; members REQ-798, REQ-799, REQ-800)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-145905/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-145905/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-145905/REQ-798-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-798-report-only-findings-default-fix-none (base e725151d, tip 794cac66; 1 commit, 1 file, 1 line changed)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-798-report-only-findings-default-fix-none
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-04T15:25:27Z. `dispatch_at` is already stamped in the REQ.
- Route: A (prose only; no pre-flight, by design) · tdd: false. Builder decisions D-01 to D-04 are in the REQ.
- Closes UR-214: NO (REQ-799 and REQ-800 remain). Flat archive path `do-work/archive/REQ-798-report-only-findings-default-fix-none.md`; UR_CLOSES=0.
- Release: yes, patch (a shipped action changes). VERSION is 0.335.28 now. Re-read VERSION right before prep-payloads; other members of this run may release before you.
- Members finalized before you: REQ-796 (0.335.28, closed UR-212). Members still in flight: REQ-797, REQ-799, REQ-800: their plan-and-build agents are still running; they write only their own REQ files, RUN/REQ-<id>-* files and their worktrees, and they record pre-flight through `advance` inside the lock `RUN/preflight.lock` (a mkdir lock). Pre-flight rewrites `do-work/working/baseline.json`, so wrap each of YOUR advance calls in the same lock: `until mkdir do-work/runs/work-2026-12-04-145905/preflight.lock 2>/dev/null; do sleep 5; done; <advance ...>; rmdir do-work/runs/work-2026-12-04-145905/preflight.lock` (always remove it, even on failure; never hold it across the gate wait loop longer than the advance itself). Never stage their files.
- Last successful integration of UR-214: NO. No Restatement Sweep.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-04-145905/REQ-798-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, one focused review. Route A quick scan, plus: (a) the rule is stated once, as a condition, and routing is unchanged; (b) no other shipped action restates a conflicting default for offering findings (`git grep -n -i "report-only\|report only" skills/`); (c) the wording is plain and the file is not longer.
4. Lesson: none proposed.
