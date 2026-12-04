# REQ-795 integrator brief — run work-2026-12-04-134512

- REQ: REQ-795 (addendum to REQ-774: the feedback-triage remedy rule is stated once in `skills/do-work-toolbox/actions/validate-feedback.md`, without "never the mechanism")
- REQ path: do-work/working/REQ-795-addendum-triage-remedy-rule-stated-once.md
- UR: UR-211 (do-work/user-requests/UR-211/input.md; one member, REQ-795). Parent: do-work/archive/UR-201/REQ-774-triage-remedy-states-condition-and-safe-outcome.md
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-134512/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-134512/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-134512/REQ-795-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-795-addendum-triage-remedy-rule-stated-once (base 7e583656, tip 89b4abda; 1 commit, 1 file, 199 -> 196 lines)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-795-addendum-triage-remedy-rule-stated-once
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T13:56:46Z. `dispatch_at` is already stamped in the REQ.
- Route: A (prose only; no pre-flight was recorded, by design) · tdd: false · impact: impact-rule-change
- Closes UR-211: YES (its only member). UR_CLOSES=1 with UR_ID=UR-211: archive path `do-work/archive/UR-211/REQ-795-addendum-triage-remedy-rule-stated-once.md`. List any documents the closure rewrites in `commit_paths` when prepare names them.
- Release: yes, patch (a shipped toolbox action changes). Re-read VERSION right before prep-payloads. REQ-794 released 0.335.26 before you.
- Members finalized before you: REQ-794 (lessons-index Tokens rough estimates; closed UR-210). Read its integration report. Members still in flight: none. Never stage their files.
- Last successful integration of UR-211: YES. Run its Restatement Sweep (point 4).
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-134512/REQ-795-probe.sh` (13 grep checks, under 1 s). It hard-codes the base line count 199 of `validate-feedback.md` at `7e583656`; if main changed that file since, stop and report. Route A, so qualification is a quick check of the diff against the REQ's GREEN condition.
2. Write set: `validate-feedback.md` only. The REQ-773 cleanup tests named in Constraints stay byte-identical (D-07); confirm with `git diff --stat <pre> <merge>`.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Route A quick scan, plus: (a) the rule is stated once (the Step 5 Accept bullet, in the user's verbatim words) and "never the mechanism" is gone everywhere it shipped (`git grep -n -i "never the mechanism" skills/`); (b) every other mention is removed or a short reminder (Step 6 option, Output Format line) and none contradicts the rule; (c) nothing now requires naming other modes when there is no reason to think one shares the condition; (d) the file is shorter and no other action restates REQ-774's rule (entry-path sweep: grep `skills/` for "safe outcome" and "other mode").
4. Restatement Sweep (UR-211): grep shipped prose and primes for sentences that restate the remedy rule (`safe outcome`, `never the mechanism`, `other mode or configuration`), including `skills/do-work-toolbox/` docs and `_dev/primes/lessons-action-files.md` (family `condition-preserving-prose-extraction`). Fix prose that is now wrong; leave archived records and CHANGELOG history.
5. Lesson: only if the builder proposed a real one (action-file lessons go to `_dev/primes/lessons-action-files.md`; leave the index Tokens cell alone).
