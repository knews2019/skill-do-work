# REQ-773 integrator brief — run work-2026-12-03-222020

- REQ: REQ-773 (addendum: cleanup leaves a missing worktree it cannot read untouched, and `worktree cleanup` removes only its own record)
- REQ path: do-work/working/REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record.md
- UR: UR-201 (do-work/user-requests/UR-201/input.md; members REQ-773 and REQ-774)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-773-handback.md (read it fully); RED output saved beside it as `REQ-773-red-output.txt`.
- Operative name / branch: worktree-agent-REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record (base 1d332332, RED 5ddb9988, tip 2c60999f)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record
- Builder: Claude Sonnet 5.5 (high), T3 delegate. The pre-dispatch plan and brief were written by Gemini 4 Neon; the builder was told to verify them against the code.
- Dispatch instant (for the builder-work timing event): 2026-12-03T23:11:20Z. `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible
- Closes UR-201: check at entry. If REQ-774 (UR-201's other member) is already archived when you finalize, this REQ closes UR-201 (UR_CLOSES=1, archive under `do-work/archive/UR-201/` per the guide). Otherwise UR_CLOSES=0 and archive flat at `do-work/archive/REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record.md`. Say which in the report.
- Release: yes, patch. Re-read VERSION right before prep-payloads (earlier members release before you; never assume a number).
- Members finalized before you: REQ-775 (0.335.6), REQ-777 (0.335.7), REQ-781 (0.335.8 at `30543008`; cleanup Pass 4 stale runs, it edited `internal/cleanup/` and `lessons-do-work-cli.md`). Set aside: none. Members building beside you: REQ-782, REQ-774, REQ-779 and possibly REQ-778; their working files and run files may be dirty; leave them alone.
- Last successful integration of the run: NO (no wave-end Restatement Sweep; the per-REQ sweep in the review still applies).
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-773-probe.sh` (about 3 s; it requires PASS on the two named tests and their subtests; the `relative-paths` subtest needs Git 2.48+ and ran on this machine's Git 2.50.1, so a skip there is a failure).
2. Merge seam: REQ-781 also changed `internal/cleanup/` (different files) and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`. The builder proposes updating the REQ-693 bullet at `lessons-do-work-cli.md:50` (around that line; it may have moved after REQ-781) at finalization: `git worktree prune` is repository-wide, so one worktree is removed with `git worktree remove -- <path>`. Edit it for truth and keep its family tag.
3. Ask the reviewer to check these by name:
   - The REQ's safe outcome is "left untouched, reported as retained". The hand-back says an unlocked `worktree-agent-*` lane in that state gets the existing consent request (D-03 of the pre-dispatch). Confirm that path never removes or prunes the worktree without `--discard-worktree` naming it, and that its branch stays protected.
   - `worktree cleanup` on a missing folder now runs `git worktree remove -- <path>` then `git branch -d`; confirm no other path in the package still runs a repository-wide `git worktree prune` (grep the package and the shipped prose).
   - Restatement sweep: the builder removed the trailing prune from `skills/do-work/actions/fan-out-reference.md` and `skills/do-work/actions/work-reference.md`; check no other shipped file still tells an agent to run `git worktree prune` after removing one worktree.
4. Builder decisions D-07 to D-09 (test fixture details) are accepted unless the review finds a problem; carry them into `## Decisions`.
