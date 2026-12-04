# REQ-789 integrator brief — run work-2026-12-04-103429

- REQ: REQ-789 (a closing finalization names every dirty linking document and accepts the ones commit_paths lists)
- REQ path: do-work/working/REQ-789-closing-finalization-names-and-accepts-dirty-link-docs.md
- UR: UR-207 (do-work/user-requests/UR-207/input.md; members REQ-788 released 0.335.20, and REQ-789). UR-208 (REQ-790) is also in this run and depends on you.
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-103429/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-103429/REQ-789-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-789-closing-finalization-names-and-accepts-dirty-link-docs (base 7a282611, RED ad5de92a, GREEN tip 66f82722; 5 files in internal/finalization/)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-789-closing-finalization-names-and-accepts-dirty-link-docs
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T11:09:35Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible
- Closes UR-205: YES (UR-207's last member). UR_CLOSES=1, UR_ID=UR-207: archive path `do-work/archive/UR-207/REQ-789-closing-finalization-names-and-accepts-dirty-link-docs.md`; the closure also moves REQ-788's flat archive file and `input.md` into `do-work/archive/UR-207/`.
- Release: yes, patch. Re-read VERSION right before prep-payloads (0.335.20 after REQ-788).
- Members finalized before you: REQ-788 (0.335.20). Read its archive and integration report.. Members still in flight (claimed in do-work/working/, not set aside): none claimed. REQ-790 waits in do-work/queue/ behind depends_on on you.. Never stage their files.
- Last successful integration of the run: NO (REQ-790 follows). No Restatement Sweep beyond your own REQ's prose.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-103429/REQ-789-probe.sh` (about 3 s; 2 named tests plus a one-planner check).
2. Dogfood, the point of this REQ: after your merge the main tree's CLI runs this REQ's code, so your UR-207 closing finalization may carry the lesson and the `do-work/lessons-index.md` refresh INSIDE the finalization commit: write them before finalizing, list both in `commit_paths`, and finalize. The guide's "commit the lesson after finalization" workaround is exactly what this REQ removes; use it only if finalization still refuses, and then report that as a defect of this REQ. Also list any document the closure rewrites when prepare names it. After finalization, `bash _dev/tests/contract-regressions.sh` must pass with no hand link fix.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Standard review. Ask it to check by name: (a) safety: a dirty document is accepted only when `commit_paths` lists it, and the bytes the plan read are exactly the bytes committed (no window where a later edit slips in between digest and commit); (b) a dirty document NOT in `commit_paths` still refuses, names every dirty path in `affected_paths`, and changes nothing; (c) the entry-path sweep: every finalization entry (manual `--manifest`, `--auto-manifest`, `advance --finalization-manifest`, resume/recovery from a journal, `finalization_apply.go:61` per builder D-04) passes the paths through, including the untested apply line (ask whether it needs a test); (d) the prepare error text is unchanged, as the brief required.
4. Builder D-10: the refusal test pins one evidence line holding both "commit or restore" and "finalize again". Note it in Lessons Learned as a coupling to REQ-788's report-only "transition" wording finding.
5. Lesson: the builder's proposed lesson asks to edit the stale last sentence of `_dev/primes/lessons-releases.md` line 11; do that edit (it is the family `canonical-link-outlives-its-target` text) and refresh the index row.
6. Seam for REQ-790: confirm in your report that your only edits to `finalization_auto_manifest.go` are the two wraps at lines 195 and 209.
