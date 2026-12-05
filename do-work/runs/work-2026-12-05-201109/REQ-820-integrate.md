# REQ-820 integrator brief — run work-2026-12-05-201109

- REQ: REQ-820 (delete the folded-value refusal and the leading-zero quoting rule)
- REQ path: do-work/working/REQ-820-delete-folded-refusal-and-leading-zero-quoting.md
- UR: UR-222 (do-work/user-requests/UR-222/input.md). UR-222 has one member: REQ-820.
- Run dir: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-05-201109/
- Shared guide (read it fully first, from main at your start): _dev/coordinated-runs/INTEGRATOR-GUIDE.md; helpers in _dev/coordinated-runs/helpers/ (gate.sh and heavy.sh take the run id first: work-2026-12-05-201109). The run's gate checkout `.git/work-run-work-2026-12-05-201109/drain-head` exists; never create or remove it.
- Hand-back: do-work/runs/work-2026-12-05-201109/REQ-820-handback.md (read it fully)
- Operative name / branch: worktree-agent-REQ-820-delete-folded-refusal-and-leading-zero-quoting (base 3edcf9d0, tip 3561e3a8; RED fa0be622, GREEN 3561e3a8; 4 files, 16 insertions, 38 deletions)
- Worktree: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-820-delete-folded-refusal-and-leading-zero-quoting
- Builder: OpenAI Codex gpt-6.2-sol (high), one plan-and-build agent.
- Dispatch instant (for the builder-work timing event): 2026-12-05T20:11:21Z. `dispatch_at` is already stamped in the REQ.
- Route: A · tdd: true. No pre-flight (Route A). Read D-03 (the builder added no dedicated `0123456` verify test, because the existing provenance test uses a hash Git resolves; the writer table case covers the bytes, and your acceptance check 4(b) covers the verify path with the real CLI).
- Closes its UR: YES (the only UR-222 member). Run the UR-closing steps the guide gives (restatement sweep, contract-regressions after the closing finalization).
- Release: yes, patch (shipped CLI Go code under skills/do-work/tools/do-work-cli). Re-read VERSION right before prep-payloads. The changelog entry says plainly that two rules added in 0.335.41 and 0.335.43 are removed, and why: each one broke a neighbour.
- Members finalized before you: none. Members still in flight: none. Every UR-219, UR-220 and UR-221 record belongs to a finished earlier run: never touch them.
- Last successful integration of its UR: YES.
- Mid-run addendum text: none
- Private scratch folder: /private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/integ-REQ-820/ (create it; delete nothing outside it).
- Do NOT run Step 10 (no loop, no `advance --checkpoint`, no `recover`). Nothing under /Users/t2/.claude/ is ever edited. Never push.
- Commit by exact path only (`git add -- <exact paths>` then plain `git commit` after the cached-name check; `git commit <path>` refuses an untracked file). Commit trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Points specific to this REQ (rigor matched to size)

The maintainer's direction for this REQ: simple, YAGNI, delete instead of add. Quote from the UR: "I don't want with every little change to keep changing files just for the sake of changing. I need a simple and robust architecture." Apply it to your own work too: add no rule, no helper and no extra test during integration, and treat any review finding that is not a real break as report-only.

1. Probe: `--probe-file do-work/runs/work-2026-12-05-201109/REQ-820-probe.sh`.
2. Heavy lanes: run exactly the lanes the classifier selects; add none on your own. A skip is not a pass.
3. Reviewer: the builder was OpenAI Codex, so use a Claude reviewer: the native Agent tool, foreground, general-purpose, no model override (one focused quick scan). Say which reviewer you used in ## Review. Ask it to check:
   (a) the Go code got shorter and nothing was added besides the two changed tests (and at most one small verify check);
   (b) `ParseDocument` now fails only for missing or unclosed frontmatter, so its three callers that read a parse error as a broken file are right again: `isBlankedDocument` (`internal/cleanup/cleanup_git.go:124`), `damagedRecordFinding` (`internal/doctor/doctor_scan.go:446`) and the periodic check (`internal/toolboxcommands/periodic_check.go:688`);
   (c) only the all-digit leading-zero check left `isPlainScalar`; the checks for a leading `-`, a leading `:` and a trailing `:` stay;
   (d) `docs/product-requirements/core-cli.md` lines 217, 219 and 298 match the code, and no other line changed;
   (e) restatement sweep for the two deleted rules: `git grep -n -i "folded block\|leading zero\|TestParseDocumentRefusesFoldedBlockScalar" -- skills docs/product-requirements _dev ':!*CHANGELOG*'`. A stale restatement is deleted to a pointer or to nothing; old changelog entries and archived REQ files are history and stay.
4. Acceptance, with the real CLI in a scratch repository (two short checks, both reproduced as failures on main before this REQ):
   (a) an archived REQ committed as v1, then committed again with `summary: >-` plus two indented lines and an Implementation Summary: `doctor` must not print `BLANKED-RECORD` for it, and `cleanup --dry-run` must not print `BLANKED-RECORD-REQUIRES-CONSENT`;
   (b) `record-commit-hash --request-path <R> --implementation-hash 0123456`, commit the file, then the `--verify` form: it must succeed, and the file holds `commit: 0123456` with no quotes.
   Ready-made scratch repositories from the review (you may copy them, never edit them in place): `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/af1618c6-6203-4459-b2ba-f86a6b4a1877/scratchpad/foldrepo` and `.../scratchpad/hashrepo`.
5. TDD: confirm the RED commit fails for the stated reason (the two rules still exist).
6. Gate: check `uptime`; if the 1-minute load is above 10, wait inside ONE Bash loop until it drops (`until [ "$(sysctl -n vm.loadavg | awk '{print int($2)}')" -lt 10 ]; do sleep 30; done`) before the gate.
7. After finalization, state the released version on the report's first line.
8. Lesson: one entry is wanted if the review confirms it, because this REQ exists only because of it: a new refusal or a new quoting rule changes what every existing caller of the changed function may assume, so check the callers before adding it (families `rule-direction-checked-against-callers`, `destructive-next-argv`). Use the guide's lesson helper; one bullet, no more.
9. `docs/product-requirements/core-cli.md` line 812 records the earlier answer ("Fix both: REQ-810 and REQ-809"). The builder was told to leave it. Keep the line and add one short pointer at its end, so the living document stays true: the REQ-809 refusal was removed again by REQ-820 on 2026-12-05, and a folded value reads as `>`. Change nothing else on that line. Never edit the archived REQ-808, REQ-809 or UR-219 files: closed records stay as they were written.
