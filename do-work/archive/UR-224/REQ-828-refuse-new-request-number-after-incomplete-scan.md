---
id: REQ-828
title: 'Refuse new request numbers after an incomplete scan'
status: completed
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go, skills/do-work/tools/do-work-cli/internal/publication/capture_files.go, skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go, skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go]
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-06T13:45:37Z
  basis:
    - Route B
    - 4-file write set
    - 2 subsystems involved
    - 4 acceptance criteria
created_at: 2026-12-06T12:19:15Z
user_request: UR-224
addendum_to: REQ-814
related: [REQ-826, REQ-827]
batch: core-cli-review-follow-ups
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
suggested_spec: bug-fix
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
dispatch_at: 2026-12-06T13:43:57Z
claimed_at: 2026-12-06T13:43:37Z
builder_handback_at: 2026-12-06T14:01:28Z
integration_at: 2026-12-06T14:01:40Z
review_at: 2026-12-06T14:04:30Z
kb_status: pending
commit: 19271d39a529d12917d791f1b97ee2fd5cc93751
heavy_verified_at: 2026-12-06T14:07:57Z
heavy_verified_revision: 19271d39a529d12917d791f1b97ee2fd5cc93751
completed_at: 2026-12-06T14:07:58Z
release_at: 2026-12-06T14:07:58Z
---

# Refuse new request numbers after an incomplete scan

## What

When the existing repository scan cannot inspect a folder that can hold requests, both `capture-files` and `defer-gate` must report that folder and refuse to issue a new number before writing anything. This promotes the earlier report-only finding (UR-222, H6).

## Prior Implementation

REQ-814 (`7e4e843b`) made `internal/publication/capture_files.go` check the repository snapshot for existing and retired numbers. Repair creation in `internal/publication/defer_gate.go` also checks held numbers. Discovery in `internal/repositorymodel/repository_model.go` can skip an unreadable subfolder with a warning.

## Red-Green Proof

**RED prompt/case:** Place an existing request in an unreadable archive subfolder. Exercise both capture and repair creation with the same requested number against that starting state.

**Why RED now:** The skipped folder leaves the snapshot incomplete. The review reproduced a committed duplicate through `capture-files`.

**GREEN when:** Each command refuses before writing, identifies the unreadable folder, and creates neither a request nor a reservation marker.

**Validation:** The maintainer specified this regression check in the capture request.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` covers collision identity and incomplete discovery. Its 10,000-token entry exceeds the budget and is only partially indexed by family.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Trace the discovery walk to both number issuers.
- [x] **[APPLY]:** Reproduce committed duplicates in both commands and guard fresh issuance.
- [x] **[UNIFY]:** Verify both refusals, folder evidence and the successful controls.

*Source: `do-work/user-requests/UR-224/input.md`.*

## Triage

Route B. Two number issuers depend on the same discovery walk.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:146` records a walk failure as a warning and continues. The archive-root failure also feeds the retired-list check.
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go:95` already discovers request numbers for a capture that issues one or more requests.
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go:147` checks number availability only after selecting the fresh repair branch.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go`
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go`
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go`
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go`

## Pre-Flight

- Git baseline was 8efb897c. The diff from 28fc4bec includes only release metadata, board lessons and do-work records.
- Tests baseline passed the focused held-number, retired-list and fold checks. The coordinator reported a passing repository gate at 28fc4bec (146 seconds).
- Dependencies are the existing Go standard library, Git and an ordinary user for the directory permission fixture.
- Checked by work action (plan-and-build agent) in private scratch.

## Implementation Summary

- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` retains repository-relative paths for failed walks of directories that can contain requests.
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go` refuses fresh numbers before planning capture writes.
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go` refuses a fresh repair number before planning writes.
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go` checks both commands with an inaccessible archive child, tracking the request, reservation, related files, HEAD and Git status.

## Decisions

- D-01. Use the existing discovery traversal and its request-section classification to retain unreadable directory paths. Preserve existing discovery warnings. Check that evidence at both number issuance points.
- D-02. Run both committed operations in TestIssuanceRefusesUnreadableRequestDirectory with the same archived request number. Verify the exact folder in the refusal, all new destinations absent, the same HEAD and a clean index and worktree.

(from the builder hand-back)

