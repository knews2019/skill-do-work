REQ-825 shipped on local main in version 0.335.58. The canonical finalizer reached cleanup_complete and closed UR-223 with REQ-821 through REQ-825 and REQ-829. No push.

- Builder tip `25cd5e5ba20b506df1e5d900a3e511b8d5b785ae`
- Integration merge `28fc4bec54e8de63371cd7a14a2aead5ece0a356`
- Finalization commit `379577583e3d1cf7e04ec819d20aab04aeb144a7`
- Archive `do-work/archive/UR-223/REQ-825-unread-mention-stops-blocking-retirement.md`

Qualification, scope, pre-merge gate (149s), merged gate (146s), focused probes for REQ-821/822/823/825/829, and post-finalization contracts passed. The four selected heavy lanes executed and exited 0: CLI integrations 87s, staged skills 37s, updater 73s, installer 33s. Step 2 still shows exceptional-member details and now shows text-mention warnings before approval. Independent holds still apply. Step 4 still runs project tests and requires approval to revert for a missing removed path.

Integrator review passed at 98%. The sibling restatement sweep is recorded in the archive. One misplaced test comment was report only. No discovered tasks. Six timing events were folded into the archive. The builder branch and worktree were removed. REQ-826/827 handbacks and progress logs and this report are untracked.
