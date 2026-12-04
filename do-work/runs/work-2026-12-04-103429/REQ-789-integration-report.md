# REQ-789 integration report (run work-2026-12-04-103429)

REQ-789 (a closing finalization names every dirty linking document and accepts the ones it commits) is completed and released as **0.335.21**. Its finalization closed UR-207 (the link-rewrite gaps REQ-785 left).

- **Archive:** `do-work/archive/UR-207/REQ-789-closing-finalization-names-and-accepts-dirty-link-docs.md`. The closure also moved REQ-788's archive and `input.md` into `do-work/archive/UR-207/`.
- **Commits:** run artifacts `1e6d3e05` (pre), merge `e86f3dde96e6c0d17ad1f7918c4430c5c8920d50`, finalization `0676b7e8` (`cleanup_complete`, empty blocked paths and reason codes). The second try passed. The first try refused only because commit_paths lacked the two REQ-788 move paths.
- **Dogfood passed.** The finalization commit holds the dirty lesson edits listed in commit_paths: the new bullet in `lessons-do-work-cli.md`, the fixed REQ-785 sentence in `lessons-releases.md` (review F3) and the index refresh. It also holds the closure's rewrite of the REQ-788 blob link to `archive/UR-207/` and the Tokens cell it changed (29260 to 29262). There was no post-finalization lesson commit. `contract-regressions.sh` exit 0, no link fix.
- **Gate:** exit 0, 161 s, first run (load 4.65). The probe passed through `advance`, and the green record holds the merge.
- **RED re-check:** I exported RED `ad5de92a`. Both named tests failed on missing behavior, and the package compiled.
- **Review:** Gemini 4 Neon (high), 96%, Approve. Checks (a) to (d) and the entry-path sweep pass, with no bloat. F1 (apply line 61 has no test, and the D-04 trigger note is imprecise, which I checked against the code) and F2 (older windows between prepare and commit) stay report only (D-11). F3 was fixed in the lesson step.
- **Heavy (executed, exit 0, no skips):** do-work-cli-integrations 83 s, staged-skills 38 s, updater 70 s, installer 30 s.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain). `## Timing` is folded.
- **Seam for REQ-790:** confirmed. The only edits to `finalization_auto_manifest.go` are the two wraps at lines 195 and 209, and the line numbers did not shift. REQ-790 waits in `do-work/queue/`.
- **Cleanup:** I removed the worktree and deleted the branch with `-d` (it was `66f82722`).
- **Left dirty:** the inbox suggestion file (not mine) and this report (untracked by design).

**Discovered tasks (all → report only):**
- F1: a deterministic test for the apply-time FINALIZATION-LIFECYCLE-PLAN paths: after prepare, edit a different tracked Markdown file so it links a moved record.
- F2: prepare re-reads targets for the journal snapshot after planning, and apply does not re-check lifecycle postimages before the prepared-diff hash. Both predate this REQ.
- Builder D-10 coupling: if REQ-788 F1 (the "transition" wording) is reworded to "finalize again", the refusal test's count of one evidence line becomes 2.
