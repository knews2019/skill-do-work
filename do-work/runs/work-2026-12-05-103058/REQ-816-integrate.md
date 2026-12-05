# REQ-816 integrator brief — run work-2026-12-05-103058

- REQ: REQ-816 (delete the unused upward root search and core REQ allocator)
- REQ path: do-work/working/REQ-816-delete-unused-root-search-and-allocator.md
- UR: UR-219 (do-work/user-requests/UR-219/input.md). UR-219 has ten members: REQ-808 (another session, finalized 0.335.41) and REQ-809..816 (this run).
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-103058/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-103058). The run's gate checkout `.git/work-run-work-2026-12-05-103058/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-103058/REQ-816-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-816-delete-unused-root-search-and-allocator (base b126b7c8, tip 0c9b263e; one commit, tdd: false)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-816-delete-unused-root-search-and-allocator
- Builder: Google Gemini 4 Neon (thought level high), one plan-and-build agent.
- Dispatch instant (for the builder-work timing event): 2026-12-05T10:53:30Z. `dispatch_at` is already stamped in the REQ.
- Route: A · tdd: false · impact-negligible. No pre-flight (Route A). Read D-03/D-04 (what was deleted and what was kept: ErrRepositoryNotFound, ReservationFile, `retired_records.go`, and the DiscoverRepository retired-file refusal now pinned by a renamed test) and D-05 (`lessons-do-work-cli.md` joined the write set: two description lines).
- Closes its UR: YES (the last UR-219 member to integrate). Run the UR-closing steps the guide gives (restatement sweep, contract-regressions after the closing finalization).
- Release: yes, patch (shipped CLI Go code removed; no behavior change). Re-read VERSION right before prep-payloads; earlier members of this run release before you.
- Members finalized before you: REQ-813 (0.335.42), REQ-809 (0.335.43), REQ-810 (0.335.44), REQ-812 (0.335.45), REQ-811 (0.335.46), REQ-817 (UR-220, 0.335.47), REQ-815 (0.335.48), REQ-814 (0.335.49, `503d2ae8`); REQ-808 (another session, 0.335.41). Members still in flight: none (you are the last member of this run). Never stage their files. REQ-808 belongs to another session: never touch its files.
- Last successful integration of its UR: YES.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-816/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git commit <paths> -m ...` form when the tree may be shared); other sessions are live in this checkout.

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-103058/REQ-816-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Gemini, so use a Claude reviewer: the native Agent tool, foreground, general-purpose, no model override (one focused quick scan, Route A). Say which reviewer you used in ## Review. Ask it to check: (a) no caller of the two deleted functions remains anywhere (Go, shell, prose, the board tool); (b) every deleted test pinned only the deleted code, and any behavior of kept code that a deleted test covered is still covered (the coordinator saw the retired-file refusal kept; check the rest); (c) the two lessons-file line edits are accurate; (d) the `core-cli.md` inventory line that names the two functions (around line 817, already ticked) still reads correctly after the deletion.
4. TDD: none (tdd: false). Confirm the probe fails at the base and passes at the tip.
5. Gate: machine load from other sessions is high. Check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate. A red only on a per-file time budget is the known load flake: rerun once and record both.
6. After finalization, state the released version on the report's first line.
7. Lesson: only if the review finds a real one.
8. Product-requirements note: REQ-816 has no Known gap line in `docs/product-requirements/core-cli.md`. REQ-814's integrator already set the `core-cli` row in `docs/product-requirements/areas.md` to `covered` (its decision D-09), because no Known gap line was left. Check that row reads `covered` and that `core-cli.md` holds no open UR-219 Known gap line; change nothing there unless one is wrong.
