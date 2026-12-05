# REQ-812 integrator brief — run work-2026-12-05-103058

- REQ: REQ-812 (the not-a-Git-repository finding names no placeholder command)
- REQ path: do-work/working/REQ-812-not-git-finding-names-no-placeholder.md
- UR: UR-219 (do-work/user-requests/UR-219/input.md). UR-219 has ten members: REQ-808 (another session, finalized 0.335.41) and REQ-809..816 (this run).
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-103058/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-103058). The run's gate checkout `.git/work-run-work-2026-12-05-103058/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-103058/REQ-812-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-812-not-git-finding-names-no-placeholder (base 010bab90, tip e31b80a8 (RED 05d77698, GREEN e31b80a8))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-812-not-git-finding-names-no-placeholder
- Builder: OpenAI Codex gpt-6.2-sol (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-05T10:32:47Z. `dispatch_at` is already stamped in the REQ.
- Route: A (no pre-flight, by design) · tdd: true. Read D-01 (the probe names TestEveryRemediationNamesTheRunningCommandWithoutPlaceholders and TestEveryDeclaredFailureKindProducesACompleteFinding) and D-02 (the existing cleanup assertion in `cleanup_apply_test.go` now expects an empty next argv). The GREEN commit also edits `docs/product-requirements/core-cli.md` (removes the REQ-812 Known gap line).
- Closes its UR: NO (other UR-219 members are still open).
- Release: yes, patch (shipped CLI Go code). Re-read VERSION right before prep-payloads; REQ-808 (0.335.41) and REQ-813 (0.335.42) already released; earlier members of this run release before you.
- Members finalized before you: REQ-813 (0.335.42), REQ-809 (0.335.43), REQ-810 (0.335.44, `6ddda3c2`); REQ-808 (another session, 0.335.41). Members still in flight: REQ-811, REQ-817, REQ-815, REQ-814, REQ-816 (all built, integrating after you in that order, one at a time). Never stage their files. REQ-808 belongs to another session: never touch its files.
- Last successful integration of its UR: NO.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-812/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git commit <paths> -m ...` form when the tree may be shared); other sessions are live in this checkout.

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-05-103058/REQ-812-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was OpenAI Codex, so use a Claude reviewer: the native Agent tool, foreground, general-purpose, no model override (one focused quick scan, Route A). Say which reviewer you used in ## Review. Ask it, by name, for the entry-path sweep (every other caller or entry path that reaches the same behavior) and to check: (a) the not-a-Git-repository finding now carries an empty next_argv and plain rerun guidance, and every caller that renders or replays next_argv (cleanup, finalization, recover, any `next_just_recipe` builder) copes with an empty list without printing a broken command; (b) no other declared failure kind still carries an angle-bracket placeholder in next_argv or verification_argv; (c) the verification argv `git rev-parse --show-toplevel` is exact; (d) the cleanup test change matches the new contract and hides no regression.
4. TDD: confirm the RED commit fails for the stated reason.
5. Gate: machine load from other sessions is high. Check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate. A red only on a per-file time budget is the known load flake: rerun once and record both.
6. After finalization, state the released version on the report's first line.
7. Lesson: only if the review finds a real one.
8. Product-requirements note: `docs/product-requirements/core-cli.md` keeps one Known gap line per open UR-219 REQ; earlier members removed theirs, so expect a trivial merge conflict there. `docs/product-requirements/areas.md` stays untouched (the last UR-219 member to remove a Known gap line sets the core-cli row).
9. Gate base repair: main carries a standalone test fix (branch `gate-fix-browser-lane-timeout`, merged before you) for the pre-existing TestLegacyStrictEntryPointsRejectZeroProbes/browser timeout; it is not your REQ's work.

