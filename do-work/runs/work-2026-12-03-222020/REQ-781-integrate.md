# REQ-781 integrator brief — run work-2026-12-03-222020

- REQ: REQ-781 (cleanup lists stale run directories and sweeps them only with explicit consent)
- REQ path: do-work/working/REQ-781-cleanup-lists-and-sweeps-stale-run-directories.md
- UR: UR-202 (do-work/user-requests/UR-202/input.md, section C8)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-781-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-781-cleanup-lists-and-sweeps-stale-run-directories (base 78c281f7, RED 25c00589, tip 0847d5ea)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-781-cleanup-lists-and-sweeps-stale-run-directories
- Builder: Claude Opus 5.5 (high), T3 delegate
- Dispatch instant (for the builder-work timing event): 2026-12-03T22:51:10Z. `dispatch_at` and `builder_handback_at` are already stamped in the REQ.
- Route: B · tdd: true · impact: impact-user-visible
- Closes UR-202: NO (other members remain). Archive path: flat `do-work/archive/REQ-781-cleanup-lists-and-sweeps-stale-run-directories.md`. UR_CLOSES=0.
- Release: yes, patch. Re-read VERSION right before prep-payloads (REQ-775 and REQ-777 release before you; never assume a number).
- Members finalized before you: REQ-775 (baseline action, 0.335.6), REQ-777 (id allocators, 0.335.7 at `b8f4b87d`; it also made `defer-gate` refuse a retired id). Set aside: none. Members building beside you: possibly REQ-779, REQ-774, REQ-778; their working files and run files may be dirty; leave them alone.
- Last successful integration of the run: NO (no wave-end Restatement Sweep; the per-REQ sweep in the review still applies).
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## Points specific to this REQ

1. Probe: `--probe-file do-work/runs/work-2026-12-03-222020/REQ-781-probe.sh` (about 3 s; four named tests).
2. Merge seam: REQ-777 changed `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` first (its line ranges are in `REQ-777-handback.md` § Integration seams). REQ-781 adds only lines 70-71, 77 and 235 there (`RunManifestFile.ContentBytes`). If `worktree merge` reports a conflict, keep both sides and run `go build ./...` and both packages' tests before the gate.
3. Ask the reviewer to check this point by name: D-12 puts `do-work-cli cleanup --sweep-stale-runs` in the candidate finding's `next_argv`. The maintainer's rule is that deletion needs the user's explicit consent, and agents replay `next_argv`. Confirm that a loop or agent following `next_argv` cannot sweep without the user saying so (for example, the finding's stop reason makes it a user decision, not a mechanical continuation). If it can, the fix is to drop the argv from `next_argv` and name the command only in the message; take the guide's re-merge path for that fix.
4. Ask the reviewer to check D-11 (two untested paths: a file tracked between preflight and deletion, and the partial-removal risk label) and say whether the code path is at least obviously correct by reading.
5. The builder also edited `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (inside its write set). Check the bullet is true and carries a family tag per `_dev/primes/lessons-action-files.md`; refresh `lessons-index.md` tokens in the same commit if the guide's lessons step requires it.
6. A read-only dry run on the main checkout listed 53 stale runs and 8 held runs. Do not sweep them; that is the user's decision. You may mention the count in the report.
7. Builder decisions D-08 to D-12 are accepted unless the review finds a problem; carry them into `## Decisions`.
