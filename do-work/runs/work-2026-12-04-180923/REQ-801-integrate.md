# REQ-801 integrator brief — run work-2026-12-04-180923

- REQ: REQ-801 (coordinated-run integrators build the finalization manifest with `finalize --auto-manifest`; `make-manifests.py` is deleted and `prep-payloads.py` also writes `release-manifest.json`)
- REQ path: do-work/working/REQ-801-coordinated-runs-finalize-auto-manifest.md
- UR: UR-215 (do-work/user-requests/UR-215/input.md; members REQ-801, REQ-802, REQ-803)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-180923/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-04-180923)
- Hand-back: do-work/runs/work-2026-12-04-180923/REQ-801-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-801-coordinated-runs-finalize-auto-manifest (base a67a3d44, tip 84dab63f; 1 GREEN commit, 3 files, +20 -56; no RED commit (no Go change, D-05))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-801-coordinated-runs-finalize-auto-manifest
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-04T18:09:40Z. `dispatch_at` is already stamped in the REQ.
- Route: B (pre-flight recorded by the builder) · tdd: false. Read D-01 to D-07 in the REQ; D-02 (no `--writer`), D-04 (`--earlier-merge-hash` per earlier merge), D-07 (the planner picks commit paths) matter to you.
- Closes UR-215: NO (REQ-802 integrates after you and closes it). Flat archive path `do-work/archive/REQ-801-coordinated-runs-finalize-auto-manifest.md`; UR_CLOSES=0.
- Release: none. Only `_dev/` files change (RELEASE-WITHOUT-SHIPPED-CHANGE in `_dev/primes/prime-releases.md`). Re-read VERSION right before prep-payloads; other members of this run may release before you.
- Members finalized before you: REQ-803 (0.335.32; UR-215, flat archive; read its integration report `do-work/runs/work-2026-12-04-180923/REQ-803-integration-report.md`). Members still in flight: REQ-802 and REQ-804 (both handed back; their integrators run after you, one at a time). No agent is building now, so no lock is needed. Never stage their files. Never stage their files.
- Last successful integration of UR-215: NO (REQ-802 runs the sweep). No Restatement Sweep.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-04-180923/REQ-801-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, one focused review. Ask it to check by name: (a) `git grep -n make-manifests -- _dev skills` is empty and nothing else calls the deleted helper; (b) `prep-payloads.py` writes a release manifest whose shape matches what `finalize --auto-manifest --release-manifest` reads (field names, sha256 per payload, entry_title rule in D-01); (c) guide section 9 is one honest flow for both release and no release, with no leftover `NO_RELEASE` or placeholder payload step; (d) the file got shorter, with no new prose that restates CLI behaviour the refusals already name.
4. **This REQ changes your own finalization step.** The guide you read at your start still has the old section 9 (make-manifests). After your merge, re-read section 9 from main and finalize with the NEW flow: no `prep-payloads.py` (no release), no `--release-manifest`, one `finalize --auto-manifest ... --emit`, then `finalize --manifest` on the emitted file. If the new flow refuses for a reason the REQ did not foresee, fix the guide inside this REQ if it is a one-line fix, otherwise report it and finish with the command the refusal names. Report in your integration report whether the new flow worked first try: it is the evidence for this REQ.
5. Lesson: only if a real one comes out of point 4.
