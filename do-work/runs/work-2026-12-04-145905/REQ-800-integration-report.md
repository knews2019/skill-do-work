REQ-800 (qualify and scope drift read a backticked token as a path only when it looks like one) is completed and released as **0.335.30**. It closed **UR-214**: all three members and input.md are now in `do-work/archive/UR-214/`.

- **Archive:** `do-work/archive/UR-214/REQ-800-qualify-backticked-token-path-rule.md`.
- **Commits:** run artifacts `66dbb44b` (pre), merge `9e99861dfa382e27b544e938935604667c268a39` (clean, no seams), finalization `71343d53` (cleanup_complete, first try).
- **Qualify:** both checks satisfied, no findings.
- **Gate:** exit 0, 204 s, first run, load 3.13. Slowest files 28.18 s (queue-kanban) and 26.49 s (do-work-cli), none over 30 s.
- **Review:** Gemini 4 Neon (high), 96%, Approve. Checks (a)-(f), entry-path sweep, anti-bloat passed. 2 important (stale guide sentences) fixed at finalization; 4 minor verified, report only.
- **Heavy lanes (all executed, exit 0, no skips):** do-work-cli-integrations 99 s, staged-skills 32 s, updater 71 s, installer 30 s.
- **Timing events:** builder-work, handback-merge, gate, review, heavy drain. `## Timing` folded (35m 35s, 7 events).
- **Lesson:** the builder's bullet went into `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` beside its family sibling REQ-771. lessons-index unchanged.
- **Cleanup:** worktree removed; branch deleted with -d (was fe350cd4). contract-regressions.sh passed, no hand fix.
- **Left dirty:** `REQ-800-progress.log` (lines written after finalization) and the 2026-12-03 inbox file (not mine).

**Restatement Sweep (UR-214):** 0 stale sentences in skills/ and _dev/primes/ for REQ-798 ("fix none") and REQ-799 (shared folder). 2 stale REQ-800 sentences in `_dev/coordinated-runs/` deleted (D-07).

**Decisions:** D-05 the finalization package's own Summary reader stays. D-06 the two root-file edge cases stay report only. D-07 deleted the stale guide sentences and fixed REQ-799's two one-line guide nits (full helper path in step 3; worktrees folder named in step 9).

**Discovered tasks (all report only):**
1. On a case-insensitive disk (macOS default), a backticked lowercase `version` matches root `VERSION` and reads as a path.
2. A root symbolic link to a folder (node_modules in a builder worktree) reads as a file.
3. A backticked shell command with a slash or extension still reads as a path (unchanged from before).
4. Still open from REQ-799: make-manifests.py under NO_RELEASE=1, dw.sh fixed temp file.
