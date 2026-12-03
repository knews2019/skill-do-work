# REQ-770 integrator brief — run work-2026-12-03-163126

- REQ: REQ-770 (queue-mode advance: a targeted run reaches done, a folded gate repair outside the targeted UR joins, a repair is claimed first, estimate totals follow the selected list)
- REQ path: do-work/working/REQ-770-queue-advance-targeted-done-cross-ur-repair-claim-order-estimate-totals.md
- UR: UR-199 (do-work/user-requests/UR-199/input.md)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-163126/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-163126/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-163126/REQ-770-handback.md
- Operative name / branch: worktree-agent-REQ-770-queue-advance-replay-repair-order (tip 34b21c13, base 0bbe5683)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-770-queue-advance-replay-repair-order
- Builder: Claude Opus 5.5 (high)
- Dispatch instant (for the builder-work timing event): 2026-12-03T16:39:36Z. The hand-back landed at 2026-12-03T16:52:37Z: stamp `builder_handback_at: 2026-12-03T16:52:37Z` (that instant, not now). The coordinator already recorded the builder-work timing event; SKIP it and say so.
- Route: B
- tdd: true
- Closes UR-199: YES, REQ-770 is the last open member of UR-199 (UR_CLOSES=1); archive path do-work/archive/UR-199/REQ-770-queue-advance-targeted-done-cross-ur-repair-claim-order-estimate-totals.md. The UR-closing move also moves REQ-769 from its flat archive path into do-work/archive/UR-199/: add both sides of that move to commit_paths, `git grep` for links to the flat REQ-769 path (lesson bullets in the satellite) and repoint them to archive/UR-199/ right before make-manifests
- Release: yes, patch. Re-read VERSION right before prep-payloads (0.335.1 at run start; REQ-769 should have released 0.335.2, so expect 0.335.2 to 0.335.3).
- Members already finalized in this run: REQ-769 (cleanup Pass 5 fixes), finalized just before you; read its archived file and integration report. Set aside: none. No member is set aside.
- Last successful integration of the run (run the Restatement Sweep): YES. Pass the reviewer REQ-769 (archived, cleanup Pass 5 fixes) as the other wave member and the full wave range from 717822e4 to your merge, so the Restatement Sweep covers both REQs.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

Notes
- GREEN probe: do-work/runs/work-2026-12-03-163126/REQ-770-probe.sh
- Pre-flight was recorded by the coordinator (`## Pre-Flight` written). A plain `advance REQ-770` may still answer `preflight` / `ADVANCE-GATE-INPUT-REQUIRED`; re-pass `advance REQ-770 --request-path do-work/working/REQ-770-queue-advance-targeted-done-cross-ur-repair-claim-order-estimate-totals.md --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- bash do-work/runs/work-2026-12-03-163126/REQ-770-preflight-probe.sh` to see success. If that rewrites `do-work/working/baseline.json`, restore it with `git checkout -- do-work/working/baseline.json`.
- Your private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integrate-REQ-770/
- Commit the builder's untracked run files in your step-0 run-artifacts commit: REQ-770-handback.md, REQ-770-progress.log, and this brief. Leave the sibling's untracked run files (REQ-769-handback.md, REQ-769-progress.log) alone.
- Write your final report to do-work/runs/work-2026-12-03-163126/REQ-770-integration-report.md and add it, the review file and the progress log to commit_paths.
- Lessons: Go lessons go to `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, beside their family block.
- CHANGELOG: use the builder's proposed entry, edited for truth; load `skills/do-work/crew-members/anti-slop.md` first. Name files in plain words or with paths that resolve from the installed core package; run `_dev/tests/shipped-package-reference-contract.sh` before finalization.
- Coordinator request on builder decision D-09: add one focused test that pins the `gate_deferred` filter in `gateRepairsByDeferredParent` (a member of a UR- run that depends on a repair owned by another UR, with NO gate deferral, must not pull that repair into the run; `work-reference.md` says the deferred-parent repair is the only cross-UR widening allowed). Commit it on the builder branch BEFORE your first merge (one merge, one range; `git -C <worktree> commit`), confirm it fails with the filter removed and passes with it, add its name to `REQ-770-probe.sh`, and record it as a coordinator addendum decision. If the builder branch moved, re-run the probe.
- Builder decisions D-06 (admission helper `gateRepairsForMembers` unchanged), D-07 and D-08 (extra guard rows) are in the hand-back; carry them into the REQ.
- The GREEN commit also changed Run scope prose in an action file: the Restatement Sweep must check every restatement of the run-scope / continuation / repair-order rules across `skills/do-work/actions/` and docs.
- Reviewer: the run's preferred reviewer is Gemini 4 Neon (see guide section 6). Tell it to check each of the four reproductions in the REQ's Review Evidence against the new tests.
- Never edit anything under /Users/t2/.claude/.
