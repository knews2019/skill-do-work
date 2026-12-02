---
id: REQ-768
title: '[impact-rule-change] Queue-mode advance: no stop reason on a refused pass, a finding for a blocked member at a full ceiling, a provenance replay test'
status: claimed
created_at: 2026-12-02T16:20:32Z
user_request: UR-198
related: [REQ-767, REQ-765]
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-rule-change
effort_estimate: effort-mechanical
tdd: true
maintenance: false
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-02T16:25:24Z
  basis:
    - trivial short-circuit
claimed_at: 2026-12-02T16:22:58Z
route: A
dispatch_at: 2026-12-02T16:25:36Z
builder_handback_at: 2026-12-02T16:31:53Z
integration_at: 2026-12-02T16:32:30Z
---

# Queue-Mode Advance: Three Fixes From the 0.335.0 Code Review

## What

Fix three findings from the code review of release 0.335.0 in queue-mode `advance`. A pass whose hold or claim was refused reports no `stop_reason`. A blocked member gets its finding also when the ceiling is full. A new test pins that an explicitly named request with an unmet dependency is still claimed on a replay. Three more findings from the same review are recorded here as accepted, so they are not work.

## Why

Release 0.335.0 (REQ-767, the simplification of the fan-out run code) gave `queue_advance.stop_reason` two values. `wait` means claims this checkout holds come first. `done` means the run has ended. The review of 2026-12-02 probed the released CLI and found one state where `done` is false, one state where a member is left behind with no finding, and one rule that no test pins.

## Review Evidence

The codes are the ones the review used. Each state was reproduced against the built CLI in a scratch copy of the tree at `189a241f`.

- **F1, `done` on a refused claim.** One ready request with an uncommitted edit in its queue file, then `advance --fan-out 2`. Result: exit 1, outcome `refused`, finding `GIT-DIRTY-TARGET`, `stop_reason: done`, and a continuation that is not empty. The ready member is still waiting. `skills/do-work/actions/work-selection-reference.md` Step 1 says that `done` means no claim here can change the answer and sends the session to the exit.
- **F2, provenance on a replay has no test.** With `stateProvenance("")` in place of `stateProvenance(selection.Provenance)` at the claim in `queue_commands.go`, the whole `lifecycleadvance` test package passes. With that break, `advance REQ-801 REQ-802`, where REQ-802 depends on a request outside the run, claims REQ-801, and the replay after REQ-801 is finished refuses REQ-802 with `CLAIM-DEPENDENCY-FAILED`. The released code claims REQ-802 with provenance `explicit-req`, which is correct.
- **F3, no finding for a blocked member at a full ceiling.** `advance REQ-831 REQ-832 --fan-out 1` with REQ-832 `blocked`. REQ-831 is finished, another claim of this checkout fills the one slot, and the continuation is replayed. Result: exit 0, outcome `success`, `stop_reason: done`, no finding, and a continuation that still names REQ-832. Step 1 of the selection reference says each member left in the queue is reported with the reason in its phase finding. The review of REQ-765 (the four fan-out run scope fixes) reported the same state as its finding R3.

## Prior Implementation

