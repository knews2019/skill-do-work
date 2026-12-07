# REQ-840 integration handback

The Calendar retired work-item total is merged, reviewed and **held at Step 7.7**. The claimed REQ records the final merge and exact Heavy Verification Plan. Main-checkout ownership returns to the coordinator. REQ-841’s protected-path repair handback is present for serial integration.

- Cumulative range base `4de4b18a204b24a5979e0a21a89cb4e82d5aa910`
- Final merge, main HEAD and diagnostic HEAD `040565fc7a4dd38a89e691701f6ce138cdb43249`
- Earlier merge `6220af582816dde9a9d7fda1c2da0988b8597213`
- Builder `t3/kanban-retired-count`, retained at `/Users/t2/.t3/worktrees/skill-do-work2/t3-7bd290b2-26efdaed9901c8cf`. Tip `d6a677e2ca4448055ec5ce65f45354fe80de8138`.
- RED `1e1c74a3ce038a7899cef276b29955cc780b60e3`, builder GREEN `f569c4c15a00bed3bd9e236e47a4da186f6b8335`

Qualification passed at both merges. Two exact-merge gates exited 0 in **243 s** and **239 s**, each with **447 board and 1,167 CLI fast tests**. Start loads were 2.18 and 6.20 with 130 and 127 GiB free and no competing gate. Both Node tests failed at RED in 2 s and passed at both merges (1.532 s package time at final). Static generation and live reload passed with scratch fixtures. Timing events 0004–0008 record 13 s merge, 265 s gate/probe observation, 300 s independent review, 0 s remerge and 259 s final gate/probe observation. Builder wait was already recorded.

Codex GPT-6.2 Astra approved at 96%. The review fixes raised contrast to 7.41:1 dark and 5.69:1 light, covered a readable empty file, removed redundant probe data and corrected a stale CSS comment. The integrator checked the delta and reran the gate. There are no follow-up tasks.

At queue exhaustion, resume Step 7.7 with `queue-kanban-javascript`, `queue-kanban-browser` and `staged-skills` in the wave's lane union. The wave-end restatement sweep is pending. After drain, fold timing and finalize the patch release with the earlier merge recorded. Apply the checked `kanban-board-baseline.patch` from `/tmp/work-2026-12-07-133239/integrate-REQ-840/` and include `docs/product-requirements/kanban-board.md` in finalization. Gate, probe and plan evidence is in the same scratch folder.

The project files and index are clean and the gate lock is clear. The working REQ and run evidence await their owning commits.
