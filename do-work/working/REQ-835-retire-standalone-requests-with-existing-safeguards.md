---
id: REQ-835
title: 'Addendum: retire standalone requests with existing safeguards'
status: claimed
created_at: 2026-12-07T10:20:23Z
user_request: UR-228
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
related: [REQ-834, REQ-836]
batch: intelligent-archive-maintenance
depends_on: []
addendum_to: REQ-776
claimed_at: 2026-12-07T11:46:22Z
---
# Addendum: retire standalone requests with existing safeguards

## What

Extend retirement to account for and retire eligible standalone archived requests without inventing parent requests. Explain remaining holds and linked evidence while preserving the existing eligibility, approval and Git recovery behavior.

## Prior Implementation

REQ-776 (retire old covered archived parent requests), committed as `e1205c24e5057b47e48e4fdc613446d9a70a152b`, implemented retirement in the CLI's existing `internal/cleanup` package. The planner, apply step and command live in `retire_plan.go`, `retire_apply.go` and `retire_commands.go`, with the shared lookup and area map in `internal/repositorymodel` and the shipped `skills/do-work/actions/retire.md` instructions. It plans before deleting and commits the retirement transaction with Git recovery. This addendum deliberately extends the original parent-folder-only candidate scope to standalone requests, as explicitly requested, while retaining its safeguards. Read the current implementation and later retirement refinements rather than copying the original specification's superseded details.

## Detailed Requirements

- Include standalone archived requests in retirement discovery and preview. Make the counts distinguish parent request groups and individual work items so older records are not silently omitted.
- Retire eligible parentless requests directly. Keep members of a known parent governed by that parent's complete membership rather than treating misplaced members as independent work.
- Apply the existing completion, age, requirements-coverage, reference, preview, approval and Git-recovery safeguards to standalone candidates as appropriate. Supported metadata repairs from the cleanup workflow must be usable by retirement without demanding exact historical values.
- Explain remaining holds and proposed repair steps clearly, including linked evidence that must be preserved before its containing record or folder can be removed.
- Preserve the existing retirement lookup and ID behavior so removed records remain recoverable from Git and retired IDs are not reused.
- Keep the installed workflow portable and reuse the existing planner, checks and records. Do not add a migration framework, database or invented parent requests.

## Constraints

- Extend the existing cleanup and retirement workflow using existing records and Git. Do not introduce a migration framework or database.
- Use code for clear mechanical operations and agent judgment for historical interpretation. Preserve existing valid information and original request content.
- A reasonable, supported inference is enough; do not require exact historical values. Explain inferred values and their supporting evidence.
- Ask the user only when conflicting evidence or uncertainty would materially change ownership, completion status or retirement eligibility. This does not remove retirement's separate approval requirement.
- Installation must not modify project archives. Keep retirement's requirements-coverage checks, preview, approval and recovery through Git.
- Work across repositories where the skill is installed; do not depend on this maintainer repository's IDs, archive contents or local history.

## Dependencies

No prerequisite within this batch.

## Builder Guidance

Choose the smallest change to existing commands and instructions that satisfies these outcomes. Leave implementation details to exploration. The local metadata repair in commit `2d7d6891` provides an example of documented inference and a dedicated legacy test fixture. It is not the installed workflow and must not become a required inference algorithm or maintainer-corpus dependency.

## Red-Green Proof

**RED prompt/case:** An old completed standalone request under archive/legacy has requirements coverage and no blocking references. A second standalone request lacks coverage, and a third has linked evidence requiring preservation.

**Why RED now:** The retirement candidate scan currently selects UR folders, so parentless legacy requests never become candidates.

**GREEN when:** Extend the existing retirement tests: the preview accounts for all three records, selects only the eligible one, and explains the others. Approved retirement writes the existing lookup, preserves IDs and recovers original bytes through show; Git revert restores the batch. A request explicitly naming a parent does not escape that group through the standalone path.

**Validation:** Inferred during capture; the user explicitly requested representative consumer tests with sufficient, conflicting and unavailable evidence.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches candidate discovery completeness, deletion boundaries and existing reader contracts. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches retirement reporting and cross-action rules. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-228/input.md` for the complete verbatim request and shared constraints.

*Source: Explicit user capture of intelligent archive cleanup and retirement across installed repositories.*
