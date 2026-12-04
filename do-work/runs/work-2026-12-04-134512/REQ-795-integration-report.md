REQ-795 (addendum to REQ-774: the feedback-triage remedy rule is stated once in `validate-feedback.md`, without "never the mechanism") is completed and released as **0.335.27**. It closed UR-211.

- **Archive:** `do-work/archive/UR-211/REQ-795-addendum-triage-remedy-rule-stated-once.md`.
- **Commits:** run artifacts `89219b05` (pre), merge `c465da5d4676b3f1086a1e371db674eaf1094ee4` (clean, no seams; main had not changed the file since base 7e583656), finalization `703913e5` (`cleanup_complete`, no blocked paths or reason codes, first try; UR-211 closure needed no extra commit paths).
- **Qualify:** satisfied on the first call. Route A, one file, +3/-6, 199 to 196 lines. The REQ-773 cleanup tests are untouched (D-07).
- **Gate:** exit 0, 171 s, first run, load 3.55. No file over 30 s (slowest: queue-kanban `strict_behavior_regression_test.go` 23.63 s, do-work-cli `report_second_opinion_test.go` 21.97 s). The probe passed 13/13 through `advance`, which recorded the green gate.
- **Review:** Gemini 4 Neon (high), quick scan, 100%, Approve. Checks (a) to (f), entry-path sweep and anti-bloat passed. No findings.
- **Heavy lanes (executed, exit 0, no skips):** staged-skills 37 s (the only selected lane).
- **Lesson:** none. The builder proposed none.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain). `## Timing` is folded (27m 16s). The gate event ends about one minute after the gate itself, because the CLI has no end-time option.
- **Cleanup:** worktree removed; branch deleted with `-d` (was `89b4abda`). `contract-regressions.sh` passed after finalization with no hand fix.
- **Left dirty (not mine to commit):** the inbox suggestion file. Also `REQ-795-progress.log`: its last two lines (the contract check) came after finalization, so the coordinator's checkpoint should commit them. This report is untracked by design.

**Restatement Sweep (UR-211):** the reviewer and I each grepped the whole tree outside `do-work/` and CHANGELOG files for "safe outcome", "never the mechanism", "other mode or configuration", "condition it applies to" and "each other mode", plus remedy mentions in `_dev/primes/` (including `lessons-action-files.md`), toolbox docs and `docs/`. The only hits are `validate-feedback.md` lines 91 and 136, and both are correct. No stale restatement, so nothing was changed. CHANGELOG history (0.335.11) and archived records were left unchanged.

**Discovered tasks:** none.
