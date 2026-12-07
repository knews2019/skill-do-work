# REQ-850 build brief

ROOT: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2
RUN: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-coordinated
Run: work-2026-12-07-coordinated
Request: do-work/working/REQ-850-delete-parallel-modes-from-actions-docs-and-guides.md
UR: UR-234; REQ-851 follows this request.
Scratch: /tmp/do-work-coordinated-20261207/build-REQ-850
Dispatch: 2026-12-07T21:03:15Z
Builder: gpt-6.2-sol high

Read PLAN-AND-BUILD-GUIDE.md and PREDISPATCH-GUIDE.md under ROOT/_dev/coordinated-runs before implementing; read maintenance crew rules, required primes and lessons. Prepared T3 worktree and branch are your isolation: discover actual cwd/name, do not create or switch checkout. No release, queue transitions, or main index operations. Own main REQ/RUN files only; preflight uses RUN/preflight.lock and canonical advance. Build and commit implementation only in T3 checkout. No full maintainer gate, pushes or subagents. Trailer Co-authored-by: Do-Work Agent <do-work@local>.

Read RUN/dependent-preparation.md. Remove the shipped parallel instruction machinery exactly as requested while preserving serial worktree, restart, merge, review, verification and cleanup rules. Serial late-handback discovery must skip redispatch and timing replay. Preserve first dispatch stamp and per-attempt live-return timing. CLI flag removal belongs to REQ-851; do not broaden into it.

REQ-849 has finalized at b72acafd (0.341.1), providing session-handoff.md. REQ-842 is integrating concurrently and changes docs/product-requirements/work-pipeline.md retirement wording; use your snapshot for building and report any possible merge seam. ROOT guides remain until your integration; deleting them in your own checkout is intended. Do not copy obsolete guides elsewhere into shipped or run files. Keep focused validation logs in private scratch, not RUN. Handback to RUN/REQ-850-handback.md with actual branch/tip/path, checked PAU, validation and proposed changelog. Request is maintenance:true, tdd:false; use specified contract/reading-volume validation, not artificial RED tests.
