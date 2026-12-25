---
id: REQ-878
title: 'Add the chk and wrap aliases for two prompts typed by hand'
status: claimed
created_at: 2026-12-25T09:22:21Z
user_request: UR-251
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
related: [REQ-877, REQ-879]
batch: fewer-user-stops
write_set: [skills/do-work/crew-members/communication-style.md]
claimed_at: 2026-12-25T09:51:20Z
---
# Add the Chk and Wrap Aliases for Two Prompts Typed by Hand
## What
Add two entries to the Aliases list in `skills/do-work/crew-members/communication-style.md`, with the same exact-token rule as the others:

- `chk`: "Is it implemented? Is it implemented correctly? Is there a simpler, more obvious and robust way to implement it? Are there problems? Do a code review."
- `wrap`: "Should we capture or update UR/REQ files? What is the best way to handle it? Is there a simpler, more obvious and robust way to implement it? Also do a retrospective."

Both act on the work of the current thread.

## Why
The user typed or pasted these two prompts 64 times from 14 to 25 December 2026.

## Context
- If a token already has a meaning in the suite, choose another short word and say so in the hand-back. A search at capture (commit `2707abdfd`) found no such meaning. `chk` does not appear in the suite's Markdown files, and `wrap` appears there only as an ordinary word.
- The help text must show the two words if it shows the other aliases. At capture, `skills/do-work/actions/help.md` shows no alias, so it needs no change unless that is different at build time.
- Independent of REQ-877 (agents ask only what only the user can answer) and REQ-879 (the session-start line after compactions). REQ-877 edits another part of the same file.
- Pushing and publishing stay with the user.

## Red-Green Proof
**RED prompt/case:** In a thread with finished work, the user sends `chk` as the whole message. Then the same with `wrap`.
**Why RED now:** The Aliases list has no entry for either word, so the agent has nothing to expand.
**GREEN when:** Both words are in the list with the texts above, and the help text shows them if it shows the other aliases.
**Validation:** User confirmed

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Request 2 of `do-work/user-requests/UR-251/input.md` ("Two short words for two prompts the user types by hand")*
