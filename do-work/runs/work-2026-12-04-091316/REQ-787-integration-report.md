# REQ-787 integration report (run work-2026-12-04-091316)

REQ-787 (the blocking-question rule points to Step 3.5, so a claim never waits on a person) is completed. It was released as **0.335.19** and closed UR-206.

- **Archive:** `do-work/archive/UR-206/REQ-787-blocking-question-rule-points-to-step-3-5.md`.
- **Commits:** pre-merge narrowing `cb921965` on the builder branch (brief point 2). Run artifacts `8d41bf91` (= pre). Merge `43db2682bdece0c03aeb0b7865d3f51152ce7d28`. Finalization `230f5cc1` (`cleanup_complete`, first try, nothing blocked). Lesson `42641a2a` (plain commit).
- **Point 2 (D-09):** Step 3.5's skip line now skips only the Open Questions scan. The same commit adds the old line to the `allowed` set in `_dev/tests/instruction-reading-volume.py`, because the replay pins every original `work.md` line. The merge conflicted at that spot with REQ-785's allowance. I kept both (D-10).
- **Gate:** exit 0, 155 s, first run, load 3.45 at the start. Probe PASS (15 of 15). No heavy lanes were selected.
- **Review:** Gemini 4 Neon (high), 98%, Approve, 0 important. I checked F1, F2 and F3 against the files and kept all three report only (D-11), so no re-merge.
- **Timing events:** builder-work, handback-merge, verification-gate, review. They are folded into `## Timing` (35m 32s).
- **Point 5:** `contract-regressions.sh` passed after finalization with no hand link fix. The UR-206 closure needed no rewritten documents in `commit_paths`.
- **Lesson:** a `restated-mechanism-unchecked` bullet in `_dev/primes/lessons-action-files.md`, after REQ-689. I committed it after finalization (point 6). Index tokens went from 9024 to 9155.
- **Cleanup:** worktree removed. Branch deleted with `-d` (was `cb921965`).
- **Left dirty:** the inbox suggestion file, which is not mine, and this report, which stays untracked by design.

**Discovered tasks (all → report only):**
- F1: `crew-members/debugging.md:54` and its differing toolbox copy describe `intent` as "ambiguous requirements" without "no defensible choice exists". The line is about failed fix attempts and cites the table, which carries the condition.
- F2: `actions/restart-with-parallel-handoff.md:117` cites `actions/work.md` Step 3.5 instead of `actions/work-selection-reference.md` Step 3.5. The citation still resolves through `work.md`'s pointer.
- F3: `docs/work-guide.md:94,125` and `docs/standing-preferences.md:19` describe the default path only for capture questions and builders. They agree with Step 3.5.
