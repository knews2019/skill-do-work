# REQ-796 integrator brief — run work-2026-12-04-145905

- REQ: REQ-796 (board verify warns once when requests are claimed and nothing has finished for about 2 hours; a single claim is reported only after about 8 hours; the status guide label drops the number)
- REQ path: do-work/working/REQ-796-board-verify-warns-on-finish-gap.md
- UR: UR-212 (do-work/user-requests/UR-212/input.md; one member, REQ-796). Requested by the maintainer's consumer-repo session; the maintainer decisions in the UR are final (full scope C1 + C2 + C3, approximate numbers, reports only, no liveness test).
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-145905/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-145905/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-145905/REQ-796-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-796-board-verify-warns-on-finish-gap (base 6a555526, RED 7976f4c5, GREEN tip 58d5a77e)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-796-board-verify-warns-on-finish-gap
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it also recorded pre-flight).
- Dispatch instant (for the builder-work timing event): 2026-12-04T14:59:28Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible. Pre-flight recorded by the plan-and-build agent at gate c465da5d. Builder decisions to read: D-01 (run-level finding has no subject; panel shows the category), D-02 (bad claim stamps ignored for the gap), D-04 (exact 2h and 8h), D-06 (three tests re-aged to staleClaimThreshold + 1h), D-09 (tests match the category string claims-without-recent-finish)
- Closes UR-212: YES (its only member). UR_CLOSES=1 with UR_ID=UR-212: archive path `do-work/archive/UR-212/REQ-796-board-verify-warns-on-finish-gap.md`. List any documents the closure rewrites in `commit_paths` when prepare names them.
- Release: yes, patch. VERSION is 0.335.27 at run start; re-read it right before prep-payloads. The board has no version of its own: the root and suite CHANGELOG plus the suite version carry the release; never commit the board binary or build/ outputs.
- Members finalized before you: none. Members still in flight: none.
- Last successful integration of UR-212: YES. Run its Restatement Sweep (point 4).
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-04-145905/REQ-796-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects (board changes may select browser lanes; `helpers/heavy.sh` sets the browser variable; a skip is not a pass). Add none on your own.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, one focused review, not a long one. Ask it to check by name: (a) the finish-gap rule matches the UR exactly: no finding with no claim; clock start = the later of the newest completion among completed tickets in RecentlyDone (cancelled excluded) and the oldest claimed_at; one finding at most; the detail and remedy wording; (b) the four tests T1 to T4 exist, pass, and pin the cases the UR names (healthy day, morning after a quiet night, no claims, real gap with two old claims); (c) staleClaimThreshold is about 8 hours, its comment no longer claims to mirror a Crash Recovery time, and the three tests that pinned 3 hours were updated deliberately; (d) nothing decides liveness or authorizes recovery: both findings only report, exit codes unchanged, `stale_claim_threshold_minutes` in open-work JSON still reads the constant, and do-work status class C7 follows it; (e) the entry-path sweep: every caller of the verify findings (verify command, generate/board HTML, open-work JSON, runstatus C7) shows the new behaviour consistently; (f) anti-bloat: no config flag, no new status class, no new JSON key.
4. Restatement Sweep (UR-212): grep shipped prose, docs and primes for the old "3 hours" / "3h0m" stale-claim number and for any sentence saying the threshold mirrors a Crash Recovery takeover time (`git grep -n -i "3 hours\|3h0m\|takeover threshold" skills/ docs/ _dev/primes/`). Fix prose that is now wrong; leave CHANGELOG history and archived records.
5. Acceptance check from the UR: run `verify` against fixtures matching the 13:50 and 09:47 states if the builder's tests do not already cover them, and quote the result in your report.
6. Lesson: only if the builder proposed a real one (board lessons go to `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md`; leave the index Tokens cell alone).
