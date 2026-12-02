# REQ-767 hand-back: member ids only, two stop values, fewer tests

Builder: the orchestrator session, on the worktree rung. Branch `worktree-agent-REQ-767-simplify-fan-out-run-code`, two commits: `bf7b3917` (RED, tests) and `121222eb` (GREEN, code and instruction files).

## File manifest

- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified): 820 lines before, 759 after
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified: two tests deleted, one added)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified)
- `skills/do-work/actions/work-finalization-reference.md` (modified)
- `skills/do-work/actions/fan-out-reference.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)

Whole diff: 9 files, 266 lines added, 415 removed. Each of the six non-test files is smaller in bytes than before.

## What changed

- **Member ids only.** A continuation names each member with `--run-member <id>`. `queue_advance.frozen_members` is a list of ids. A pass builds one map of open members from the snapshot: a member is open when it has a record in `do-work/queue/` whose status is not an archive-collision or dependency-cycle hold. A hold or a claim in the pass closes it. The path comes from that record and the provenance from the fresh selection record.
- **Deleted with the flag:** `reopenReturnedMembers`, `returnedToQueue`, `hasQueueRecord`, `hasUnconsumedQueueMember`, `canonicalQueueMember`, `queueRequestAtPath`, `queuePathForID`. Added: `openQueueRecord`, `queueRequestForID`.
- **Older continuations.** `--frozen-member <id> <path> <provenance> <bool>` still parses, and only the id is read.
- **Two stop values.** `wait`: claims this checkout holds come first (capacity pause, members in flight, the refusal). `done`: no claim here can change the answer. The three finding codes are unchanged and now carry the detail.
- **Instruction files.** The wait rule is in `work-selection-reference.md` Step 1 only. The other three files name `wait` or `done` and point there. Exit-summary row 11 is gone; one sentence under the table sends a session that stops mid-run to `actions/restart-with-parallel-handoff.md`.
- **Tests.** The two named tests are deleted. `TestSavedContinuationFromOlderReleaseStillReplays` replays a hand-written 0.334.2 continuation. Two tests are renamed for the new values: `TestRunWithOnlyBlockedMembersLeftIsDone`, `TestMembersInFlightIsAWaitNotTheEnd`.

## Evidence

- RED at `bf7b3917`: 27 tests of the focused probe fail on the old code (the ids list does not decode, the stop values differ, no `--run-member`).
- GREEN at `121222eb`: `go test ./... -count=1` in `skills/do-work/tools/do-work-cli` prints only `ok` lines; `go vet ./...` clean; `gofmt -l .` empty; `_dev/tests/shipped-package-reference-contract.sh` exit 0; `python3 _dev/tests/instruction-reading-volume.py` exit 0; `git diff --check` clean.
- No shipped instruction file names one of the six old stop values any more (grep over `skills/do-work`, changelog and the dated lesson bullets aside).

## Decisions

- D-02 DECIDE & STATE: provenance is not carried. The continuation keeps its target tokens, so the replayed selection gives each member the same provenance, and a member is claimed only when it is selected. `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation` now checks the provenance of a claim made on a replay.
- D-03 DECIDE & STATE: "open" is read from the queue record's status, so a held member is skipped without a flag. One visible consequence: a member that is already held when a run starts is now skipped by `advance` (outcome success, `done`), where 0.334.2 tried to hold it again and refused with `REQUEST-SNAPSHOT-STALE`. The hold is still in `excluded` (`STATUS-NOT-PENDING`) and in exit-summary rows 4 and 5.
- D-04 DECIDE & STATE: the new token is `--run-member`. The old token takes four values, so one name for both shapes would need a guess about what follows it. The JSON field keeps its name `frozen_members`.
- D-05 DECIDE & STATE: the finding codes stay. With two stop values they are what tells a capacity pause from a wait for builds.
- D-06 DECIDE & STATE: row 11 is removed from the table and replaced by one sentence under it, because a pointer is not a section with a heading, fields and a remedy.
- D-07 DECIDE & STATE: the change to `result_model_test.go` is in the GREEN commit. The type change forces it, and in the RED commit it would stop the package from compiling.

## REQ-765 review findings R1 to R3

None of the three is removed by this change. R1 (a parent that is gate-deferred before the run starts is claimed on the first pass): `holdDeferredParents` still runs only on a replay. R2 (a waiting pass can exit 1): the outcome rules are unchanged. R3 (a pass at a full ceiling can end with a blocked member and no finding for it): the claim loop still stops at the bound before it reports that member.

## Discovered Tasks

- The JSON field `frozen_members` and the token `--run-member` use two words for one thing. Renaming the field changes the result contract for every reader. impact-negligible → report only

## Lesson evidence

Read `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` and `_dev/primes/prime-action-files.md` before the build. The dropped satellites were read for their two newest bullets, both about this code. No required entry was missing.

## P-A-U

- PLAN: tests first for the new contract, then the ids-only member list and the two values, then the four instruction files.
- APPLY: nine files, as scoped.
- UNIFY: `git diff --stat ec8f4fdd..121222eb` shows the nine scoped files; `gofmt -l` empty, `go vet` clean, `git diff --check` clean, no debug output, the temporary probe test was removed before each commit.
