REQ-799 (one shared, tracked folder _dev/coordinated-runs/ of coordinator guides, helpers and dispatch prompts with no run name inside) is completed with **no release** (VERSION stays 0.335.29). UR-214 stays open: REQ-800 integrates next and closes it.

- **Archive:** `do-work/archive/REQ-799-shared-coordinator-guide-folder.md` (flat path).
- **Commits:** run artifacts `edf9f1fa` (pre; builder_handback_at stamp), merge `fa0f3d1db9b34a70d21a14fca779b86513fab8c5` (clean, no seams, no CHANGELOG/VERSION hunks), finalization `37f9614e` (`cleanup_complete`, no blocked paths or reason codes, first try).
- **Qualify:** 14 reporter-output warnings and 2 library-output errors, all print lines in standalone helper scripts that are their intended output. Accepted in `## Qualification` (same judgment as REQ-720).
- **Gate:** exit 0, 162 s, first run, load 3.87. Slowest files 25.09 s and 24.57 s, none over 30 s. Probe passed through advance, green gate recorded.
- **Review:** Gemini 4 Neon (high), 98%, Approve. Checks (a)-(e), entry-path sweep and anti-bloat passed. Two minor findings, both verified, both report only (below).
- **Heavy lanes (all executed, exit 0, no skips):** queue-kanban-javascript 7 s, queue-kanban-browser 81 s, do-work-cli-integrations 79 s, staged-skills 32 s, updater 71 s, installer 38 s. All six were selected because no lane covers the new helpers folder.
- **D-07:** REQ-800 had not released, so the two backtick-trap sentences stay in the shared guides for REQ-800's integrator to delete.
- **Lesson:** the builder's bullet was added to `_dev/primes/lessons-shell-commands.md` beside its family sibling REQ-554 (moved-prose-loses-its-anchor). The family was already in lessons-index, so the index is unchanged.
- **Timing events:** builder-work, handback-merge, verification-gate (gate), review, verification-gate (heavy drain). `## Timing` is folded.
- **Cleanup:** worktree removed. Branch deleted with -d (was a0fd3db4). contract-regressions.sh passed after finalization with no hand fix.
- **Left dirty (not mine to commit):** REQ-797's working file and run files, the 2026-12-03 inbox file, and REQ-799-progress.log (its last lines came after finalization). This report is untracked by design.

**Decisions:** D-11: the hand-back's Decisions were already in the REQ, so they were not copied twice. D-12: the manifest helper hashes release payloads even with NO_RELEASE=1, so I wrote empty placeholder files into my scratch folder. Nothing reads them.

**Discovered tasks (all report only):**
1. PREDISPATCH-GUIDE.md step 9 uses "the worktrees folder your brief names", but no list of brief values names that folder. REQ-800's integrator edits the same guide and can add it.
2. PREDISPATCH-GUIDE.md step 3 cites helpers/set-estimate.py with no folder prefix (nit).
3. make-manifests.py (the run copy and _dev/coordinated-runs/) fails under NO_RELEASE=1 unless the release payload files exist.
4. dw.sh writes to one fixed temp file, so parallel callers overwrite each other (from the hand-back).
5. No heavy lane covers _dev/coordinated-runs/, so any change there selects all six lanes.
