# REQ-792 integration report (run work-2026-12-04-115416)

REQ-792 (retire refreshes the lessons-index tokens of satellites it rewrites) is completed and released as **0.335.23**. It does not close UR-209: REQ-791 and REQ-793 remain.

- **Archive:** `do-work/archive/REQ-792-retire-refreshes-lessons-index-tokens.md` (flat).
- **Commits:** run artifacts `9313114f` (pre), merge `4d15339f11f82a97e719d3a9f3719d67fa0c5e4b`, finalization `a78af31d` (`cleanup_complete`, empty blocked paths and reason codes, first try).
- **Lesson:** one bullet in `lessons-do-work-cli.md` (family guard-on-one-entry-path, beside REQ-788) and the index row refresh (Tokens 29486 to 29748), both in `a78af31d`. `contract-regressions.sh` passed after finalization.
- **Gate:** exit 0, 185 s, first run (load 3.02). Slowest do-work-cli test file 22.43 s, so the new cleanup test needs no heavy opt-in. Probe passed through `advance`.
- **RED re-check:** RED `ae738af9` failed 3 of 6 subtests (the 3 no-change cases pass by design), as the hand-back says.
- **Qualify trap:** five identifiers and one code in backticks in Scope tripped scope-drift; I removed only those backticks.
- **Review:** Gemini 4 Neon (high), 98%, Approve. Checks (a) to (g) passed, no bloat. F1 (cleanup link rewrite skips the token refresh) confirms my D-11: report only. F2 (helper comment says every satellite writer calls it, untrue while F1 stands): report only, not worth a re-merge. Nothing rejected.
- **REQ-793 seam:** the refusal string at `move_rewrites.go:97` is byte-identical; the helper doc comment below line 100 grew 2 lines.
- **Heavy (executed, exit 0, no skips):** do-work-cli-integrations 96 s, staged-skills 46 s, updater 75 s, installer 34 s.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain); `## Timing` folded (15m 46s, 5 events).
- **Decisions:** D-11: cleanup gap stays outside this REQ.
- **Cleanup:** worktree removed, branch deleted with `-d` (was `357c8ddb`).
- **Left dirty:** the inbox suggestion file and REQ-791's hand-back and progress log (not mine), and this report (untracked by design).

**Discovered tasks (all → report only):**
- F1/D-11: route cleanup's documentation-link rewrite (`internal/cleanup/cleanup_apply.go` OperationRewriteLinks) through `markdownlinks.RefreshLessonsIndexTokens`.
- F2: make the helper's doc comment true, best in the F1 follow-up.
