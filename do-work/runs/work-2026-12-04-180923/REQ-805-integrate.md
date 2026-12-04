# REQ-805 integrator brief — run work-2026-12-04-180923

- REQ: REQ-805 (the board's `verify` finish-gap line ignores a completion stamp dated in the future, as its claim loop already skips a future claim)
- REQ path: do-work/working/REQ-805-finish-gap-ignores-future-completion.md
- UR: UR-217 (do-work/user-requests/UR-217/input.md; only member REQ-805; addendum to REQ-796)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-180923/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-04-180923)
- Hand-back: do-work/runs/work-2026-12-04-180923/REQ-805-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-805-finish-gap-ignores-future-completion (base cc4b8f1c, RED 18fb4725 (T5 test only), GREEN tip f6ddeef7; one condition plus one doc-comment sentence)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-805-finish-gap-ignores-future-completion
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-04T19:48:51Z. `dispatch_at` is already stamped in the REQ.
- Route: A (no pre-flight, by design) · tdd: true. Read D-01 to D-05 in the REQ; D-02 (required_lessons narrowed), D-04 (T5 checks the exact detail text), D-05 (normal patch bump, no parser/model.go/board-core.js edit, no binary or build/ committed) matter to you.
- Closes UR-217: YES (its only member). UR_CLOSES=1 with UR_ID=UR-217: archive path `do-work/archive/UR-217/REQ-805-finish-gap-ignores-future-completion.md`; the closure moves `input.md` too. Keep every document the planner names in commit_paths.
- Release: yes, patch (shipped board Go code). Follow `_dev/primes/prime-kanban-board.md` for the board's version handling. Re-read VERSION right before prep-payloads; other members of this run may release before you.
- Members finalized before you: REQ-803 (0.335.32), REQ-801 (no release), REQ-802 (0.335.33, closed UR-215) and REQ-804 (closed UR-216). Read REQ-804's integration report in the run folder. Members still in flight: none. Never stage their files.
- Last successful integration of UR-217: YES, a one-member addendum: the Restatement Sweep is one grep for shipped prose that describes how the finish-gap clock picks its start (`git grep -n -i "finish-gap\|none finished" skills/`); fix a sentence that is now wrong by deleting it to a pointer, report the rest.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-04-180923/REQ-805-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, one focused review. Ask it to check by name: (a) the completion loop now uses the same horizon variable and the same comparison as the claim loop, so both skip exactly the same future instants; (b) a completion stamp within the skew allowance still counts; (c) T5 fails without the fix and checks the exact detail "none finished for 3h0m"; (d) T1-T4 are unchanged; (e) no other reader of RecentlyDone needs the same guard (report only, do not widen this REQ).
4. TDD: RED `18fb4725` holds only the test; confirm RED fails for the stated reason ("got 0 findings").
5. Gate note: the per-file 30 s budget and a browser child-process 30 s limit fail under machine load from other projects (REQ-801's integrator needed 4 gate runs; the builder saw `TestLegacyStrictEntryPointsRejectZeroProbes/browser` time out twice and pass alone). Check `uptime` before the gate; if load is high, wait for it to drop rather than reading a time-limit failure as a code failure.
6. After finalization, state the released version on the report's first line: the coordinator sends it to the thread that asked for this change.
7. Lesson: only if the review finds a real one (family `paired-predicate-drift` in lessons-do-kanban.md is the natural home).
