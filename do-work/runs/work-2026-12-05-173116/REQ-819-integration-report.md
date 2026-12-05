Released 0.335.51 — REQ-819 (defer-gate refuses a repair number held at any digit width; the unused reservation snapshot is deleted) is completed.

- Archive: do-work/archive/REQ-819-defer-gate-held-ids-and-dead-reservation-snapshot.md
- Commits: run artifacts d3d5892c (pre), merge 8e69bc00ae44ad3a1ed9ef24f7a0ba5be2db4102, finalization b6881b7cf3b10df75c646f8ffc0ad5c9fccb4233 (phase cleanup_complete, no blocked paths, no reason codes).
- TDD: RED c22e415c re-run from an exported tree fails TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth with a nil refusal (the stated reason); passes at the merge.
- Gate: maintainer-verify exit 0, 185 s, at the merge (1-minute load 7.5, one run). GREEN probe passed; green-gate record written.
- Review: Claude reviewer (native Agent tool, general-purpose, foreground, no model override; builder was Codex). 95%, Pass. Entry-path sweep clean (capture-files, defer-gate create and fold, board next-req); doctor still reports a nested stray REQ under do-work/.req-reservations/; codes and exit codes unchanged; anti-bloat 0.
  - F1 Minor: core-cli.md:584 Proof line of "Any spelling of a number blocks a new capture or repair" does not name the new defer-gate test. Verified. Report only.
  - F2 Minor, older than this REQ: heldRequestPaths (REQ-814 helper) matches frontmatter ids case-sensitively, so `id: req-0905` does not block REQ-905. Verified (reservations.go:16 pattern). Report only.
- Heavy lanes (all executed, exit 0, at the merge): do-work-cli-integrations 77 s, staged-skills 38 s, updater 79 s, installer 33 s.
- Timing events recorded: builder-work, handback-merge, verification-gate (repository gate), review, verification-gate (heavy drain); folded into ## Timing (16m 24s over 7 events). The heavy-drain event ends at record time, so it is about 1 minute longer than the real 3m49s drain.
- Lesson recorded (review confirmed it): family projection-rides-a-traversal, at the top of skills/do-work/tools/do-work-cli/lessons-do-work-cli.md; index row families updated, Tokens left at 10,000. contract-regressions.sh passed after finalization.
- Worktree and branch removed (`worktree cleanup REQ-819`).
- Left dirty under ROOT, not mine: do-work/working/REQ-818-browser-probes-check-browser-first.md, do-work/working/baseline.json, RUN/REQ-818-{handback.md,preflight-probe.sh,probe.sh,progress.log}. This report is untracked for the coordinator's checkpoint.
- Discovered tasks: none from the builder. F1 and F2 are report-only follow-up candidates.
