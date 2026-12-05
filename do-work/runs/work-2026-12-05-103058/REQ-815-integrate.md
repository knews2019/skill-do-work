# REQ-815 integrator brief — run work-2026-12-05-103058

- REQ: REQ-815 (stage-exact-deletion checks the path before it stages anything)
- REQ path: do-work/working/REQ-815-stage-exact-deletion-checks-before-staging.md
- UR: UR-219 (do-work/user-requests/UR-219/input.md). UR-219 has ten members: REQ-808 (another session, finalized 0.335.41) and REQ-809..816 (this run).
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-103058/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-103058). The run's gate checkout `.git/work-run-work-2026-12-05-103058/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-103058/REQ-815-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-815-stage-exact-deletion-checks-before-staging (base b126b7c8, tip 465ddac4 (RED 04a9f22b, GREEN 465ddac4))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-815-stage-exact-deletion-checks-before-staging
- Builder: OpenAI Codex gpt-6.2-sol (high), one plan-and-build agent.
- Dispatch instant (for the builder-work timing event): 2026-12-05T10:53:30Z. `dispatch_at` is already stamped in the REQ.
- Route: A · tdd: true. No pre-flight (Route A). Read D-02 (shared read-only precheck with the worktree diff's implicit index refresh disabled; nonrecursive `git rm --cached` without force for the literal deletion; existing finding codes kept).
- Closes its UR: NO (REQ-816 integrates after you and closes UR-219).
- Release: yes, patch (shipped CLI Go code). Re-read VERSION right before prep-payloads; earlier members of this run release before you.
- Members finalized before you: REQ-813 (0.335.42), REQ-809 (0.335.43), REQ-810 (0.335.44), REQ-812 (0.335.45), REQ-811 (0.335.46), REQ-817 (UR-220, 0.335.47, `6b5e5045`); REQ-808 (another session, 0.335.41). Members still in flight: REQ-814, REQ-816 (built, integrating after you in that order, one at a time). Never stage their files. REQ-808 belongs to another session: never touch its files.
- Last successful integration of its UR: NO.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-815/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git commit <paths> -m ...` form when the tree may be shared); other sessions are live in this checkout.

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-103058/REQ-815-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass. The shell case file `_dev/tests/prescribed-shell-cases/stage-exact-deletion.sh` runs under `DO_WORK_MAINTAINER_TIER=heavy`; make sure a selected lane covers it, or run it once by hand and record it.
3. Reviewer: the builder was OpenAI Codex, so use a Claude reviewer: the native Agent tool, foreground, general-purpose, no model override (one focused quick scan, Route A). Say which reviewer you used in ## Review. Ask it, by name, for the entry-path sweep (every other caller that stages a deletion: work finalization, cleanup, release staging) and to check: (a) a refused path (modified file, tracked directory, missing path, pathspec-magic literal) leaves the index byte-identical; (b) a clean tracked file still stages its deletion, and an already-staged deletion still succeeds; (c) the precheck is truly read-only (no index refresh write) and the `git rm --cached` call cannot recurse or touch other paths; (d) finding codes and exit codes are unchanged.
4. TDD: confirm the RED commit fails for the stated reason.
5. Gate: machine load from other sessions is high. Check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate. A red only on a per-file time budget is the known load flake: rerun once and record both.
6. After finalization, state the released version on the report's first line.
7. Lesson: the builder proposed one (git diff's implicit index refresh); record it only if the review confirms it and the guide allows an entry in the lessons file; otherwise name it in the report.
8. Product-requirements note: `docs/product-requirements/core-cli.md` keeps one Known gap line per open UR-219 REQ; earlier members removed theirs, so expect a trivial merge conflict there (keep only the removal of the REQ-815 line). `docs/product-requirements/areas.md` stays untouched (REQ-816, the last UR-219 member, sets the core-cli row).
