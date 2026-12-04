# REQ-780 integration report (asking to delete old requests now reaches retire)

- **Release:** 0.335.15. Closes UR-202. Archive `do-work/archive/UR-202/REQ-780-cleanup-routes-removing-old-requests-to-retire.md`. The six sibling files and `input.md` moved into that folder. Finalization `1cee5ef5`, `cleanup_complete`, no blocked paths or reason codes. Two attempts were refused first: the 12 sibling move paths were missing from `commit_paths`.
- **Merges:** pre `5ca6a69a`. Merge 1 `f496786a` (builder `083de298`). Merge 2 `51ea8d31` (D-06, D-07). Merge 3 `01384657` (review fixes, D-08). 10 files, +19/-14.
- **D-06 (brief point 4):** an explicitly named REQ bypasses `depends_on` unless it is `gate_deferred: true`. It is stated at `work-selection-reference.md:69`, with qualifiers at `:76` and `run-simple-reqs.md:84`. **D-07:** the reading-volume test's `allowed` set gained the two reworded lines.
- **Gate:** exit 0 at `51ea8d31` (150 s, load 4.82) and at `01384657` (139 s, load 4.76). Recorded with `advance` plus the probe.
- **Heavy at `01384657`:** 6 lanes, all exit 0, no skips. queue-kanban-javascript 7 s, queue-kanban-browser 75 s, do-work-cli-integrations 71 s, staged-skills 33 s, updater 69 s, installer 28 s.
- **Review:** native Agent (Claude, not Gemini), 95%, Approve, with the wave-end sweep. FIXED (D-08): M1, a gate-deferred REQ keeps all of its `depends_on`. M2, the three `background-agents.md` copies name `--sweep-stale-runs`. M3, `work-guide.md:122` and `work-reference.md:429` qualify "ignores dependency gating". N1 to N5 are report only. Anti-bloat: 0. The fix delta had no second reviewer (D-09).
- **Timing:** hand-back merge, review and heavy drain were recorded and folded (4 events). Not recorded: builder-work (D-05) and the gates (D-10).
- **Lesson:** the builder proposed none. Closing the UR broke 5 lesson links (REQ-775, 776, 777, 778, 781). Fixed in `7b8c388b` with index tokens refreshed. `contract-regressions.sh` exit 0.
- **Cleanup:** `worktree cleanup REQ-780` removed the worktree and the branch. No prune.
- **Left dirty, not mine:** the inbox suggestion and REQ-783's hand-back and progress log. This report is untracked.
- **Report only:** review nits N1 to N5. The link fix `7b8c388b` also touches the shipped `lessons-do-work-cli.md` after the release.
