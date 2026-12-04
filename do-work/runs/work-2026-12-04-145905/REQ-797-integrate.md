# REQ-797 integrator brief — run work-2026-12-04-145905

- REQ: REQ-797 (report gallery: every card has a same-size cover (Markdown as a readable text preview, a placeholder for a missing image), missing HTML previews captured when the gallery command regenerates, clamped titles, a white light theme; reports grouped per month in closed groups with a counter and an in-page search)
- REQ path: do-work/working/REQ-797-report-gallery-same-size-covers-month-groups-search.md
- UR: UR-213 (do-work/user-requests/UR-213/input.md; one member, REQ-797; two consumer suggestions folded into one REQ with two acceptance sections)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-145905/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-145905/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-145905/REQ-797-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-797-report-gallery-same-size-covers-month-groups-search (base e725151d, RED d4b9539c, GREEN tip fde64eed)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-797-report-gallery-same-size-covers-month-groups-search
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-04T15:25:27Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · pre-flight recorded by the plan-and-build agent. Builder decisions: D-01 (missing previews captured only by `ai-report-gallery` with no arguments, never during do-work update), D-02 (no Chromium: warning AI-REPORT-GALLERY-PREVIEWS-MISSING, stdout stays the page path), D-11 (scope change: one fixture line in internal/suiteinstall/suite_commands_test.go so the real-CLI test never starts Chromium), D-13 (the first do-work update to this version renders with the older CLI, keeps the old page and warns once; running the gallery command once fixes it; the CHANGELOG entry must say so).
- Closes UR-213: YES (its only member). UR_CLOSES=1 with UR_ID=UR-213: archive path `do-work/archive/UR-213/REQ-797-report-gallery-same-size-covers-month-groups-search.md`. List any documents the closure rewrites in `commit_paths` when prepare names them.
- Release: yes, patch. Re-read VERSION right before prep-payloads; other members of this run may release before you.
- Members finalized before you: REQ-796 (0.335.28, closed UR-212), REQ-798 (0.335.29), REQ-799 (no release), REQ-800 (0.335.30, closed UR-214). Read REQ-800's integration report. Since REQ-800 the scope-drift check reads a backticked token as a path only when it has a slash, a lowercase extension or names a root file. Members still in flight: none. Never stage their files.
- Last successful integration of UR-213: YES. Run its Restatement Sweep (point 5).
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-04-145905/REQ-797-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, one focused review. Ask it to check by name: (a) cards: every repository-report card has the same 1040/740 cover; a .md entry shows readable text (Markdown syntax stripped, no <img>) and a stale Markdown PNG is ignored; an HTML entry without a PNG gets the placeholder; titles clamp to 3 lines with a title attribute; no 'Design unavailable.' line; light --ground is #ffffff, dark unchanged; (b) months and search: one closed <details> per month newest first with 'N reports', an 'Undated' group last, the search box hidden without JS, filtering by title/path/kind with 'N of M' and a match-count line, Escape or clearing restores the collapsed page; (c) capture: regeneration through the gallery command captures only missing HTML previews, never recaptures, skips .md entries, and without Chromium warns with the count and still writes the page; no test starts a real browser unless it is a heavy test; (d) entry-path sweep: every path that renders the gallery (static regeneration, live viewer shared card templates, do-work update's render, the ai-report writer's capture) behaves consistently, and nothing in --capture-previews <entry> changed; (e) anti-bloat.
4. Heavy lanes: the gallery changes may select browser lanes; heavy.sh sets the browser variable; a skip is not a pass. Quote the acceptance checks of both sections from the UR with the result of each (run the gallery command on a scratch copy if the tests do not already show it).
5. Restatement Sweep (UR-213): the capture found ai-report.md (backfill advice, about line 298) and ai-report-guide.md ('newest first', about line 115) made wrong; confirm the builder fixed both, and grep shipped prose for other gallery descriptions (cream background, flat grid, manual backfill) that are now wrong. Leave CHANGELOG history and archived records.
6. Lesson: only if the builder proposed a real one.
