# REQ-778 integration report (archive readers treat a retired id as resolved)

- **Release:** 0.335.10. Archive `do-work/archive/REQ-778-archive-readers-treat-retired-id-as-resolved.md` (flat; UR-202 stays open, UR_CLOSES=0). Finalization commit `6bd945fb`, phase `cleanup_complete`, no blocked paths.
- **Merges:** pre `b9ce73cd`. Merge 1 `835ac687` (RED `47ab4c25`, GREEN `8e30cbb9`, no conflict). Merge 2 `6f65b3d7` (review fix `98dd5f21`). Range: 27 files, +806/-27.
- **RED re-checked** on an export of `47ab4c25`: all new tests fail (build errors or missing-target evidence); the doctor lock-in passes by design.
- **Scope:** accepted the builder's 4 additions (`serve.go` + 3 board test files, D-22) and my F1 file (D-23).
- **Gate:** exit 0 at `835ac687` (156 s, load 2.44, via advance + probe) and at `6f65b3d7` (158 s, load 4.59, `record-green-gate`). Probe passes at both.
- **Heavy at `6f65b3d7`:** 6 lanes executed, exit 0: queue-kanban-javascript 7 s, queue-kanban-browser 82 s (no skip), do-work-cli-integrations 88 s, staged-skills 40 s, updater 75 s, installer 34 s. Also all green at merge 1.
- **Review:** Gemini 4 Neon, 80%, Approve with follow-ups. F1 FIXED: cleanup Pass 4 (`staleRunHoldReason`, REQ-781) held runs naming a retired REQ forever; a retired REQ now counts as stopped after the checkpoint-claim check, with a test that is red without the fix. F2 report only: `periodic_check.go` repair-request status ignores `retired.md` (fails safe: `defer`). F3 report only: exact-string maps beside numeric `HasID` (needs a stale retired line next to a live file).
- **Timing:** recorded the hand-back merge and the merge-2 gate and heavy drain, each in the call that ended it. Not recorded (D-21): builder-work, the merge-1 gate and drain, and the review. Timing folded (5 events).
- **Lesson:** new family `cache-fingerprint-inventory` in `_dev/primes/lessons-kanban-board.md`; index tokens 7614. `contract-regressions.sh` passed after finalization.
- **Cleanup:** `worktree cleanup REQ-778` removed the worktree and branch. No prune.
- **Left dirty, not mine:** the inbox suggestion and the REQ-774, 779 and 782 hand-back and progress files. This report is untracked.
- **Discovered tasks:** none to capture. Report only: D-20 (JavaScript ids above 2^53), F2, F3.

## Seams for REQ-776 (retire command)

1. Hold a UR whose `cancelled` member is named in a live REQ's `depends_on` (D-04/D-16).
2. Retire also collects loose archive-root REQs that name the UR (cleanup Pass 2 now leaves them in place).
3. Retire an `addendum_to` follow-up only together with its failed original (doctor cannot see retired follow-ups).
4. Use `IsRetiredID` (CLI) or `isRetiredId` (board) only after the reader has established absence; never write a retired line while the file still exists (F3).
5. Runs whose manifest names only retired REQs become stale in cleanup Pass 4 (F1 fix).
