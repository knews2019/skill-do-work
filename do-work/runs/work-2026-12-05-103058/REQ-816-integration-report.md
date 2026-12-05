# REQ-816 integration report

Released 0.335.50. REQ-816 (delete the unused upward root search and core REQ allocator) is complete and closes UR-219.

- Archive: `do-work/archive/UR-219/REQ-816-delete-unused-root-search-and-allocator.md` (the closing finalization also moved REQ-808..815 and `UR-219/input.md` into `do-work/archive/UR-219/`).
- Commits: run artifacts `c2810966` (pre), merge `79ebd4c1` (79ebd4c14b1cbe16513c9fbc69486f09c2547e5d), finalization `3d57e800` (3d57e800f667605fc18a11ea0b6b7b4fd284d1ab). No re-merge.
- Gate: `maintainer-verify.sh` green at `79ebd4c1`, one run, 188 s, load about 7-8. Probe red at base (both names present), green at merge.
- Review: one Claude reviewer (native Agent, general-purpose, foreground), quick scan, 95%, Approve. F1 Minor: `RepositorySnapshot.ReservationFiles` / `ReservationFile` lost their only production reader (verified) -> report only. F2 Nit: redundant `IsRetiredID("REQ-050")` assertion in the new test (verified) -> report only. Restatement sweep: lessons lines fixed, core-cli rules still true; REQ-808, 811, 813, 814, 815 unread for the sweep (no line). `areas.md` core-cli row reads `covered`; no open UR-219 Known gap line.
- Heavy lanes (all executed, exit 0): do-work-cli-integrations 102 s, staged-skills 39 s, updater 75 s, installer 36 s.
- Timing events: builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain); folded into `## Timing`.
- Lesson: none to the satellite (D-07); the review's habit lesson stays in the REQ.
- Cleanup: worktree removed, branch deleted (was `0c9b263e`). `contract-regressions.sh` passed after finalization.
- Left dirty: `do-work/working/baseline.json` (not mine, untouched); `do-work/runs/work-2026-12-05-103058/REQ-816-progress.log` (one line appended after the finalization commit); this report (untracked, for the coordinator's checkpoint).
- Report-only discovered task: (F1) remove `RepositorySnapshot.ReservationFiles` and `ReservationFile`, which also changes the core-cli discovery rules at `docs/product-requirements/core-cli.md:107` and `:132`.
