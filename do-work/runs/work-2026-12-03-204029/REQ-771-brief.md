# Builder brief for REQ-771 (queue-mode advance: one scope rule, repair first, one fold rule, dead branches out)

You build this request in your assigned worktree. The orchestrator merges, runs the repository gate, reviews, and releases.

- Branch and operative name `worktree-agent-REQ-771-queue-advance-one-scope-rule-repair-first-fold-simplify`.
- Worktree `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-771-queue-advance-one-scope-rule-repair-first-fold-simplify` (created from main at `c2ec56ec`).
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-771-queue-advance-one-scope-rule-repair-first-fold-simplify.md`. Its Detailed Requirements, Constraints, Red-Green Proof, Exploration and Scope are the contract.
- Write your hand-back to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-204029/REQ-771-handback.md`.
- Before and after any command you expect to take over a minute, append a `<UTC> <phase> <command>` line to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-204029/REQ-771-progress.log` (`date -u`; the second line carries the result).
- Keep both files out of the index and your commits. They are your only writable main-tree paths.

## Read first

1. `CLAUDE.md`, and under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, `testing.md`, `backend.md` (if present).
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, `_dev/primes/prime-action-files.md`. Use the bug-fix checklist in `skills/do-work/specs/bug-fix.md`.
3. The archived REQ-770 at `do-work/archive/UR-199/REQ-770-queue-advance-targeted-done-cross-ur-repair-claim-order-estimate-totals.md`: its Decisions D-01 to D-11 and Lessons Learned. D-07 (a parent named by its own `REQ-` token does not admit its repair) and D-10 (a member with no gate deferral does not bring in another UR's repair) must still hold.
4. In `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, read only the bullets tagged `[family: run-end-read-from-claim-ledger]`, `[family: closed-enumeration-for-a-condition]` and `[family: guard-on-one-entry-path]` (the whole file is over the budget).

## The rule of this batch

Fix by deleting branches, not by adding cases. A new mode check, flag or special case needs a written reason as a decision in the hand-back. The bolder Q1 (treat the serial loop as a `--continuous` run with bound 1) was rejected by the maintainer (D1 at capture): do not take it. Confirm each of Q1 to Q6 against the code before deleting; if one turns out to be needed, keep it and record why.

## Commit 1 — RED, tests only

Add four tests in `internal/lifecycleadvance/` (paths under `internal/` are relative to `skills/do-work/tools/do-work-cli`), one per Red-Green Proof case, driving the real CLI with the fixtures and helpers already in `run_scope_capacity_test.go`. Assert on typed JSON (claims, `frozen_members`, `stop_reason`, findings), never on an exit code alone. Choose descriptive names and list them in the hand-back.

1. `advance UR-3 UR-4 --fan-out 1`, a UR-4 member gate-deferred behind a ready repair and an ordinary ready UR-3 member: the repair is the claimed member.
2. A fresh serial `advance UR-3` whose only open member is a gate-deferred parent behind a ready repair owned by UR-5: the repair is in `frozen_members` on the first pass and is claimed.
3. `advance --simple` over a queue with a non-mechanical REQ and an assigned REQ, then a replay: the frozen members are only the selected REQs and the replay reaches `done`. Add the `--wave` variant from Q1 (a `--wave 0` run must not freeze a wave-1 REQ, and reaches `done`).
4. A fresh `advance REQ-X` on a gate-deferred parent with an unmet repair: the parent is not claimed and is reported waiting on the repair.

Run them on base and record each failure. A compile error or a setup refusal does not establish RED. If the base code cannot even parse a shape your test needs, say so and pick the closest shape that runs.

## Commit 2 — GREEN, code and prose

Do Q1 to Q6 as the request states them. Notes from exploration:

