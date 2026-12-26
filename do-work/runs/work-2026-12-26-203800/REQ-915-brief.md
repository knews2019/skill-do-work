# Builder brief for REQ-915

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-915-core-narration-routing-and-help`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-915-handback.md`
- Subject prefix of every commit: `[REQ-915] `
- Extra crew files to read: none
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-257/input.md`

## Notes from the coordinator
Another builder removes the interview words from the same two files at the same time: touch only the lines you need.

---

# The request (copy of the working file)

---
id: REQ-915
title: 'Addendum: Route narration through core and list both missing toolbox commands'
status: claimed
created_at: 2026-12-26T18:24:29Z
user_request: UR-257
addendum_to: REQ-874
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
related: [REQ-916, REQ-917]
batch: standalone-narration-follow-ups
write_set: [skills/do-work/SKILL.md, skills/do-work/actions/help.md]
claimed_at: 2026-12-26T18:34:47Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-26T18:36:02Z
  basis:
    - trivial short-circuit
---
# Addendum: Route narration through core and list both missing toolbox commands
## What
Forward all three triggers with their arguments to the existing toolbox action before capture. List narrate and agent-instructions in core help.

## Prior Implementation
REQ-874 (Universal toolbox narration, b62e47c62) added the toolbox route and actions/narrate.md. The action prepares speech for the shared local renderer. Commit a15854b21 preserved explanatory context. This extends that work.

## Requirements
> ```
> 1. Core routing & help (`skills/do-work/SKILL.md`, `skills/do-work/actions/help.md`): forward `narrate`, `narrate --list-voices`, and `spoken summary` in `skills/do-work/SKILL.md` to `../do-work-toolbox/actions/narrate.md` before the unmatched-multi-word `capture.md` catch-all (matching `validate-feedback`), so typing `do-work narrate ...` never falls through into request capture. Add `narrate` and `agent-instructions` to the `do-work-toolbox` sibling list in `skills/do-work/actions/help.md` per its sibling-sync rule.
> ```

## Constraints
Keep the renderer and recording speed behavior unchanged. No prerequisite order.

## Context
**Evidence:** Core SKILL.md:36 forwards validate-feedback, but the three triggers in skills/do-work-toolbox/SKILL.md:26 have no equivalent before core line 52. Core help lines 45–51 omit both names despite line 80.

**Surface-cost:** N/A. Direct routing correction.

No queued candidate in any UR shares this root cause.

## Red-Green Proof
**RED prompt/case:** Trace do-work narrate, do-work narrate notes.md, do-work narrate --list-voices and do-work spoken summary notes.md through core.

**Why RED now:** Core SKILL.md:36 forwards validate-feedback, but the three triggers in skills/do-work-toolbox/SKILL.md:26 have no equivalent before core line 52. Core help lines 45–51 omit both names despite line 80.

**GREEN when:** Check the routing table and help output. All four reach the toolbox action without capture. Voice listing stops without rendering. Both names appear in the toolbox list.

**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` (10,000 tokens) covers routing. Partial coverage prevents selecting individual entries.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: F1, pasted text, validate-feedback verdict Accept, severity unspecified. do-work capture-request: Capture all three accepted findings F1–F3 from the preceding validate-feedback report.*
