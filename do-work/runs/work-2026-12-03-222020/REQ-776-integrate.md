# REQ-776 integrator brief — run work-2026-12-03-222020

- REQ: REQ-776 (the `retire` command removes old, covered, archived URs; `show` prints a retired file)
- REQ path: do-work/working/REQ-776-retire-command-removes-old-covered-archived-urs.md
- UR: UR-202 (do-work/user-requests/UR-202/input.md, section C2)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-776-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-776-retire-command-removes-old-covered-archived-urs (base 4845d03c, RED 0a0c31ba, tip a1331559; 14 files)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-776-retire-command-removes-old-covered-archived-urs
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T00:58:00Z. `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: C · tdd: true · impact: impact-user-visible
- Closes UR-202: NO (REQ-780 remains; it is claimed after you). Archive flat at `do-work/archive/REQ-776-retire-command-removes-old-covered-archived-urs.md`. UR_CLOSES=0.
- Release: yes, patch. Re-read VERSION right before prep-payloads.
- Members finalized before you: REQ-775 (0.335.6), REQ-777 (0.335.7), REQ-781 (0.335.8), REQ-773 (0.335.9), REQ-778 (0.335.10), REQ-774 (0.335.11, closed UR-201), REQ-779 (0.335.12), REQ-782 (0.335.13, closed UR-203; it added a fixture-twin check to `core-checks.sh`, and its D-10 notes the release guard diffs only `hash^1..hash`: if your last merge adds only maintainer files, finalize with the merge that shipped code). Another user session may share this checkout; never stage a file you did not change.
- Last successful integration of the run: NO (REQ-780 follows and runs the wave-end Restatement Sweep).
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-776-probe.sh`.
2. This is the run's only command that deletes tracked work items. Never run `retire --commit` (or `retire` without `--dry-run`) against ROOT or any real checkout; this repository has no `docs/product-requirements/areas.md`, so a dry run here must refuse, and you may run that dry run once to confirm the refusal.
3. The heavy `staged-skills` lane must run (the builder edited `_dev/tests/staged-skills-contract.sh`; alone it needs `DO_WORK_MAINTAINER_TIER=heavy`, D-28). A "skipped" lane is not a pass.
4. Reviewer: Gemini is fine (builder was Claude). Standard review for Route C, plus these checks by name:
   - Entry-path sweep: every path that deletes archive files or writes `retired.md` goes through the eligibility predicate and the fresh re-read inside the transaction (D-11); no deleting command sits in any finding's `next_argv` (lesson family `destructive-next-argv`); the bare command is a dry run (D-05).
   - The REQ-778 seams: a UR whose `cancelled` member is still in a live `depends_on` is held; loose archive-root REQs naming the UR are collected; an `addendum_to` follow-up retires only with its failed original; no retired line is ever written while its file still exists; any delete failure rolls back everything.
   - Round trip: what retire writes parses back with `ParseRetiredRecords` to exactly the removed ids, and the board twin reads the same lines.
   - Every hold reason (16 hold codes) has a test that fails without it.
   - `areas.md` parsing (`ParseAreaMap`) matches `skills/do-work-knowledge/actions/baseline.md` exactly (two tables, the empty-`prime_files` rule, trim order D-20).
5. Decisions: pre-dispatch D-01 to D-19 stand (D-19 is the coordinator's acceptance of D-11 and D-17). Builder D-23 (ESCALATE: reference-style links `[label]: path` into a retired UR are neither rewritten nor held, the same as cleanup today) is accepted as report only. Carry D-20 to D-28 into `## Decisions`.
6. Seam for REQ-780 (next): REQ-776 already added the retire routing row in `skills/do-work/SKILL.md` and `skills/do-work/actions/help.md`; name the exact lines in your report.
