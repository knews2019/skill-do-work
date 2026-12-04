# REQ-782 integration report (claim waits for a gate repair; the board reads hidden worktree edits)

- **Release:** 0.335.13. Closes UR-203. Archive `do-work/archive/UR-203/REQ-782-claim-and-board-use-shared-rules.md`, with `input.md`. Finalization `518ee047`, `cleanup_complete`, no blocked paths or reason codes.
- **Merges:** pre `1733b838`. Merge 1 `9ccc9ef5` (builder `83f736d9`), no conflict with REQ-778. Merge 2 `c366ea2c` (my fix `06e4ce7d`). 8 files, +349/-7.
- **Gate:** exit 0 at `9ccc9ef5` (162 s, load 4.17) and at `c366ea2c` (159 s, load 4.06). Probe passed through `advance`. The cleanup and claim packages passed on the combined revision.
- **Heavy at `c366ea2c`:** all 6 lanes executed with exit 0 and no skips. queue-kanban-javascript 7 s, queue-kanban-browser 78 s, do-work-cli-integrations 75 s, staged-skills 31 s, updater 75 s, installer 32 s. All 6 ran because another session's reservation file made coverage uncertain.
- **Review:** Gemini 4 Neon, 96%, Approve. Named checks (a), (b) and (d) pass. M2 FIXED (D-07): the fixture byte comparison ran only in the run probe. `core-checks.sh` now fails when a `// <name>-fixture` block differs from its twin or has none, which covers REQ-777's fixtures too. I mutation-checked it 3 ways. M1 report only: the "explicit REQ bypasses depends_on" prose has been stale since REQ-771 (`work-selection-reference.md:69`, `run-simple-reqs.md:84`). N1 report only: a `verify.go` comment.
- **D-10:** finalizing with `c366ea2c` was refused (`RELEASE-WITHOUT-SHIPPED-CHANGE`) because the guard diffs only `hash^1..hash`. `commit:` is therefore `9ccc9ef5`, and `heavy_verified_revision` is `c366ea2c`.
- **Timing:** recorded the hand-back merge, the heavy drain, the re-gate and the heavy re-drain. Not recorded: builder-work, the first gate and the review (D-05, D-09).
- **Lesson:** a `paired-predicate-drift` bullet in `lessons-do-kanban.md`, with its index row refreshed. `contract-regressions.sh` passed after finalization.
- **Cleanup:** `worktree cleanup REQ-782` removed the worktree and the branch. No prune.
- **Left dirty, not mine:** the inbox suggestion and REQ-776's hand-back and progress log. This report is untracked.
- **Discovered (report only):** the release guard refuses a REQ whose last merge adds only maintainer files after an earlier shipped merge. Also M1 and N1.
