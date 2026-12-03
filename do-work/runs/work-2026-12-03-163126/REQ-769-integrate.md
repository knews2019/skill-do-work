# REQ-769 integrator brief — run work-2026-12-03-163126

- REQ: REQ-769 (cleanup Pass 5 keeps a checkout with hidden tracked edits, reads request state from the invoking checkout, passes an offline locked worktree)
- REQ path: do-work/working/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md
- UR: UR-199 (do-work/user-requests/UR-199/input.md)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-163126/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-163126/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-163126/REQ-769-handback.md
- Operative name / branch: worktree-agent-REQ-769-cleanup-hidden-edits-offline-lock (tip 51a30ebc, base 0bbe5683)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-769-cleanup-hidden-edits-offline-lock
- Builder: OpenAI Codex gpt-6.2-sol (high)
- Dispatch instant (for the builder-work timing event): 2026-12-03T16:38:16Z. The coordinator already stamped `builder_handback_at` and recorded the builder-work timing event at hand-back; SKIP both and say so.
- Route: B
- tdd: true
- Closes UR-199: NO, REQ-770 is still building (UR_CLOSES=0); archive path flat do-work/archive/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md
- Release: yes, patch. Re-read VERSION right before prep-payloads (0.335.1 at run start; expected 0.335.1 to 0.335.2).
- Members already finalized in this run: none. Set aside: none. REQ-770 (queue-mode advance fixes) is still building in its worktree; it is claimed in do-work/working/ and is NOT set aside.
- Last successful integration of the run (run the Restatement Sweep): NO (REQ-770 integrates after you and runs the sweep).
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

Notes
- GREEN probe: do-work/runs/work-2026-12-03-163126/REQ-769-probe.sh
- Pre-flight was recorded by the coordinator (`## Pre-Flight` written). A plain `advance REQ-769` may still answer `preflight` / `ADVANCE-GATE-INPUT-REQUIRED`; re-pass `advance REQ-769 --request-path do-work/working/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- bash do-work/runs/work-2026-12-03-163126/REQ-769-preflight-probe.sh` to see success. If that rewrites `do-work/working/baseline.json`, restore it with `git checkout -- do-work/working/baseline.json`.
- Your private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integrate-REQ-769/
- Commit the builder's untracked run files in your step-0 run-artifacts commit: REQ-769-handback.md, REQ-769-progress.log, and this brief. Leave the sibling's untracked run files (REQ-770-handback.md, REQ-770-progress.log) alone.
- Write your final report to do-work/runs/work-2026-12-03-163126/REQ-769-integration-report.md and add it, the review file and the progress log to commit_paths.
- Lessons: Go lessons go to `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, beside their family block.
- CHANGELOG: use the builder's proposed entry, edited for truth; load `skills/do-work/crew-members/anti-slop.md` first. Name files in plain words or with paths that resolve from the installed core package; run `_dev/tests/shipped-package-reference-contract.sh` before finalization.
- Builder note to judge: its hidden-edit check compares blob content, so an executable-bit-only change on a skip-worktree / assume-unchanged file is not detected. Decide whether that is acceptable for this REQ (the REQ names content edits); if you keep it, record it as a decision and a report-only discovered task.
- Pre-dispatch decision D-01 widened F1 into the shared dirt reader `worktreeDirtyPaths`, so `worktree remove` / `worktree status` also change behavior. Make sure the review checks those callers and that the CHANGELOG entry says so.
- Reviewer: the run's preferred reviewer is Gemini 4 Neon (see guide section 6). Tell it to check each of the three reproductions in the REQ's Review Evidence against the new tests, and the sparse-checkout control.
- Never edit anything under /Users/t2/.claude/.
