---
id: REQ-843
title: 'An ordinary request does not run the full gate before building'
status: completed
created_at: 2026-12-07T19:12:00Z
user_request: UR-232
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
related: [REQ-844, REQ-845, REQ-846, REQ-847, REQ-848]
batch: test-gate-cost
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates_test.go, skills/do-work/actions/work-exploration-reference.md, skills/do-work/actions/work-reference.md, skills/do-work/actions/work.md, _dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md, _dev/coordinated-runs/PREDISPATCH-GUIDE.md, _dev/coordinated-runs/DISPATCH-PROMPTS.md, docs/product-requirements/work-pipeline.md]
estimate:
  p50_active_minutes: 40
  confidence: medium
  calculated_at: 2026-12-07T19:12:32Z
  basis:
    - Route C
    - 8-file write set
    - 2 subsystems involved
    - 6 acceptance criteria
    - full-suite verification
claimed_at: 2026-12-07T19:13:40Z
route: C
planning_at: 2026-12-07T19:15:54Z
dispatch_at: 2026-12-07T19:19:57Z
builder_handback_at: 2026-12-07T19:25:22Z
integration_at: 2026-12-07T19:25:38Z
review_at: 2026-12-07T19:28:08Z
kb_status: pending
commit: b7e1dae43cdc9cf84bca480e08cd7b539052da07
heavy_verified_revision: b7e1dae43cdc9cf84bca480e08cd7b539052da07
heavy_verified_at: 2026-12-07T19:32:36Z
completed_at: 2026-12-07T19:32:37Z
release_at: 2026-12-07T19:32:37Z
---
# An Ordinary Request Does Not Run the Full Gate Before Building

## What

For an ordinary Route B or Route C request, pre-flight stops demanding a green full-gate record at the current commit. It uses a matching green record when one exists and otherwise continues without a full gate run. The maintainer guides stop telling agents to write a green record for a commit that never ran the gate.

## Why

The feedback sentences this answers, verbatim: "Remove mandatory full-suite runs before implementation." and "Do not fabricate direct-command provenance, copy a passing label to another SHA, or disable meaningful checks."

In a consumer project with a 40-minute suite, every request paid one full gate run before any code was written. The workaround in the maintainer guides writes a record saying the current commit passed a run it never had. REQ-848 (the last green commit becomes findable with plain git) depends on this request, because a pointer to the last green commit is only trustworthy once no flow writes a green record for an untested commit.

## Detailed Requirements

From the user's feedback, verbatim:

> Remove mandatory full-suite runs before implementation.

> Do not fabricate direct-command provenance, copy a passing label to another SHA, or disable meaningful checks.

### Capturer's notes, not the user's words

Copied from the committed capture prompt `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`, request 1, which the user approved for capture.

- **Problem:** for a Route B or Route C request, the suite demands a green record of the full repository gate at the current commit before the builder starts. Claiming a request commits files under `do-work/`, and a green record survives only commits that touch `_dev/gate-runs/`. So the record from the last request never matches, and every request pays one full gate run before any code is written.
- **Evidence:**
  - The rule: `skills/do-work/actions/work-exploration-reference.md` → **Pre-Build Evidence Judgment** ("A matching green record authorizes dispatch; otherwise run that argv directly").
  - The enforcement: `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go`, the `CommandPreflight` case, which always adds `composeGreenGate`.
  - The workaround this cost produced: `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (Part 1, Step 7) and `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (final message) tell the agent to pass `--gate-exit-status 0` at pre-flight for a gate run that happened on an older commit. That writes a record saying the current commit passed a run it never had.
- **Wanted:**
  1. For an ordinary request, pre-flight uses a matching green record when one exists. When none matches, pre-flight continues without a full gate run. The focused baseline probe, the working-tree check and the dependency checks stay as they are.
  2. When the final gate is red and there is no pre-build green record, late attribution runs the gate once at the saved pre-build commit in a detached diagnostic worktree. `skills/do-work/actions/work-reference.md` → **Late attribution** already describes this run for worktree dispatch. It must work the same way in every dispatch mode.
  3. Delete the `--gate-exit-status 0` pre-flight instruction from both maintainer guides, together with the "gate evidence pre-flight cites" part of the brief.
