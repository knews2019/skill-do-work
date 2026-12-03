# Builder brief for REQ-770 (queue-mode replay, repair order, and estimate totals)

You build this request in your assigned worktree. The coordinator creates the worktree from main HEAD just before dispatch. The integrator merges, runs the repository gate, and releases.

- Branch and operative name `worktree-agent-REQ-770-queue-advance-replay-repair-order`.
- Worktree `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-770-queue-advance-replay-repair-order`.
- Read the current request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-770-queue-advance-targeted-done-cross-ur-repair-claim-order-estimate-totals.md`. Use its acceptance criteria, Exploration, Scope, and D-01 through D-05.
- Write your hand-back to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-163126/REQ-770-handback.md`.
- Before and after any command you expect to take over a minute, append a `<UTC> <phase> <command>` line to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-163126/REQ-770-progress.log`. Use `date -u` and include the result on the second line.
- Keep both hand-back files out of the index and your commits. These are your only writable main-tree paths.

## Read first

1. Read `CLAUDE.md` and the crew files `general.md`, `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, and `testing.md` under `skills/do-work/crew-members/`.
2. Read `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, `_dev/primes/prime-action-files.md`, and `_dev/primes/prime-releases.md`. Use the bug-fix checklist in `skills/do-work/specs/bug-fix.md`.
3. Read the Lessons Learned from REQ-767 (member IDs and replay) in `do-work/archive/UR-197/REQ-767-simplify-fan-out-run-code.md` and REQ-768 (refused passes and blockers) in `do-work/archive/UR-198/REQ-768-queue-advance-refused-pass-and-blocked-member-fixes.md`. Read the dropped-lesson reasons in the current request.
4. Open the source and tests at the pointers in Exploration. Read Run scope in `skills/do-work/actions/work-selection-reference.md` and the deferral paragraph in `skills/do-work/actions/work-reference.md`. Step 10 in `skills/do-work/actions/work-finalization-reference.md` already says that only `done` ends the run.

## Commit 1 — RED, tests only

Add these four tests with the exact names in D-04 to `internal/lifecycleadvance/run_scope_capacity_test.go`. Paths under `internal/` in this brief are relative to `skills/do-work/tools/do-work-cli`. Reuse the CLI fixtures and replay helpers in the package. Evaluate the replay's typed claims, stop reason, and findings. An exit code on its own does not prove which transition happened.

1. `TestTargetedSerialContinuationReachesDone` covers REQ and UR tokens without fan-out. Claim the last member, replay while it is in working, finish it, and replay to `done` with an empty continuation. For the UR case, place a new member of the same UR in the queue after the first claim. Verify it stays there and the run reports it outside scope. Keep the existing untargeted serial assertion for comparison.
2. `TestTargetedURReplayAdmitsFoldedGateRepair` starts a run targeted at a UR, then writes the gate deferral state. The deferred member depends on a repair owned by another UR. Include ready and dependency-blocked rows. In the ready row, assert that the repair joins `frozen_members`, is claimed, and the pass does not say `done`. Add a ready request in the repair's UR and assert that it stays out of the run. In the blocked row give the repair its own unmet dependency and check that the repair joins, stays queued, and has a dependency blocker that names it. A named REQ would bypass this check, so drive the case through the UR continuation. Use fan-out 1 for the RED setup so it can replay on the old code.
3. `TestReplayClaimsGateRepairBeforeOrdinaryMember` starts an untargeted fan-out with one slot and two ready members. Return the first member behind a newly queued repair. Assert that fresh selection ranks the repair before the ordinary sibling, that the repair takes the one slot, and that the ordinary sibling stays in the queue. Keep the saved membership order intact aside from appending the repair.
4. `TestDeferredParentsDoNotCountInSelectionEstimates` targets the parent explicitly with fan-out 1 so the base returns a continuation. Return it to the queue with `gate_deferred: true` and a dependency on a queued repair. Assert the parent's dependency finding, the empty `selected` list, and zero in both estimate fields. Use a known 30-minute estimate and an unknown estimate as separate rows to catch either stale field. Extend the package's JSON test projection for `selected` and `selection_summary` where needed. Check that the summary is present so a missing field does not pass as zero.

Update the two outdated last-claim assertions in D-03. In `explicit_continuation_test.go`, still require REQ-802 to be claimed while REQ-801 is unfinished. In `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation`, replay the new last-claim continuation for the wait check. Finish the last fixture and check `done` with an empty continuation. Keep the existing claim and provenance assertions. Run the four new tests and capture each failure before the RED commit. A compile error or a setup refusal does not establish RED.

## Commit 2 — GREEN, code and action rules

1. Restrict `serialLastClaim` to the untargeted serial path. Keep the existing `wait` and `done` calculation and the legacy saved dispatch-bound interpretation.
2. Supply only the exact queued, marked repair IDs linked by `depends_on` to gate-deferred members of the replay. Use the selector's existing UR expansion to assign provenance, evaluate the repairs, and rank them. One way is an internal selection option keyed by frozen parent ID. For each UR expansion, add the linked repair candidates before its existing sort. Deduplicate same-UR repairs and preserve normal target order and explicit token precedence. The ordinary selector still supplies the readiness and blocker evidence. Keep the original target tokens in the continuation. A run aimed only at REQ tokens retains the existing repair boundary. See D-01.
3. Keep the membership ledger and the hold loop. Dispatch ready members in the fresh selection order after filtering to open run members. Keep excluded members at their existing places in the walk, as in D-02. Preserve refusal handling and the distinction between a positive bound reached and a full ceiling with zero available slots.
4. Recount `total_estimated_minutes` and `unknown_estimate_count` from the retained records in `holdDeferredParents`. Keep the rest of the selection summary intact.
5. Update Run scope so the end of a targeted run and the folded repair exception are clear. Refer to that rule from the gate-deferral paragraph. Keep the prose aligned with the continuation and the explicit-REQ exception.

Reuse the existing flags, continuation format, findings, and stop values. Keep the claim capacity check at its current boundary. Leave release files and all queue state to the integrator. Follow the Scope file list. Record any change the request requires under Scope changes. Put unrelated findings under Discovered Tasks.

## Verify in the assigned worktree

1. From `skills/do-work/tools/do-work-cli`, run `go test ./internal/lifecycleadvance/... ./internal/nextselection/...` and `go vet ./internal/lifecycleadvance/... ./internal/nextselection/...`. Check the changed Go files with `gofmt -l`.
2. From the worktree root, run `bash _dev/tests/shipped-package-reference-contract.sh`, `python3 _dev/tests/instruction-reading-volume.py`, and `bash _dev/tests/contract-regressions.sh`. Run `git diff --check` and inspect the whole branch diff against the dispatch base. Rerun a 30-second per-file budget failure once under load and record both runs.
3. In the worktree, run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-163126/REQ-770-probe.sh`. It must print a PASS line for each of the four new tests. The probe failed as expected on base `0bbe5683` because those tests were absent. The pre-flight probe passed there in 15.8 s with 14 existing tests.
4. Break the new rules one at a time in your worktree and run the focused tests that should catch them. Restore your GREEN edits and check the final tree. Record which test failed for each mutation.

The repository gate `_dev/tests/maintainer-verify.sh` belongs to the integrator. Commit by exact path, RED first and GREEN second. Start subjects with `[REQ-770]` and end each commit message with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Leave pushing, merging, and dispatch to the coordinator. Work in the assigned worktree and keep `/Users/t2/.claude/` outside the task. Record any open choice as D-06 or later in the hand-back and continue.

## Hand-back headings

- `## Commits` — RED and GREEN hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each change with its reason, or `none`.
- `## Red-green evidence` — each named test's RED failure and GREEN pass, plus mutation results.
- `## Verification` — commands, results, runtimes, and each retry.
- `## P-A-U` — PLAN, APPLY, and UNIFY, including what you checked in the branch diff.
- `## Decisions` — D-06 onward, with the reason for each choice.
- `## Discovered Tasks` — unresolved issues outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title and a short “What changes for an installed copy” line that covers all four fixes.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — name what you read.

## Integration seams

REQ-769 (cleanup keeps worktrees with hidden edits or unavailable locked paths) runs in parallel in `internal/cleanup/`. Its source files and fixtures are separate from this request's queue and selector changes. Report any overlap you discover. The integrators release the two requests serially and each chooses its own patch version at finalization.
