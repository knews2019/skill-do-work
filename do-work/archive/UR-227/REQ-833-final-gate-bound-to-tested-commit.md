---
id: REQ-833
title: 'The final gate stays bound to the tested commit when the branch tip moves'
status: completed
route: B
write_set: ["skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go", "skills/do-work/tools/do-work-cli/internal/gateevidence/gate_commands.go", "skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go", "skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go", "skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates_test.go", "skills/do-work/tools/do-work-cli/cmd/do-work-cli/gate_evidence_integration_test.go", "skills/do-work/actions/fan-out-reference.md", "skills/do-work/actions/work-reference.md", "skills/do-work/actions/work-testing-reference.md", "_dev/coordinated-runs/INTEGRATOR-GUIDE.md", "_dev/coordinated-runs/helpers/gate.sh", "docs/product-requirements/work-pipeline.md", "skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence_test.go"]
created_at: 2026-12-06T23:09:21Z
user_request: UR-227
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-06T23:10:44Z
  basis:
    - Route B
    - 10-file write set
    - 2 subsystems involved
    - 5 acceptance criteria
dispatch_at: 2026-12-06T23:14:32Z
builder_handback_at: 2026-12-06T23:18:07Z
integration_at: 2026-12-06T23:18:07Z
review_at: 2026-12-06T23:24:46Z
kb_status: pending
heavy_verified_at: 2026-12-06T23:30:46Z
heavy_verified_revision: 786c19c11441d2e47c7dce6565237447f503c4ad
claimed_at: 2026-12-06T23:10:21Z
commit: 786c19c11441d2e47c7dce6565237447f503c4ad
completed_at: 2026-12-06T23:30:46Z
release_at: 2026-12-06T23:30:46Z
---
# The Final Gate Stays Bound to the Tested Commit When the Branch Tip Moves

## What

The user's words: "Final gate must not chase the branch tip."

Today a green-gate record counts only at HEAD, or at a descendant whose extra commits touch nothing but `_dev/gate-runs/`. A commit by another session on the integration branch therefore makes an integrator run a long gate again. A second fault sits beside it: `advance --gate-exit-status 0` writes the record for the HEAD of the checkout that calls it, even when the gate ran in a detached checkout at another commit.

## Why

A consumer project hit this on 2026-12-06. Five merged requests stayed claimed for more than 7 hours. Other sessions committed on the same branch while a 40-minute gate ran, the integrator re-targeted the gate twice, and about 90 minutes of test time was thrown away. The user stopped it by hand with "no moving target please, run it on an isolated worktree".

The suite's own contract already says such a commit should not matter: `skills/do-work/actions/work-reference.md` → **Current-REQ relevance** says a commit that lands mid-run matters only when it prevents the active REQ from being implemented, tested, archived, or committed.

## Detailed Requirements

Each item is the user's rule, quoted exactly.

1. "(1) Write the green record from the checkout where the gate ran."
2. "(2) advance takes the request's merge commit and accepts a green record whose commit contains that merge and is an ancestor of HEAD; without the input nothing changes."
3. "(3) Rule text in fan-out-reference.md and the Late attribution paragraph of work-reference.md: a later commit by anyone else never restarts the gate, a new merge of the same request does."
4. "Leave out: pin file, exact-match mode, per-commit record storage, run-kind label, commits-after list."

### Capturer's notes, not the user's words

- **Where today's behavior lives.**
  - `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go`: `RecordGreenGate` stores the HEAD of the repository root it is given. `evaluateEvidenceRecord` accepts an exact match or a `_dev/gate-runs/`-only descendant, and returns `invalidated_by_non_gate_log_commit` otherwise.
  - `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go`: `composeGreenGate` calls the check handler with the gate argv only, and switches to the record handler when `--gate-exit-status` is supplied.
  - `skills/do-work/actions/fan-out-reference.md` → **Coordinated run rules** (the Full-gate lock rule) and the "Integration is serial" bullet.
  - `skills/do-work/actions/work-reference.md` → **Late attribution**.
