---
id: REQ-841
title: '[impact-critical] Review fix: Keep protected paths out of finalization preparation'
status: claimed
builder_handback_at: 2026-12-07T14:20:45Z
dispatch_at: 2026-12-07T14:01:51Z
route: A
domain: backend
created_at: 2026-12-07T13:59:29Z
user_request: UR-229
addendum_to: REQ-838
review_generated: true
impact: impact-critical
effort_estimate: effort-substantive
prime_files: [_dev/primes/prime-shell-commands.md]
tdd: true
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-07T14:01:26Z
  basis:
    - Route A
    - 4-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-07T14:00:46Z
---

# Keep Protected Paths Out of Finalization Preparation

## What

Reject protected manifest paths before finalization reads or stages their contents. A refusal must leave no new object containing the protected bytes in the repository.

## Context

Independent review of REQ-838 confirmed that finalization can refuse an explicitly declared protected path and still leave a plaintext Git blob behind after rollback. Preparation reads declared preimages and calculates a prospective commit in a temporary index that writes to the repository's object store. The commit-safety check runs after those operations. See F1 in the [review record](../runs/work-2026-12-07-133239/REQ-838-review.md).

The relevant preparation and safety checks are in `finalization_prepare.go`, `finalization_apply.go` and `finalization_discovery.go` under `skills/do-work/tools/do-work-cli/internal/finalization/`. The fold-first scan found no pending candidate in any UR with this root cause.

## Requirements

- Apply the established protected inventory to the exact declared paths before reading their preimages or preparing commit content. Cover explicit protected paths and additions the existing ambiguity rule excludes, including when a lifecycle step creates a new addition.
- Refuse with typed evidence and preserve existing rollback and legitimately resumable journal behavior. Keep the existing secret-origin checks and the valid request-record exception.
- Verify that a refusal leaves the real index and HEAD unchanged and leaves no object containing the synthetic protected bytes. Keep legitimate known-safe exact-path finalization working.

## Red-Green Proof

**RED prompt/case:** Add a finalization regression using a synthetic protected fixture declared in a manifest. Check that the refused operation leaves the fixture outside the repository object store. Include an ambiguity-promoted addition in the protected-path coverage.

**Why RED now:** The independent review found a persisted synthetic blob even though finalization refused and rolled back.

**GREEN when:** Both protected cases refuse before content can enter the repository object store. Ordinary finalization and journal-resume regression checks pass.

**Validation:** Independent review F1. Apply the Finding-Closure Ratchet in `skills/do-work/actions/work-reference.md`.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed prime files and write the technical approach before code.)
- [ ] **[APPLY]:** (Agent: Implement the planned correction.)
- [ ] **[UNIFY]:** (Agent: Review the full diff, run project linters and validate each changed file.)
