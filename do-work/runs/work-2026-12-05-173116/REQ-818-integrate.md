# REQ-818 integrator brief — run work-2026-12-05-173116

- REQ: REQ-818 (browser probes check for a browser before they build their page)
- REQ path: do-work/working/REQ-818-browser-probes-check-browser-first.md
- UR: UR-221 (do-work/user-requests/UR-221/input.md). UR-221 has two members: REQ-819 (finalized 0.335.51) and REQ-818.
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-173116/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-173116). The run's gate checkout `.git/work-run-work-2026-12-05-173116/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-173116/REQ-818-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-818-browser-probes-check-browser-first (base 282f5811, tip fa4faea7; one commit, tdd: false)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-818-browser-probes-check-browser-first
- Builder: Claude Opus 5.5 (high), one plan-and-build agent.
- Dispatch instant (for the builder-work timing event): 2026-12-05T17:31:19Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: false. Pre-flight: recorded by the coordinator (`advance` pre-flight against the green repository gate at `8e69bc00`, REQ-819's merge, exit 0, 185 s; `## Pre-Flight` appended). Read D-01 (the lookup moved to the top of 26 probes instead of a helper change, so `write_set` grew to 7 test files) and D-04 (the 120 s child timeout from `d17009ca` stays; only its comment changed).
- Closes its UR: YES (the last UR-221 member). Run the UR-closing steps the guide gives (restatement sweep, contract-regressions after the closing finalization).
- Release: test-only change under `skills/do-work-board/tools/queue-kanban/`. Decide with `_dev/primes/prime-releases.md` and `_dev/primes/prime-kanban-board.md` whether it ships a release; if not, finalize without one (the helpers' NO_RELEASE path) and say why in the report.
- Members finalized before you: REQ-819 (0.335.51, `b6881b7c`). Members still in flight: none. REQ-808 and every UR-219/UR-220 record belong to the finished earlier run: never touch them.
- Last successful integration of its UR: YES.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-818/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git add -- <exact paths>` then plain `git commit` after the cached-name check; `git commit <path>` refuses an untracked file).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-173116/REQ-818-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass. Board changes select the browser lane: set QUEUE_KANBAN_BROWSER so it really runs (the builder ran 39 of 39 with Chrome 158).
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer (one standard review, Route B). Say which reviewer you used in ## Review. Ask it to check: (a) every `TestBrowserBehavior*` probe, and every other browser test that builds a page or reads the live repository, finds the browser before that work; (b) strict-lane counting is unchanged: the lane still refuses zero probes and counts each probe that ran; (c) the new source-scanning test `TestBrowserProbesLookUpTheBrowserFirst` pins a real failure and is not brittle (a probe written with a helper or a different first line); the maintainer wants focused tests, not decorative ones, so say plainly if it should go; (d) the 120 s timeout comment is accurate now.
4. TDD: none (tdd: false). Confirm the before-and-after timing in the hand-back (base 23.36 s child, 36.68 s zero-probe check; tip 0.01 s) by re-running the no-browser child once at the merge.
5. Gate: check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate.
6. After finalization, state the released version (or "no release" and why) on the report's first line.
7. Lesson: only if the review finds a real one.
