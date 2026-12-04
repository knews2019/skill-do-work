# REQ-790 integrator brief — run work-2026-12-04-103429

- REQ: REQ-790 (finalize --auto-manifest checks provenance and earlier merges before its dry run, through one validateProvenance)
- REQ path: do-work/working/REQ-790-auto-manifest-checks-provenance-before-dry-run.md
- UR: UR-208 (do-work/user-requests/UR-208/input.md; REQ-790 is its only member; `addendum_to: REQ-784`, archived at do-work/archive/UR-205/REQ-784-release-guard-judges-every-merge-of-a-req.md)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-103429/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-103429/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-103429/REQ-790-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-790-auto-manifest-checks-provenance-before-dry-run (base 2031ca3c, RED dc7a61dc, GREEN tip 291173bc; 4 files in internal/finalization/)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-790-auto-manifest-checks-provenance-before-dry-run
- Builder: Claude Opus 5.5 (high), T3 delegate. Pre-dispatch by Opus 5.5.
- Dispatch instant (for the builder-work timing event): 2026-12-04T11:33:26Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible
- Closes UR-205: YES (UR-208's only member). UR_CLOSES=1, UR_ID=UR-208: archive path `do-work/archive/UR-208/REQ-790-auto-manifest-checks-provenance-before-dry-run.md`. Since REQ-789 (0.335.21) a closing finalization accepts dirty documents listed in `commit_paths`, so write your lesson and index refresh before finalizing and list them; add any path prepare names.
- Release: yes, patch. Re-read VERSION right before prep-payloads (0.335.21 after REQ-789).
- Members finalized before you: REQ-788 (0.335.20) and REQ-789 (0.335.21, closed UR-207). Read REQ-789's integration report.. Members still in flight (claimed in do-work/working/, not set aside): none. Never stage their files.
- Last successful integration of the run: YES, the run's last member. Restatement Sweep for the whole run: grep shipped prose and primes for sentences that restate (a) how auto-manifest validates a manifest or earlier merges (`work-finalization-reference.md`, `work-reference.md`), (b) which moves rewrite links (REQ-788: clarify answers and the defer gate now do), (c) when a closing finalization refuses a dirty document (REQ-789: only when `commit_paths` does not list it). Fix stale ones on the builder branch with a re-merge (same `<pre>`), or in the finalization if only maintainer files.
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-04-103429/REQ-790-probe.sh` (about 2 s; 9 named PASS lines plus a one-validator check).
2. Behavior widening the builder reports: the whole provenance check now runs before the dry run, so an unknown provenance mode or a bad implementation hash also returns FINALIZATION-AUTO-INPUT (previously some reached the guard first). Judge it intended (the REQ asks for the provenance check before the dry run) and record it as a decision; the reviewer should confirm no caller depended on the old codes (`git grep -n "RELEASE-SHIPPED-CHANGE-UNVERIFIABLE\|FINALIZATION-PREPARE-REFUSED" skills/ _dev/`).
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer. Standard review. Ask it to check: (a) one provenance validator: `validateManifest` and `handleAutoManifest` both call `validateProvenance`, and no copy of the switch remains; (b) the entry-path sweep: manual `--manifest`, `--auto-manifest`, `advance --finalization-manifest`, journal resume all still validate provenance exactly once with identical messages; (c) each new test pins a named requirement and fails without the fix where the REQ says RED (only the auto-manifest test is RED at base by design, D-05); (d) REQ-789's two `withLifecycleRefusalPaths` wraps are unchanged.
4. Lesson: only if the builder proposed a real one.
