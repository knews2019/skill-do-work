---
id: REQ-915
title: 'Addendum: Route narration through core and list both missing toolbox commands'
status: completed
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
dispatch_at: 2026-12-26T18:36:58Z
builder_handback_at: 2026-12-26T18:39:49Z
integration_at: 2026-12-26T18:39:50Z
review_at: 2026-12-26T18:40:51Z
commit: ba7e682b27fd1610d3ce5a43f09d64afe1031e66
heavy_verified_at: 2026-12-26T19:52:54Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:29Z
release_at: 2026-12-26T19:53:29Z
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
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: F1, pasted text, validate-feedback verdict Accept, severity unspecified. do-work capture-request: Capture all three accepted findings F1–F3 from the preceding validate-feedback report.*

## Implementation Summary

**Files changed:**
- `skills/do-work/SKILL.md` (modified)
- `skills/do-work/actions/help.md` (modified)

**What was done:** The core router sends `narrate`, `narrate --list-voices` and `spoken summary` with their arguments to the toolbox action, before the rule that captures unknown text. The core help lists `narrate` and `agent-instructions`.

## Decisions

- D-01: Reused the toolbox router's trigger wording and the existing core dispatch rule for argument forwarding.

## Qualification

Passed. The typed check is satisfied on `c40c41451..ba7e682b2`. Two text files changed, both named by the request: one new row in the core command table above the capture row, and two names in the help list.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).


**Result:** ✓ All passing

**Red-green validation:** the row for `narrate` in the router stands before the catch-all: ✗ no such row → ✓ `narrate`, `narrate --list-voices` and `spoken summary` reach the narration tool, and the help names it. This is a check of the instructions, not a recorded voice.

**New tests added:** none, the change is text.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

NOT BLOCKING: no automated test pins the new core routing row, which is acceptable for one line in a table.
All requirements met. A script applied the routing table to `narrate`, `narrate notes.md`, `narrate --list-voices`, `narrate --speed 1.5 notes.md` and `spoken summary notes.md`: all reach the toolbox action, none reaches capture. Voice listing rendered nothing. The staged-skills lane was not run by the reviewer; the coordinator's heavy run confirms it. RISK: Low. ACCEPTANCE: Pass.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `c40c4145145aa1eb2a7825f6a71240eefb4b1824`
- Target revision: `ba7e682b27fd1610d3ce5a43f09d64afe1031e66`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 2 changed paths, first: skills/do-work/SKILL.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `ba7e682b27fd1610d3ce5a43f09d64afe1031e66`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:36:58Z to 2026-12-26T18:39:51Z: 2m 53s total, 2m 53s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 2m 52s | 1 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 2m 52s, outcome success.
