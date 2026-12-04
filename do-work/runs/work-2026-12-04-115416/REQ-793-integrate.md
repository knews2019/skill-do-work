# REQ-793 integrator brief — run work-2026-12-04-115416

- REQ: REQ-793 (the link-rewrite refusal names each caller's retry command, and stakeholder-answers Step 7 says "planned targets")
- REQ path: do-work/working/REQ-793-link-refusal-names-caller-retry.md
- UR: UR-209 (do-work/user-requests/UR-209/input.md; members REQ-791, REQ-792, REQ-793)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-115416/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-115416/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-115416/REQ-793-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-793-link-refusal-names-caller-retry (base 9247ac30, RED 21f37ad5, GREEN tip 1ad0baa6; 10 files)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-793-link-refusal-names-caller-retry
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T12:23:37Z. `dispatch_at` and `## Pre-Flight` are already in the REQ (the coordinator recorded them before dispatching you).
- Route: B · tdd: true · impact: impact-negligible (shipped CLI wording and one action sentence change)
- Closes UR-209: YES (the run's last member). UR_CLOSES=1 with UR_ID=UR-209: archive path `do-work/archive/UR-209/REQ-793-link-refusal-names-caller-retry.md`; the closure also moves REQ-791's and REQ-792's flat archive files and `input.md` into `do-work/archive/UR-209/`. The closure rewrites links to those records (REQ-785): list every document prepare names in `commit_paths`, then retry if the first prepare misses an archive-move path.
- Release: yes, patch. Re-read VERSION right before prep-payloads (REQ-792 released 0.335.23; REQ-791 releases before you).
- Members finalized before you: REQ-792 (retire refreshes lessons-index tokens, 0.335.23) and REQ-791 (stale-run sweep). Read both integration reports. Members still in flight: none. Never stage files you did not change.
- Last successful integration of the run: YES. Run the UR-209 Restatement Sweep (point 6).
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-115416/REQ-793-probe.sh` (about 4 s).
2. Seams: the branch base `9247ac30` is REQ-791's merge before its finalization, so main moved by REQ-791's finalization and release commits only. The builder found no shared file with `internal/cleanup/`. Expect a clean merge; if not, stop and report.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Standard review. Ask it to check by name: (a) the planner owns the sentence and every caller passes its own command name: `git grep -n "PlanMoveRewrites(" skills/do-work/tools/do-work-cli/` shows only the two callers, and no copy of the old "run the transition again" text survives outside archived records; (b) only the `Reason` string changed: the refusal fires on the same paths with the same finding code; (c) the finalization paths set `RetryCommand: "finalize"` and REQ-789's count pin (exactly one line with "commit or restore" and "finalize again") still holds (D-07); (d) the builder's report-only gap: `lifecycleadvance` literals keep the transition name, so a hold refusal can say "the hold-archive-collision command", which is not a CLI command. Ask the reviewer whether a hold ever moves a linked file; keep it report-only unless it is a one-line fix inside this REQ's write set (it is not, so report it).
4. TDD: RED `21f37ad5` holds only the three test files; confirm RED fails for the stated reason from the hand-back evidence or a re-run on that commit.
5. Lesson: the builder proposed one in family `guard-on-one-entry-path` (a shared planner that owns a refusal sentence must take the caller's name). That family lives in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`. Put the bullet beside that family's bullets, link the UR-209 archive path of this REQ (the closure moves the record), and refresh the `do-work/lessons-index.md` row token count. Commit the lesson and index inside your finalization's `commit_paths` (REQ-789 allows dirty documents listed there); never leave them dirty outside it, or the closure refuses.
6. Restatement Sweep (last member of UR-209): grep shipped prose and primes for sentences that restate what the three members changed, and fix or report each one that now disagrees:
   - (a) REQ-791: which stale runs `cleanup` lists and which `--sweep-stale-runs` deletes (`skills/do-work/actions/cleanup.md` and any reference file that says mixed or held runs are only listed);
   - (b) REQ-792: whether retire refreshes the lessons-index token count (`retire.md`, `do-work/lessons-index.md` header prose, `_dev/primes/lessons-releases.md` family `canonical-link-outlives-its-target`);
   - (c) REQ-793: any prose that quotes "run the transition again" or "stages only its declared paths" (archived records are history, leave them).
   Keep fixes to prose that is now wrong; report the rest in one line each.
7. Discovered Tasks: keep the builder's `lifecycleadvance` gap as report-only in your integration report. The coordinator brings it to the maintainer at run end.
