Released 0.335.42 — REQ-813 (the strict version reader rejects a plus or minus sign) is finalized and archived.

- Archive: `do-work/archive/REQ-813-version-reader-rejects-signs.md` (the UR stays open). Finalization commit `e8563231` (phase cleanup_complete, no blocked paths, no reason codes).
- Commits: run artifacts `968e930d` (pre), builder merge `1cb11825` (the implementation hash; range `968e930d..1cb11825`), then the coordinator's standalone test fix `d17009ca`, merged as `7af5aff0` (`[UR-219] merge standalone test fix`). That fix is not REQ-813 work; `## Testing` names it as the gate's base repair.
- TDD: RED `60ee3ac4` fails for the stated reason (`ParseSemanticVersion("+1.0.0") accepted ...`). I re-ran it from a clean export of that commit. GREEN `0b552300` passes.
- Gate: `maintainer-verify` at `7af5aff0`, exit 0, 163 s, first run, load about 3.4. Probe passed (3 tests). `green-gate` and `run-blocked-check` are satisfied.
- Heavy lanes (planned for `968e930d..1cb11825`, drained at `7af5aff0`): do-work-cli-integrations 76 s, staged-skills 36 s, updater 70 s, installer 31 s. All executed with exit 0 and no skips. The two board lanes that only the test fix reaches were not run (D-06).
- Review: Gemini 4 Neon through a T3 delegate, a quick scan (Route A). Result: 100%, Pass. The entry-path sweep covered all three callers; queue-kanban is not affected. Findings, both report only:
  - F1: confirmed in the code. `knowledgecommands/interview_commands.go` `semverMajor` (line 1527) is a second, lenient reader, so the cross-major path of interview migration still accepts a signed major part. It predates this REQ.
  - F2: the test has no row for a part too large for an int (nit).
- Timing events: builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain). They are folded into `## Timing` (17m 56s over 7 events).
- Lesson: none. The builder proposed none, and the satellite was dropped for budget (D-02).
- Decisions: added D-06 (gate and heavy drain at `7af5aff0`; the implementation range stays at `1cb11825`; the run-artifacts commit left sibling probes uncommitted).
- Worktree and branch were removed with `worktree cleanup REQ-813`. `contract-regressions.sh` passed after finalization.
- Left dirty under ROOT, not mine: the working files of REQ-809 to REQ-812, and the sibling hand-back, probe and progress files under `do-work/runs/work-2026-12-05-103058/` (for their integrators or the coordinator). This report file is untracked, as the guide asks. The `gate-fix-browser-lane-timeout` branch and its worktree are left for the coordinator.
- Report-only discovered task: F1 above (make `semverMajor` use the shared strict reader).