Discovery retains skipped directory paths alongside its existing warnings. The planners consult those paths only when issuing numbers. An ordinary existing-repair fold continues to use its existing authority checks.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

The merge changed the four declared files. Qualification and scope checks matched the four declared paths after restoring the standard Scope list label. Both fresh-number checks consume directory paths from the same discovery walk before any transaction is applied. The existing-repair branch bypasses the fresh-number check. Warnings outside request directories retain their prior behavior. The committed regression exercises both refusal paths.

## Testing

**Red-green validation:** Replayed the new TestIssuanceRefusesUnreadableRequestDirectory regression at e7cb8f52. Capture and defer-gate each committed a duplicate REQ-901 and its reservation. At merge 19271d39 both named regression subtests passed. The full publication and repositorymodel Go packages passed uncached.

Seven compiled CLI cases ran as uid 501. Each command returned exit 1 and its own inspection-failure code for an unreadable archive root and child. Each reported exactly the unreadable folder. Index bytes and HEAD matched before and after, Git status was clean, and every planned destination remained absent. With an unrelated unreadable run directory both commands committed successfully. A committed existing repair folded successfully with an unreadable archive child.

The canonical maintainer gate passed in 122 seconds. The selected heavy commands and reasons appear in Heavy Verification Plan below. All three UR-224 regression probes passed at this merge.

## Review

**Overall: 100%** | 2026-12-06T14:04:30Z

Requirements, code quality, test adequacy and scope discipline each passed at 100%. Risk is low.

The integrator reviewed the four-file diff and its registered publication handlers. Capture, including structured answer overrides, and fresh repair creation pass through the guard before publication. A separate override fixture confirmed the wrapped refusal preserves the unreadable folder. Dry-run and commit share the planners. Initial capture with an absent tree still follows bootstrap handling. A matching existing repair retains its preimage and reservation checks.

The walk shares the queue, working and archive predicate with request-file classification. Discovery still preserves its existing warnings and retired-record error. The patch adds one snapshot field and one regression with two command cases. It adds zero production helpers, options or files.

**Restatement sweep:** Read both archived reviews. REQ-826 recorded no signature change and REQ-827 recorded no redefinition. The capture action, transaction guidance, shell launcher and command contracts agree with the merged behavior. Re-ran both sibling probes, tracked-deletion controls and an independent YAML read of the saved summary.

**Acceptance:** Pass. Both fresh-number commands refused with exact folder evidence and preserved the index bytes, HEAD, parent, checkpoint and all destinations. Both unrelated-directory cases and the existing-repair fold succeeded.

**Findings and follow-ups:** None.

## Heavy Verification Plan

Range: 9bce94d2994dd41664f3ac6d948a7c8e970af999..19271d39a529d12917d791f1b97ee2fd5cc93751

- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. skills/do-work/tools/do-work-cli/internal/publication/capture_files.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go matched subtree skills/do-work/tools/do-work-cli.
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work/tools/do-work-cli/internal/publication/capture_files.go matched subtree skills. skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go matched subtree skills. skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go matched subtree skills. skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go matched subtree skills.
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. skills/do-work/tools/do-work-cli/internal/publication/capture_files.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go matched subtree skills/do-work/tools/do-work-cli.
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. skills/do-work/tools/do-work-cli/internal/publication/capture_files.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go matched subtree skills/do-work/tools/do-work-cli.

## Heavy Verification Result

Target and execution revision: 19271d39a529d12917d791f1b97ee2fd5cc93751

- do-work-cli-integrations passed (executed, 69s).
- staged-skills passed (executed, 31s).
- updater passed (executed, 70s).
- installer passed (executed, 30s).

## Lessons Learned

A partial walk can make a held number look free. Carry skipped request-directory paths from discovery to each fresh-number planner. Checking those paths at issuance keeps unrelated warnings and existing repair folds usable.

## Orientation

Repository discovery owns request-directory classification. Capture and gate-repair planners decide whether the available evidence permits issuing a number.

## Timing

Observed 2026-12-06T13:43:57Z to 2026-12-06T14:07:53Z: 23m 56s total, 24m 47s attributed across 5 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 17m 31s | 1 |
| verification-gate | 5m 24s | 2 |
| review | 1m 39s | 1 |
| handback-merge | 13s | 1 |

Slowest stage: builder-work / builder worktree build, 17m 31s, outcome success.
