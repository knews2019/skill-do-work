# REQ-792 integrator brief — run work-2026-12-04-115416

- REQ: REQ-792 (retire refreshes the lessons-index tokens of satellites it rewrites, through one shared helper)
- REQ path: do-work/working/REQ-792-retire-refreshes-lessons-index-tokens.md
- UR: UR-209 (do-work/user-requests/UR-209/input.md; members REQ-791, REQ-792, REQ-793)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-115416/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-115416/REQ-792-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-792-retire-refreshes-lessons-index-tokens (base 81116ef7, RED ae738af9, GREEN tip 357c8ddb; 4 files)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-792-retire-refreshes-lessons-index-tokens
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T12:00:25Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible
- Closes UR-205: NO (REQ-791 and REQ-793 remain). Flat archive path `do-work/archive/REQ-792-retire-refreshes-lessons-index-tokens.md`; UR_CLOSES=0.
- Release: yes, patch. VERSION is 0.335.22 at run start.
- Members finalized before you: none in this run. Members still in flight (claimed in do-work/working/, not set aside): REQ-791 (stale-run sweep; its builder is still running in its own worktree; never touch its branch or working file). REQ-793 waits in do-work/queue/ behind depends_on on you.. Never stage their files.
- Last successful integration of the run: NO. No Restatement Sweep.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-115416/REQ-792-probe.sh` (about 3 s).
2. Budget: the builder reports `internal/cleanup` at 28-33 s under load, and the new test adds about 2.3 s. Read the gate's go-test budget line (per-file slowest, limit 30 s); if a cleanup test file goes over on a quiet machine, report it and judge whether the new test belongs behind the existing heavy opt-in.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Standard review. Ask it to check by name: (a) one token-refresh helper: `markdownlinks.RefreshLessonsIndexTokens` is the only copy, used by both the lifecycle path (REQ-785) and retire (`git grep -n "ceil\|+ 3) / 4\|tokens" skills/do-work/tools/do-work-cli/internal/`); (b) the entry-path sweep: every command that rewrites a lesson satellite (lifecycle transitions, clarify/defer gate via REQ-788's planner, retire, cleanup's documentation-link enrichment) refreshes the index row or is shown not to rewrite satellites; report cleanup as a gap if it rewrites without refreshing; (c) `RETIRE-LESSONS-INDEX-BLOCKED` refuses before any file changes and names the row; (d) a dirty index refuses through the transaction (D-05) and is tested.
4. Seam for REQ-793 (next on this file): the refusal string at `move_rewrites.go:97` is unchanged; the helper comment grew 2 lines. Confirm in your report.
5. Lesson: only if the builder proposed a real one.
