# REQ-786 integrator brief — run work-2026-12-04-091316

- REQ: REQ-786 (a test pins that a second retire --commit run appends to retired.md and rollback keeps it byte for byte)
- REQ path: do-work/working/REQ-786-retire-second-run-append-test.md
- UR: UR-205 (do-work/user-requests/UR-205/input.md; members REQ-784, REQ-785, REQ-786)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-091316/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-091316/REQ-786-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-786-retire-second-run-append-test (base f692b31f, one commit, tip 47ef7cb7; 1 test file, +100)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-786-retire-second-run-append-test
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T09:20:15Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: false · impact: impact-user-visible
- Closes UR-205: NO (REQ-784 and REQ-785 are still building). Archive path is the flat `do-work/archive/REQ-786-retire-second-run-append-test.md`; UR_CLOSES=0.
- Release: NO. Test-only REQ (D-04): finalize with `NO_RELEASE=1` set for `helpers/make-manifests.py` (it drops the release manifest, `release_at` and the release paths; the commit message carries no version). If finalization refuses for a missing release, read the finding and judge; never write a release for a test-only change.
- Members finalized before you: none (you are the first integrator of this run). Members still in flight (claimed in do-work/working/, not set aside): REQ-784 (release guard judges every merge; builder running) and REQ-785 (UR closure rewrites links; builder running). Never stage their files.
- Last successful integration of the run: NO. No Restatement Sweep.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-091316/REQ-786-probe.sh` (about 2 s; asserts PASS for `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` and `TestRetireSecondCommitRollbackKeepsExistingRetiredList`).
2. Red evidence for a `tdd: false` REQ is the builder's three mutation runs (M1 prepend, M2 drop earlier bytes, M3 skip restore), recorded in the hand-back. Re-run ONE of them yourself in the worktree (M1 is simplest), confirm the append test fails, revert it, and record the result in `## Testing`. Leave the worktree clean afterwards (`git -C <worktree> status --short` empty).
3. Builder D-07: mutation M2 fails both tests, not only the append test as the brief expected. Judge whether the rollback test's hook assertion is a real pin or a decorative one; the reviewer should say too.
4. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Route B but a test-only change: ask for a quick standard review focused on (a) each assertion pins a named requirement of the REQ (prefix bytes, exactly one new heading, ParseRetiredRecords union with per-batch commit, change kind `append`, rollback byte-for-byte), (b) the tests reuse the existing helpers in `retire_test.go` and add no decorative assertions, (c) the entry-path sweep: every path that writes `retired.md` (retire commit, rollback) is covered.
5. Lesson: the builder proposed a bullet for family `assertion-passes-when-feature-is-dead` in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`. Put it beside that family's existing bullets (not at the top of the file), with the blob-URL link form that file uses, to the flat archive path. Refresh the `do-work/lessons-index.md` row.
6. Heavy lanes: plan them; a test-only change in `internal/cleanup/` may select none. Say so if none.
