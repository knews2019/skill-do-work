# REQ-775 integrator brief — run work-2026-12-03-222020

- REQ: REQ-775 (baseline action writes one feature area's product rules)
- REQ path: do-work/working/REQ-775-baseline-action-writes-one-area-product-rules.md
- UR: UR-202 (do-work/user-requests/UR-202/input.md, section C1)
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/
- Shared guide (read it fully first): do-work/runs/work-2026-12-03-222020/INTEGRATOR-GUIDE.md
- Hand-back: do-work/runs/work-2026-12-03-222020/REQ-775-handback.md (read it fully, including `## Addendum (review fixes)` at the end)
- Operative name / branch: worktree-agent-REQ-775-baseline-action-writes-one-area-product-rules (base 718efa9d, tip 3abd598e)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-775-baseline-action-writes-one-area-product-rules
- Builder: Claude Opus 5.5 (native subagent of the coordinator)
- Route: B · tdd: false
- Closes UR-202: NO (six members remain). Archive path: flat `do-work/archive/REQ-775-baseline-action-writes-one-area-product-rules.md`. UR_CLOSES=0.
- Release: yes, patch. Re-read VERSION right before prep-payloads (0.335.5 at run start; another integrator never runs at the same time as you).
- Members finalized before you: none. Set aside: none. Members still building beside you: REQ-777 and REQ-781 (pre-dispatch or builders; their working files and run files may be dirty; leave them alone).
- Last successful integration of the run: NO (no wave-end Restatement Sweep; the per-REQ sweep in the review still applies).
- Mid-run addendum text: none.
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`).

## What the coordinator already did (do not redo)

The coordinator ran the first half of integration itself before switching to coordinator mode:
- Pre-flight recorded (`## Pre-Flight`). Timing stamps `dispatch_at`, `builder_handback_at`, `integration_at` are written. The builder-work timing event was NOT recorded and must be SKIPPED: the hand-back landed at 22:33:56Z and recording now would charge the builder with the wait; say so in `## Testing` or the report.
- First merge: `<pre>` = `b077f8ed`, first merge `003f354e` (`worktree merge REQ-775`). KEEP `b077f8ed` as `<pre>` for every later step.
- `## Scope` (with the D-01 scope change), `write_set`, `## Decisions` (D-01..D-07), `## Implementation Summary`, P-A-U ticks, `## Qualification` (qualify + scope-drift satisfied on `b077f8ed..003f354e`).
- Repository gate at `003f354e`: exit 0 in 170 s (stage reuse off). Not yet fed to the advance test gate.
- Review: done by an independent Claude reviewer on `b077f8ed..003f354e`, report `do-work/runs/work-2026-12-03-222020/REQ-775-review.md` (88%, Approve). The coordinator decided the fixes and the builder made them on its branch: I1 → D-08 (second `| Request | Area |` table and the mapping rule), I2 → D-09 (prime `## Stakes` keeps no `Req:` restatement when a requirements file exists), M1 (parse contract), M2 (unreadable-REQ test), M3 (package content lists), N1 (duplicate rules lines).

## What you do

1. Enter with `advance REQ-775 --request-path <P>`; read the hand-back addendum.
2. Commit the dirty run artifacts first (step 0 of the guide): this brief, `REQ-775-handback.md`, `REQ-775-progress.log`, and your working REQ if dirty.
3. Re-merge: `worktree merge REQ-775` (it reports the previous merge as `pre`; keep `b077f8ed`). Cumulative range `b077f8ed..<merge2>`.
4. Update the REQ: add D-08 and D-09 (orchestrator decisions from review, with the reason) and any builder addendum decisions to `## Decisions` (bump the counter), add new files from the addendum to `## Scope` (marked "added at review") and `write_set`, update `## Implementation Summary` (files and what was done). Re-run qualify on `b077f8ed..<merge2>`; if `advance` refuses a second qualify call because `## Qualification` exists, extend the existing `## Qualification` text with the re-run result instead.
5. Test gate at `<merge2>` (guide section 5): quiet machine, `helpers/gate.sh`, then the advance test gate with `--probe-file do-work/runs/work-2026-12-03-222020/REQ-775-probe.sh`. Add the new unreadable-REQ test name to the probe first (keep it under 30 s). Write `## Testing`.
6. Review: send a short delta re-check of `003f354e..<merge2>` to ONE reviewer (guide section 6; Gemini preferred) that checks I1, I2, M1, M2, M3, N1 against the code and does a restatement sweep for the prime `## Stakes` / `Req:` change; then append `## Review` summarising the first review (88%, findings and their resolution) and the re-check, with your own `date -u`.
7. Builder decision D-10 (a cross-cutting prime may stay out of every area row; its requests are assigned in the `| Request | Area |` table) is accepted by the coordinator: carry it into `## Decisions` as a builder decision.
8. Guide sections 7 to 11: lessons (the builder's proposed `consumer-path-citation` bullet goes to `_dev/primes/lessons-action-files.md`, edited for truth), heavy plan and drain, finalization, worktree cleanup, report.
