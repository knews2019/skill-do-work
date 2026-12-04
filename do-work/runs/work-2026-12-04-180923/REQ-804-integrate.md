# REQ-804 integrator brief — run work-2026-12-04-180923

- REQ: REQ-804 (the static report gallery's "Sample designs" grid becomes one collapsible group styled like a month row, closed after repository reports and open when there are none; in-page links open the group that holds their target)
- REQ path: do-work/working/REQ-804-gallery-sample-designs-collapse.md
- UR: UR-216 (do-work/user-requests/UR-216/input.md; only member REQ-804; addendum to REQ-797)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-180923/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-04-180923)
- Hand-back: do-work/runs/work-2026-12-04-180923/REQ-804-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-804-gallery-sample-designs-collapse (base 16f73a6a, RED b5b5fb00 (tests only), GREEN tip f7c16352; 4 files, +175 -10)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-804-gallery-sample-designs-collapse
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-04T18:16:27Z. `dispatch_at` is already stamped in the REQ.
- Route: B (pre-flight recorded by the builder) · tdd: true. Read D-01 to D-09 in the REQ; D-01 (summary holds the h2), D-03 (no samples, no group), D-06 (unguarded link handler), D-09 (tracked docs/report-gallery/index.html not regenerated) matter to you.
- Closes UR-216: YES (its only member). UR_CLOSES=1 with UR_ID=UR-216: archive path `do-work/archive/UR-216/REQ-804-gallery-sample-designs-collapse.md`; the closure moves `input.md` too. List every document the planner names in commit_paths.
- Release: yes, patch (shipped gallery template). Use the CHANGELOG entry the hand-back proposes. Re-read VERSION right before prep-payloads; other members of this run may release before you.
- Gate note: the per-file 30 s budget fails under machine load from other projects (REQ-801's integrator needed 4 runs; a different file failed each time, no test failed). Check `uptime` before the gate; if load is high, wait for it to drop rather than reading a budget failure as a code failure.
- Members finalized before you: REQ-803 (0.335.32), REQ-801 (no release; it switched guide section 9 to `finalize --auto-manifest`, which worked first try for both no-release and release) and REQ-802 (0.335.33, closed UR-215). Read REQ-802's integration report. Members still in flight: one plan-and-build agent for a small board fix (REQ-805 expected, its own UR; queue-kanban verify.go). It writes only its own REQ file, RUN/REQ-<id>-* files and its worktree, and may record pre-flight through advance, which rewrites do-work/working/baseline.json, inside the mkdir lock RUN/preflight.lock. Wrap each of YOUR advance calls in it: `until mkdir do-work/runs/work-2026-12-04-180923/preflight.lock 2>/dev/null; do sleep 5; done; <advance ...>; rmdir do-work/runs/work-2026-12-04-180923/preflight.lock` (always remove it, even on failure; never hold it across a gate wait). Never stage its files. Never stage their files.
- Last successful integration of UR-216: YES, but it is a one-member addendum: the Restatement Sweep is one grep: shipped prose that says the sample designs are always open or not collapsible (`git grep -n -i "sample design" skills/`); fix a sentence that is now wrong, report the rest.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-04-180923/REQ-804-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, one focused review. Ask it to check by name: (a) the search filters only month groups (`.report-month[data-month]`) and never hides or counts the sample group; (b) the month-group reset CSS renders on a page with samples and no reports, and nothing else changes on a page with reports; (c) the link handler opens the right `details` for `#samples`, `#sample-<name>` and a report permalink, and does nothing harmful for an unknown hash or an empty one; (d) the closed/open rule matches the REQ (closed after reports, open with no reports, no group with no samples); (e) the heavy test really ran (PASS, not SKIP) and uses replaceState plus a dispatched hashchange.
4. TDD: RED `b5b5fb00` holds only the two test files; confirm RED fails for the stated reason (hand-back evidence or a re-run on that commit). D-08: GREEN narrowed one RED check; confirm it still tests the same behaviour.
5. Heavy lanes: the browser lane needs QUEUE_KANBAN_BROWSER or its gallery equivalent set; a skipped browser lane is not a pass. Use the classifier's lanes and the guide's heavy.sh.
6. Finalization: follow guide section 9 as it is on main when you reach it (REQ-801 may have switched it to `finalize --auto-manifest`).
7. Lesson: the builder proposed one (an absence test that searches for a bare class word breaks once a script names that class; search for the markup). Add it beside the closest family in the toolbox or CLI lessons satellite if one fits; Tokens in `do-work/lessons-index.md` are rough powers of ten. Commit lesson files inside commit_paths.
8. After finalization, state the released version on the report's first line: the coordinator sends it to the thread that asked for this change.
