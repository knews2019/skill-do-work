# REQ-817 integrator brief — run work-2026-12-05-103058

- REQ: REQ-817 (cleanup Pass 5 never removes the worktree or deletes the branch named main)
- REQ path: do-work/working/REQ-817-cleanup-pass-5-never-removes-main.md
- UR: UR-220 (do-work/user-requests/UR-220/input.md). UR-220 has one member: REQ-817. It is an addendum to REQ-772 (archived under `do-work/archive/UR-200/`).
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-103058/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-103058). The run's gate checkout `.git/work-run-work-2026-12-05-103058/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-103058/REQ-817-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-817-cleanup-pass-5-never-removes-main (base b126b7c8, tip 0b4a56f4 (RED 9fab1854, GREEN 0b4a56f4))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-817-cleanup-pass-5-never-removes-main
- Builder: Claude Opus 5.5 (high), one plan-and-build agent.
- Dispatch instant (for the builder-work timing event): 2026-12-05T10:53:30Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · impact-critical. Pre-flight: recorded by the coordinator at the gap after REQ-809 (`advance` pre-flight against the green repository gate at `17dd008b`, exit 0, 171 s; `## Pre-Flight` appended). Read D-01 (only `main` is protected, no `origin/HEAD` lookup), D-02 (no report line for the kept tree; this departs from the capturer's note, which is not the user's words) and D-03 (the unattached-branch loop needs no check).
- Closes its UR: YES (UR-220's only member). Run the UR-closing steps the guide gives (restatement sweep, contract-regressions after the closing finalization).
- Release: yes, patch (shipped CLI Go code; a safety fix). Re-read VERSION right before prep-payloads; earlier members of this run release before you.
- Members finalized before you: REQ-813 (0.335.42), REQ-809 (0.335.43), REQ-810 (0.335.44), REQ-812 (0.335.45), REQ-811 (0.335.46, `7d3775d6`); REQ-808 (another session, 0.335.41). Members still in flight: REQ-815, REQ-814, REQ-816 (UR-219, all built, integrating after you in that order, one at a time). Never stage their files. REQ-808 belongs to another session: never touch its files.
- Last successful integration of its UR: YES.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-817/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git commit <paths> -m ...` form when the tree may be shared); other sessions are live in this checkout.

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-103058/REQ-817-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, a full standard review (Route B, impact-critical: a wrong candidate deletes the local `main` branch). Say which reviewer you used in ## Review. Ask it, by name, for the entry-path sweep (every other path in cleanup and the `worktree` commands that can remove a worktree or delete a branch ref) and to check: (a) with the primary checkout on another branch, a linked worktree on `main` is never removed and `refs/heads/main` is never deleted, on every removal path (Pass 5 candidates, the update-ref batch, any unattached-branch or prune path); (b) `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` still pins the comparison base as the primary checkout's branch; (c) `worktree cleanup`'s narrower rule (UR-200 decision D3) is unchanged; (d) whether D-02 (no report line) hides anything a user needs; report it, do not change it unless it is a real defect.
4. TDD: confirm the RED commit fails for the stated reason.
5. Gate: machine load from other sessions is high. Check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate. A red only on a per-file time budget is the known load flake: rerun once and record both.
6. After finalization, state the released version on the report's first line.
7. Lesson: the builder proposed one (`guard-on-one-entry-path`); the lessons file is over budget and `slugged: partial` (see the REQ's "Required Lessons — Dropped for Budget"). Record it only if the guide allows an entry there; otherwise name it in the report as report-only.
8. Product-requirements: REQ-817 is UR-220, not UR-219. Do not touch `docs/product-requirements/core-cli.md` Known gap lines or `areas.md` unless your REQ names them.