- **REQ-767 (simplify the fan-out run code), release 0.335.0, merges `c2fab5a4` and `68631cf7`.** It introduced the two stop values and the id-only continuation. Archived at `do-work/archive/UR-197/REQ-767-simplify-fan-out-run-code.md`. Its review is `do-work/runs/work-2026-12-02-141517/REQ-767-review.md`.
- Decision D-02 in that archived file says a test checks the provenance of a claim made on a replay. That is too strong: the test checks the `provenance` field of the result, not the value the claim uses. The archived file is not edited. The test in this request makes the sentence true.
- The code is in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go`, function `handleQueueAdvance`: the hold loop, the claim loop and the stop-reason block after them. The tests are in `run_scope_capacity_test.go` and `queue_commands_test.go` in the same package.

## Detailed Requirements

- **No stop reason on a refused pass.** When a pass claims nothing because it stopped early (a hold, an unblock or a claim was refused, or the repository could not be read again), `queue_advance.stop_reason` is empty. The refusal finding is the answer. `wait` and `done` keep their meaning for every pass that did not stop early.
- **The instruction text says what an empty stop reason means.** Step 1 of `skills/do-work/actions/work-selection-reference.md` says in one sentence that a pass with no claim and no stop reason was refused, and that its finding is handled as a stuck run (`actions/work-reference.md` → **Stuck Runs Hand Off to Judgment (any step)**).
- **A blocked member is reported at a full ceiling.** When a pass reaches its claim bound, also a bound of zero, it still reports the selection blocker of each open member that selection excluded. It claims nothing beyond the bound.
- **Provenance replay test.** A test claims an explicitly named request with an unmet dependency on a replay of the continuation. It fails when the claim does not use the provenance of the fresh selection.
- **Accepted findings are recorded.** See Accepted Findings. They need no change.

## Accepted Findings

Decided by the user on 2026-12-02. A later review that finds one of these again can cite this section.

- **F4, a `wait` pass can exit 1.** When a pass waits and also reports a blocked member, the outcome is `findings` and the exit status is 1. Accepted: the instruction files read `stop_reason` and the findings from the JSON result, not the exit status.
- **F5, an explicitly named request that is already held returns exit 0.** `advance REQ-NNN` on a request held for an archive collision or a dependency cycle reports `done` with no finding. Accepted: the request is in `excluded` with its status, and exit-summary rows 4 and 5 list it.
- **F6, two error messages say "frozen member".** The token is `--run-member`, and the JSON field is `frozen_members`. Accepted: wording only, and renaming the field changes the result contract for every reader.

## Constraints

- No new stop value and no new finding code.
- A member whose queue file is damaged is one unavailable member, not a refused pass: the pass goes on to the members behind it and still ends `done`. `TestUnparseableMemberStaysInRunAndIsReported` stays as it is.
- The refusal of a fresh untargeted `--fan-out` selection over unfinished claims keeps `wait` (Decision D-01 of REQ-767). It refuses before any state change and names the claims to finish first.
- The requirement for F3 makes more passes at a full ceiling carry a blocker finding, and with it exit status 1. That follows from F4 being accepted and is not a defect of this request.
- The existing run-scope and queue-advance tests keep passing without a change to what they assert, other than a stop value on a refused pass if one of them asserts it.
- This changes shipped files, so it carries a version and a changelog entry.

## Dependencies

None.

## Builder Guidance

- The three changes sit in about 40 lines of one function. Expect about 15 changed lines of Go, one sentence of instruction text and three tests.
- For the first requirement, the passes in question are the ones where the hold loop or the claim loop leaves through `break`. The shape is the builder's choice.
- For F3, the claim loop checks the bound before it reports an unselected member. Reporting first and checking the bound after it is one way. Keep the order of claims unchanged.
- A one-line comment at the code that F4 or F5 describes is welcome if it stops a later review from reporting it again. It is not required.
- Run a few mutation checks on the three changed rules before the review: break the rule, run the package, and see that a test fails.

## Red-Green Proof

**RED prompt/case:** (1) A ready request with an uncommitted edit in its queue file, then `advance --fan-out 2`; read `stop_reason`. (2) The F3 state above; look for a finding that names the blocked member. (3) Replace `stateProvenance(selection.Provenance)` with `stateProvenance("")` and run `go test ./internal/lifecycleadvance/ -count=1`.
**Why RED now:** (1) The pass reports `done`. (2) The pass has no finding. (3) The package passes with the rule broken.
**GREEN when:** (1) A test asserts an empty `stop_reason`, outcome `refused` and a continuation that is not empty for the refused pass. (2) A test asserts the blocker finding for the blocked member at a full ceiling and that nothing was claimed. (3) A new test claims the explicitly named request with the unmet dependency on a replay; it passes on the real code and fails under the mutation.
**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 26265 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes the claim loop and the stop reason of queue-mode `advance`; its newest bullet, family `state-carried-beside-its-source`, records the change this REQ repairs.
- `_dev/primes/lessons-action-files.md` — 8851 tokens, over the budget, and the satellite is `slugged: partial`. It matches because the request changes a status contract that an instruction file reads (families `alternate-writer-contract-drift`, `restated-mechanism-unchecked`).

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Read both prime files. One flag, set at every refusal that leaves the hold loop or the claim loop, keeps the stop-reason block from running. The claim loop ends at the bound only when the bound is above zero, and at a bound of zero it reports excluded members and skips selected ones. Three tests first, in `run_scope_capacity_test.go`.
- [x] **[APPLY]:** Done as planned in commits `92034ec0` (tests) and `51280c3b` (fix). Four files: `queue_commands.go`, `run_scope_capacity_test.go`, one comment in `result_model.go`, one sentence in `work-selection-reference.md`.
- [x] **[UNIFY]:** Ran `git diff --stat main...HEAD` (4 files, 125 added, 11 removed) and read the whole diff. `gofmt -l .` and `go vet ./...` print nothing, `go test ./... -count=1` passes in every package. `queue_commands.go`: every refusal break sets the flag, no leftover of the old flag name. `run_scope_capacity_test.go`: three tests, no debug output. `result_model.go`: comment only. `work-selection-reference.md`: one sentence, and the citation resolves (`shipped-package-reference-contract.sh` PASS).

## Full Context

See `do-work/user-requests/UR-198/input.md` for complete verbatim input.

*Source: do-work capture-request: in queue-mode advance, leave stop_reason empty when a hold or claim was refused, report a blocked member's finding also when the ceiling is full, and add a test that an explicitly named request with an unmet dependency is still claimed on a replay; record F4 to F6 from the 0.335.0 code review as accepted*

## Triage

**Route: A** - Simple

**Reasoning:** The request names the function, the two loops and the stop-reason block in one Go file, and the two test files beside it. The three states are reproduced with exact commands. The change is about 15 lines of Go, one sentence of instruction text and three tests. No location or pattern is left to discover.

**Planning:** Not required

## Plan

**Planning not required** - Route A: direct implementation from the request.

*Skipped by work action*

## Decisions

- D-01 DECIDE & STATE: the blocker report past the bound applies at a bound of zero only. One request sentence reads wider: "When a pass reaches its claim bound, also a bound of zero". I built the wider reading first as a check. It breaks `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation` and `TestAdvanceQueueContinuationSkipsUnavailableMemberAndClaimsReadySibling`: a serial pass that claims its one member then reports each sibling that waits on that member, so the pass has outcome `findings` and exit status 1. The request's Constraints say the existing tests keep what they assert, and its title and requirement heading say "at a full ceiling", so the request decides this. The reported defect (review finding F3) is fixed: a pass that claims nothing now always names a blocked member. What stays as it was: a pass that claims up to a bound above zero does not name a blocked member behind the bound, and the next pass that claims nothing names it. The rule is one condition in the claim loop.
- D-02 DECIDE & STATE: one flag covers every refusal. A repository read that fails in the hold loop now also stops the claim loop. Before, the claim loop went on after that failure, with the hold check not finished for the members behind it.
- D-03 DECIDE & STATE: the refused-pass test has two cases, a refused claim and a refused hold. The request asks for one. The hold loop has its own `break`, and the mutation check shows the second case is the only test that fails when that `break` does not set the flag.
- D-04 DECIDE & STATE: `result_model.go` is in the change for one comment. The field comment said the stop reason is empty when the pass claimed. That is no longer the only case.

## Discovered Tasks

- None.

## Implementation Summary

**What was done:** Queue-mode `advance` got three changes in `handleQueueAdvance`. A pass that leaves the hold loop or the claim loop on a refusal (a hold, an unblock or a claim was refused, or the repository could not be read again) now has an empty `queue_advance.stop_reason`; before, it said `done` while its member was still ready. A pass at a full ceiling, a claim bound of zero, now reports the blocker finding of each member that selection excluded and still claims nothing. A new test claims an explicitly named request with an unmet dependency on a replay and fails when the claim does not take the provenance of the replayed selection. Step 1 of the work-selection reference says in one sentence what an empty stop reason means. Two comments record accepted review findings F4 and F5. The diff adds 125 lines and removes 11.

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified)

**Merge range:** `a6f4e805..f733b38b` (builder commits `92034ec0` RED and `51280c3b` GREEN)

*Written by the orchestrator from the builder hand-back (`do-work/runs/work-2026-12-02-162536/REQ-768-handback.md`)*
