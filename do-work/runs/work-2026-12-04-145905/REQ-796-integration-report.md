REQ-796 (board verify warns once when claims exist and nothing has finished for 2 hours; a single claim is reported only after 8 hours; the status guide drops the number) is completed and released as **0.335.28**. It closed UR-212.

- **Archive:** `do-work/archive/UR-212/REQ-796-board-verify-warns-on-finish-gap.md`.
- **Commits:** run artifacts `3a9b4164` (pre), merge `166aaa2e4e9a6aae95998b2dae18447db2f2c62d` (clean, no seams), finalization `aae490ce` (`cleanup_complete`, no blocked paths or reason codes, first try; the UR-212 closure needed no extra commit paths).
- **Qualify:** qualify and scope-drift satisfied on the first call (4 declared = 4 touched, +182/-10). RED `7976f4c5` held tests only.
- **Gate:** exit 0, 202 s, first run, load 3.89. No file over 30 s (slowest: do-work-cli `run_scope_capacity_test.go` 29.99 s, close to the budget; queue-kanban `strict_behavior_regression_test.go` 28.61 s). The probe passed 4/4 through `advance`, which recorded the green gate.
- **Review:** Gemini 4 Neon (high), standard review, 97%, Approve. Checks (a) to (g), the entry-path sweep and anti-bloat passed. F1 (verified): when every claim stamp is unusable, the clock falls back to the newest completion. Kept as report only (D-10), because each broken stamp already has its own finding.
- **Heavy lanes (executed, exit 0, no skips):** queue-kanban-javascript 12 s, queue-kanban-browser 115 s, staged-skills 57 s.
- **Lesson:** one bullet in `lessons-do-kanban.md`, new family `threshold-names-its-source`. The index row gained the family, and Tokens stays 10,000. `contract-regressions.sh` passed after finalization with no hand fix.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain). `## Timing` is folded (15m 29s).
- **Cleanup:** worktree removed; branch deleted with `-d` (was `58d5a77e`).
- **Left dirty (not mine to commit):** three untracked inbox suggestion files (the 2026-12-03 one, plus two 2026-12-04 gallery suggestions that appeared during the run). Also `REQ-796-progress.log`: its last lines came after finalization, so the coordinator's checkpoint should commit them. This report is untracked by design.

**Acceptance check (UR-212):** a scratch copy of the package ran both states. 13:50 state: 3 findings, the claim lines for A (17h26m) and B (14h33m) at threshold 8h0m, plus "6 requests claimed, none finished for 2h24m (threshold 2h0m) — reported, not judged stalled". 09:47 state: only the A (13h22m) and B (10h30m) lines, and no run-level line. The status-guide grep prints nothing.

**Restatement Sweep (UR-212):** the reviewer and I each grepped `skills/`, `docs/` and `_dev/primes/` for "3 hours", "3h0m", "takeover threshold" and Crash Recovery hour claims. No shipped prose is stale. `status.md` already said "the board's stale-claim threshold". The two verify.go comments that point at the threshold comment still read true. KB and ADR records that mention the old 3-hour value describe history, so I left them unchanged, together with CHANGELOG history.

**Discovered tasks:** none.