- **Item 1 may need no new Go code.** `record-green-gate` already records the HEAD of the checkout passed as `--repo-root`, and linked worktrees share one record store (`TestGreenGateEvidenceReplacesRecordAndSharesCommonGitDirectory`). What is missing is the instruction. The maintainer's own guide prescribes the faulty sequence today: `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` section 5 runs the gate through `_dev/coordinated-runs/helpers/gate.sh` in a detached checkout and then calls `advance --gate-exit-status 0` from the main checkout. Both should change with this REQ. Shipped files under `skills/` must not cite those `_dev/` paths.
- **Item 1 also closes a false pass.** When `advance` is called from the integration checkout with `--gate-exit-status` after a gate that ran elsewhere, it records a commit nobody tested. Under the new input that combination must not write such a record. Refusing the combination is the simplest mechanism. The builder decides.
- **Reading of item 2.** "Contains that merge" means the merge commit is the recorded commit or an ancestor of it. "Ancestor of HEAD" includes HEAD itself. `recordedRevisionIsAncestor` already answers both questions.
- **What the two ancestry questions already cover, which is why item 4's list is left out.**
  - A review fix or gate fix makes a new merge. The old recorded commit does not contain it, so the check asks for a new run.
  - The baseline run happened before the merge, so its record never contains the merge. This keeps the existing rule that the baseline record never stands in for a direct final run.
  - A later run of the same argv on the same branch replaces the record with a commit that still contains the merge, so the check still passes. A run somewhere else fails the check and asks for a new run.
  - A rewritten branch fails the "ancestor of HEAD" question.
- **Entry paths.** `composeGreenGate` runs in more than one `advance` phase. Check every phase that reaches it, not only the test gate.
- **Name of the input.** The builder chooses. `finalize` and `record-commit-hash` already call the merge commit `--implementation-hash`.
- **Gate-created log commits.** The Late attribution paragraph says the recorded revision includes any gate-created `_dev/gate-runs/` log commit. In a detached checkout such a commit is not on the branch, so the record would fail the "ancestor of HEAD" question. The upstream report proposed keeping the log as a file in the run directory instead of committing it there. The rule text of item 3 needs to say where that log goes. The maintainer gate itself commits nothing.

## Constraints

- Without the new input, `advance`, `check-green-gate` and `record-green-gate` behave exactly as today, including `exact_revision_match`, `gate_log_descendant_match` and `invalidated_by_non_gate_log_commit`.
- No lock, hook or commit guard on the integration branch, and no probe for other sessions (`skills/do-work/actions/work-reference.md` → **Current-REQ relevance**).
- The upstream report's larger design is not requested: no `gate-candidate` pin file, no `--gate-revision` exact-match mode, no `pinned_candidate` match basis, no `commits_after_candidate` list, no change to how records are stored, no label for the kind of run.
- No change to which command is the gate, to the one-retry rule, or to fingerprinting.

## Red-Green Proof

**RED prompt/case:** In a fixture repository, make a merge commit M on the branch. Add a detached worktree at M and run `record-green-gate --gate-exit-status 0 -- <gate argv>` from that worktree. Commit a change to `src/x` on the branch. From the branch checkout, run `advance <request> --gate-arg <each gate argv token>` in the test-gate phase with M as the request's merge commit.

**Why RED now:** `advance` has no input for the merge commit, so the call is refused as a usage error. Without the input the check reports `invalidated_by_non_gate_log_commit`.

**GREEN when:** named regression tests beside `cmd/do-work-cli/gate_evidence_integration_test.go` and the `lifecycleadvance` tests show all of these.