- **Keep:** a request with `repository_gate_repair: true` still runs the gate before building, because proving the gate red or already green is that request's whole job. The rows for deferred parents in the branch table of **Repository Gate Deferral and Resumption** keep their current rule.
- **Cost to state in the REQ's Decisions:** the green path saves one full run per request. A red final gate costs one extra run at the pre-build commit. A repository that is already red is found after the build, not before it, and the built work is kept through the existing saved-range resume proof.

## Constraints

- The branch table row "Ordinary REQ, still non-zero after its one retry → Defer before source edits" no longer has a pre-build run to read. Update the table, `work-exploration-reference.md`, and the "skip pre-build evidence" row in `skills/do-work/actions/work.md` together, so no file still demands the run.
- No stored record changes format, so no migration is needed, and a request in progress keeps every record it already has.
- Batch-wide, not wanted in any request of this batch:
  - A separate integration branch, review before merge, or several requests merged into one test run. Serial integration is a kept decision (ADR-018).
  - A receipt for every tested commit with hashed logs, environment identity and queue-wait times (left out when REQ-833 was captured, UR-227).
  - A test scheduler, a machine-wide lock or a lock daemon.
  - A rule that every commit under `do-work/` is safe for tests. The Kanban board tests read files under `do-work/`.
- Seen but not captured, on purpose — leave it alone: `record-green-gate` trusts the caller's exit status and does not check for a dirty working tree. After this request the only callers run the gate themselves first. (Added by `do-work verify-requests` on 2026-12-07.)

## Dependencies

None. REQ-848 (the last green commit becomes findable with plain git) depends on this request. No queued request shares this root cause: the only other queued request at capture time was REQ-842 (retire archived requests by age only), which is unrelated.

## Builder Guidance

This mostly deletes things: a demand, an enforcement case and a workaround. Prefer removing rules and code over adding new ones.

## Red-Green Proof

