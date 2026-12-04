# REQ-803 integrator brief — run work-2026-12-04-180923

- REQ: REQ-803 (a stale restated rule found in review or in a Restatement Sweep is deleted down to a pointer to its one home, never reworded; stated once in review-work.md Step 6, Restatement Sweep item 3)
- REQ path: do-work/working/REQ-803-restated-rule-deleted-to-pointer.md
- UR: UR-215 (do-work/user-requests/UR-215/input.md; members REQ-801, REQ-802, REQ-803)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-180923/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-04-180923)
- Hand-back: do-work/runs/work-2026-12-04-180923/REQ-803-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-803-restated-rule-deleted-to-pointer (base a67a3d44, tip 5dad4f78; 1 commit, 3 files, one line each (169 words removed, 62 added))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-803-restated-rule-deleted-to-pointer
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-04T18:09:40Z. `dispatch_at` is already stamped in the REQ.
- Route: A (prose only; no pre-flight, by design) · tdd: false. Builder decisions D-01 to D-06 are in the REQ; D-02 (item 3 routes like any other finding, Step 10), D-03 (work-review-reference.md line is now a pointer), D-04 (fan-out-reference.md cut also drops a wrong work.md Step 7 citation), D-05 (the probe skips CHANGELOG.md).
- Closes UR-215: NO (REQ-801 and REQ-802 integrate after you; the last of them closes it). Flat archive path `do-work/archive/REQ-803-restated-rule-deleted-to-pointer.md`; UR_CLOSES=0.
- Release: yes, patch (shipped action prose changes). Re-read VERSION right before prep-payloads; other members of this run may release before you.
- Members finalized before you: none in this run (the run's earlier releases today ended at 0.335.31). Members still in flight: REQ-801 (handed back; its integrator runs after you), REQ-802 and REQ-804 (UR-216, report gallery; its own UR): their plan-and-build agents may still run. They write only their own REQ files, RUN/REQ-<id>-* files and their worktrees, and may record pre-flight through advance, which rewrites do-work/working/baseline.json, inside the mkdir lock RUN/preflight.lock. Wrap each of YOUR advance calls in it: `until mkdir do-work/runs/work-2026-12-04-180923/preflight.lock 2>/dev/null; do sleep 5; done; <advance ...>; rmdir do-work/runs/work-2026-12-04-180923/preflight.lock` (always remove it, even on failure; never hold it across a gate wait). Never stage their files.
- Last successful integration of UR-215: NO (the last of REQ-801/REQ-802 runs the sweep). No Restatement Sweep.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-04-180923/REQ-803-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, one focused review. Route A quick scan, plus: (a) the rule is stated once and extends the existing REQ-787 item, with no second rule; (b) each cut copy now points to the one home and no meaning was lost (compare each removed sentence with what remains); (c) the D-04 citation removal is right (check work.md Step 7); (d) no other shipped file restates the rule (`git grep -n -i "never reword\|reword" skills/`); (e) files got shorter.
4. Lesson: only if the builder proposed a real one.
