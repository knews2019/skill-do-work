---
id: REQ-832
title: 'Restore the maintainer fast Go test time budget'
status: completed
route: C
write_set: [_dev/tests/run-go-tests-with-budget.sh]
created_at: 2026-12-06T21:17:04Z
user_request: UR-226
domain: backend
tdd: 'true'
maintenance: 'false'
impact: impact-critical
effort_estimate: effort-substantive
repository_gate_repair: 'true'
sweep: 'true'
sweep_key: maintainer-fast-go-test-file-time-budget
depends_on: []
related: [REQ-831]
claimed_at: 2026-12-06T21:17:22Z
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-06T21:17:44Z
  basis:
    - Route C
    - 1-file write set
    - 2 acceptance criteria
review_at: 2026-12-06T21:25:15Z
planning_at: 2026-12-06T21:17:51Z
completed_at: 2026-12-06T21:25:16Z
commit: 5cff0a0b40de0faf3b473661bde78e03eecb9d98
---

# Restore the maintainer fast Go test time budget

## What

Repair the repository-gate failure recorded below so dependency-gated requests can resume.

## Instances

- [x] repository gate: sha256:6d7fb3828e8fcc27a2aea3d5e7da400bf492f875725199adc02ea514e1d3cd1f affecting REQ-831 (found by REQ-831 / UR-226)

## Repository Gate Repair Intake

- **Parent:** REQ-831
- **Gate command (argv JSON):** ["env","GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:6d7fb3828e8fcc27a2aea3d5e7da400bf492f875725199adc02ea514e1d3cd1f
- **Repair dependency:** REQ-832
- **Diagnostic evidence:** "Revision 7ac0db4ec24f8ff38c37f84c3ec537642edc5229"
- **Diagnostic evidence:** "FAIL: internal/toolboxcommands/report_second_opinion_test.go accumulated 44.96s; each test file must finish under 30s"
- **Diagnostic evidence:** "FAIL: internal/finalization/finalization_recovery_test.go accumulated 34.66s; each test file must finish under 30s"
- **Diagnostic evidence:** "FAIL: internal/publication/defer_gate_test.go accumulated 34.30s; each test file must finish under 30s"

## Triage

**Route: C**. The pre-existing failures are elapsed-time limits in three separate test files. Run the entire maintainer gate on the captured baseline before deciding whether a source change is warranted.

## Plan

Run the exact maintainer command with Go scheduling at most two packages concurrently. Inspect the same runtime budgets. If it passes before source edits, validate and finalize the recorded no-change repair.

## Exploration

All observed failures were per-file elapsed-time limits. The failing revision predates changes to the retire preview. The runner sums test durations by file. The machine reported eight CPUs with multiple Go packages running concurrently during the failed command.

## Scope

**Files I will touch:**
- `_dev/tests/run-go-tests-with-budget.sh` (conditional) — investigate scheduling only if the original failure repeats. A green check before source edits takes the no-change repair path.

**Acceptance criteria:** Direct gate exit 0 and independent verification of the recorded evidence.

## Repository Gate Repair No-Op

- **Expected diagnostic fingerprint:** sha256:6d7fb3828e8fcc27a2aea3d5e7da400bf492f875725199adc02ea514e1d3cd1f
- **Gate command:** ["env","GIT_CONFIG_NOSYSTEM=1","GIT_CONFIG_GLOBAL=/dev/null","bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 0
- **Recorded green revision:** e5a30fe3b6e42e53b3b0a91ba21135d11fe5dc4e
- **Observed result:** green before implementation; repair already satisfied
- **Verified at:** 2026-12-06T21:23:27Z

## Implementation Summary

**Files changed:** None — verified repository-gate repair no-op.

**What was done:** Re-ran the repair's recorded canonical repository gate before source edits and confirmed it is already green; no implementation changes were necessary.

## Qualification

Passed — repository-gate repair no-op; durable gate evidence verified and project diff empty.

## Testing

The parent baseline returned 1 twice for existing test-file wall times. The recorded repair gate passed with package concurrency capped at two on this machine. It used the full configured test selection and original per-file time limit.

## Review

Independent review passed. The validator matched the intake fingerprint and green revision, allowed TDD and review, and returned empty staged paths, project changed paths, and reason codes. The gate exited 0 after the recorded failure.

## Lessons Learned

Limiting concurrent Go packages kept the full test selection within the existing wall-time budgets on this host.

## Orientation

Resume the retire-preview implementation using the verified package concurrency.

## Timing

Observed 2026-12-06T21:17:30Z to 2026-12-06T21:23:18Z: 5m 48s total, 5m 48s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 5m 48s | 1 |

Slowest command: verification-gate / repair pre-build maintainer gate, 5m 48s, exit 0, env (5 argv tokens).
