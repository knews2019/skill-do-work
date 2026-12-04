# REQ-779 integrator brief — run work-2026-12-03-222020

- REQ: REQ-779 (a REQ that changes a rule edits its baseline home at close)
- REQ path: do-work/working/REQ-779-rule-change-edits-baseline-home-at-close.md
- UR: UR-202 (do-work/user-requests/UR-202/input.md, section C5)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-779-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-779-rule-change-edits-baseline-home-at-close (base efddcc63, tip 6d19a735; one commit)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-779-rule-change-edits-baseline-home-at-close
- Builder: GPT-6.2 Sol (high), T3 delegate. Pre-dispatch by Sonnet 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-03T23:15:00Z (approximate). `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: A (no pre-flight; quick-scan review) · tdd: false · impact: impact-rule-change
- Closes UR-202: NO (REQ-778, REQ-776 and REQ-780 remain). Archive flat at `do-work/archive/REQ-779-rule-change-edits-baseline-home-at-close.md`. UR_CLOSES=0.
- Release: yes, patch. Re-read VERSION right before prep-payloads.
- Members finalized before you: REQ-775 (0.335.6), REQ-777 (0.335.7), REQ-781 (0.335.8), REQ-773 (0.335.9), REQ-778 (0.335.10), REQ-774 (0.335.11, closed UR-201). REQ-776 (retire command) is building in its worktree beside you; its run files may be dirty; leave them alone. A gate run that fails in a file outside your range while the machine is busy is rerun once on a quiet machine (REQ-774 saw this in `uncommitted-inventory.sh`).
- Last successful integration of the run: NO.
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-779-probe.sh` (about 25 s; it runs the reading-volume and contract scripts).
2. Reviewer: Gemini is fine (the builder was GPT). Quick scan, plus these checks by name:
   - The new **Rule baseline** paragraph in `skills/do-work/actions/work-review-reference.md` is silent when `docs/product-requirements/` is absent (the user's answer), and its relative link `../../do-work-knowledge/actions/baseline.md` resolves from that file.
   - D-01's clause ("A rule edit made after the implementation commit goes into finalization with the lesson paths"): confirm finalization really carries extra paths that way (`skills/do-work/actions/work-finalization-reference.md`); drop the clause only if the path is already carried another way.
   - Restatement sweep: `skills/do-work/actions/work.md` and `skills/do-work/actions/kb-lessons-handoff.md` name the Lessons-Capture Phase; they must not list its steps in a way that now misses this one.
3. Pre-dispatch decisions D-01 to D-06 stand unless the review finds a problem.