- The RED case is satisfied: the green-gate record counts for the request.
- A record whose commit does not contain the supplied merge is refused with a named reason. Two fixtures: a baseline record at `<pre>`, and a record at the first merge when the supplied merge is a later re-merge.
- A record whose commit is not an ancestor of HEAD is refused with a named reason.
- With no merge input, the existing tests in `internal/gateevidence/gate_evidence_test.go` and `cmd/do-work-cli/gate_evidence_integration_test.go` pass unchanged.
- The rule text is present in `fan-out-reference.md` → **Coordinated run rules** and in the Late attribution paragraph of `work-reference.md`.

**Validation:** Inferred during capture, adapted from the upstream report's acceptance check to the user's rule.

## Dependencies

None.

## Builder Guidance

The four quoted items are firm. The builder has latitude on the input's name, on which Go package holds the two ancestry checks, on the names of the refusal states, and on whether item 1 needs any Go change. This changes shipped files, so it is a release.

## Context

- **Source.** An upstream suggestion report written in a consumer project against version 0.337.1. A local copy is at `do-work/inbox/2026-12-07_do-work-upstream-suggestion-gate-binds-to-pinned-candidate.md`, untracked at capture time. It holds the incident timeline and a reproduction in an empty repository.
- **How this request was reached.** The report asked for three changes. A `validate-feedback` pass accepted the rule text, accepted the log-destination sentence, and asked for a decision on the code change. The user then chose the smaller design quoted above over the report's design.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "Changing condition-based classifiers"; relevant families `guard-on-one-entry-path` (`composeGreenGate` runs in several phases) and `existence-is-not-identity`.
- `_dev/primes/lessons-action-files.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "Changing … status contracts, downstream readers"; relevant family `restated-mechanism-unchecked`.

## Full Context

See `do-work/user-requests/UR-227/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Test the lifecycle ancestry bounds and a public CLI round trip. Reuse shared validated evidence and storage.
- [x] **[APPLY]:** Added final-only --implementation-hash, shared record validation, two ancestry checks, typed mismatch, detached writer and aligned workflow instructions.
- [x] **[UNIFY]:** Inspected the changed public command, validation, fixtures, helper and reference rules. Focused packages, vet, ShellCheck and diff hygiene passed.

*Source: Final gate must not chase the branch tip. (1) Write the green record from the checkout where the gate ran. (2) advance takes the request's merge commit and accepts a green record whose commit contains that merge and is an ancestor of HEAD; without the input nothing changes. (3) Rule text in fan-out-reference.md and the Late attribution paragraph of work-reference.md: a later commit by anyone else never restarts the gate, a new merge of the same request does. Leave out: pin file, exact-match mode, per-commit record storage, run-kind label, commits-after list.*

## Triage

Route B. The change spans the final evidence check, its calling phase and the integration guide.

## Plan

Route B. Follow the existing evidence reader and lifecycle command.

## Exploration

The gate reader shares one record per repository and command across linked worktrees. The lifecycle composer handles preflight and final checks and builds separate continuations for direct runs. The integration guide currently records in the main checkout.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go`
- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_commands.go`
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go`
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go`
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates_test.go`
- `skills/do-work/tools/do-work-cli/cmd/do-work-cli/gate_evidence_integration_test.go`
- `skills/do-work/actions/fan-out-reference.md`
- `skills/do-work/actions/work-reference.md`
- `skills/do-work/actions/work-testing-reference.md`
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md`
- `_dev/coordinated-runs/helpers/gate.sh`
- `docs/product-requirements/work-pipeline.md`

- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence_test.go` — added during remediation after the repository audit required moving a test-only entry point.

**Acceptance criteria:** Record where the final gate ran, verify both ancestry relationships, reject a stale merge, preserve serial behavior and document the new input.

## Pre-Flight

The focused Go probe passed. The full repository gate passed in 152 seconds in a detached checkout of 10bb0f5d. Both request-bound preflight records were satisfied. The untracked inbox is user input.

## Implementation Summary

**Files changed:**
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md`
- `_dev/coordinated-runs/helpers/gate.sh`
- `docs/product-requirements/work-pipeline.md`
- `skills/do-work/actions/fan-out-reference.md`
- `skills/do-work/actions/work-reference.md`
- `skills/do-work/actions/work-testing-reference.md`
- `skills/do-work/tools/do-work-cli/cmd/do-work-cli/gate_evidence_integration_test.go`
- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_commands.go`
- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence_test.go` (modified) — keep the test-only entry point with its callers.
- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go`
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go`
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates_test.go`
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go`

