REQ-794 (lessons-index Tokens become rough power-of-ten estimates; LINK-REWRITE-BLOCKED says "run the same command again") is completed and released as **0.335.26**. It closed UR-210.

- **Archive:** `do-work/archive/UR-210/REQ-794-lessons-index-tokens-rough-estimates.md`.
- **Commits:** run artifacts `373080a7` (pre), merge `826d5b7dbe4b88d74011e135b1536d8f9f54af0f` (clean, no seams; main's index was unchanged since the base, so no hand merge), finalization `fc6ed978` (`cleanup_complete`, no blocked paths or reason codes, first try).
- **Qualify:** qualify and scope-drift satisfied on the first call (18 declared = 18 touched, +87/-422).
- **RED re-check:** this is a deletion REQ (D-07). RED `06b15574` touches only the four test files. The deletion-surface grep finds 12 hits at RED and 0 at the merge.
- **Gate:** exit 0, 187 s, first run, load 4.56. No file over 30 s: the slowest were do-work-cli `finalization_recovery_test.go` 27.39 s and queue-kanban `strict_behavior_regression_test.go` 25.54 s. The probe passed through `advance`, which recorded the green gate.
- **Review:** Gemini 4 Neon (high), 99%, Approve. Checks (a) to (g) and the entry-path sweep passed, with no bloat. F1 (verified): `baseline.md` Step 7 still tied a row refresh to the satellite's size. Fixed in `fc6ed978` (D-20). No finding was rejected.
- **Heavy lanes (executed, exit 0, no skips):** do-work-cli-integrations 103 s, staged-skills 54 s, updater 76 s, installer 34 s.
- **Lesson:** one bullet in `lessons-do-work-cli.md` (family guard-on-one-entry-path), placed directly after REQ-793's bullet. REQ-793's bullet gained one sentence saying REQ-794 reversed it (D-21). The index row is unchanged: the family already existed, and Tokens stays 10,000 (about 30,400 measured, under the 10x audit line). `contract-regressions.sh` passed after finalization with no hand fix.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain). `## Timing` is folded (28m 48s). The review event runs to 14:15, so it includes my wait after the reviewer finished.
- **Cleanup:** worktree removed; branch deleted with `-d` (was `89c5561e`).
- **Left dirty (not mine to commit):** the inbox suggestion file. Also `REQ-794-progress.log`: its last four lines were written after finalization, so the coordinator's checkpoint should commit them. This report is untracked by design.

**Restatement Sweep (UR-210):** I grepped `skills/`, `_dev/primes/`, both `general.md` copies, `work-finalization-reference.md`, `retire.md`, `review-work.md`, `capture-reference.md`, `prime.md`, `prime-releases.md` and all seven satellite headers. I searched for exact Tokens formulas, refresh duties and the old caller-named retry wording. One stale sentence remained, `skills/do-work-knowledge/actions/baseline.md` Step 7, and it is now fixed. `prime.md` line 297 (`ceil(bytes / 4)` for instruction volume) is still true. CHANGELOG history and archived records were left unchanged.

**Discovered tasks:** none.
