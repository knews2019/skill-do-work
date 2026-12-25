---
id: REQ-877
title: 'Addendum: agents ask only what only the user can answer'
status: claimed
created_at: 2026-12-25T09:22:21Z
user_request: UR-251
addendum_to: REQ-724
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-878, REQ-879]
batch: fewer-user-stops
claimed_at: 2026-12-25T09:23:07Z
---
# Addendum: Agents Ask Only What Only the User Can Answer
## What
Replace the ask rule in `skills/do-work/crew-members/communication-style.md` (line 25 at capture). Today it sends every decision to the ask-user tool. The new rule: when the agent would mark one option "Recommended" and the user can undo it later, the agent takes that option, says so in one line, and goes on. Then align or delete every other suite text that contradicts the new rule.

This replaces a rule that REQ-724 (moving the maintainer's global standing rules into the skill) shipped.

## Why
From 14 to 25 December 2026, the user answered 108 agent questions by choosing the option marked "Recommended". Those questions were open for 24.2 hours of daytime with the Mac switched on. 36 of the 108 came from Codex, which does not read the user's global Claude rules. The largest groups were "run or fix this now" (8.4 h), "capture these findings" (7.0 h) and "commit, merge, delete or clean up" (6.4 h). Some questions came after the work was finished, so not all of that time blocked work.

The current rule does not stop this. It mentions the DECIDE & STATE tier only for a choice "whose answer is clear from context", so an agent that already has a clear recommendation still asks.

## Prior Implementation
- REQ-724 added the bullet to `communication-style.md` (commit `ab80e3a29`). That file is the one the installer links from each project's agent instructions, so it loads in every session.
- REQ-735 (deciding which moved standing rules load in ordinary sessions) added the clause "unless the action in use says how to ask" (commit `82db9eb29`). Its reason: `skills/do-work-toolbox/actions/tutorial.md` prints plain-text menus on purpose and does not use the ask-user tool.

## Detailed Requirements
- Replace the bullet with this text, or shorter text with the same meaning:

  > **Ask only what only the user can answer.** If you would mark one option "Recommended" and the user can undo it later, do not ask. Take it, say so in one line with how to undo it, and go on.
  >
  > - Always ask before you delete data or unmerged work, push, deploy, change a live system, spend money, write to other people, or widen the task.
  > - Also ask when the choice is about taste, or when reasonable people would disagree.
  > - Never stop work for one question. First finish everything the question does not block. Then ask all open questions together with the ask-user tool.
  > - When the work is done, do not ask what to do next. List the follow-ups, each with the command to type.

- Search the suite for other places that tell an agent to ask for a reversible choice, and align or delete them. Prefer deleting text.
- Add a check in the suite's existing test style that fails if the old "every decision goes through the ask-user tool" wording returns.

## Constraints
- `crew-members/coding-guardrails.md` stays the one home of the three tiers (DECIDE & STATE, ESCALATE, SILENT). Change its DECIDE & STATE wording only if it contradicts the new text.
- Do not change the rule that a finding below `impact-critical` stays "report only". The agent prints the ready `do-work capture-request:` line instead of asking. It does not capture by itself.
- Commands whose purpose is to ask, such as `do-work clarify`, keep asking.
- Batch: independent of REQ-878 (the `chk` and `wrap` aliases) and REQ-879 (the session-start line after compactions). Pushing and publishing stay with the user.

## Context
Seen at capture, at commit `2707abdfd`. These are starting points for the search, not a complete list and not verdicts.

- `skills/do-work-toolbox/crew-members/coding-guardrails.md:18` and `:21` say "If uncertain, ask" and "If something is unclear, stop. Name what's confusing. Ask." The core copy of this file no longer has these lines. They contradict "Never stop work for one question".
- Questions about a choice that looks reversible: `skills/do-work/actions/verify-requests.md` Step 7 (apply the recommended fixes), `skills/do-work-toolbox/actions/slop-check.md` Step 5 (write a rewrite), `skills/do-work-toolbox/actions/present-work.md` Step 5 (save a snapshot too), `skills/do-work-toolbox/actions/code-review.md:69` (which scope to review).
- `clear-questions.md` has a copy in the core, toolbox and knowledge packages. Its section 5 tells the agent to mark the recommended option. That still fits a question that must be asked.
- The old bullet also carries three things that the wanted text does not: the clause from REQ-735, "load `crew-members/clear-questions.md` first" (also stated in `skills/do-work/SKILL.md` under Safety), and "never a prose list of questions".
- The user's own `~/.claude/CLAUDE.md` still says that any decision goes through the ask tool. That file is outside this repository. Changing it is the user's step, not part of this REQ.

## Dependencies
None.

## Builder Guidance
- Certainty: firm. The user wrote the rule text and the limits. Shorter text is allowed when the meaning stays the same.
- For each thing the old bullet carries and the new text does not, check that another home states it, or keep it in a few words. Record the choice in `## Decisions`.
- The check can only pin the wording. Judging whether other text contradicts the rule is the search and the review, not the check.

## Red-Green Proof
**RED prompt/case:** Run the new check against the current `communication-style.md`, which says "A decision for the user goes through the ask-user tool".
**Why RED now:** The old wording is still in the file, and no check looks for it.
**GREEN when:** The rule has one home, no other suite text contradicts it, and the check passes on the new text and fails when the old wording is put back.
**Validation:** User confirmed

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` — about 10,000 tokens, over the 2,000-token budget, and `slugged: partial`, so it cannot be narrowed. Matching reason: the request moves one rule across action files and package copies, which its `cross-action-exception-closure` and `alternate-writer-contract-drift` families cover.

## Full Context
See `do-work/user-requests/UR-251/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Request 1 of `do-work/user-requests/UR-251/input.md` ("Agents ask only what only the user can answer")*
