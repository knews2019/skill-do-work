REQ-826 finalized on main as 0.335.59. No push.

- Implementation merge: `53edba4748be622deee9b9accdadb1d1d7e365c0`
- Finalization: `430970e2ddfc1ee3107c74c8a2c288cdf8f02063`
- Archive: `do-work/archive/REQ-826-protect-staged-additions-from-deletion.md`

The regression reproduced both failures on RED. On the merge, dry-run and mutation refused the staged addition and preserved its bytes. Ordinary and already-staged deletions passed. Direct CLI checks also covered an unborn HEAD and a staged rename destination.

The canonical maintainer gate passed (139s). All four heavy lanes executed and passed: CLI integrations (79s), staged skills (34s), updater (71s), and installer (32s). Integrator review approved (100%, no findings). Five timing events were folded into the archive. Builder checkout and branch were removed with Git after the cleanup helper could not resolve the operative name. Sibling REQ-827 and REQ-828 artifacts were left untouched. No discovered tasks.

Post-finalization contract regressions passed.
