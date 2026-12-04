# REQ-774 integrator brief — run work-2026-12-03-222020

- REQ: REQ-774 (triage remedies state the condition they apply to and the safe outcome)
- REQ path: do-work/working/REQ-774-triage-remedy-states-condition-and-safe-outcome.md
- UR: UR-201 (do-work/user-requests/UR-201/input.md; members REQ-773 and REQ-774)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-774-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-774-triage-remedy-states-condition-and-safe-outcome (base 953a12f3, tip 0e2a3b55; one commit)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-774-triage-remedy-states-condition-and-safe-outcome
- Builder: Gemini 4 Neon (high), T3 delegate. Pre-dispatch by Sonnet 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-03T23:13:30Z (approximate). `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: A (no pre-flight; quick-scan review) · tdd: false · impact: impact-rule-change
- Closes UR-201: check at entry. REQ-773 (UR-201's other member) integrates before you. If it is archived when you finalize, this REQ closes UR-201 (UR_CLOSES=1; the guide's closing-UR archive path under `do-work/archive/UR-201/`, which also moves REQ-773's flat archive file in). If REQ-773 was set aside, UR_CLOSES=0 and archive flat. Say which in the report.
- Release: yes, patch. Re-read VERSION right before prep-payloads.
- Members finalized before you: REQ-775 (0.335.6), REQ-777 (0.335.7), REQ-781 (0.335.8), REQ-773 (0.335.9, archived flat; UR-201 left open for you), REQ-778 (0.335.10). Members building beside you may leave dirty files; leave them alone.
- Last successful integration of the run: NO.
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-774-probe.sh` (under 1 s; eight grep checks).
2. Reviewer: the builder was Gemini, so do NOT use a Gemini reviewer for this REQ. Use the native Agent tool (general-purpose, foreground) or a `delegate_task` on `codex` / `gpt-6.2-sol`, and say which in `## Review`. Quick scan: check the five edited places in `skills/do-work-toolbox/actions/validate-feedback.md` read as one rule, one word for one thing (`condition`, `safe outcome`, `remedy`), and the illustrative example is marked as such. Restatement sweep: any other shipped file that restates validate-feedback's Accept remedy format (for example the capture payload in Step 7 or the toolbox help) must not now disagree.
3. Pre-dispatch decisions D-01 to D-04 stand unless the review finds a problem.