The gate helper records the tested checkout. The final request check verifies merge ancestry in the integration checkout.

## Decisions

D-01: Use the existing --implementation-hash spelling and require the complete merge hash. The integration checkout checks existing evidence; supplying a gate exit status alongside the merge input is a usage error. The same record store serves both modes.

## Discovered Tasks

None.

## Qualification

Passed for the cumulative range 8d9961ce..786c19c1. The qualification check was satisfied. Scope comparison identified one additional test file. It holds the compatibility function used by the existing tests, which keeps the unused wrapper out of production as required by the repository audit. Existing default matching cases and stored evidence remain compatible.

## Testing

**Red-green validation:** The detached-checkout CLI regression and TestAdvanceMergeGate failed at aff0c529 with ADVANCE-GATE-USAGE and passed after c62eb50f. The tests cover the ancestry bounds, refusal of a baseline or first merge after remediation, and refusal to record a remote test result via a branch-side exit status.

**Repository gate:** The first merge failed twice on the unused exported wrapper. The saved pre-merge tree passed. After c308baf4 the final gate passed in the detached checkout at 786c19c11441d2e47c7dce6565237447f503c4ad. The public CLI and focused lifecycle checks passed again on the integration branch. Its request-bound green record matched on the basis `tested_implementation` with integration HEAD `c63cf2cddcc6b208ae8b72b1a7cca26c3c72514d`.

**Heavy verification:** queue-kanban-javascript, queue-kanban-browser, do-work-cli-integrations, staged-skills, updater, installer.

## Review

Independent review passed for the implementation and the remediation merge. The reviewer reran the detached CLI fixture, ancestry guards and existing evidence tests. The production paths and instructions agree on where to record the test result.

## Lessons Learned

Run the real integration round trip with separate Git worktrees. A unit test at one HEAD cannot detect a passing result recorded from the wrong checkout.

## Orientation

Coordinated final tests can finish when another commit lands on the branch. A new merge of the same request requires fresh evidence.

## Heavy Verification Plan

Range `8d9961cef694be35a9b66cdbe13f0b3c87479dc1..786c19c11441d2e47c7dce6565237447f503c4ad`.

- `queue-kanban-javascript` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`. coverage is uncertain for: _dev/coordinated-runs/helpers/gate.sh.
- `queue-kanban-browser` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`. coverage is uncertain for: _dev/coordinated-runs/helpers/gate.sh.
- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. coverage is uncertain for: _dev/coordinated-runs/helpers/gate.sh.
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. coverage is uncertain for: _dev/coordinated-runs/helpers/gate.sh.
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. coverage is uncertain for: _dev/coordinated-runs/helpers/gate.sh.
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. coverage is uncertain for: _dev/coordinated-runs/helpers/gate.sh.

## Heavy Verification Result

Target and execution revision `786c19c11441d2e47c7dce6565237447f503c4ad`.

- `queue-kanban-javascript` executed, exit 0, 7s.
- `queue-kanban-browser` executed, exit 0, 65s.
- `do-work-cli-integrations` executed, exit 0, 98s.
- `staged-skills` executed, exit 0, 50s.
- `updater` executed, exit 0, 86s.
- `installer` executed, exit 0, 44s.

## Timing

Observed 2026-12-06T23:21:40Z to 2026-12-06T23:30:46Z: 9m 06s total, 9m 01s attributed across 2 events, 5s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 9m 01s | 2 |

Slowest stage: verification-gate / Extended verification at the tested merge, 6m 00s, outcome success.
