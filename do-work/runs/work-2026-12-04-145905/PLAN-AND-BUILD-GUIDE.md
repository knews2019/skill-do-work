# Plan-and-build guide — run work-2026-12-04-145905 (one small REQ, rigor matched to size)

ROOT = /Users/t2/Desktop/e1-experimental-repos/skill-do-work2. RUN = ROOT/do-work/runs/work-2026-12-04-145905. One agent per REQ plans, records pre-flight and builds; one integrator per REQ merges and releases after. REQ-NNN below means your REQ. A sibling plan-and-build agent may run at the same time for another REQ: it writes only its own REQ file and RUN/REQ-<its id>-* files, and another maintainer session may be open, so touch only the paths below.

## Part 1: plan (in ROOT)
Follow `RUN/PREDISPATCH-GUIDE.md` steps 1 to 9 for your REQ, with these changes:
- Keep it proportional: Triage, the estimate, the Plan skip note, Exploration with file:line pointers, Scope. No extra sections.
- Step 7: you record pre-flight yourself. It rewrites the shared `do-work/working/baseline.json`, so a sibling agent must not record at the same moment: run the advance below inside one Bash call that first takes the lock with `until mkdir RUN/preflight.lock 2>/dev/null; do sleep 5; done` and removes it with `rmdir RUN/preflight.lock` afterwards, even when the advance fails. write `RUN/REQ-NNN-preflight-probe.sh`, run it once, then run
  `bash skills/do-work/tools/do-work-cli.sh --repo-root ROOT --format json advance REQ-NNN --request-path <P> --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- bash RUN/REQ-NNN-preflight-probe.sh`
  The gate evidence is the repository gate exit 0 (202s) at `166aaa2e` (REQ-796's merge, run by its integrator); since then only release files, one lesson and `do-work/` records changed (check with `git diff --stat 166aaa2e HEAD -- . ':!do-work'`; if code changed, stop and report). Then append `## Pre-Flight` with `req append-section REQ-NNN --section Pre-Flight --from <file>` in the shape of the previous runs' sections (Git / Tests baseline / Dependencies lines, citing that gate), checked by "work action (plan-and-build agent)".
- Step 8: write `RUN/REQ-NNN-probe.sh` (the GREEN probe) with the new test names fixed as a decision.
- Step 9: skip the separate builder brief; write the decisions into the REQ instead.
- Record timing with `record-timing-event --request REQ-NNN --run work-2026-12-04-145905 ...`.

## Part 2: build (in the worktree)
The coordinator already created the worktree `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/<your operative name, given in your dispatch prompt>` (branch of the same name, from main). cd there for every build command.
- RED commit (tests only, failing for the stated reason) first, then GREEN. Subjects start with `[REQ-NNN]`; trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push.
- Run the focused Go suites of the package you touched and the contract scripts the REQ names; never `_dev/tests/maintainer-verify.sh`. A 30-second per-file budget that fails once under load is rerun once and both runs are recorded.
- Follow every rule in `_dev/primes/prime-kanban-board.md` for board changes (versioning, build outputs, parser lock-step) and say in the hand-back which ones applied.
- Never edit `CHANGELOG.md`, `VERSION` (any copy), or any `do-work/` path in the worktree.

## Write boundary
- In ROOT you may write only: your REQ file `do-work/working/REQ-NNN-*.md`, `do-work/working/baseline.json` (through the pre-flight advance only), and `RUN/REQ-NNN-*` files. Never `git add`/`commit`/`stash`/`checkout` in ROOT; the coordinator commits your ROOT files by exact path.
- Never run `recover`, `advance` without your REQ id, `advance --checkpoint`, or `cleanup`. Nothing under `/Users/t2/.claude/` is ever edited. Scratch: `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/31b3af1f-ca9d-4785-a93a-b4d24cdc0d2e/scratchpad/build-REQ-NNN/`; delete nothing outside it.
- Never ask the user a question. Open choices become D-XX decisions. If the suite contract forbids part of the REQ, finish the rest and write a `pending-answers` follow-up through the capture tool's documented path with your recommended alternative, and say so in the hand-back.

## Hand-back
Write `RUN/REQ-NNN-handback.md` with: `## Commits`, `## Files`, `## Scope changes`, `## Red-green evidence`, `## Verification`, `## Decisions`, `## Discovered Tasks`, `## Proposed CHANGELOG entry` (descriptive title plus the "what changes for an installed copy" line), `## Proposed lesson` (one bullet or "none"). Final message under 1200 characters: route, branch tip, commits, tests with results, pre-flight recorded (yes/no), decisions the integrator must know.
