# REQ-791 integration report (run work-2026-12-04-115416)

REQ-791 (the stale-run sweep deletes the mixed runs that cleanup lists) is completed and released as **0.335.24**. It does not close UR-209: REQ-793 remains.

- **Archive:** `do-work/archive/REQ-791-stale-run-sweep-deletes-mixed-runs.md` (flat).
- **Commits:** run artifacts `9a84e997` (pre), merge `9247ac30d28297a59cacb564ca58c17253c097ed`, finalization `aa02eccc` (`cleanup_complete`, empty blocked paths and reason codes, first try).
- **RED re-check:** all three D-08 tests fail at RED `0c819bfd` (git archive export, no worktree record).
- **Qualify trap:** one backticked Go identifier in Scope tripped scope-drift; I removed only those backticks.
- **Gate:** exit 0, 161 s, first run (load 4.89). Probe passed through `advance`; green-gate recorded.
- **Review:** Gemini 4 Neon (high), 97%, Approve. Checks (a) to (e) passed, restore command proven on an unstaged deletion, no bloat. F1 nested-Git untracked run skips the root check, F2 no direct test for the D-13 Commit refusal, F3 pre-existing generic rollback label (REQ-409): all verified, all report only. Nothing rejected.
- **Heavy (executed, exit 0, no skips):** do-work-cli-integrations 79 s, staged-skills 33 s, updater 77 s, installer 30 s.
- **Lesson:** one bullet in `lessons-do-work-cli.md` (family paired-predicate-drift, beside REQ-777) and the index row refresh (Tokens 29748 to 29915), both in `aa02eccc`. `contract-regressions.sh` passed after finalization.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain); `## Timing` folded (28m 11s, 5 events).
- **Run -170800:** `cleanup --dry-run` holds it because REQ-791's own working file named it; now archived, so it should list as stale again.
- **Cleanup:** worktree removed, branch deleted with `-d` (was `d04afa41`). I never ran cleanup without `--dry-run` against ROOT.
- **Left dirty (not mine):** the inbox suggestion file, REQ-793's working file and its `REQ-793-*` run files; this report (untracked by design).

**Discovered tasks (all → report only):**
- F1: a wholly untracked stale run inside a nested Git repository skips the Git preflight root check.
- F2: add a direct test for the ApplyPlan Commit refusal of a stale run with untracked files (D-13).
- F3: rolled-back transactions label tracked stale-run paths with the generic consumed-scratch label (pre-existing).
