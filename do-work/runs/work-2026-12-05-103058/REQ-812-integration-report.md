# REQ-812 integration report — released 0.335.45

REQ-812 (the not-a-Git-repository finding names no placeholder command) is done and released as **0.335.45**.

- Archive: `do-work/archive/REQ-812-not-git-finding-names-no-placeholder.md`
- Commits: run artifacts `dbdf0bae` (pre), merge `641ab817af8f35fba2f78cd7be160d496ca86724` (no conflicts; `core-cli.md` auto-merged), finalization `8dd20e805977f2989d0cd2258efb9dea110b36bc` (phase `cleanup_complete`, no blocked paths, no reason codes).
- TDD: RED `05d77698` re-run by the integrator on an extracted tree; both probe tests fail for the stated reason (`<git-repository>` placeholder, populated next argv, old stop reason). Pass at GREEN and at the merge.
- Gate: `GATE-EXIT=0 WALL=165s` at the merge, first run (load about 5). Probe `REQ-812-probe.sh` passed via `advance`; green-gate record written.
- Review: Claude reviewer (native Agent tool, general-purpose, foreground; builder was OpenAI Codex). 95%, Approve. Entry-path sweep covered all 14 `BuildCommandResult` callers and the JSON and text renderers: an empty `next_argv` prints no broken command. Findings, all verified and report only: M1 pre-existing `requeststate/state_apply.go:138-141` adds a same-command `just` recipe to every lifecycle finding; M2 cleanup test row does not pin the stop reason; N1 placeholder regex catches whole tokens only (no embedded ones exist); N2 `<count>` tokens in the advance estimate argv are out of scope.
- Heavy lanes (all executed, exit 0, at `641ab817`): `do-work-cli-integrations` 79 s, `staged-skills` 32 s, `updater` 70 s, `installer` 31 s. I read the wrong JSON key first and drained the first two lanes, then ran `updater` and `installer` in a second drain.
- Timing events: builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain); folded into `## Timing` (55m 47s observed).
- Lesson: none to the satellite (builder proposed none; review found none). `contract-regressions.sh` passed after finalization.
- Cleanup: builder worktree removed, branch `worktree-agent-REQ-812-not-git-finding-names-no-placeholder` deleted (was `e31b80a8`).
- Left dirty, not mine: sibling working REQs 811, 814, 815, 816, 817, `do-work/working/baseline.json`, and the sibling run files under the run folder. This report is untracked for the coordinator to commit.
- Discovered tasks: none. Product rule: the REQ-812 Known gap line is gone from `core-cli.md`; `areas.md` untouched (other UR-219 gaps remain).
