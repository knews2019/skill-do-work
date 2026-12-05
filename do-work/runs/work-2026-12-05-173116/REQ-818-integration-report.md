Released 0.335.52 — REQ-818 (board browser probes look up the browser before they build their page) is completed. UR-221 is closed: this was its last member.

- Archive: do-work/archive/UR-221/REQ-818-browser-probes-check-browser-first.md (REQ-819's record moved into do-work/archive/UR-221/ in the same commit).
- Commits: run artifacts e5ebaa16 (pre), merge 1e6f36f765973fd7ef6ca8a4327dbc8b32056405, finalization 7ee10fc19288e380fbf4c74d1c87bb24ba9d022b (phase cleanup_complete, no blocked paths, no reason codes).
- Release decision (D-08): patch release. The seven changed files are _test.go files under skills/do-work-board/ and they ship; prime-releases.md makes every commit that changes shipped files under skills/ a release.
- Timing proof (tdd: false): no-browser strict child 23.36 s at base, 0.01 s at tip (hand-back); re-run at the merge: TestLegacyStrictEntryPointsRejectZeroProbes/browser 0.01 s at 1-minute load 8.2.
- Gate: maintainer-verify exit 0, 139 s at the merge (load 3.3, one run). The GREEN probe passed through advance, and advance wrote the green-gate record.
- Review: Gemini 4 Neon (high) via delegate_task, builder was Claude. 96%, Pass. Brief checks (a) to (c) pass, and the new source-scan test stays because a mutation made it fail. Entry-path sweep clean; anti-bloat count 2, both asked for by D-02.
  - F1 Minor: strict_behavior_regression_test.go:20-22 comment says "every probe ... skips in about 0 s", true for the browser subtest only (the JavaScript subtest in the same loop takes 2.46 s). Verified. Report only.
  - F2 Minor: startsWithBrowserLookup rejects a probe whose first line is t.Parallel() or a captured lookup result. Verified; no probe uses either form, and the failure names the fix. Report only.
- Heavy lanes (executed, exit 0, at the merge, Chrome set): queue-kanban-javascript 7 s, queue-kanban-browser 78 s (strict, 39 tests ran).
- Timing events recorded: builder-work, handback-merge, verification-gate (repository gate), verification-gate (heavy drain), review. They are folded into ## Timing (25m 44s over 6 events, including the builder's planning event).
- Lesson: none. The brief allows one only when the review finds a real one, and it did not. The builder's proposed lesson is in the hand-back. contract-regressions.sh passed after finalization.
- Worktree and branch removed (`worktree cleanup REQ-818`).
- Left dirty under ROOT: do-work/working/baseline.json (not mine); RUN/REQ-818-progress.log (my last line, written after the finalization commit); RUN/REQ-818-review.md (the reviewer shortened its wording after the commit, with the same findings and score). This report is untracked for the coordinator's checkpoint.
- Discovered tasks: none from the builder. F1 and F2 can become report-only follow-ups.
