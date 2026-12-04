# REQ-794 integrator brief — run work-2026-12-04-134512

- REQ: REQ-794 (lessons-index Tokens become rough order-of-magnitude estimates; the LINK-REWRITE-BLOCKED retry sentence becomes neutral)
- REQ path: do-work/working/REQ-794-lessons-index-tokens-rough-estimates.md
- UR: UR-210 (do-work/user-requests/UR-210/input.md; one member, REQ-794)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-134512/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-134512/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-134512/REQ-794-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-794-lessons-index-tokens-rough-estimates (base 48569261, RED 06b15574, GREEN tip 89c5561e; 18 files, net -335 lines)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-794-lessons-index-tokens-rough-estimates
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T13:52:11Z. `dispatch_at` and `## Pre-Flight` are already in the REQ.
- Route: B · tdd: false (deletion REQ; GREEN names the deletion surface and the kept tests, D-07) · impact: impact-rule-change · maintenance: true
- Closes UR-210: YES (its only member). UR_CLOSES=1 with UR_ID=UR-210: archive path `do-work/archive/UR-210/REQ-794-lessons-index-tokens-rough-estimates.md`. List any documents the closure rewrites in `commit_paths` when prepare names them.
- Release: yes, patch. Re-read VERSION right before prep-payloads. VERSION is 0.335.25 at run start; REQ-795 may release before you.
- Members finalized before you: none in this run. Members still in flight: REQ-795 (UR-211, validate-feedback remedy rule; its builder runs in its own worktree and writes only REQ-795-handback.md and REQ-795-progress.log in ROOT; its integrator runs after you). Never stage their files.
- Last successful integration of UR-210: YES. Run its Restatement Sweep (point 6).
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-134512/REQ-794-probe.sh`.
2. The branch edits `do-work/lessons-index.md` (D-15, allowed for this REQ only). At the merge, if main's index changed since the branch base (for example another integrator added a family), merge by hand: keep main's rows and families, take the branch's power-of-ten Tokens values and header prose. Your own lesson must not write an exact Tokens count: `helpers/add-lesson.py` leaves Tokens alone.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Standard review. Ask it to check by name: (a) deletion is complete: no `RefreshLessonsIndexTokens`, `RetryCommand`, `RETIRE-LESSONS-INDEX-BLOCKED`, or `commandName` parameter remains (`git grep -n` each over `skills/`); (b) every reader of Tokens treats it as a rough power of ten: the audit `LESSONS-INDEX-ESTIMATE-DRIFT` fires only on a 10x miss (D-02), the selection budget stays 2000 and selects the same rows (D-03), targeted entry cost is measured at selection time (D-04); (c) no prose still tells an agent to refresh Tokens after an edit (`git grep -n -i "refresh.*token\|tokens = \|(bytes+3)" skills/ _dev/primes/`); (d) the neutral sentence is the exact D-13 text, lives once, and REQ-789's count pin holds; (e) the entry-path sweep: lifecycle moves, retire, cleanup's link rewrite, clarify/defer gate and finalization all reach the one planner and none still writes the index for tokens; (f) anti-bloat: net line deletion expected, count anything added that the REQ did not name.
4. Budget: the finalization, publication and cleanup packages are slow as wholes; read the gate's per-file budget line and report any file over 30 s on a quiet machine.
5. REQ-793's lesson (family `guard-on-one-entry-path`, "a shared planner that owns a refusal sentence must take the caller's name") is reversed by this REQ (D-12): the builder's branch should edit or remove it; confirm it no longer gives the old advice.
6. Restatement Sweep (UR-210): grep shipped prose, primes and crew members for sentences that restate an exact Tokens formula or a refresh duty (`work-finalization-reference.md`, `retire.md`, `review-work.md`, `general.md` copies, `capture-reference.md`, `prime.md`, `_dev/primes/prime-releases.md`, `lessons-*.md` headers) and for the old retry wording. Fix prose that is now wrong; leave archived records and CHANGELOG history.
7. Lesson: only if the builder proposed a real one.
