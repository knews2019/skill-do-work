# REQ-777 integrator brief — run work-2026-12-03-222020

- REQ: REQ-777 (id allocators never reuse a retired REQ or UR id)
- REQ path: do-work/working/REQ-777-id-allocators-never-reuse-retired-ids.md
- UR: UR-202 (do-work/user-requests/UR-202/input.md, section C3)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-777-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-777-id-allocators-never-reuse-retired-ids (base b65c4aed, tip 48845ad2)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-777-id-allocators-never-reuse-retired-ids
- Builder: GPT-6.2 Sol (high), T3 delegate
- Dispatch instant (for the builder-work timing event): 2026-12-03T22:48:40Z. `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: B · tdd: true · impact: impact-rule-change
- Closes UR-202: NO (other members remain). Archive path: flat `do-work/archive/REQ-777-id-allocators-never-reuse-retired-ids.md`. UR_CLOSES=0.
- Release: yes, patch. Re-read VERSION right before prep-payloads (REQ-775 releases before you; never assume its number).
- Members finalized before you: REQ-775 (baseline action), released as 0.335.6 at `785d9482`. Set aside: none. Members building beside you: REQ-781 (stale run sweep) and possibly REQ-779 / REQ-774; their working files and run files may be dirty; leave them alone.
- Last successful integration of the run: NO (no wave-end Restatement Sweep; the per-REQ sweep in the review still applies).
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-777-probe.sh` (about 30 s cold; it asserts the six named tests and the byte-identical fixture blocks).
2. The board package `skills/do-work-board/tools/queue-kanban` changed. Read `_dev/primes/prime-kanban-board.md` before review: no independent board version (the root CHANGELOG entry covers it), never commit build outputs, and the write-surface count is unchanged (`next-req` still creates one marker; it now refuses earlier).
3. The board suite took 81 s in the builder's worktree. Its browser lane is heavy-only; the heavy plan decides whether it runs. A heavy browser lane that reports "skipped" is not a pass: set `QUEUE_KANBAN_BROWSER` if the plan selects it.
4. Builder decisions D-10 (exhaustion error at `math.MaxInt`) and D-11 (an unlistable queue root or archive directory counts as an unreadable retired file) are accepted unless the review finds a problem; carry them into `## Decisions`.
5. Seam for later integrators: REQ-781 also edits `internal/repositorymodel/repository_model.go`. REQ-777's line ranges are in the hand-back's `## Integration seams`. If REQ-781 lands first, a textual conflict there is resolved by keeping both changes.
6. Proposed lesson from the hand-back goes to the CLI lessons satellite only if it is true and not already present.
</content>
</invoke>
<invoke name="Bash">
<parameter name="command">cd /Users/t2/Desktop/e1-experimental-repos/skill-do-work2; R=do-work/runs/work-2026-12-03-222020; git commit -q -m "[REQ-777] builder hand-back landed: stamps and integrator brief

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>" -- do-work/working/REQ-777-id-allocators-never-reuse-retired-ids.md $R/REQ-777-integrate.md 2>&1 || { git add -- $R/REQ-777-integrate.md && git commit -q -m "[REQ-777] builder hand-back landed: stamps and integrator brief

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>" -- do-work/working/REQ-777-id-allocators-never-reuse-retired-ids.md $R/REQ-777-integrate.md; }; git log --oneline -1; sed -i '' 's/| 2026-12-03T22:48:40Z | building |/| 2026-12-03T22:48:40Z | handed back, waiting for integrator |/' $R/manifest.md; git commit -q -m "[UR-202] run manifest: REQ-777 handed back

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>" -- $R/manifest.md; git log --oneline -1; tail -2 $R/REQ-775-progress.log