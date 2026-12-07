---
id: REQ-846
title: 'A red full gate reruns the failing part first'
status: completed
created_at: 2026-12-07T19:12:00Z
user_request: UR-232
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
related: [REQ-843, REQ-844, REQ-845, REQ-847, REQ-848]
batch: test-gate-cost
estimate:
  p50_active_minutes: 40
  confidence: medium
  calculated_at: 2026-12-07T19:12:32Z
  basis:
    - Route C
    - 5-file write set
    - 2 subsystems involved
    - 4 acceptance criteria
    - async lifecycle behavior
    - full-suite verification
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go, skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go, skills/do-work/actions/work-reference.md, skills/do-work/actions/work-exploration-reference.md, skills/do-work/actions/work-testing-reference.md, skills/do-work/actions/fan-out-reference.md, _dev/coordinated-runs/INTEGRATOR-GUIDE.md, docs/product-requirements/work-pipeline.md]
claimed_at: 2026-12-07T19:41:57Z
route: C
planning_at: 2026-12-07T19:42:49Z
review_at: 2026-12-07T19:46:31Z
kb_status: pending
commit: 86281c063265e774406e51bfc32acfd3b67da3c6
heavy_verified_at: 2026-12-07T19:58:34Z
heavy_verified_revision: d17ff7f0245aa34b2a7c199d954fa332f6c14a2b
completed_at: 2026-12-07T19:58:46Z
release_at: 2026-12-07T19:58:46Z
---
# A Red Full Gate Reruns the Failing Part First

## What

Replace the two disagreeing rules for a red full gate with one rule in `work-reference.md`: rerun only the failing part alone first, and run the full gate again at most once. Pre-flight stops rerunning a baseline command that never launched.

## Why

The feedback sentences this answers, verbatim: "A failure stays visible. Diagnose the smallest relevant case before automatically repeating a long suite." and "Define bounded retry behavior; do not loop until green."

With a 40-minute gate, today's "rerun the whole gate at once" rule costs 40 minutes for every red, including a real regression that the second run cannot fix.

## Detailed Requirements

From the user's feedback, verbatim:

> A failure stays visible. Diagnose the smallest relevant case before automatically repeating a long suite.

> Define bounded retry behavior; do not loop until green.

### Capturer's notes, not the user's words

Copied from the committed capture prompt `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md`, request 4, which the user approved for capture.

- **Problem:** two shipped rules disagree about a red full gate.
  - `skills/do-work/actions/work-reference.md` → **One retry before classification** says: run the exact same full gate once more, at once, before anything else.
  - `skills/do-work/actions/fan-out-reference.md` → **Coordinated run rules** → *Red full gate* says: rerun the failed suites alone, and run one more full gate only when they pass alone.
- **Second problem:** `preflight` reruns its baseline command after any non-zero exit, including 126 and 127, which mean the command never started (`skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go`, `handlePreflight`). A rerun cannot help a command that does not exist.
- **Wanted:**
  1. One rule, kept in `work-reference.md`, and `fan-out-reference.md` points to it. On a red full gate, rerun only the failing test file or suite alone. If it fails alone, the failure is real: classify it with no second full run. If it passes alone, the failure came from machine load: run the full gate exactly once more, and that run decides. When the gate output names no part that can run alone, today's rule stays: one full rerun. There is never more than one full rerun, and every exit status is recorded in the REQ's `## Testing` section, as today.
  2. `preflight` does not rerun a baseline command that did not launch.

## Constraints

- **Late attribution**, **Session state and baseline** and `work-exploration-reference.md` all say that the second run supplies the status, output and fingerprint. State, for each branch of the new rule, which run supplies them.
- Not wanted: per-stage receipts or a stage dependency graph. Heavy lanes and fast stages already rerun one at a time.
- No stored record changes format, so no migration is needed.
- Seen but not captured, on purpose — leave it alone: `preflight` keeps the first exit status of a retried baseline in its finding but drops the first run's output. (Added by `do-work verify-requests` on 2026-12-07.)
- Batch-wide, not wanted in any request of this batch: a test scheduler, a machine-wide lock or a lock daemon; a receipt for every tested commit; a separate integration branch or batch merges; a rule that every commit under `do-work/` is safe for tests.

## Dependencies

None. REQ-843 (an ordinary request does not run the full gate before building) edits neighbouring rules in the same files; there is no ordering between them.

## Builder Guidance

Prefer deleting the duplicate rule in `fan-out-reference.md` and pointing to the kept one.

## Red-Green Proof

