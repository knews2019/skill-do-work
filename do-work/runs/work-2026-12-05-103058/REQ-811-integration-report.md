Released 0.335.46 (REQ-811: a report-only `audit-archive-timestamps` run now exits 1 when it prints `FAILED to repair`).

- Archive: `do-work/archive/REQ-811-audit-archive-timestamps-report-only-exits-nonzero.md`
- Commits: run artifacts `0ed49035` (pre), merge `e2aab52a`, finalization `7d3775d6` (VERSION, CHANGELOG and mirrors, version.md, archive move, CHECKPOINT, calibration log, hand-back, review, progress log).
- Merge: clean, no seams. `commands.go` and `core-cli.md` auto-merged beside REQ-810's and earlier Known gap removals; no conflict markers. The builder's `## Decisions` sat after Triage; I moved it after Implementation Summary (classifier order), text unchanged.
- TDD: RED `f285344d` re-run from a `git archive`: `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp` fails with outcome "success" (the stated reason). Passes at the merge.
- Gate: `maintainer-verify.sh` at `e2aab52a` exit 0, 147 s, one run (1-minute load 3.0). Probe passed through `advance`; green-gate record written.
- Heavy lanes (all executed, exit 0): queue-kanban-javascript 7 s, queue-kanban-browser 80 s, do-work-cli-integrations 76 s, staged-skills 33 s (runs the new shell case), updater 71 s, installer 31 s.
- Review: Gemini 4 Neon via `delegate_task` (builder was Claude). 97%, Approve. Entry-path sweep: only report-only `audit-archive-timestamps` (text, JSON, shell launcher) changed; `--fix`, `--dry-run`, `repair-req-timestamps`, doctor and session-start unchanged. Checks (a)-(d) all pass; REQ-810's `handleNow` change survives. Anti-bloat count 0. F1 (Go test lacks a permanent-refusal and JSON assertion; shell case covers it) and F2 (pre-existing: refusal substring match spans the raw value) both report only.
- Timing events: builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain); folded 1h 07m 05s over 7 events.
- Lesson: none (builder proposed none, review found none).
- Worktree and branch removed with `worktree cleanup REQ-811`. `contract-regressions.sh` exit 0 after finalization.
- Left dirty under ROOT, not mine: `do-work/working/baseline.json`, the working REQ files of REQ-814..817, and their RUN files. This report is untracked for the coordinator to commit.
- Report-only discovered task: none.
