---
id: REQ-829
title: 'Repair historical duration calibration after archive retirement'
status: completed
route: C
write_set: [skills/do-work-board/tools/queue-kanban/durations_test.go, skills/do-work-board/tools/queue-kanban/citations_test.go, skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-112.txt, skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-239.txt]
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
integration_at: 2026-12-06T12:47:53Z
review_at: 2026-12-06T12:51:38Z
kb_status: pending
remediation_at: 2026-12-06T12:57:00Z
re_review_at: 2026-12-06T12:57:48Z
commit: d8783193f6f2882fb2072848b84bb3b34f07f815
heavy_verified_at: 2026-12-06T13:01:29Z
heavy_verified_revision: d8783193f6f2882fb2072848b84bb3b34f07f815
completed_at: 2026-12-06T13:01:30Z
release_at: 2026-12-06T13:01:30Z
---

# Repair historical duration calibration after archive retirement

## What

Repair the repository-gate failure recorded below so dependency-gated requests can resume.

## Instances

- [x] repository gate: sha256:54a612b5a62f8ecc0acb5d80d2ccb27f18be4a73db09658044054089f81c5b2e affecting REQ-821 (found by REQ-821 / UR-223)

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

**Files I will touch:**
- `skills/do-work-board/tools/queue-kanban/durations_test.go` — historical fixture and live aggregation smoke.

- `skills/do-work-board/tools/queue-kanban/citations_test.go` — freeze the historical parity cases.
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-112.txt` — original parity source.
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-239.txt` — original parity source.

## Pre-Flight

- Git. Repository gate ran at `461befda6b7ab84d2804ceec89d9055006513ae2`. No project code delta to canonical HEAD at pre-flight.
- Tests baseline. `bash _dev/tests/maintainer-verify.sh` exited 1 in 84s and exited 1 on retry in 58s. The retry in `/tmp/work-2026-12-06-123947/baseline-retry.log` matches the intake fingerprint `sha256:54a612b5a62f8ecc0acb5d80d2ccb27f18be4a73db09658044054089f81c5b2e`. The focused baseline also exited 1 on both advance attempts, reporting 22 instead of 25 and 19.8750 instead of 19.6. Advance recorded the red pre-flight and returned `GATE-EVIDENCE-NOT-GREEN` for the repository gate. This is the matching red baseline for REQ-829.
- Dependencies. None. REQ-821 is gated on this repair.
- Checked by work action (plan-and-build agent).

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Reproduce the retirement failure and use the pre-retirement archive as the historical source.
- [x] **[APPLY]:** Separate fixed numerical checks from the current board's measurable sample count.
- [x] **[UNIFY]:** The builder ran the focused probe, board module tests, quiet-grep audit and diff check on the one-file patch.

## Implementation Summary

**Files changed:**

