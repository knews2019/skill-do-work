# REQ-787 integrator brief — run work-2026-12-04-091316

- REQ: REQ-787 (the blocking-question rule points to Step 3.5 so a claim never waits on a person)
- REQ path: do-work/working/REQ-787-blocking-question-rule-points-to-step-3-5.md
- UR: UR-206 (do-work/user-requests/UR-206/input.md; REQ-787 is its only member; it joined this run mid-way)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-091316/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-091316/REQ-787-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-787-blocking-question-rule-points-to-step-3-5 (base 42198437 (REQ-784's merge), one commit, tip afbfc0cb; 3 action files, +4/-2)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-787-blocking-question-rule-points-to-step-3-5
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5. `maintenance: true`: load `skills/do-work/crew-members/maintenance.md`.
- Dispatch instant (for the builder-work timing event): 2026-12-04T09:42:31Z. `dispatch_at` is already stamped in the REQ.
- Route: A (prose only; no pre-flight was recorded, by design) · tdd: false · impact: impact-user-visible
- Closes UR-205: YES (UR-206's only member). UR_CLOSES=1 with UR_ID=UR-206: archive path `do-work/archive/UR-206/REQ-787-blocking-question-rule-points-to-step-3-5.md`. REQ-785's lifecycle link rewrite is on main by then: list any documents the closure rewrites in `commit_paths` when prepare names them.
- Release: yes, patch (shipped action prose). Re-read VERSION right before prep-payloads (REQ-784 and REQ-785 release before you).
- Members finalized before you: REQ-786 (no release), REQ-784, REQ-785 (closed UR-205). Check their archives and integration reports.. Members still in flight (claimed in do-work/working/, not set aside): none. Never stage their files.
- Last successful integration of the run: YES, the run's last member. REQ-785 already ran the UR-205 Restatement Sweep; run only this REQ's own sweep: grep shipped prose for any other sentence that restates what happens to a blocking question or a held claim (for example `pending-answers follow-up`, `never a wait`, `hold the claim`) and make it point to Step 3.5 or agree with it.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-091316/REQ-787-probe.sh` (15 grep checks). Route A, so qualification is a quick check of the diff against the REQ's GREEN condition.
2. Coordinator decision on builder D-07 (accepted): Step 3.5's line "If all `- [ ]` items are already `[x]` or `[~]`, or no Open Questions section exists, skip this step entirely." contradicts the new first paragraph, which covers questions raised during build and integration. BEFORE the first merge, commit on the builder branch in the worktree a change that narrows that line to the Open Questions scan, for example "..., skip the Open Questions scan below; the first paragraph of this step still applies to a question that arises later." (`[REQ-787] Step 3.5 skip line covers only the Open Questions scan`). Re-run the probe in the worktree, then merge. Record it as a decision in the REQ.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Route A quick scan, plus: (a) the rule now has one home (Step 3.5) and every other place that mentions a blocking question points there (`git grep -n "pending-answers" skills/do-work/actions/`, check each hit for a restated rule); (b) the Intent row and Step 3.5 agree word for word on the condition "no defensible choice"; (c) the Confirm follow-up template anchor named in Step 3.5 resolves; (d) `crew-members/maintenance.md` rules for an instruction-maintenance REQ are met.
4. Lesson: only if the builder proposed a real one; action-file lessons go to `_dev/primes/lessons-action-files.md`.
5. Run `bash _dev/tests/contract-regressions.sh` after finalization (UR-206 closure moves records); it must pass without a hand link fix now that REQ-785 ships the rewriter.
6. From REQ-785's integration (read its report): a closing finalization refuses when a document the closure rewrites (the lessons index or a lesson satellite) has uncommitted changes, and the refusal does not name the file (report-only F2). Since your finalization closes UR-206, keep `do-work/lessons-index.md` and every satellite clean when you finalize: if you add a lesson, commit it and the index refresh AFTER finalization as a plain `[REQ-787] lesson` commit, linking the `do-work/archive/UR-206/` path. Prepare may name rewritten documents missing from `commit_paths`; add exactly those and retry.
