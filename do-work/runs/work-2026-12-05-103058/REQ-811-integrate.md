# REQ-811 integrator brief — run work-2026-12-05-103058

- REQ: REQ-811 (audit-archive-timestamps report-only run exits non-zero when a value cannot be repaired)
- REQ path: do-work/working/REQ-811-audit-archive-timestamps-report-only-exits-nonzero.md
- UR: UR-219 (do-work/user-requests/UR-219/input.md). UR-219 has ten members: REQ-808 (another session, finalized 0.335.41) and REQ-809..816 (this run).
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-103058/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-103058). The run's gate checkout `.git/work-run-work-2026-12-05-103058/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-103058/REQ-811-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-811-audit-archive-timestamps-report-only-exits-nonzero (base 010bab90, tip 0f35f722 (RED f285344d, GREEN 0f35f722))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-811-audit-archive-timestamps-report-only-exits-nonzero
- Builder: Claude Opus 5.5 (high), one plan-and-build agent.
- Dispatch instant (for the builder-work timing event): 2026-12-05T10:32:47Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true. Pre-flight: recorded by the coordinator at the gap after REQ-813 (`advance` pre-flight against the green repository gate at `7af5aff0`, exit 0, 163 s; `## Pre-Flight` appended). Read D-01 (narrow the report-only override with the predicate `--fix` already uses; text unchanged), D-02 (`--dry-run` report-only path out of scope), D-05/D-06 (pre-flight probe names one test).
- Closes its UR: NO (other UR-219 members are still open).
- Release: yes, patch (shipped CLI Go code; an exit-status fix). Re-read VERSION right before prep-payloads; earlier members of this run release before you.
- Members finalized before you: REQ-813 (0.335.42), REQ-809 (0.335.43), REQ-810 (0.335.44, merged; it also edits `corehelpers/commands.go`), REQ-812 (0.335.45, `8dd20e80`); REQ-808 (another session, 0.335.41). Members still in flight: REQ-817, REQ-815, REQ-814, REQ-816 (all built, integrating after you in that order, one at a time). Never stage their files. REQ-808 belongs to another session: never touch its files.
- Last successful integration of its UR: NO.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-811/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git commit <paths> -m ...` form when the tree may be shared); other sessions are live in this checkout.

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-103058/REQ-811-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass. The changed shell case file `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` runs under `DO_WORK_MAINTAINER_TIER=heavy`; make sure the selected lanes cover it, or run that file once by hand and record it.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer (one standard review, Route B). Say which reviewer you used in ## Review. Ask it, by name, for the entry-path sweep (every other caller or entry path that reaches the same behavior) and to check: (a) report-only exits 1 exactly when `FAILED to repair` is printed, and `--fix` behavior is unchanged; (b) a permanently refused value and a clean archive still exit 0; (c) `hasActionableTimestampRefusal` means the same thing on both paths; (d) REQ-810 (already merged) also edited `corehelpers/commands.go` (the `now` command): check the merged file has no conflict leftovers and both changes survive.
4. TDD: confirm the RED commit fails for the stated reason.
5. Gate: machine load from other sessions is high. Check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate. A red only on a per-file time budget is the known load flake: rerun once and record both.
6. After finalization, state the released version on the report's first line.
7. Lesson: only if the review finds a real one.
8. Product-requirements note: `docs/product-requirements/core-cli.md` keeps one Known gap line per open UR-219 REQ; earlier members removed theirs, so expect a trivial merge conflict there. `docs/product-requirements/areas.md` stays untouched (the last UR-219 member to remove a Known gap line sets the core-cli row).