**RED prompt/case:** a `preflight` Go test with a baseline command that cannot launch (exit 127).
**Why RED now:** `handlePreflight` reruns the baseline after any non-zero exit.
**GREEN when:** the result has the not-launched finding and no retried finding. The rule text is prose and is checked in review.
**Validation:** Inferred during capture (from the approved capture prompt's Proof line)

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens, over the 2,000 budget; `slugged: partial`, so no targeted entry is allowed. Matched because this request changes the preflight helper in do-work-cli.
- `_dev/primes/lessons-action-files.md` — cost 10,000 tokens, over budget; `slugged: partial`. Matched because the request reconciles two shipped rules (family `restated-mechanism-unchecked`).

## Full Context

See `do-work/user-requests/UR-232/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Use the existing launch result to decide whether to retry a focused baseline. Keep the full-suite retry decision in the work reference and update each caller and result template.
- [x] **[APPLY]:** Used the existing launched flag in the retry condition, added a missing-command regression, and updated the retry rule and its callers.
- [x] **[UNIFY]:** Reviewed the eight changed files against the declared scope, ran go vet and the full corehelpers package, and checked the diff for whitespace errors.

*Source: follow-up request 4 of `docs/run-prompts/2026-12-07-test-gate-cost-follow-ups.md` ("A red full gate reruns the failing part first"), captured on the user's answer "Capture all five follow-ups plus the tag fix".*

## Triage

Route C. The same retry decision is used during exploration, final testing and failure attribution. The CLI separately owns the focused baseline retry.

## Plan

Use the existing launch result to decide whether to retry a focused baseline. Keep the full-suite retry decision in the work reference and update each caller and result template.

## Exploration

The focused probe already reports whether the command started. The serial and coordinated guides disagree about retry order and which output should identify the failure. The first failing full run, isolated reproduction and possible full rerun must stay distinguishable.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go`
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go`
- `skills/do-work/actions/work-reference.md`
- `skills/do-work/actions/work-exploration-reference.md`
- `skills/do-work/actions/work-testing-reference.md`
- `skills/do-work/actions/fan-out-reference.md`
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md`
- `docs/product-requirements/work-pipeline.md`

**Acceptance criteria:** A failed launch is reported once. A failing part is tried alone when possible, one full rerun is the maximum, and only a successful full run can certify the repository. Record the status and evidence from the deciding command.

## Pre-Flight

Git has no existing source edits in the declared files. Both existing baseline retry tests passed. No dependencies are required. No full check was needed at pre-flight.

## Implementation Summary

A failed full test run now tries the failing part by itself before another full run. The separate pre-flight probe checks whether its command started before retrying.

- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` (modified)
- `docs/product-requirements/work-pipeline.md` (modified)
- `skills/do-work/actions/fan-out-reference.md` (modified)
- `skills/do-work/actions/work-exploration-reference.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/work-testing-reference.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go` (modified)

## Decisions

D-01. An isolated pass triggers a full rerun. It cannot certify the full suite or establish why the first run failed. A reproduced failure uses the isolated evidence while the original full command keeps its actual exit status.

## Qualification

The merged range contains all eight declared files. Qualification and scope checks passed. The focused probe covers the launch distinction and the review traced each full-gate caller to its deciding run.

## Testing

A missing baseline executable gave both the not-launched and retried findings at RED commit 7c2182da. At GREEN commit 41a5d324 the not-launched finding stands alone. The tests for launched baselines still prove exactly one retry. The corehelpers package and go vet passed. The repository check and the focused check passed on `86281c063265e774406e51bfc32acfd3b67da3c6`. GATE-EXIT=0 WALL=123s REV=86281c063265e774406e51bfc32acfd3b67da3c6

## Review

Acceptance passed. The CLI uses the existing launch result for its retry, preserves previous handling of launched failures, and changes no stored record. The repair baseline, final gate, diagnostic checkout and coordinated integrator all use the same retry rule. An isolated failure supplies its own diagnostic. If isolation passes or cannot be run as a separate test, the single full rerun decides. The testing template records every command and status. A failed launch or interrupted run stops attribution.

## Lessons Learned

The full repository check and the focused pre-flight probe have different retry contracts. Sharing a sentence about the second run had hidden this difference. The existing launch flag already supplies the information pre-flight needs.

## Orientation

An isolated reproduction can now identify a regression without repeating the full suite. The work reference owns this decision for every dispatch mode.

## Heavy Verification Plan

Base `4b1dfad8afe39f9da686ee7feed4d8e18d6cca55`, target `86281c063265e774406e51bfc32acfd3b67da3c6`.
- do-work-cli-integrations — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go matched subtree skills/do-work/tools/do-work-cli
- staged-skills — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — skills/do-work/actions/fan-out-reference.md matched subtree skills, skills/do-work/actions/work-exploration-reference.md matched subtree skills, skills/do-work/actions/work-reference.md matched subtree skills, skills/do-work/actions/work-testing-reference.md matched subtree skills, skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go matched subtree skills, skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go matched subtree skills
- updater — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go matched subtree skills/do-work/tools/do-work-cli
- installer — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go matched subtree skills/do-work/tools/do-work-cli, skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

Target `86281c063265e774406e51bfc32acfd3b67da3c6` was included in the tested commit `d17ff7f0245aa34b2a7c199d954fa332f6c14a2b`.
- do-work-cli-integrations executed, exit 0, 106 seconds.
- staged-skills executed, exit 0, 38 seconds.
- updater executed, exit 0, 75 seconds.
- installer executed, exit 0, 43 seconds.