- `--dispatch-bound` goes, so a continuation is recognized by its `--run-member` tokens (and `--active-ceiling`). The JSON output field `dispatch_bound` in `internal/resultmodel/result_model.go` is output and stays; derive its value (the ceiling, or 1 with no ceiling). `internal/resultmodel/result_model_test.go:220` only formats a given argv string; leave it.
- The `--frozen-member` upgrade test in `run_scope_capacity_test.go` (about `:685-698`) and the legacy-bound test near `:425` change to expect `ADVANCE-USAGE`, or go if nothing else remains to prove. Name each changed expectation as a decision.
- Every REQ-770 test must pass unchanged, or its changed expectation is named as a decision with the requirement that changed it (Q2 changes the explicit-parent behavior; `TestExplicitMemberWithUnmetDependencyIsClaimedOnReplay` and `TestReturnedExplicitMemberWaitsForItsDependency` are the likely ones).
- Keep: slot filling in `dispatchOrder`, the `openQueueRecord` / `queueRequestForID` difference, per-token order across `REQ-` and `UR-` tokens (`TestMixedExplicitAndURTargetsKeepCallerAnchorsAndPriorityEachExpansion`), and `TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue`. Do not add the UR graph-depth tiebreak to untargeted runs.
- Q6 prose: `skills/do-work/actions/work-reference.md` *Session state and baseline*, the ordinary-parent bullet in `skills/do-work/actions/work-exploration-reference.md`, *Run scope* in `skills/do-work/actions/work-selection-reference.md`, and the restated lifetime sentence in `skills/do-work/actions/fan-out-reference.md:124`. Then `git grep` the whole `skills/` tree for any other sentence that restates the removed rules (`suppress`, `closure`, `replayable`, `dispatch-bound`, `frozen-member`) and fix it in place. Keep what the agent must do: replay the continuation until it is empty and read `stop_reason`.

Stay inside the Scope file list. A needed file outside it goes under `## Scope changes` with its reason. Leave `VERSION`, changelogs, lessons files and all `do-work/` paths to the orchestrator.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`: `go test ./internal/lifecycleadvance/... ./internal/nextselection/... ./internal/resultmodel/...`, `go vet` on the same packages, `gofmt -l` on the changed files.
2. From the worktree root: `bash _dev/tests/shipped-package-reference-contract.sh`, `python3 _dev/tests/instruction-reading-volume.py`, `bash _dev/tests/contract-regressions.sh`, `git diff --check`. Rerun a 30-second per-file budget failure once under load and record both runs.
3. Write a GREEN probe at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-204029/REQ-771-probe.sh` in the shape of `do-work/runs/work-2026-12-03-163126/REQ-770-probe.sh` (exec bash -s heredoc, `-timeout 25s`, a PASS line required per test) naming your four new tests plus the REQ-770 tests that still apply. It is a main-tree file you may write; keep it out of commits. Run it in the worktree.
4. Prove the deletions: `grep` finds no `holdDeferredParents`, `FoldedGateRepairs`, `gateRepairsByDeferredParent`, `--frozen-member`, `--dispatch-bound` or `appendQueueFailure` in non-test Go.
5. Mutation check: break each new rule one at a time (repair-first ranking, the fold reading `depends_on`, the `gate_deferred` requirement in `gateRepairsForMembers`, the selection hold of an explicit deferred parent, the scope value at each place) and record which test fails. Restore and re-run.
6. Report the real net line count of Go (non-test and test separately) with `git diff --stat`.

The repository gate `_dev/tests/maintainer-verify.sh` belongs to the orchestrator: do not run it. Commit by exact path, RED first, GREEN second. Subjects start with `[REQ-771]`; each message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push, merge or touch `/Users/t2/.claude/`. Record any open choice as a decision (D-01 onward; the REQ has none yet) and continue.

## Hand-back headings

- `## Commits` — RED and GREEN hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — each named test's RED failure and GREEN pass, plus mutation results.
- `## Verification` — commands, results, runtimes, retries; the deletion grep; the net line counts.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in the branch diff).
- `## Decisions` — D-01 onward, each with its reason; mark DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`.
- `## Proposed CHANGELOG entry` — a descriptive title and a short "What changes for an installed copy" paragraph. Say that a continuation saved by 0.335.3 or older now fails with `ADVANCE-USAGE`.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — what you read, whole or by family.

## Integration seam

REQ-772 (cleanup simplification) runs after this one in `internal/cleanup/` and `internal/corehelpers/`. Report any overlap you find.
