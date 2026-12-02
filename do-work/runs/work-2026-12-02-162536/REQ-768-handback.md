# REQ-768 hand-back: three fixes in queue-mode advance

Builder: the orchestrator session, on the worktree rung. Branch `worktree-agent-REQ-768-queue-advance-refused-pass-and-blocked-member-fixes`, commits `92034ec0` (RED, tests only) and `51280c3b` (GREEN).

## File manifest

- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified, three tests added)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified, one comment)
- `skills/do-work/actions/work-selection-reference.md` (modified, one sentence)

## What changed

- **Refused pass.** `handleQueueAdvance` has one flag, `stoppedEarly`, in place of `holdRefused`. Every `break` that leaves the hold loop or the claim loop on a refusal sets it: a hold, an unblock or a claim was refused, or the repository could not be read again. The stop-reason block runs only when the pass claimed nothing and did not stop early, so such a pass has an empty `stop_reason`.
- **Blocked member at a full ceiling.** The claim loop ends at the bound only when the bound is above zero. At a bound of zero it walks the members, reports the blocker of each member selection excluded, and skips every selected member, so it claims nothing.
- **Provenance on a replay.** No code change. `TestExplicitMemberWithUnmetDependencyIsClaimedOnReplay` pins the rule.
- **Instruction text.** Step 1 of the work-selection reference has one more sentence: a pass with no claim and no stop reason was refused, and its finding is handled as a stuck run.
- **Comments for accepted findings.** One at the stop-reason block (a wait pass can exit 1), one at `openQueueRecord` (a member held before the run starts has no finding).

## Red-green evidence

- `TestRefusedPassReportsNoStopReason` (two cases, claim refused and hold refused): at `92034ec0` both fail with `stop="done"`. At `51280c3b` both pass.
- `TestBlockedMemberIsReportedAtFullCeiling`: at `92034ec0` it fails with `stop="done" findings=[]`. At `51280c3b` it passes.
- `TestExplicitMemberWithUnmetDependencyIsClaimedOnReplay`: passes at both commits, as the request expects. With `stateProvenance("")` at the claim it fails with `CLAIM-DEPENDENCY-FAILED`.

Mutation checks on `51280c3b`, each one line changed and the package run:

| Mutation | Test that fails |
| --- | --- |
| Stop reason set also on a refused pass | `TestRefusedPassReportsNoStopReason`, both cases |
| Old loop order: stop at the bound before the report | `TestBlockedMemberIsReportedAtFullCeiling` |
| The skip of selected members at a bound of zero removed | five ceiling tests, for example `TestFanOutCeilingCountsUnfinishedClaimsAcrossReplays` |
| Claim without the provenance of the selection | `TestExplicitMemberWithUnmetDependencyIsClaimedOnReplay` |
| Claim refusal does not set the flag | `TestRefusedPassReportsNoStopReason/claim_refused` |
| Hold refusal does not set the flag | `TestRefusedPassReportsNoStopReason/hold_refused` |

Checks run on the branch: `go test ./... -count=1`, `go vet ./...` and `gofmt -l .` in `skills/do-work/tools/do-work-cli` (all packages ok, no output from the other two), `bash _dev/tests/shipped-package-reference-contract.sh` (PASS), `python3 _dev/tests/instruction-reading-volume.py` (no failure).

## Decisions

- D-01 DECIDE & STATE: the blocker report past the bound applies at a bound of zero only. One request sentence reads wider: "When a pass reaches its claim bound, also a bound of zero". I built the wider reading first as a check. It breaks `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation` and `TestAdvanceQueueContinuationSkipsUnavailableMemberAndClaimsReadySibling`: a serial pass that claims its one member then reports each sibling that waits on that member, so the pass has outcome `findings` and exit status 1. The request's Constraints say the existing tests keep what they assert, and its title and requirement heading say "at a full ceiling", so the request decides this. The reported defect (review finding F3) is fixed: a pass that claims nothing now always names a blocked member. What stays as it was: a pass that claims up to a bound above zero does not name a blocked member behind the bound, and the next pass that claims nothing names it. The rule is one condition in the claim loop.
- D-02 DECIDE & STATE: one flag covers every refusal. A repository read that fails in the hold loop now also stops the claim loop. Before, the claim loop went on after that failure, with the hold check not finished for the members behind it.
- D-03 DECIDE & STATE: the refused-pass test has two cases, a refused claim and a refused hold. The request asks for one. The hold loop has its own `break`, and the mutation check shows the second case is the only test that fails when that `break` does not set the flag.
- D-04 DECIDE & STATE: `result_model.go` is in the change for one comment. The field comment said the stop reason is empty when the pass claimed. That is no longer the only case.

## Discovered Tasks

- None.

## Lesson evidence

- `required_lessons`: none. Both matching satellites are over the budget and `slugged: partial` (see the dropped-candidates section of the request).
- Read anyway, because the change touches the code the prime names: the two newest bullets of `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (families `state-carried-beside-its-source` and `per-call-counter-for-a-standing-limit`). The first one asks for a test that fails when a rule is removed, which is what the mutation table checks.
- Prime files read: `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` and `_dev/primes/prime-action-files.md`.

## Addendum: review fixes (commit `5f22b9ad`)

The independent review (`REQ-768-review.md`, verdict approve, 94%) had two should-fix findings and three notes. This commit applies the reviewer's own smallest fixes.

- `skills/do-work/actions/work-reference.md` (modified) and `skills/do-work/actions/work-finalization-reference.md` (modified): both gave a pass with no claim only `wait` or `done`. Both now say that only a `done` pass ends the run, and that a `wait` pass and a pass with no stop reason follow Step 1 of the selection reference. The finalization sentence lost its copy of the wait rule, which Step 1 already holds.
- `skills/do-work/actions/work-selection-reference.md` (modified): the new sentence now ends with the replay of the continuation.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified): `TestRefusedPassReportsNoStopReason` has a third row, a refused unblock, and every row has a clean second member behind the refused one.

Two more mutation checks on this commit: a refused unblock that does not set the flag fails the new `unblock_refused` row, and a claim loop that goes on after a refused hold fails the `hold_refused` row. `go test` for the two packages, `gofmt`, `go vet`, `shipped-package-reference-contract.sh`, `instruction-reading-volume.py` and `contract-regressions.sh` pass on the branch.

- D-05 DECIDE & STATE: the review fixes went in without a second review round. They are the reviewer's own smallest fixes: three sentences and test rows. No Go code outside the tests changed after the review.
