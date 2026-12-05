# REQ-813 integrator brief — run work-2026-12-05-103058

- REQ: REQ-813 (the strict version reader rejects a plus or minus sign)
- REQ path: do-work/working/REQ-813-version-reader-rejects-signs.md
- UR: UR-219 (do-work/user-requests/UR-219/input.md). UR-219 has ten members: REQ-808 (another session) and REQ-809..816 (this run).
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-103058/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-103058). The run's gate checkout `.git/work-run-work-2026-12-05-103058/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-103058/REQ-813-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-813-version-reader-rejects-signs (base 010bab90, tip 0b552300 (RED 60ee3ac4, GREEN 0b552300))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-813-version-reader-rejects-signs
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-05T10:32:48Z. `dispatch_at` is already stamped in the REQ.
- Route: A (no pre-flight, by design) · tdd: true. Read D-01 to D-05 in the REQ: D-04 (the GREEN probe also passes at base, because the new rows exist only from RED on; the RED commit is the TDD proof) and D-05 (`docs/product-requirements/core-cli.md` joined write_set: the GREEN commit deletes the REQ-813 Known gap line) matter to you.
- Closes its UR: NO (other UR-219 members are still open).
- Release: yes, patch (shipped CLI Go code). Re-read VERSION right before prep-payloads; another session (REQ-808) and earlier members of this run may release before you.
- Members finalized before you: none in this run (REQ-808, another session, may finalize before you). Members still in flight: REQ-809, REQ-810, REQ-811, REQ-812 (building); REQ-814..817 queued members. Never stage their files. REQ-808 belongs to another session: never touch its files.
- Last successful integration of its UR: NO.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-813/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git commit <paths> -m ...` form when the tree may be shared); other sessions are live in this checkout.

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-103058/REQ-813-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer (one focused quick scan, Route A). Ask it, by name, for the entry-path sweep (every other caller or entry path that reaches the same behavior) and to check: (a) every version part is checked for ASCII digits before strconv.Atoi, so `+1.0.0`, `-0.0.0` and `1.+0.0` are refused; (b) a part too large for an int is still refused; (c) the removed negative check was really dead; (d) every caller of the version reader (publication, knowledgecommands and any other) gets the stricter answer and none relied on a sign; (e) the core-cli.md Known gap line removal matches the change.
4. TDD: confirm the RED commit fails for the stated reason.
5. Gate: machine load from other sessions is high. Check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate. A red only on a per-file time budget is the known load flake: rerun once and record both.
6. After finalization, state the released version on the report's first line.
7. Lesson: only if the review finds a real one.
8. Product-requirements note: `docs/product-requirements/core-cli.md` keeps one Known gap line per open UR-219 REQ; `docs/product-requirements/areas.md` stays untouched here (the last UR-219 member to remove a Known gap line sets the core-cli row). Other members also delete lines in core-cli.md, so a later merge there may need a trivial conflict fix.

