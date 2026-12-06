---
id: REQ-828
title: 'Refuse new request numbers after an incomplete scan'
status: claimed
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

- [x] **[PLAN]:** Locate the relevant code and regression test.
- [x] **[APPLY]:** Reproduce the failure, then make the correction.
- [x] **[UNIFY]:** Run the regression and review the diff.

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

- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go`
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go`
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go`
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go`

## Decisions

- D-01. Use the existing discovery traversal and its request-section classification to retain unreadable directory paths. Preserve existing discovery warnings. Check that evidence at both number issuance points.
- D-02. Run both committed operations in TestIssuanceRefusesUnreadableRequestDirectory with the same archived request number. Verify the exact folder in the refusal, all new destinations absent, the same HEAD and a clean index and worktree.

## Pre-Flight

- Git baseline was 8efb897c. The diff from 28fc4bec includes only release metadata, board lessons and do-work records.
- Tests baseline passed the focused held-number, retired-list and fold checks. The coordinator reported a passing repository gate at 28fc4bec (146 seconds).
- Dependencies are the existing Go standard library, Git and an ordinary user for the directory permission fixture.
- Checked by work action (plan-and-build agent) in private scratch.
