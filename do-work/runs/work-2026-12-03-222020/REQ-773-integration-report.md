# REQ-773 integration report (cleanup leaves an unreadable missing worktree untouched; worktree cleanup removes only its own record)

- **Release:** 0.335.9. Archive `do-work/archive/REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record.md` (flat). UR-201 stays open, because REQ-774 is still in working (D-14, UR_CLOSES=0). Finalization commit `0b1ad1be`, phase `cleanup_complete`, no blocked paths.
- **Merges:** pre `9b6a0e7a`. Merge 1 `94378b3c` (RED `5ddb9988`, GREEN `2c60999f`, no conflict with REQ-781). Merge 2 `670d3fad` (review fixes `fdb69af1`). Final range: the 6 write-set files, +258/-13.
- **RED re-checked:** I ran both new tests on an export of `5ddb9988`. Both top-level tests and all 4 subtests fail. The probe passes 4/4 at both merges, and `relative-paths` ran (Git 2.50.1).
- **Gate:** exit 0 at `94378b3c` (181 s, load 4.71; recorded via `advance` plus the probe). Exit 0 at `670d3fad` (164 s, load 3.88; recorded with `record-green-gate`).
- **Heavy at `670d3fad`:** all 4 lanes executed with exit 0: do-work-cli-integrations 98 s, staged-skills 35 s, updater 78 s, installer 32 s. The same lanes were also green at merge 1.
- **Review:** Gemini 4 Neon gave 97%, Approve. F2 is fixed: the stale `/prune` in `fan-out-reference.md:25`. F3 is fixed: the unused `addRelative` parameter. F1 is handled by rewriting the REQ-693 lesson bullet (D-13). The entry-path sweep found no real repository-wide `git worktree prune`. Only read-only `--dry-run` hints remain, in `corehelpers/commands.go:421` and `handoff.go:89`, and they predate this REQ. No `next_argv` changed. The restatement sweep is clean.
- **Timing:** recorded the hand-back merge (5 s) and both heavy drains, each in the call that ended it. Not recorded: builder-work (D-10), and both gates and the review (D-12). Timing is folded.
- **Lesson:** I edited the REQ-693 bullet in `lessons-do-work-cli.md` (`ignored-path-is-expendable`) and gave it a link to REQ-773. Index tokens are now 28089. `contract-regressions.sh` passed after finalization.
- **Cleanup:** `worktree cleanup REQ-773` removed the worktree and the branch (`-d`). I skipped the guide's trailing `git worktree prune`, because this REQ removes it as unsafe. There were no prunable records.
- **Left dirty, not mine:** the inbox suggestion and the hand-back and progress files of REQ-774, 778, 779 and 782. This report is untracked.
- **Discovered tasks:** none. Report only: the reviewer's suggested tests (a branch-only subtest, and the oldest supported Git).
