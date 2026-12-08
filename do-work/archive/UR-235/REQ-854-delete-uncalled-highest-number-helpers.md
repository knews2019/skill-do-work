---
id: REQ-854
title: '[impact-negligible] Delete the uncalled highest-retired-number helpers'
status: completed
created_at: 2026-12-08T09:46:13Z
user_request: UR-235
domain: backend
prime_files: []
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
related: [REQ-852, REQ-853]
batch: retire-busy-checkout
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go, skills/do-work-board/tools/queue-kanban/retired_records.go]
claimed_at: 2026-12-08T11:58:51Z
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
review_at: 2026-12-08T12:16:27Z
commit: 70a6bb26fd260dd3e52f671a1dfbf4268730cac7
heavy_verified_at: 2026-12-08T12:51:37Z
heavy_verified_revision: aeea6e8402b05ce1ba0505e1b91150463bbb173c
completed_at: 2026-12-08T12:52:18Z
release_at: 2026-12-08T12:52:18Z
---
# Delete the Uncalled Highest-Retired-Number Helpers
## What
Three helpers have no caller outside tests: `HighestRequestNumber` and `HighestUserRequestNumber` in `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go:203-219`, and `HighestUserRequestNumber` in `skills/do-work-board/tools/queue-kanban/retired_records.go:79-87`. Delete them and their tests. Keep the board's `HighestRequestNumber`, which `skills/do-work-board/tools/queue-kanban/allocate.go:60` calls.
## Red-Green Proof
**RED prompt/case:** `grep -rn "HighestUserRequestNumber\|HighestRequestNumber" --include=*.go skills | grep -v _test.go`
**Why RED now:** It lists three definitions with no caller.
**GREEN when:** The only remaining match outside tests is the board's `HighestRequestNumber` definition and its call in `allocate.go`; `go test ./...` passes in both modules.
**Validation:** Inferred during capture.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Finding C4, source: do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan.md — "make the UR allocation start above `HighestUserRequestNumber`" and "(`HighestUserRequestNumber`): defined, never called." Severity: none given. Pushed back: no code allocates UR numbers, so the helpers are deleted instead of called; the capture-files UR guard was skipped by maintainer choice.*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/retired_records.go` (modified)
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` (modified)

**What was done:** Deleted the three highest-retired-number helpers that had no caller outside tests, two in the CLI and one in the board, and the test assertions that called them. The board keeps its request-number helper, which the allocator calls. One retire test outside the captured write set called the deleted CLI helpers and now compares the parsed ID list instead (builder decision D-01). Builder commit a8b447c4, merged in 70a6bb26 (range 6031748b..70a6bb26). Built by gemini-4-neon.

## Qualification

- **Mechanical gate:** `advance --diff-range 6031748b..70a6bb26` returned `qualify` satisfied with no findings.
- **Judgment:** I read the diff (five files, 7 added and 48 deleted lines). It deletes the three helpers and the assertions that called them and adds no behavior. The request's own search now shows only the board's request-number helper and its call in the allocator. The retire test outside the captured write set had to change because it called the deleted helpers; it now compares the full parsed ID list, which checks more than the two maxima did.
- **Requirement trace:** three helpers deleted, their tests deleted or rewritten, the board's allocator helper kept. The twin fixture block in the two test files stays byte-identical (builder decision D-02).

## Testing

- **Focused tests:** the probe `do-work/runs/work-2026-12-08-115857/REQ-854-probe.sh` (the retired-records Go tests in the CLI and the board) exited 0 when `advance` ran it at the test gate.
- **Repository gate:** `bash _dev/tests/maintainer-verify.sh` exited 0 in 174 seconds at `70a6bb26`, a tip that contains this request's merge. It ran in the detached drain-head checkout and `record-green-gate` saved it; `advance` matched it as `tested_implementation_match`. Full log kept only in the session scratchpad.
- **Repository gate retry:** the first full run at the same tip exited 1 on time budgets only (five CLI test files over 30 seconds, board wall time 31 seconds) while the machine load was 35 from this run's own builders and reviewers. No assertion failed. The skill allows one retry before classification; the retry on a quieter machine (load 9) is the green run above. Gate passed on first try: no.

## Review

**Overall: 98%** | 2026-12-08T12:16:27Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 deleting the highest-number assertions left the fixture line with a REQ number too large for an int unasserted in the CLI parser test: a mutation that drops the overflow skip failed before this change and passes after it. The board's LF and CRLF subtests likewise no longer bound the UR number set. Optional hardening: assert the parsed ID count against the fixture's expected lists in both test files — impact-negligible → report only

**Acceptance:** Pass — the request's search, the byte-identical twin fixtures, build and vet in both modules, and the focused tests all passed in an exported copy of the merge.
**Restatement sweep:** nothing redefined
**Suggested testing:** 1 items (the full Go test run of both modules; the repository gate does that)
**Follow-ups created:** None (1 findings report only)

*Reviewed by review-work action (blind review by gemini-4-carbon, verdict APPROVE)*

## Heavy Verification Plan

- **Base revision:** `6031748bc139aa9857367ec692f356ab9b59a621`
- **Target revision:** `70a6bb26fd260dd3e52f671a1dfbf4268730cac7`
- **Lanes held for the drain at queue exhaustion:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: skills/do-work-board/tools/queue-kanban/retired_records.go matched subtree skills/do-work-board/tools/queue-kanban; skills/do-work-board/tools/queue-kanban/retired_records_test.go matched subtree skills/do-work-board/tools/queue-kanban
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: skills/do-work-board/tools/queue-kanban/retired_records.go matched subtree skills/do-work-board/tools/queue-kanban; skills/do-work-board/tools/queue-kanban/retired_records_test.go matched subtree skills/do-work-board/tools/queue-kanban
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go matched subtree skills/do-work/tools/do-work-cli
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: skills/do-work-board/tools/queue-kanban/retired_records.go matched subtree skills; skills/do-work-board/tools/queue-kanban/retired_records_test.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go matched subtree skills; skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go matched subtree skills
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go matched subtree skills/do-work/tools/do-work-cli
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go matched subtree skills/do-work/tools/do-work-cli; skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go matched subtree skills/do-work/tools/do-work-cli

## Heavy Verification Result

- **Target revision:** `70a6bb26fd260dd3e52f671a1dfbf4268730cac7`
- **Execution revision:** `aeea6e8402b05ce1ba0505e1b91150463bbb173c` (one drain for the whole run, in the detached drain-head checkout, 2026-12-08T12:51Z)
- `queue-kanban-javascript`: exit 0, 8 s, executed, not skipped
- `queue-kanban-browser`: exit 0, 68 s, executed, not skipped
- `do-work-cli-integrations`: exit 0, 118 s, executed, not skipped
- `staged-skills`: exit 0, 46 s, executed, not skipped
- `updater`: exit 0, 91 s, executed, not skipped
- `installer`: exit 0, 50 s, executed, not skipped

## Timing

Observed 2026-12-08T12:01:26Z to 2026-12-08T12:05:31Z: 4m 05s total, 4m 05s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 4m 05s | 1 |

Slowest stage: builder-work / builder worktree build, 4m 05s, outcome success.
