# REQ-791 integrator brief — run work-2026-12-04-115416

- REQ: REQ-791 (the stale-run sweep deletes the mixed runs that cleanup lists; listing and sweep share one check)
- REQ path: do-work/working/REQ-791-stale-run-sweep-deletes-mixed-runs.md
- UR: UR-209 (do-work/user-requests/UR-209/input.md; members REQ-791, REQ-792, REQ-793)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-115416/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-115416/REQ-791-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-791-stale-run-sweep-deletes-mixed-runs (base 81116ef7, RED 0c819bfd, GREEN d2bc4a44, extra subtest tip d04afa41; 3 files)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-791-stale-run-sweep-deletes-mixed-runs
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T12:00:57Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible
- Closes UR-205: NO (REQ-793 remains). Flat archive path `do-work/archive/REQ-791-stale-run-sweep-deletes-mixed-runs.md`; UR_CLOSES=0.
- Release: yes, patch. Re-read VERSION right before prep-payloads (REQ-792 releases before you).
- Members finalized before you: REQ-792 (retire refreshes lessons-index tokens). Read its integration report.. Members still in flight (claimed in do-work/working/, not set aside): REQ-793 (link refusal names each caller's retry; claimed after REQ-792 released, may be in pre-dispatch or building; it writes only its REQ file and REQ-793-* run files). Never stage those.. Never stage their files.
- Last successful integration of the run: NO. No Restatement Sweep.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-115416/REQ-791-probe.sh`.
2. NEVER run `cleanup --sweep-stale-runs` (or any cleanup without `--dry-run`) against ROOT: the mixed runs there are the maintainer's evidence and deletion is the maintainer's call after the run. You may run `cleanup --dry-run` at the merge to show what the listing now reports.
3. Builder note: only `work-2026-09-05-182000` and `-183500` are listed as stale today; `-170800` is no longer listed by the old or new binary although the REQ named it. Find out why with `cleanup --dry-run` (held? age? other rule?) and say it in your report in one line.
4. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Standard review. Ask it to check by name: (a) one shared check: the listing and the sweep call the same function to decide sweepable vs held, so the listing can never offer a run the sweep refuses (try to find a run shape where they disagree); (b) data safety: untracked files are removed only after the tracked deletions succeed and a fresh re-check passes; a refusal after the Git transaction leaves tracked deletions restorable (D-06, D-11) and the untracked files intact; (c) the entry-path sweep: `cleanup --dry-run`, `cleanup --sweep-stale-runs`, `--commit`, and direct `ApplyPlan` callers (D-13); (d) the deleted REQ-781 subtest pinned only the old bug (D-07) and no other guarantee was lost.
5. Seam: REQ-792 changed `internal/cleanup/` retire files and `internal/markdownlinks/`; this branch touches `cleanup_stale_runs.go`, `cleanup_apply.go` and their test. Expect no conflict.
6. Lesson: only if the builder proposed a real one.
