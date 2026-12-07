---
id: REQ-836
title: 'Verify archive maintenance in installed consumer repositories'
status: claimed
created_at: 2026-12-07T10:20:23Z
user_request: UR-228
domain: testing
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-shell-commands.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: false
maintenance: false
related: [REQ-834, REQ-835]
batch: intelligent-archive-maintenance
depends_on: [REQ-834, REQ-835]
required_lessons: [skills/do-work/tools/lessons-do-work-update.md]
claimed_at: 2026-12-07T12:14:24Z
---
# Verify archive maintenance in installed consumer repositories

## What

Verify the completed repair and retirement workflow through an installed copy of the skill in representative consumer repositories. Exercise evidence-based judgment and mechanical safeguards together, including installation leaving project archives unchanged.

## Detailed Requirements

- Use representative consumer repositories and an installed skill layout instead of depending on this maintainer repository's real archive or IDs.
- Cover sufficient evidence from request contents, related records and Git, including a work-completing commit that supports an inferred completion date without an exact recorded historical timestamp.
- Cover conflicting evidence that materially changes ownership, completion status or retirement eligibility and unavailable evidence that cannot support a material decision. Verify the workflow shows holds and asks only where that uncertainty matters.
- Cover older request formats, misplaced members, genuine standalone requests and linked evidence that must be preserved. Confirm existing valid information and original request text survive repairs.
- Verify installation leaves existing project archives unchanged. Verify previews do not apply repairs or retirements, proposed repairs and remaining holds are visible, and retirement still requires requirements coverage and explicit approval.
- Verify successful retirement preserves ID tracking and recovery through the existing Git lookup/show path and Git revert.
- Use the existing test harness for mechanical behavior and repeatable agent walkthroughs for historical interpretation; do not claim a text assertion proves the agent's judgment. Keep the fixtures and checks focused on these requested outcomes.

## Constraints

- Extend the existing cleanup and retirement workflow using existing records and Git. Do not introduce a migration framework or database.
- Use code for clear mechanical operations and agent judgment for historical interpretation. Preserve existing valid information and original request content.
- A reasonable, supported inference is enough; do not require exact historical values. Explain inferred values and their supporting evidence.
- Ask the user only when conflicting evidence or uncertainty would materially change ownership, completion status or retirement eligibility. This does not remove retirement's separate approval requirement.
- Installation must not modify project archives. Keep retirement's requirements-coverage checks, preview, approval and recovery through Git.
- Work across repositories where the skill is installed; do not depend on this maintainer repository's IDs, archive contents or local history.

## Dependencies

Depends on REQ-834 (Derive archive metadata and repair misplaced members), REQ-835 (Addendum: retire standalone requests with existing safeguards) to verify the completed workflow.

## Builder Guidance

Choose the smallest change to existing commands and instructions that satisfies these outcomes. Leave implementation details to exploration. The local metadata repair in commit `2d7d6891` provides an example of documented inference and a dedicated legacy test fixture. It is not the installed workflow and must not become a required inference algorithm or maintainer-corpus dependency.

## Red-Green Proof

**RED prompt/case:** Exercise the representative consumer scenarios against the prior workflow: standalone requests are not selected, a misplaced member remains in legacy storage, and the guided inference cases lack the requested behavior.

**Why RED now:** Existing tests and this repository's one-off metadata repair do not demonstrate the full installed workflow across sufficient, conflicting and unavailable evidence.

**GREEN when:** The representative installed-consumer checks and recorded judgment walkthroughs establish every requested outcome, including unchanged archives after installation, supported inference without unnecessary questions, material-conflict holds, clear preview, approval and recoverable retirement. Report any remaining gap rather than treating local corpus success as consumer proof.

**Validation:** Inferred during capture; the user explicitly requested representative consumer tests with sufficient, conflicting and unavailable evidence.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches consumer fixtures, semantic recovery and shipped test self-containment. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.
- `_dev/primes/lessons-shell-commands.md` — 10,000 tokens, `slugged: partial`; matches installer and verification probes proving execution rather than prose. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-228/input.md` for the complete verbatim request and shared constraints.

*Source: Explicit user capture of intelligent archive cleanup and retirement across installed repositories.*
