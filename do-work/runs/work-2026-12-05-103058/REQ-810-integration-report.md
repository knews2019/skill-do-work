Released 0.335.44 (REQ-810, `do-work-cli --format json now` returns its instant in `utc_instant`).

- Archive: `do-work/archive/REQ-810-now-json-carries-the-instant.md`
- Commits: run artifacts `21cc9a79` (pre), merge `dbeb0793`, finalization `6ddda3c2` (VERSION, CHANGELOG and mirrors, archive move, CHECKPOINT, calibration log, hand-back, review, progress log).
- Merge: clean, no seams needed. `core-cli.md` auto-merged beside REQ-813's and REQ-809's earlier Known gap removals. No conflict markers.
- TDD: RED `c8d762f6` re-run by the integrator from a `git archive`. `TestNowRendersSameUTCInstantInTextAndJSON` fails with `utc_instant ""` (the stated reason). Both tests pass at GREEN and at the merge.
- Gate: `maintainer-verify.sh` at `dbeb0793` exit 0, 203 s, one run (1-minute load 5.1 at start). Probe passed through `advance`. Green-gate record written.
- Heavy lanes (all executed, exit 0): do-work-cli-integrations 93 s, staged-skills 37 s, updater 76 s, installer 32 s.
- Review: Claude (native Agent tool, general-purpose, foreground; the builder was Codex). 98%, Approve. The entry-path sweep found no caller that parses `now` JSON; every documented reader uses the text form, which is byte-for-byte unchanged. The field is `omitempty`, so no other command's JSON changed. `go test ./...` passed in all 34 packages. `now extra` exits 2 with `HELPER-USAGE`. REQ-811's branch merges cleanly on top (`git merge-tree` exit 0). Anti-bloat count: 0. One nit, report only: the parity test could call `handleNow` once and render it twice instead of wrapping the handler map.
- Timing events: builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain). `record-timing-event` has no end option, so the gate and review events end when they were recorded. That adds about one minute to each. `fold-timing-summary` folded 43m 44s over 7 events.
- Lesson: none (the builder proposed none, and the review found none).
- Worktree and branch removed with `worktree cleanup REQ-810`. `contract-regressions.sh` exit 0 after finalization.
- Left dirty under ROOT, not mine: `do-work/working/baseline.json` and the sibling working REQ files and RUN files of REQ-811..817. This report is untracked for the coordinator to commit.
- Report-only discovered task: none.
