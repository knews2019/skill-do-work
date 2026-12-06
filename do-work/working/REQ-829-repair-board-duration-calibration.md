---
id: REQ-829
title: 'Repair historical duration calibration after archive retirement'
status: claimed
route: C
write_set: [skills/do-work-board/tools/queue-kanban/durations_test.go]
created_at: 2026-12-06T12:43:21Z
user_request: UR-223
domain: backend
tdd: 'true'
maintenance: 'false'
impact: impact-critical
effort_estimate: effort-substantive
repository_gate_repair: 'true'
sweep: 'true'
sweep_key: board-duration-calibration-after-retirement
depends_on: []
related: [REQ-821]
dispatch_at: 2026-12-06T12:43:49Z
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-06T12:45:25Z
  basis:
    - Route C
    - 1-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-06T12:43:28Z
planning_at: 2026-12-06T12:45:55Z
builder_handback_at: 2026-12-06T12:47:45Z
---

# Repair historical duration calibration after archive retirement

## What

Repair the repository-gate failure recorded below so dependency-gated requests can resume.

## Instances

- [ ] repository gate: sha256:54a612b5a62f8ecc0acb5d80d2ccb27f18be4a73db09658044054089f81c5b2e affecting REQ-821 (found by REQ-821 / UR-223)

## Repository Gate Repair Intake

- **Parent:** REQ-821
- **Gate command (argv JSON):** ["bash","_dev/tests/maintainer-verify.sh"]
- **Direct exit status:** 1
- **Diagnostic fingerprint:** sha256:54a612b5a62f8ecc0acb5d80d2ccb27f18be4a73db09658044054089f81c5b2e
- **Repair dependency:** REQ-829
- **Diagnostic evidence:** "TestLiveArchiveDurationsMatchTheCalibratedFigures: 2026-08-15 should carry 25 completed REQs, got 22"
- **Diagnostic evidence:** "2026-08-15 should report a median of 19.6 min, got 19.8750"

## Triage

Route C. Repair the repository gate for REQ-821. Preserve the historical numerical regression and keep the live board smoke independent of the number and age of archived requests.

## Plan

1. Reproduce the changed historical count and median with the existing live data.
2. Run the historical numerical regression on the fixed timestamp inputs for both dates. Keep a live aggregation smoke test whose expectation follows the current measurable tickets.
3. Run focused and board module tests. Hand off the final repository gate to the coordinator.

**D-01:** Use the pre-retirement archive at `e504db45` as provenance for the fixed two-day fixture. Test `TestHistoricalDurationCalibration` and `TestLiveBoardDurationSamplesMatchMeasurableTickets` in the focused probe.

## Exploration

REQ-219 at `cfffd906` pinned July 31's ruled and unruled medians and August 15's historical median and count. The live corpus assumption in `durations_test.go` failed when `9ada6ea8` removed REQ-175, REQ-195 and REQ-207. `durations.go:105` aggregates the parsed tickets it receives. The failure reproduces without any change to the aggregation or parser.

## Scope

- `skills/do-work-board/tools/queue-kanban/durations_test.go` — historical fixture and live aggregation smoke.

## Pre-Flight

- Git. Repository gate ran at `461befda6b7ab84d2804ceec89d9055006513ae2`. No project code delta to canonical HEAD at pre-flight.
- Tests baseline. `bash _dev/tests/maintainer-verify.sh` exited 1 in 84s and exited 1 on retry in 58s. The retry in `/tmp/work-2026-12-06-123947/baseline-retry.log` matches the intake fingerprint `sha256:54a612b5a62f8ecc0acb5d80d2ccb27f18be4a73db09658044054089f81c5b2e`. The focused baseline also exited 1 on both advance attempts, reporting 22 instead of 25 and 19.8750 instead of 19.6. Advance recorded the red pre-flight and returned `GATE-EVIDENCE-NOT-GREEN` for the repository gate. This is the matching red baseline for REQ-829.
- Dependencies. None. REQ-821 is gated on this repair.
- Checked by work action (plan-and-build agent).
