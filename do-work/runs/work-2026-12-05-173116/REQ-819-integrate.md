# REQ-819 integrator brief — run work-2026-12-05-173116

- REQ: REQ-819 (defer-gate refuses a repair id held at any digit width, and the unused reservation snapshot goes)
- REQ path: do-work/working/REQ-819-defer-gate-held-ids-and-dead-reservation-snapshot.md
- UR: UR-221 (do-work/user-requests/UR-221/input.md). UR-221 has two members: REQ-818 (still building) and REQ-819.
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-173116/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-173116). The run's gate checkout `.git/work-run-work-2026-12-05-173116/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-173116/REQ-819-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-819-defer-gate-held-ids-and-dead-reservation-snapshot (base 282f5811, tip 89908293 (RED c22e415c, GREEN 89908293))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-819-defer-gate-held-ids-and-dead-reservation-snapshot
- Builder: OpenAI Codex gpt-6.2-sol (high), one plan-and-build agent.
- Dispatch instant (for the builder-work timing event): 2026-12-05T17:31:19Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true. Pre-flight: recorded by the coordinator (`advance` pre-flight against the green repository gate at `79ebd4c1`, exit 0, 188 s; `## Pre-Flight` appended). Read D-02 (discovery still walks `do-work/.req-reservations/` so doctor reports nested REQ-shaped stray files; only the reservation projection was deleted) and D-03 (fixture shape).
- Closes its UR: NO (REQ-818 integrates after you and closes UR-221).
- Release: yes, patch (shipped CLI Go code). Re-read VERSION right before prep-payloads.
- Members finalized before you: none in this run. Members still in flight: REQ-818 (builder in its own worktree; it writes only its own working REQ file and RUN/REQ-818-* files). Never stage its files.
- Last successful integration of its UR: NO.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-819/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git add -- <exact paths>` then plain `git commit` after the cached-name check; `git commit <path>` refuses an untracked file); other sessions are live in this checkout.

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-173116/REQ-819-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was OpenAI Codex, so use a Claude reviewer: the native Agent tool, foreground, general-purpose, no model override (one standard review, Route B). Say which reviewer you used in ## Review. Ask it, by name, for the entry-path sweep (every path that mints or checks a REQ number: `capture-files`, `defer-gate` create and replay modes, the board's `next-req`) and to check: (a) `defer-gate` create mode refuses DEFER-GATE-REPAIR-COLLISION when any REQ file holds the repair's number at any width, by filename or frontmatter id, naming every holding path; (b) replay mode and the existing reservation, retired-list and destination checks behave as before; (c) the deleted projection had no reader left (Go, shell, prose, the board tool) and doctor still reports a nested REQ-shaped stray file under `do-work/.req-reservations/` (D-02); (d) the `core-cli.md` discovery and ordering edits match the code; (e) finding codes and exit codes are unchanged.
4. TDD: confirm the RED commit fails for the stated reason.
5. Gate: check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate. A red only on a per-file time budget is the known load flake: rerun once and record both.
6. After finalization, state the released version on the report's first line.
7. Lesson: the builder proposed one (trace the traversal a projection enabled before deleting it); record it only if the review confirms it and the guide allows an entry in the lessons file; otherwise name it in the report.
