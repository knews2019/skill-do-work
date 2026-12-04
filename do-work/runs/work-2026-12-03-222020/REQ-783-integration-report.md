# REQ-783 integration report (do-work-cli test binaries remove their CLI temp folders)

- **Release:** 0.335.16, accepted by the release guard on the first try. Closes UR-204. Archive `do-work/archive/UR-204/REQ-783-test-binaries-remove-their-cli-temp-folder.md`; `input.md` moved into the same folder. Finalization `1687a6eb`, `cleanup_complete`, no blocked paths or reason codes. The CHANGELOG entry has one line for the earlier lesson-link fixes (brief point 6), and the release diff includes `lessons-do-work-cli.md`.
- **Merge:** pre `f4d33acc`, merge `4aca8b59` (builder tip `473c1d16`). 4 `_test.go` files, +361/-7. No re-merge.
- **Qualify:** the first pass refused because Go identifiers were backticked in the Implementation Summary. I removed the backticks and the second pass was satisfied.
- **RED/GREEN, checked by me:** I copied the RED commit `f437e65a` with `git archive` and ran it with a private TMPDIR. All 8 rows fail. All 8 pass at the merge and leave no files. The ordinary advance test adds 0.62 s, so D-10 keeps it out of the heavy-only set (brief point 2).
- **Gate:** exit 0 at `4aca8b59`, 155 s, load 3.47. Recorded with `advance` and the probe (11 PASS checks).
- **Heavy at `4aca8b59`:** 4 lanes, all exit 0, none skipped: do-work-cli-integrations 75 s, staged-skills 33 s, updater 72 s, installer 30 s.
- **Review:** Gemini 4 Neon (high), 100%, Approve, no findings. Checks (a) to (d) pass. I repeated the module-wide `MkdirTemp` audit (c) and found the same 8 allocations. Anti-bloat: 0. Restatement sweep for this REQ only: nothing stale.
- **Lessons (point 4):** REQ-607 is the pattern this REQ applies. REQ-506 (break the cleanup on purpose to prove the test) is met by the RED run. REQ-609 does not apply.
- **Lesson:** a new family, `shared-temp-folder-owner`, in `lessons-do-work-cli.md`. The index row was refreshed (28513 tokens). `contract-regressions.sh` exits 0 after the archive move.
- **Timing:** I recorded the hand-back merge and the heavy drain, then folded them into the REQ. I did not record builder-work (D-09), the gate run or the review (D-11): each span had ended before the recording call.
- **Cleanup:** `worktree cleanup REQ-783` removed the worktree and the branch. No prune.
- **Left dirty, not mine:** the inbox suggestion `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`. This report is untracked.
- **Report only:** none. The machine's existing leaked temp folders were not touched (out of scope).
