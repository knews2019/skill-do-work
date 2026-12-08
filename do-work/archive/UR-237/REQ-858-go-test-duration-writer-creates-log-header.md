---
id: REQ-858
title: 'Go-test duration writer creates the log header, so fresh checkouts stop failing heavy lanes'
status: completed
created_at: 2026-12-08T10:52:39Z
user_request: UR-237
domain: testing
prime_files: [_dev/primes/prime-shell-commands.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
related: [REQ-859, REQ-860]
batch: retro-fixes-2026-12-08
claimed_at: 2026-12-08T11:58:56Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-08T11:59:28Z
  basis:
    - trivial short-circuit
dispatch_at: 2026-12-08T12:01:26Z
builder_handback_at: 2026-12-08T12:05:30Z
integration_at: 2026-12-08T12:05:48Z
review_at: 2026-12-08T12:16:01Z
commit: 6031748bc139aa9857367ec692f356ab9b59a621
heavy_verified_at: 2026-12-08T12:51:37Z
heavy_verified_revision: aeea6e8402b05ce1ba0505e1b91150463bbb173c
completed_at: 2026-12-08T12:52:13Z
---
# Go-Test Duration Writer Creates the Log Header

## What

Make every writer of `do-work/test-durations.tsv` leave a valid header. Today the Go-test budget writer appends rows without one, so in a fresh checkout the staged-skills, updater and installer heavy lanes fail at 0 seconds with "test duration log has an invalid header".

## Detailed Requirements

The user chose this from the UR-236 run retrospective on 2026-12-08 (option "Test-timing header fix"):

> Test-timing header fix

Evidence, verified against the code on 2026-12-08:

- `_dev/tests/test-duration-log.sh:12` defines the header `run_id\tfile\tseconds\tother_gate_processes`, creates it only when the file is absent (`:18-20`), and fails when line 1 differs (`:23-24`).
- The Python writer inside `_dev/tests/run-go-tests-with-budget.sh` (about `:128-140`) opens the same log with `open("a")` and writes rows, never a header.
- In a fresh detached checkout, `run-heavy-verification --lane do-work-cli-integrations --lane staged-skills --lane updater --lane installer` ran the Go lane first. It created the file with a data row on line 1, and the three shell lanes then exited 1 at 0s. Rerunning them after writing the header by hand passed (35s, 69s, 34s). This is the third known hit (REQ-505, REQ-570, UR-236's drain).
- Why it matters: `actions/work-heavy-testing-reference.md` treats a red lane as `HEAVY-RUN-LANE-RED`, which deletes `commit:` and sends the REQ to remediation. A false red withdraws good work.

### Capturer's notes, not the user's words

- Smallest fix: the Python writer writes the header line when the file is new or empty. Another option is that `maintainer-verify.sh` creates the header once before any lane. The builder picks one rule that covers every entry point and records it in `## Decisions`; prefer the one that leaves one place owning the header text.
- No shipped file changes, so no release is expected.

## Red-Green Proof

**RED prompt/case:** In `_dev/tests/run-go-tests-with-budget-behavior.sh`, run the budget runner with `DO_WORK_TEST_DURATION_LOG` pointing at a path that does not exist yet (plus the run-id and repo-root variables the writer needs), then source `_dev/tests/test-duration-log.sh` against that same path.
**Why RED now:** The runner creates the file with a data row on line 1, so the header check prints "invalid header" and fails.
**GREEN when:** Line 1 of the new log is the exact header and the header check passes; an existing valid log still gets rows appended with no second header.
**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-shell-commands.md` — 10,000 tokens, `slugged: partial`; matches a change to shipped-style shell tooling. It exceeds the 2,000-token budget, and a partial satellite cannot be selected by family.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-237/input.md` for complete verbatim input.

## Implementation Summary

**Files changed:**
- `_dev/tests/run-go-tests-with-budget.sh` (modified)
- `_dev/tests/run-go-tests-with-budget-behavior.sh` (modified)

**What was done:** The Go-test budget runner now sources the duration-log script in a subshell before its Python writer appends rows, so a new log gets the header from the one script that owns the header text. The behavior test gained a fresh-log case: header check passes, line 1 is the exact header, and a second run appends without a second header. Builder commit 55da5250, merged in 6031748b (range 83e73c62..6031748b). Built by gemini-4-hydrogen.

## Qualification

- **Mechanical gate:** `advance --diff-range 83e73c62..6031748b` returned `qualify` satisfied with no findings.
- **Judgment:** I read the whole diff (two files under the test tooling folder, 57 added lines, nothing shipped). The runner creates the log's folder, then sources the duration-log script in a subshell, guarded on the same three variables the Python writer needs. The header text stays in one place. The new test case fails on the old runner with the exact captured message and checks the no-second-header case.
- **Requirement trace:** every writer leaves a valid header (the builder listed each writer: the duration-log script itself and the budget runner; a third match is a fixture in a temp folder); one rule covers every entry point, recorded as the builder's D-01; no shipped file changed.

## Testing

- **Focused tests:** the probe `do-work/runs/work-2026-12-08-115857/REQ-858-probe.sh` (the budget runner behaviour script) exited 0 when `advance` ran it at the test gate.
- **Repository gate:** `bash _dev/tests/maintainer-verify.sh` exited 0 in 174 seconds at `70a6bb26`, a tip that contains this request's merge. It ran in the detached drain-head checkout and `record-green-gate` saved it; `advance` matched it as `tested_implementation_match`. Full log kept only in the session scratchpad.
- **Repository gate retry:** the first full run at the same tip exited 1 on time budgets only (five CLI test files over 30 seconds, board wall time 31 seconds) while the machine load was 35 from this run's own builders and reviewers. No assertion failed. The skill allows one retry before classification; the retry on a quieter machine (load 9) is the green run above. Gate passed on first try: no.

## Review

**Overall: 99%** | 2026-12-08T12:16:01Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 (pre-existing) the duration-log script does not create a missing parent folder itself, so a shell-only caller with a custom log path in an absent folder fails on the redirect; the budget runner now creates the folder first — impact-negligible → report only
- F2 the budget runner checks the log header after the Go tests ran, so an existing log with a wrong or empty header fails only after the tests finish — impact-negligible → report only

**Acceptance:** Pass — the reviewer ran the behavior test green at the merge and red with the old runner restored, and probed a missing folder, an empty file, a wrong header, six runners creating one log at once, and a Go writer followed by a shell writer.
**Restatement sweep:** nothing redefined
**Suggested testing:** 1 items (a full heavy drain in a fresh checkout without the log; this run's drain does that)
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action (blind review by gemini-4-carbon, verdict APPROVE)*

## Heavy Verification Plan

- **Base revision:** `83e73c62bf9f6e893a71bb378438f71aaa50d68e`
- **Target revision:** `6031748bc139aa9857367ec692f356ab9b59a621`
- **Lanes held for the drain at queue exhaustion:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: _dev/tests/run-go-tests-with-budget-behavior.sh matched subtree _dev/tests; _dev/tests/run-go-tests-with-budget.sh matched subtree _dev/tests
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: _dev/tests/run-go-tests-with-budget-behavior.sh matched subtree _dev/tests; _dev/tests/run-go-tests-with-budget.sh matched subtree _dev/tests
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: _dev/tests/run-go-tests-with-budget-behavior.sh matched subtree _dev/tests; _dev/tests/run-go-tests-with-budget.sh matched subtree _dev/tests
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: _dev/tests/run-go-tests-with-budget-behavior.sh matched subtree _dev/tests; _dev/tests/run-go-tests-with-budget.sh matched subtree _dev/tests
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: _dev/tests/run-go-tests-with-budget-behavior.sh matched subtree _dev/tests; _dev/tests/run-go-tests-with-budget.sh matched subtree _dev/tests
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: _dev/tests/run-go-tests-with-budget-behavior.sh matched subtree _dev/tests; _dev/tests/run-go-tests-with-budget.sh matched subtree _dev/tests

## Heavy Verification Result

- **Target revision:** `6031748bc139aa9857367ec692f356ab9b59a621`
- **Execution revision:** `aeea6e8402b05ce1ba0505e1b91150463bbb173c` (one drain for the whole run, in the detached drain-head checkout, 2026-12-08T12:51Z)
- `queue-kanban-javascript`: exit 0, 8 s, executed, not skipped
- `queue-kanban-browser`: exit 0, 68 s, executed, not skipped
- `do-work-cli-integrations`: exit 0, 118 s, executed, not skipped
- `staged-skills`: exit 0, 46 s, executed, not skipped
- `updater`: exit 0, 91 s, executed, not skipped
- `installer`: exit 0, 50 s, executed, not skipped

## Timing

Observed 2026-12-08T12:01:26Z to 2026-12-08T12:05:30Z: 4m 04s total, 4m 04s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 4m 04s | 1 |

Slowest stage: builder-work / builder worktree build, 4m 04s, outcome success.
