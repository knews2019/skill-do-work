# Builder brief for REQ-916

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-916-narration-playback-reminder`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-916-handback.md`
- Subject prefix of every commit: `[REQ-916] `
- Extra crew files to read: `maintenance.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-257/input.md`

## Notes from the coordinator
REQ-917 changes Step 1 of the same file later. Leave Step 1 alone. For the proof, write the two speech scripts and the two replies that the new text leads to, and put them in the hand-back. You do not need to render audio.

---

# The request (copy of the working file)

---
id: REQ-916
title: 'Addendum: Keep playback advice out of speech and say it once in the reply'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: F2, pasted text, validate-feedback verdict Accept, severity unspecified. do-work capture-request: Capture all three accepted findings F1–F3 from the preceding validate-feedback report.*
