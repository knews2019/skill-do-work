# REQ-814 integrator brief — run work-2026-12-05-103058

- REQ: REQ-814 (capture-files refuses a REQ number an existing REQ or the retired list holds)
- REQ path: do-work/working/REQ-814-capture-refuses-numbers-held-by-records.md
- UR: UR-219 (do-work/user-requests/UR-219/input.md). UR-219 has ten members: REQ-808 (another session, finalized 0.335.41) and REQ-809..816 (this run).
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-103058/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-103058). The run's gate checkout `.git/work-run-work-2026-12-05-103058/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-103058/REQ-814-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-814-capture-refuses-numbers-held-by-records (base b126b7c8, tip 7fdb3549 (RED 4b989454, GREEN 7fdb3549))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-814-capture-refuses-numbers-held-by-records
- Builder: Claude Opus 5.5 (high), one plan-and-build agent.
- Dispatch instant (for the builder-work timing event): 2026-12-05T10:53:30Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true. Pre-flight: recorded by the coordinator at the gap after REQ-809 (`advance` pre-flight against the green repository gate at `17dd008b`, exit 0, 171 s; `## Pre-Flight` appended). Read the REQ's ## Decisions D-01..D-08, chiefly D-02 (the new check runs right after the reservation-marker check) and D-03 (absent `do-work/` skips the check; a non-folder `do-work` stays with CAPTURE-TOPOLOGY-UNSAFE; other discovery errors refuse CAPTURE-INSPECTION-FAILED).
- Closes its UR: NO (REQ-816 integrates after you and closes UR-219).
- Release: yes, patch (shipped CLI Go code; a new refusal on a real collision). Re-read VERSION right before prep-payloads; earlier members of this run release before you.
- Members finalized before you: REQ-813 (0.335.42), REQ-809 (0.335.43), REQ-810 (0.335.44), REQ-812 (0.335.45), REQ-811 (0.335.46), REQ-817 (UR-220, 0.335.47), REQ-815 (0.335.48, `4a9309c0`); REQ-808 (another session, 0.335.41). Members still in flight: REQ-816 (built, integrates after you and closes UR-219). Never stage their files. REQ-808 belongs to another session: never touch its files.
- Last successful integration of its UR: NO.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-814/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git commit <paths> -m ...` form when the tree may be shared); other sessions are live in this checkout.

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-103058/REQ-814-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer (one standard review, Route B). Say which reviewer you used in ## Review. Ask it, by name, for the entry-path sweep (every other path that mints a REQ number: `capture-files`, any `next-id` or allocator helper, addendum and fold paths) and to check: (a) a new REQ number held by any REQ file in queue, working, archive (flat and UR folders) or the retired list is refused CAPTURE-COLLISION, naming the holding path; (b) addenda and folds that point at an existing number are still accepted; (c) an unreadable retired list refuses instead of silently allowing; (d) the check reads one snapshot and adds no measurable cost to a capture without new REQs; (e) REQ-816 deletes an unused allocator in `internal/repositorymodel`: check nothing here relies on it.
4. TDD: confirm the RED commit fails for the stated reason (3 of 4 tests; the addendum/fold test passes on both sides by design).
5. Gate: machine load from other sessions is high. Check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate. A red only on a per-file time budget is the known load flake: rerun once and record both.
6. After finalization, state the released version on the report's first line.
7. Lesson: only if the review finds a real one.
8. Product-requirements note: `docs/product-requirements/core-cli.md` keeps one Known gap line per open UR-219 REQ; earlier members removed theirs, so expect a trivial merge conflict there (keep only the removal of the REQ-814 line). `docs/product-requirements/areas.md` stays untouched (REQ-816, the last UR-219 member, sets the core-cli row).
