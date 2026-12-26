---
id: REQ-916
title: 'Addendum: Keep playback advice out of speech and say it once in the reply'
status: completed
created_at: 2026-12-26T18:24:29Z
user_request: UR-257
addendum_to: REQ-874
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-mechanical
related: [REQ-915, REQ-917]
batch: standalone-narration-follow-ups
write_set: [skills/do-work-toolbox/actions/narrate.md]
claimed_at: 2026-12-26T18:34:47Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-26T18:36:02Z
  basis:
    - trivial short-circuit
dispatch_at: 2026-12-26T18:36:58Z
builder_handback_at: 2026-12-26T18:38:49Z
integration_at: 2026-12-26T18:38:49Z
review_at: 2026-12-26T18:40:37Z
commit: d933eafec9e9a915ad4e807701312f3d34d3d48d
heavy_verified_at: 2026-12-26T19:52:54Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:31Z
release_at: 2026-12-26T19:53:31Z
---
# Addendum: Keep playback advice out of speech and say it once in the reply
## What
Keep only follow-ups from the source in the script. Give the 1× player reminder once with the recording details and end there if the listener has no decision to make.

## Prior Implementation
REQ-874 (Universal toolbox narration, b62e47c62) added the toolbox route and actions/narrate.md. The action prepares speech for the shared local renderer. Commit a15854b21 preserved explanatory context. This extends that work.

## Requirements
> ```
> 2. Stop playback advice from leaking into the MP3 or duplicating as a closing next step (`skills/do-work-toolbox/actions/narrate.md`): in Step 2 ("keep the facts, dates, exceptions, uncertainty, next action"), clarify that `next action` means a follow-up from the source material—never put player or playback-speed instructions inside the spoken script (where the listener only hears them as the recording ends). In Output Format, note that stating the 1× player reminder once with the recording details is sufficient; when delivering a standalone narration with no real follow-up decision, do not manufacture a "press play at 1×" next-step command at the end of the reply.
> ```

## Constraints
Keep the renderer and recording speed behavior unchanged. No prerequisite order.

## Context
**Evidence:** Step 2 at narrate.md:40 leaves “next action” open. Line 72 already gives player advice. skills/do-work/crew-members/communication-style.md:12 asks for a closing action. The combination risks repetition.

**Surface-cost:** Earned. The two cases below test a narrow clarification in the existing speech and reply instructions. No new playback check is needed.

No queued candidate in any UR shares this root cause.

## Red-Green Proof
**RED prompt/case:** Compare standalone recordings of “The bridge opens Monday.” and “The bridge opens Monday. Call the site manager by Friday.”

**Why RED now:** Step 2 at narrate.md:40 leaves “next action” open. Line 72 already gives player advice. skills/do-work/crew-members/communication-style.md:12 asks for a closing action. The combination risks repetition.

**GREEN when:** Inspect both speech transcripts and replies. Neither script gives player instructions. Only the second keeps the call and deadline. Each reply gives one reminder without a duplicate closing command.

**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` (10,000 tokens) covers cross-action exceptions. Partial coverage prevents selecting individual entries.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: F2, pasted text, validate-feedback verdict Accept, severity unspecified. do-work capture-request: Capture all three accepted findings F1–F3 from the preceding validate-feedback report.*

## Implementation Summary

**Files changed:**
- `skills/do-work-toolbox/actions/narrate.md` (modified)

**What was done:** Step 2 of `narrate.md` keeps only follow-up actions from the source and forbids player advice in the script. The output format asks for the 1× reminder once and ends the reply there when the listener has nothing to decide.

## Decisions

- D-01: Narrowed “next action” to source follow-up actions and retained the existing player reminder in the reply. This preserves real follow-ups while removing the ambiguous instruction.

## Qualification

Passed. The typed check is satisfied on `98b82c2dd..d933eafec`. Only the narration action changed, in two lines. The renderer and the recording speed did not change.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).


**Result:** ✓ All passing

**Red-green validation:** the instructions applied by hand to two short texts: ✗ "next action" could mean a hint about the player → ✓ the recording holds only the text and its own call to act, and the hint about the player stands once in the reply. No recording was made.

**New tests added:** none, the change is text.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

NOT BLOCKING: `narrate.md:40` says "never" without an exception, so a supplied text that is itself about player speed conflicts with "keep short, speakable text intact" (rare). `narrate.md:72` asks for the 1× reminder even when the recording fell back to 1×, as the old text did.
All requirements met. The reviewer rendered both cases of the request with the real command: neither transcript has player advice, and the second keeps the call and the deadline. RISK: Low. ACCEPTANCE: Pass.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `98b82c2ddcb7d8453311a13a9552ef7889a4e6a5`
- Target revision: `d933eafec9e9a915ad4e807701312f3d34d3d48d`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: skills/do-work-toolbox/actions/narrate.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `d933eafec9e9a915ad4e807701312f3d34d3d48d`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:36:58Z to 2026-12-26T18:38:49Z: 1m 51s total, 1m 51s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1m 51s | 1 |
| handback-merge | 0s | 1 |

Slowest stage: builder-work / builder worktree build, 1m 51s, outcome success.
