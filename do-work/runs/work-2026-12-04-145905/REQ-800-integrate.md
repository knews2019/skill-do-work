# REQ-800 integrator brief — run work-2026-12-04-145905

- REQ: REQ-800 (the qualify / scope-drift check reads a backticked token as a path only when it contains a slash, ends in a lowercase extension, or names an existing file at the repository root)
- REQ path: do-work/working/REQ-800-qualify-backticked-token-path-rule.md
- UR: UR-214 (do-work/user-requests/UR-214/input.md; members REQ-798, REQ-799, REQ-800)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-145905/
- Shared guide (read it fully first): do-work/runs/work-2026-12-04-145905/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-04-145905/REQ-800-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-800-qualify-backticked-token-path-rule (base e725151d, RED d0e0fc88, GREEN tip fe350cd4; 3 files in internal/corehelpers (checks.go, checks_test.go, inventory.go))
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-800-qualify-backticked-token-path-rule
- Builder: Claude Opus 5.5 (high), one plan-and-build agent (it recorded pre-flight itself if its route needs one).
- Dispatch instant (for the builder-work timing event): 2026-12-04T15:25:27Z. `dispatch_at` is already stamped in the REQ.
- Route: B · tdd: true · pre-flight recorded by the plan-and-build agent. Builder decisions: D-01 (the path rule above), D-03 (firstBacktickedPaths and its two tests deleted), D-04 (one table test; the probe names the two final tests).
- Closes UR-214: YES (the last of its three members to integrate). UR_CLOSES=1 with UR_ID=UR-214: archive path `do-work/archive/UR-214/REQ-800-qualify-backticked-token-path-rule.md`; the closure also moves REQ-798's and REQ-799's flat archive files and input.md. List any documents the closure rewrites in `commit_paths` when prepare names them.
- Release: yes, patch (shipped CLI behaviour changes). Re-read VERSION right before prep-payloads; other members of this run may release before you.
- Members finalized before you: REQ-796 (0.335.28, closed UR-212), REQ-798 (0.335.29; UR-214, flat archive), REQ-799 (no release; UR-214, flat archive; created `_dev/coordinated-runs/`). Read REQ-799's integration report. Members still in flight: REQ-797 (handed back at fde64eed; its integrator runs after you, so nothing else writes in ROOT while you run). Never stage their files.
- Last successful integration of UR-214: YES. Run its Restatement Sweep (point 5).
- Mid-run addendum text: none
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ (rigor matched to size)

1. Probe: `--probe-file do-work/runs/work-2026-12-04-145905/REQ-800-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was Claude, so use the guide's Gemini reviewer, one focused review. Ask it to check by name: (a) the rule accepts every real path form the existing tests and recent REQ Scope lists use (relative paths, root files such as VERSION and justfile, dotted file names) and rejects Go identifiers, method calls such as os.Lstat, version numbers such as 0.335.28 and flags; (b) one shared predicate serves every reader, with no second copy (`git grep -n "Backtick" skills/do-work/tools/do-work-cli/internal/`); (c) the entry-path sweep: every command that reads Scope or Implementation Summary paths (qualify, scope drift, lifecycle advance, finalization, doctor, repair validation) reaches the predicate; (d) the existing-file test at the repository root cannot be fooled into accepting a word that happens to match a root file in an unwanted way, and reads the right root in a worktree; (e) the deleted reader served only its own tests; (f) anti-bloat.
4. Shared-folder cleanup (REQ-799 D-07): REQ-799 integrates before you and creates `_dev/coordinated-runs/`. Delete the two backtick-trap sentences there (PREDISPATCH-GUIDE.md step 6 and INTEGRATOR-GUIDE.md section 4) once your merge is on main, in your finalization commit_paths, and record it as a decision. Do not edit any do-work/runs/ folder.
5. Restatement Sweep (UR-214, last member): grep shipped prose, primes and _dev/coordinated-runs/ for sentences that restate (a) how findings are offered (REQ-798: one rule in review-work.md Step 10), (b) per-run guide copies (REQ-799), (c) that every backticked token is read as a path (REQ-800: `git grep -n -i "backtick" skills/ _dev/`). Fix prose that is now wrong; leave CHANGELOG history and archived records.
6. Optional, same files as point 4: REQ-799's integration report lists two nits in `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (step 9 names a worktrees folder no brief value lists; step 3 names helpers/set-estimate.py without its folder prefix). Fix them in the same edit if each is one line; otherwise leave them.
7. Known helper bug: this run's `helpers/make-manifests.py` hashes release payload files even with NO_RELEASE=1; you release, so it does not affect you.
8. Lesson: only if the builder proposed a real one.
