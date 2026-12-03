# REQ-781 integration report (cleanup lists stale runs, sweeps only with consent)

- **Release:** 0.335.8. Archive `do-work/archive/REQ-781-cleanup-lists-and-sweeps-stale-run-directories.md` (flat, UR-202 open). Finalization commit `30543008`, `cleanup_complete`, no blocked paths.
- **Merges:** pre `4a08cef8`. Merge 1 `c00156cc` (RED `25c00589`, GREEN `0847d5ea`; no conflict with REQ-777). Merge 2 `c2413357` (review fixes `2934c829`, `33614819`). Final range: 9 write-set files, +984/-20.
- **Gate:** exit 0 at `c00156cc` (169 s, load 4.14; via `advance` + probe 4/4) and `c2413357` (157 s, load 3.42; `record-green-gate` at HEAD `d29b65ae`, which adds only coordinator `do-work/` files). I re-ran RED on `25c00589`: 3 tests fail, and the control passes.
- **Heavy at `c2413357`:** all 6 lanes executed with exit 0. kanban-js 7 s, kanban-browser 79 s, cli-integrations 76 s, staged-skills 34 s, updater 73 s, installer 34 s. The four project lanes were also green at merge 1.
- **Review:** Gemini 4 Neon gave 60% (critical cap), Approve with follow-ups. Fixed with tests that fail without the fix: I1 (D-12's `next_argv` was the deleting `cleanup --sweep-stale-runs`; it is now empty and the stop reason names the command); M2 (swept runs were still reported as waiting for consent); M1 (contract line); the `RunManifestFile` comment. Report only: I2 (`background-agents.md` ×3 says only consumed runs are swept, which is still true for automatic calls), M3, N1. Entry-path sweep: only the flag path calls `AddStaleRunSweeps`. The D-11 paths are correct by reading. I checked the fix delta myself.
- **Timing:** recorded hand-back merge (16 s), review and final heavy drain. Not recorded: builder-work (D-13), gates and first drain (D-14). Timing folded.
- **Lesson:** new `[family: destructive-next-argv]` bullet beside its siblings (D-16). Index tokens 27982. `contract-regressions.sh` passed after finalization.
- **Cleanup:** worktree removed, branch deleted (`-d`), pruned.
- **Left dirty, not mine:** the inbox suggestion, plus the hand-back and progress files of REQ-773, 774, 778, 779 and 782. This report is untracked.
- **Not swept:** 53 stale and 8 held runs in this repo. Sweeping them is the user's decision.
- **Discovered tasks:** none. Report only: I2, M3, N1.
