# REQ-817 integration report (cleanup Pass 5 never removes the worktree or deletes the branch named main)

Released 0.335.47. Archive: `do-work/archive/UR-220/REQ-817-cleanup-pass-5-never-removes-main.md`. UR-220 closed (its only member).

- Merges (pre `b4be6bcf`): `bff0f5d4` (builder RED `9fab1854`, GREEN `0b4a56f4`), then `e2390538` (review fix `96302872`). Finalization commit `6b5e5045` (single commit, no metadata commit).
- RED confirmed by the integrator: `9fab1854` fails with "Pass 5 removed the main worktree", the stated reason.
- Gate: exit 0 at `bff0f5d4` (150 s) and at `e2390538` (169 s); probe "2 tests passed" at both.
- Heavy lanes (selected by the planner, all executed, exit 0) at `e2390538`: do-work-cli-integrations 90 s, staged-skills 38 s, updater 76 s, installer 36 s. First drain at `bff0f5d4` also green (102/38/77/39 s).
- Review: Gemini 4 Neon (high) via delegate_task, 98%, Approve. Entry-path sweep clean: `cleanupCandidates` is the only producer of removals; `worktree cleanup` (UR-200 D3) unchanged; D-02 sound; anti-bloat 0.
  - F1 fixed (D-07): `skills/do-work/actions/cleanup.md` and `skills/do-work/docs/cleanup-guide.md` now name `main` among Pass 5's protections (restatement sweep). Re-merged, re-gated, re-drained.
  - F2 rejected (D-08): asserting zero findings would pin output the REQ does not own -> report only.
- Lesson: recorded (D-06) in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, family `guard-on-one-entry-path`, next to its siblings; lessons-index row unchanged (family already listed, Tokens still 10,000). `contract-regressions.sh` passed after finalization.
- Timing events: builder-work, handback-merge, verification-gate x4 (two gates, two drains), review; folded into `## Timing`.
- Cleanup: `worktree cleanup REQ-817` succeeded; worktree and branch `worktree-agent-REQ-817-cleanup-pass-5-never-removes-main` removed.
- Left dirty under ROOT, not mine: `do-work/working/REQ-814/815/816-*.md` and `do-work/working/baseline.json` (siblings and coordinator). This report is untracked for the coordinator.
- Discovered tasks: none. Report-only: F2.