- `skills/do-work-board/tools/queue-kanban/durations_test.go` (modified).
- `skills/do-work-board/tools/queue-kanban/citations_test.go` (modified) — seed the historical reference targets in a temporary board and compare the real drawer and Copy outputs.
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-112.txt` (new) — complete historical source for the nested-path regression.
- `skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-239.txt` (new) — complete historical source for the multi-reference case.

The historical test runs the duration aggregator on the original July and August records. The live test counts measurable completions from the parsed board.

## Decisions

(from the builder hand-back)

D-01. Freeze the original calibrated dates' inputs in the test. The live smoke compares aggregation with the measurable tickets in that checkout, so archive size and membership can change.

D-02. After the first drain, the coordinator authorized fixing the retirement-related citation browser failure under REQ-829. The board requirements limit the drawer glossary to resolved IDs while Copy also describes unresolved IDs. Freeze the complete original parity documents and their target data to preserve REQ-388’s static and live comparisons.

## Discovered Tasks

(from the builder hand-back)

None.

## Qualification

The qualification and scope-drift gates passed for `56330369..92a147ec`. The diff changes one declared Go test file. The July 31 checks cover two measured completions, one retained sample, the idle gap, and both medians. August 15 covers all 25 samples and checks the 19.65-minute median within 0.01 minutes. The live test derives its expected count from parsed completions in the current checkout, including a possible count of zero.

The cumulative scope check passed at `d8783193`. Qualification flagged `QUALIFY-DEBUG-ARTIFACT` and `QUALIFY-LIBRARY-OUTPUT` on a sentence in the frozen REQ-112 transcript that lists examples of debugging tokens. The matching line is historical Markdown read as test data. The SHA of the fixture matches the source archive blob. Both findings were dismissed on inspection.

## Testing

- Both baseline invocations of `bash _dev/tests/maintainer-verify.sh` at `461befda` exited 1 (84s, then 58s). The focused baseline also exited 1 twice. The August 15 live archive had 22 completions and a 19.8750-minute median. The RED commit `d909f889` reproduced both discrepancies in `TestHistoricalDurationCalibration`.
- At `92a147ec`, the full repository gate passed in 150s (448 board tests and 1,133 CLI tests). The focused probe executed both `TestHistoricalDurationCalibration` and `TestLiveBoardDurationSamplesMatchMeasurableTickets` and required a PASS line for each. The builder also passed the uncached board module in 44.274s.
- These tests replace the two live-corpus calibration tests from REQ-219 and its portability follow-up. All 28 fixture rows match their original IDs, statuses and timestamps at `e504db45`. An independent calculation yields July 31 medians of 328.8667 minutes raw and 2.5167 after exclusion, and an August 15 median of 19.65 minutes.
- The typed heavy verification plan below records the exact range, commands and selection reasons.
- At the second merge `d8783193`, the full repository gate passed in 140s and both named duration probes passed again. The focused browser probe verified the expected historical reference order in all six static and all six live cases.

*Verified by work action*

## Review

**Overall: 100%** | 2026-12-06T12:51:38Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None.

**Minor findings:** None.

**Acceptance:** Pass — both focused tests executed at the merge, and all 28 two-day fixture records matched their historical sources.

**Restatement sweep:** Redefined the calibration test's data source. The green probe names the replacement tests. Baseline evidence and historical knowledge-base records describe their original revisions.

**Suggested testing:** 0 additional items.

**Follow-ups created:** None.

*Reviewed by review-work action*

## First Heavy Verification Attempt

Range `5633036947de2013e8acc1599bbb7c07b4785667..92a147ec8f7fcc493df6cdec1a7bcb8e301096a0`.

- `queue-kanban-javascript` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`. skills/do-work-board/tools/queue-kanban/durations_test.go matched subtree skills/do-work-board/tools/queue-kanban.
- `queue-kanban-browser` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`. skills/do-work-board/tools/queue-kanban/durations_test.go matched subtree skills/do-work-board/tools/queue-kanban.
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work-board/tools/queue-kanban/durations_test.go matched subtree skills.

At `92a147ec`, JavaScript passed (8s), browser failed (87s), and staged-skills passed (43s). All three lanes executed. The same browser test failed at pre-merge `56330369` in both modes. REQ-239’s drawer held REQ-233, and Copy also listed the retired REQ-240, REQ-236 and REQ-235.

## Remediation Review

The integrator reviewed `92a147ec..d8783193`. Both source fixtures are byte-identical to their pre-retirement Git blobs at `e504db45`. The test still opens the drawer and clicks Copy on the full bodies in static and HTTP-served boards. It supplies the resolved historical targets, including the actual nested file path in REQ-112, and asserts both agreement and the original ordered IDs. The independent fence-info, path-only, URL and later-prose cases still run. The focused browser test passed all twelve measurements with HeadlessChrome 158. The changes comprise one test and two complete historical fixtures. Verdict: pass. No findings.

## Heavy Verification Plan

Range `5633036947de2013e8acc1599bbb7c07b4785667..d8783193f6f2882fb2072848b84bb3b34f07f815`.

- `queue-kanban-javascript` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`. skills/do-work-board/tools/queue-kanban/citations_test.go matched subtree skills/do-work-board/tools/queue-kanban. skills/do-work-board/tools/queue-kanban/durations_test.go matched subtree skills/do-work-board/tools/queue-kanban. skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-112.txt matched subtree skills/do-work-board/tools/queue-kanban. skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-239.txt matched subtree skills/do-work-board/tools/queue-kanban.
- `queue-kanban-browser` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`. skills/do-work-board/tools/queue-kanban/citations_test.go matched subtree skills/do-work-board/tools/queue-kanban. skills/do-work-board/tools/queue-kanban/durations_test.go matched subtree skills/do-work-board/tools/queue-kanban. skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-112.txt matched subtree skills/do-work-board/tools/queue-kanban. skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-239.txt matched subtree skills/do-work-board/tools/queue-kanban.
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work-board/tools/queue-kanban/citations_test.go matched subtree skills. skills/do-work-board/tools/queue-kanban/durations_test.go matched subtree skills. skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-112.txt matched subtree skills. skills/do-work-board/tools/queue-kanban/testdata/citation-parity/REQ-239.txt matched subtree skills.

## Heavy Verification Result

Target and execution revision `d8783193f6f2882fb2072848b84bb3b34f07f815`.

- `queue-kanban-javascript` executed, exit 0, 8s.
- `queue-kanban-browser` executed, exit 0, 75s.
- `staged-skills` executed, exit 0, 35s.

## Lessons Learned

Checking the two dated samples against the pre-retirement revision preserved the numerical regression. A historical count taken from the live archive failed as soon as retirement removed three of its records. Use fixed inputs for historical medians and the current measurable tickets for the live count.

## Orientation

The board’s Durations view now has a numerical regression that survives archive retirement and a smoke test that follows the current queue. The board’s drawer and clipboard citation tests also retain the full original documents and their reference targets across retirement.

## Timing

Observed 2026-12-06T12:43:49Z to 2026-12-06T13:01:29Z: 17m 40s total, 17m 30s attributed across 8 events, 10s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 9m 32s | 4 |
| builder-work | 6m 04s | 2 |
| review | 1m 46s | 1 |
| handback-merge | 8s | 1 |

Slowest stage: builder-work / builder worktree build, 3m 56s, outcome success.
