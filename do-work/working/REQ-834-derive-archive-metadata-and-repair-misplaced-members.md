---
id: REQ-834
title: 'Derive archive metadata and repair misplaced members'
status: claimed
created_at: 2026-12-07T10:20:23Z
user_request: UR-228
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
related: [REQ-835, REQ-836]
batch: intelligent-archive-maintenance
depends_on: []
claimed_at: 2026-12-07T10:57:35Z
---
# Derive archive metadata and repair misplaced members

## What

Extend the existing cleanup workflow to repair older records using supported inferences and safe mechanical operations. Let the agent interpret history while code performs clear record and location changes.

## Detailed Requirements

- Derive missing metadata from request contents, related records and Git history when those sources reasonably support a value. A commit that completes the work may support an inferred completion date; do not make exact historical timestamps or one particular evidence source mandatory.
- Explain what was inferred and cite the evidence supporting it in existing records or the existing workflow's output. Preserve existing valid information rather than replacing it with a guess.
- Handle older request formats and misplaced members. Use existing ownership evidence, including explicit parent references, and do not invent parent requests for standalone work.
- Show proposed repairs and remaining holds clearly. When evidence conflicts or is unavailable, use judgment to determine whether it materially affects ownership, completion status or eligibility; ask only for material unresolved choices.
- Keep mechanical moves and edits guarded against ambiguous identity, collisions and unintended overwrites, reusing existing cleanup protections. Leave historical interpretation to the agent.
- Update the shipped instructions and affected archive-immutability guidance so supported metadata repairs are permitted consistently, without authorizing unrelated rewrites of historical intent.
- Identify linked evidence that must be preserved before removal and explain the required preservation or link repair in the repository's existing documentation structure.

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

**RED prompt/case:** A consumer repository contains an older request without readable metadata, a completed member misplaced under legacy storage with an explicit existing parent, and history supporting an inferred completion date.

**Why RED now:** Cleanup currently consolidates archive-root members but leaves members under legacy storage misplaced, while missing metadata can keep retirement held without a guided inference path.

**GREEN when:** A regression in the existing cleanup tests fails for the misplaced member before the change and passes afterward. A repeatable agent walkthrough derives supported missing values, states the evidence, preserves valid values, reports proposed changes and holds, and escalates only material unresolved conflicts. Include a completing-commit inference example rather than requiring exact recorded completion metadata.

**Validation:** Inferred during capture; the user explicitly requested representative consumer tests with sufficient, conflicting and unavailable evidence.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches record writers, recovery completeness and guarded filesystem changes. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches cross-action exceptions and historical repair instructions. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-228/input.md` for the complete verbatim request and shared constraints.

*Source: Explicit user capture of intelligent archive cleanup and retirement across installed repositories.*
