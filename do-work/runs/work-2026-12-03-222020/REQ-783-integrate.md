# REQ-783 integrator brief — run work-2026-12-03-222020

- REQ: REQ-783 (do-work-cli test binaries remove the temp folder they build the CLI into)
- REQ path: do-work/working/REQ-783-test-binaries-remove-their-cli-temp-folder.md
- UR: UR-204 (do-work/user-requests/UR-204/input.md; REQ-783 is its only member; it joined this run mid-way)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-783-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-783-test-binaries-remove-their-cli-temp-folder (base b810c491, RED f437e65a, tip 473c1d16; 4 test files, +361/-7)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-783-test-binaries-remove-their-cli-temp-folder
- Builder: Claude Sonnet 5.5 (high), T3 delegate. Pre-dispatch by GPT-6.2 Sol.
- Dispatch instant (for the builder-work timing event): 2026-12-04T02:11:00Z. `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: B · tdd: false · impact: impact-user-visible
- Closes UR-204: YES (its only member). UR_CLOSES=1: follow the guide's closing-UR archive path under `do-work/archive/UR-204/`.
- Release: yes, patch. Re-read VERSION right before prep-payloads (REQ-780 releases just before you and closes UR-202).
- Members finalized before you: REQ-775, 777, 781, 773, 778, 774, 779, 782, 776, and REQ-780 (check the archive; it closes UR-202). Another user session may share this checkout; never stage a file you did not change.
- Last successful integration of the run: YES, but REQ-780 already ran the UR-202 wave-end Restatement Sweep. Run only this REQ's own sweep (prose that restates how test binaries own their temp folders).
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-783-probe.sh` (about 2 s; 11 required PASS checks).
2. Test runtime: the builder reports ordinary package runs of 56 s (lifecycleadvance) and 67 s (finalization) under load. Compare with the same packages at `<pre>`; if the new child-run tests add more than a few seconds to an ordinary run, or the gate's per-file budget fails on them, gate the new child runs behind the heavy opt-in (as nextselection's already are) and record the choice.
3. Reviewer: Gemini is fine (builder was Claude). Ask it to check: (a) every test-owned shared temp folder in the three packages is removed after `m.Run()` whatever the exit code, and on setup failure before `m.Run()`; (b) the D-05 registry in finalization cannot remove a folder a later test still uses; (c) the module-wide condition: no other test helper in the CLI module allocates a shared `os.MkdirTemp` folder without an owner that removes it (search, do not trust the Exploration table); (d) the RED proof fails with the cleanup removed.
4. The builder did not read the archived lessons for REQ-607, REQ-609 and REQ-506 in full; read their `## Lessons Learned` yourself before review and say whether anything in them applies.
5. Out of scope: deleting folders already leaked in the machine's `$TMPDIR`. Do not delete them.
6. Shipped-file note: lesson-link fixes `a9c03529` (REQ-774) and `7b8c388b` (REQ-780) changed shipped lessons files after their releases. Your release is the first after them; make sure your CHANGELOG entry or the release diff covers them (one line is enough) so an installed copy receives them.
