# REQ-780 integrator brief — run work-2026-12-03-222020

- REQ: REQ-780 (cleanup routes removing old requests to retire)
- REQ path: do-work/working/REQ-780-cleanup-routes-removing-old-requests-to-retire.md
- UR: UR-202 (do-work/user-requests/UR-202/input.md, section C6)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-780-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-780-cleanup-routes-removing-old-requests-to-retire (base 519651a5, tip 083de298; one commit, 2 files, +3/-3)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-780-cleanup-routes-removing-old-requests-to-retire
- Builder: Gemini 4 Neon (high), T3 delegate. Pre-dispatch by Sonnet 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T02:05:40Z. `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: A (no pre-flight; quick-scan review) · tdd: false · impact: impact-user-visible
- Closes UR-202: YES. Every other member is archived flat: REQ-775 (0.335.6), REQ-777 (0.335.7), REQ-781 (0.335.8), REQ-778 (0.335.10), REQ-779 (0.335.12), REQ-776 (0.335.14). UR_CLOSES=1: follow the guide's closing-UR archive path under `do-work/archive/UR-202/`, which moves those six flat files in. After finalization run `bash _dev/tests/contract-regressions.sh`: the moves can break lesson links to those files (REQ-774 hit this when it closed UR-201); fix each link and commit `[REQ-780] fix lesson link`.
- Release: yes, patch. Re-read VERSION right before prep-payloads (0.335.14 when this brief was written).
- Members finalized before you in this run: the six above plus REQ-773 (0.335.9), REQ-774 (0.335.11, closed UR-201), REQ-782 (0.335.13, closed UR-203). REQ-783 (UR-204, CLI test temp folder) may be in pre-dispatch or building beside you; its files may be dirty; another user session may share this checkout. Never stage a file you did not change.
- Last successful integration of the UR-202 wave: YES. Run the wave-end Restatement Sweep (see below).
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-780-probe.sh` (about 27 s; it runs the reading-volume, reference and contract scripts).
2. Reviewer: the builder was Gemini, so do NOT use a Gemini reviewer. Use the native Agent tool (general-purpose, foreground) or a `delegate_task` on `codex` / `gpt-6.2-sol`, and say which in `## Review`.
3. Wave-end Restatement Sweep (pass this to the reviewer with the sibling ids REQ-775, REQ-776, REQ-777, REQ-778, REQ-779, REQ-781): look for shipped prose that now contradicts what this wave shipped (the baseline action and `areas.md`, `retired.md` and retired-id resolution, the retire command, the stale-run sweep consent rule, the close-step baseline edit). Fix true contradictions through the guide's re-merge path; report the rest.
4. Known stale restatement to fix in the sweep (REQ-782's review finding M1, report-only there): `skills/do-work/actions/work-selection-reference.md:69` (and the parallel sentence at `:76`) and `skills/do-work/actions/run-simple-reqs.md:84` say an explicitly-named REQ bypasses `depends_on`. Since REQ-771 (selection) and REQ-782 (claim, 0.335.13), a `gate_deferred: true` parent still waits for its repair REQ even when named explicitly. Add that exception in a few words where the rule is stated; do not restate it elsewhere. Record it as an integrator decision with the reason, and include the files in the release.
5. Pre-dispatch decisions D-01 to D-04 stand unless the review finds a problem.
