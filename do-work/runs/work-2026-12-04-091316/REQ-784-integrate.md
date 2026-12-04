# REQ-784 integrator brief — run work-2026-12-04-091316

- REQ: REQ-784 (the release guard judges every listed merge of a REQ, not only the last one)
- REQ path: do-work/working/REQ-784-release-guard-judges-every-merge-of-a-req.md
- UR: UR-205 (do-work/user-requests/UR-205/input.md; members REQ-784, REQ-785, REQ-786)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-091316/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-091316/REQ-784-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-784-release-guard-judges-every-merge-of-a-req (base f692b31f, RED aebae4e4, GREEN tip 7a042b7c; 8 files, +256/-27)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-784-release-guard-judges-every-merge-of-a-req
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T09:19:44Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible
- Closes UR-205: NO (REQ-785 is still in flight). Archive path is the flat `do-work/archive/REQ-784-release-guard-judges-every-merge-of-a-req.md`; UR_CLOSES=0.
- Release: yes, patch. Re-read VERSION right before prep-payloads (0.335.16 at run start; REQ-786 finalized before you without a release).
- Members finalized before you: REQ-786 (test-only, no release; check its archive and integration report). Members still in flight (claimed in do-work/working/, not set aside): REQ-785 (UR closure rewrites links; builder may still be running or handed back and waiting). Never stage their files.
- Last successful integration of the run: NO. No Restatement Sweep.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-091316/REQ-784-probe.sh` (about 4 s; 3 new tests).
2. Dogfood: if this REQ reaches main in more than one merge (a review fix), finalize with the LAST merge as `implementation_hash` and the first merge in the new `earlier_merge_hashes` manifest field (add it to `make-manifests.py` output by hand or with a small edit). The CLI on main runs from source, so after your merge it already knows the field. Say in the report whether you used it.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Standard review. Ask it to check by name: (a) the entry-path sweep: every caller of the release guard and of `validateManifest` (manifest reader, auto-manifest `--earlier-merge-hash`, journal resume/recovery) handles `earlier_merge_hashes`, including a journal written before this field existed; (b) an earlier hash that is not on the first-parent line of `implementation_hash`, a duplicate, the same commit as `implementation_hash`, and any use under `primary_commit` are refused with messages naming the field; (c) commits from other work between two merges never count (the maintainer-only control test exists and fails without the fix); (d) a single-merge manifest and `primary_commit` give byte-identical behavior and journals; (e) the two doc edits (`work-reference.md`, `work-finalization-reference.md`) describe the field where integrators read the manifest shape, and nothing else restates the old one-commit rule (grep for it).
4. Builder D-10..D-12 are in the hand-back; D-12 says the brief named the wrong validator (`prepareManifestJournal`) and the check lives in `validateManifest`. Confirm there is one validation path.
5. Lesson: the builder proposed a bullet for family `guard-on-one-entry-path` in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`. Put it beside that family's existing bullets, with that file's blob-URL link form to the flat archive path. Refresh the `do-work/lessons-index.md` row.
6. CHANGELOG: the hand-back has a proposed entry; edit it for truth and the house rules.
