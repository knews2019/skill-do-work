# Wave integration and finalization

All three local patch releases reached `cleanup_complete`. UR-230 closed with the Calendar release. UR-229 closed with the protected-path release and moved REQ-838 to its final archive path.

- REQ-838 0.340.2 · implementation `90096f19df3b7ff1cef3b9118bbb87d0e5069097` · finalization `0d5d085790f1ae98a04ab1919be9afb3af5a7785` · [REQ-838-keep-task-records-eligible-for-finalization.md](../../archive/UR-229/REQ-838-keep-task-records-eligible-for-finalization.md)
- REQ-840 0.340.3 · implementation `040565fc7a4dd38a89e691701f6ce138cdb43249` · finalization `20ba20aa03995a899652cb02d1a3a065d16c8977` · [REQ-840-calendar-shows-retired-work-item-count.md](../../archive/UR-230/REQ-840-calendar-shows-retired-work-item-count.md)
- REQ-841 0.340.4 · implementation `4d0c5d89677917683e79f052b719b742a3e02cd7` · finalization `69d9ce45150e64a97a2b22a70aabe0ec450aee6a` · [REQ-841-keep-protected-paths-out-of-finalization-preparation.md](../../archive/UR-229/REQ-841-keep-protected-paths-out-of-finalization-preparation.md)

Gemini 4 Neon high approved REQ-841 at 98%, closed critical REQ-838 F1 and passed the wave sweep. Prior reviews passed at 97% (REQ-838) and 96% (REQ-840). Updated both product baselines and annotated the historical hidden-file lesson. The pre-journal stop-reason field remains report only.

REQ-841’s nine-test probe passed in 6 s. Its exact full gate passed in 245 s after one test-file budget failure. The first heavy drain passed five lanes. The browser lane reproduced four Timeline fixture failures before the Calendar change. Test-only merge `3d1fab4b` stabilized those probes and passed its full gate in 217 s.

All six lanes passed at `3d1fab4b4dce9cdefd1ebb9b67db79a628c81403`. queue-kanban-javascript 7 s (executed), queue-kanban-browser 45 s (executed), do-work-cli-integrations 176 s (executed), staged-skills 41 s (executed), updater 78 s (executed), installer 47 s (executed). Chrome 158.0.8127.108 ran the browser suite. The post-finalization contracts and lesson links passed.

Folded 5 timing events for REQ-838, 8 for REQ-840 and 7 for REQ-841. REQ-841 records both heavy drains, the full gate attempts and the independent review. The earlier REQ-838 events overlap, so their attributed time exceeds its observed span. Removed the three clean merged builder worktrees. Preserved the diagnostic checkout, four inbox notes and seven REQ-838 logs. The wave report and final contract progress entries await coordinator checkpoint.