**RED prompt/case:** A Go test on a small temporary Git repository with a fake gate command. An ordinary Route B request with no green record reaches pre-flight.
**Why RED now:** pre-flight always adds `composeGreenGate` for `CommandPreflight`, so it demands a full gate run.
**GREEN when:** the ordinary request passes pre-flight and no gate run is demanded, while a `repository_gate_repair: true` request in the same fixture still gets the demand. Each test names the real failure it pins.
**Validation:** Inferred during capture (from the approved capture prompt's Proof line)

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens, over the 2,000 budget; `slugged: partial`, so no targeted entry is allowed. Matched because this request changes a do-work-cli evidence gate (families such as `time-is-not-authorization`, `existence-is-not-identity`).
- `_dev/primes/lessons-action-files.md` — cost 10,000 tokens, over budget; `slugged: partial`. Matched because the request changes pipeline status contracts across several action files (family `cross-action-exception-closure`).

## Full Context

See `do-work/user-requests/UR-232/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Separate optional lookup at ordinary pre-flight from the required full gate.
- [x] **[APPLY]:** Kept matching evidence and rejected a reported exit at ordinary pre-flight. Preserved the repair, deferred parent and final checks.
- [x] **[UNIFY]:** Focused tests passed on the builder branch. The merge owns only the nine declared files.

*Source: follow-up request 1 of `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md` ("An ordinary request does not run the full gate before building"), captured on the user's answer "Capture all five follow-ups plus the tag fix".*

## Triage

**Route: C** - Complex

**Reasoning:** The change spans the do-work-cli pre-flight gate, two maintainer guides and four shipped rule files that must change together (branch table, exploration reference, late attribution, work.md row). It touches two subsystems and has a stated cross-file constraint, so it gets a plan.

## Plan

**Approach:** delete the pre-build full-gate demand for ordinary requests in one place in code and in each prose file that restates it. Keep the demand for `repository_gate_repair: true` and `gate_deferred: true` requests.

**Tasks, in order:**

1. **Code — `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go`, `CommandPreflight` case.** Add a small predicate that says whether a request still needs a pre-build gate run (`repository_gate_repair: true` or `gate_deferred: true`). For those requests keep `composeGreenGate` exactly as today. For an ordinary request: when no `--gate-arg` is supplied, add no green-gate record; when `--gate-arg` is supplied, still check for a matching green record (so a match is reported with its baseline revision), but a miss stays `satisfied` with an info finding instead of `needs_input` with `ADVANCE-GREEN-GATE-DIRECT-RUN-REQUIRED`. `--gate-exit-status` at pre-flight keeps its current meaning (the caller ran the gate) — no new refusal; changing `record-green-gate` trust is out of scope.
2. **Tests — `evidence_gates_test.go`.** RED first: a new test with a temporary Git repository and a fake gate command: an ordinary Route B request with no green record passes pre-flight with no direct-run demand, with and without `--gate-arg`; a `repository_gate_repair: true` request in the same fixture still gets `ADVANCE-GREEN-GATE-DIRECT-RUN-REQUIRED`. Change `TestAdvanceGreenGateMissRequiresDirectRunThenRecordsIt` to a repair request (its subject is the repair path now), and drop the preflight case's `--gate-arg` expectation in `TestAdvanceEvidenceGatesReturnTypedMissingInputs` if it depended on it.
3. **Shipped rules, together (the REQ's constraint):** `skills/do-work/actions/work-exploration-reference.md` → **Pre-Build Evidence Judgment**; `skills/do-work/actions/work-reference.md` → **Session state and baseline** (its paragraph and branch table: ordinary rows become "matching record → save its baseline; no match → dispatch with no gate run"), **Late attribution** (the detached diagnostic run at the saved `<pre>` applies in every dispatch mode when no pre-build green record exists), and the **One retry** paragraph's lane list; `skills/do-work/actions/work.md` → the "skip pre-build evidence" rationalization row. State the cost (one run saved per green request, one extra run at `<pre>` per red final gate, an already-red repository found after the build and kept through the saved-range resume proof) in `## Decisions`.
4. **Maintainer guides:** delete the `--gate-exit-status 0` pre-flight instruction from `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (Part 1, Step 7) and `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (final message), and the "gate evidence pre-flight cites" part of the brief.
5. **Rule baseline:** update `docs/product-requirements/work-pipeline.md` → "Separate pre-existing gate failures from implementation failures" so its Rule and Proof match.

**Testing approach:** focused `go test -run` on the new and changed tests in `internal/lifecycleadvance`, the whole package once, then the canonical gate `bash _dev/tests/maintainer-verify.sh` on the merged tree.

**Plan validation:**
- Requirement coverage: Wanted 1 → tasks 1-2; Wanted 2 → task 3 (Late attribution); Wanted 3 → task 4; Keep → task 1 predicate; Cost → task 3 Decisions; Constraint → task 3. All covered.
- No orphan tasks: task 5 is the Rule-baseline step's own obligation for a changed rule in force.
- Scope sanity: 5 tasks — over the 3-task warning line. Not split: tasks 3-5 are one rule stated in several homes and the REQ requires them to change together.
- Consumer field contract: the action consumes `advance.gate_records[].state` and `green_gate.baseline_revision`; both keep their meaning, and an ordinary miss now carries `state: satisfied` with an info finding code.

*Generated by Plan agent (orchestrator acting as planner in the serial loop)*

## Exploration

Key findings at main `fd624f47` (claim commit `9f78b62e`):

- **Enforcement:** `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go:55-65` — the `CommandPreflight` case appends `composeGreenGate` unconditionally. `composeGreenGate` (`:207-246`) returns `needs_input` with `ADVANCE-GREEN-GATE-DIRECT-RUN-REQUIRED` when no `--gate-arg` is given (`:208-211`) or when the record does not match (`:229-244`). The test-gate case (`:80-100`) also calls it; that final-gate path stays unchanged.
- **Request fields:** `requestmodel.TypedRecord.RepositoryGateRepairValue` and `GateDeferredValue` (`internal/requestmodel/request_model.go:83-85`) already carry the two kept cases.
- **Classifier:** `advance_commands.go:228-230` names the preflight phase with a `--gate-arg <canonical-gate-argv-token>` placeholder; nothing else reads pre-flight gate state.
- **Tests that pin the old demand:** `evidence_gates_test.go:143` `TestAdvanceGreenGateMissRequiresDirectRunThenRecordsIt` (an ordinary Route C request at pre-flight); `:53` `TestAdvanceEvidenceGatesReturnTypedMissingInputs` preflight row only checks the `preflight` record's missing test argv, so it is unaffected. `TestAdvanceExecutesPreflightAndProjectsGreenEvidence` (`:79`) covers the matching-record path and stays valid. `docs/product-requirements/work-pipeline.md` "Separate pre-existing gate failures" names `TestAdvanceGreenGateMissRequiresDirectRunThenRecordsIt` as proof.
- **Prose that demands the run:** `skills/do-work/actions/work-exploration-reference.md:45` (Pre-Build Evidence Judgment) and `:47` (ordinary parent defers); `skills/do-work/actions/work-reference.md:338` (Session state and baseline), `:344-345` (ordinary rows of the branch table), `:330` (one-retry lane list: "the baseline lane and late attribution"), `:364` (diagnostic worktree only "In worktree dispatch mode"); `skills/do-work/actions/work.md:199` (rationalization row).
- **Workaround:** `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md:3` (brief names "the gate evidence pre-flight cites") and `:8-10` (Step 7 `--gate-exit-status 0` plus the revision-diff check); `_dev/coordinated-runs/PREDISPATCH-GUIDE.md:43` (final message argv with `--gate-exit-status 0`); `_dev/coordinated-runs/DISPATCH-PROMPTS.md:9` (brief value "the repository gate run pre-flight cites"). `_dev/coordinated-runs/helpers/gate.sh:15` records only after running the gate itself, so it stays.
- **No contract script pins the changed sentences** (searched `_dev/tests` and `skills/do-work/tools` for the phrases).
- **Lessons consult:** captured drops stand — `lessons-do-work-cli.md` and `lessons-action-files.md` are 10,000-token `slugged: partial` satellites. Read by family for the touched code: `time-is-not-authorization` (REQ-564: revoke an old green, uncertainty requires execution) and `cross-action-exception-closure` (REQ-518: a cached-evidence check bound to `HEAD` cannot serve a past revision) — both support leaving the final gate untouched.

*Generated by Explore agent (orchestrator acting as explorer in the serial loop)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go` (modify) — ordinary pre-flight no longer demands a gate run
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates_test.go` (modify) — new ordinary/repair pre-flight test; repoint the old miss test at a repair request
- `skills/do-work/actions/work-exploration-reference.md` (modify) — Pre-Build Evidence Judgment
- `skills/do-work/actions/work-reference.md` (modify) — Session state and baseline, branch table, one-retry lanes, Late attribution
- `skills/do-work/actions/work.md` (modify) — "skip pre-build evidence" row
- `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (modify) — delete the `--gate-exit-status 0` pre-flight step and the brief value
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (modify) — final message argv without the gate shortcut
- `_dev/coordinated-runs/DISPATCH-PROMPTS.md` (modify) — drop "the repository gate run pre-flight cites" from the brief
- `docs/product-requirements/work-pipeline.md` (modify) — rule baseline for the changed rule

**Files I will NOT touch:** `internal/gateevidence/*` (record format and `record-green-gate` trust are out of scope), `_dev/coordinated-runs/helpers/gate.sh` (runs the gate before it records), the final-gate path in `evidence_gates.go`, `fan-out-reference.md` (REQ-846 owns its red-gate rule).

**Acceptance criteria (restated from REQ):**
- [ ] An ordinary Route B/C request with no matching green record passes pre-flight with no gate run demanded; a matching record is still used.
- [ ] The focused baseline probe, working-tree check and dependency checks stay as they are.
- [ ] A `repository_gate_repair: true` request still gets the pre-build gate demand; deferred-parent rows keep their rule.
- [ ] A red final gate with no pre-build green record runs the gate once at the saved pre-build commit in a detached diagnostic worktree, in every dispatch mode.
- [ ] The `--gate-exit-status 0` pre-flight instruction and the "gate evidence pre-flight cites" brief value are gone from the maintainer guides.
- [ ] The branch table, `work-exploration-reference.md` and the `work.md` row change together; no file still demands the run.
- [ ] Go tests on a temporary Git repository with a fake gate command pin both the ordinary pass and the repair demand, each naming the failure it pins.

## Pre-Flight

**Git:** ⚠ 1 pre-existing untracked path not owned by this REQ — preserve and exclude it (`do-work/inbox/`)
**Tests baseline:** ✓ `bash do-work/runs/work-2026-12-07-191300/REQ-843-preflight-probe.sh` passed (4 named `internal/lifecycleadvance` tests)
**Repository gate:** ✓ `bash _dev/tests/maintainer-verify.sh` exited 0 in 124 s at `9f78b62e`; green record written at that revision. The old rule still demanded this run because the last green record (`3d1fab4b`) was invalidated by the claim commit — the cost this REQ removes.
**Dependencies:** ✓ Installed

*Checked by work action*

## Implementation Summary

**Files changed:**
- `_dev/coordinated-runs/DISPATCH-PROMPTS.md` (modified)
- `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (modified)
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (modified)
- `docs/product-requirements/work-pipeline.md` (modified)
- `skills/do-work/actions/work-exploration-reference.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/work.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates_test.go` (modified)

**What was done:** Ordinary pre-flight checks reusable evidence for the canonical command and continues when none matches. Supplying an exit status to ordinary pre-flight is refused before writing evidence. The guides use the same command lookup and diagnose a red final run at its actual base.

## Decisions

An ordinary green request saves one full run. If the final gate fails without a known-green pre-merge base, diagnosis costs a run at that base. A pre-existing failure is discovered after building and the saved merge range preserves the implementation when work resumes. The pre-flight revision must match the pre-merge base before the action treats that base as green.

## Qualification

The qualification and scope checks passed for `e00dfb1a..b7e1dae4`. All nine modified files were declared. The pre-flight switch changes only the repository gate, leaves focused, working-tree and dependency checks in place, and the final gate still requires evidence. The serial and coordinated instructions pass the canonical command and describe late attribution in a detached checkout.

## Testing

The canonical command `bash _dev/tests/maintainer-verify.sh` exited 0 in 136 seconds at `b7e1dae43cdc9cf84bca480e08cd7b539052da07` in the detached checkout. The request-bound gate matched that commit in the integration checkout. The focused probe passed through `advance` alongside scope-drift.

**Red-green validation** — `TestAdvanceOrdinaryPreflightDemandsNoGateRunButRepairStillDoes` at RED commit `0e341447` required a full gate for ordinary pre-flight. At GREEN `f13d782d` the request proceeds, the fake gate leaves no execution marker, and a repair still requires a run. The old maintainer recipe reporting an exit status on ordinary pre-flight is refused. The existing matching-record and repair-recording tests passed.

**Heavy verification plan** — the planner selected do-work-cli-integrations, staged-skills, updater, installer for the range below.

## Review

Acceptance passed on the merged diff. The ordinary CLI path reads evidence by exact command. A lookup error keeps its failure state. The repair, deferred parent and final gate still require evidence. Both maintainer entry points pass the canonical command, and late attribution compares the saved revision to the pre-merge base. No public option, stored format or background process was added.

## Heavy Verification Plan

Range `e00dfb1a691a94f288a50751eb215e8c2b89a6ec..b7e1dae43cdc9cf84bca480e08cd7b539052da07`.

- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` because skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go matched subtree skills/do-work/tools/do-work-cli.
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` because skills/do-work/actions/work-exploration-reference.md matched subtree skills.
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` because skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go matched subtree skills/do-work/tools/do-work-cli.
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` because skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go matched subtree skills/do-work/tools/do-work-cli.

## Heavy Verification Result

Execution and target `b7e1dae43cdc9cf84bca480e08cd7b539052da07`.

- `do-work-cli-integrations` executed, exit 0, 87 seconds.
- `staged-skills` executed, exit 0, 41 seconds.
- `updater` executed, exit 0, 78 seconds.
- `installer` executed, exit 0, 46 seconds.

## Lessons Learned

Pass the command tokens for a lookup even when a fresh execution is optional. The lookup can carry a known-good baseline, and its failure still needs to reach the caller.

## Orientation

An ordinary request starts after its focused checks. The full suite still decides whether the finished change can ship.

## Timing

Observed 2026-12-07T19:17:33Z to 2026-12-07T19:32:36Z: 15m 03s total, 14m 18s attributed across 4 events, 45s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 8m 53s | 3 |
| builder-work | 5m 25s | 1 |

Slowest stage: builder-work / builder worktree build, 5m 25s, outcome success.
Slowest command: verification-gate / pre-build repository gate, 2m 04s, exit 0, bash (2 argv tokens).
