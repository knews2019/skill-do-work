---
id: UR-251
title: 'Fewer stops for the user in the do-work suite'
created_at: 2026-12-25T09:22:21Z
requests: [REQ-877, REQ-878, REQ-879]
word_count: 864
---
## Summary

The user gave this input on 2026-12-25 as a file and asked: "Read /Users/t2/2code/audit-macos/docs/run-prompts/2026-12-25-capture-do-work-suite-fewer-stops.md and capture the requests in it as my own words. Capture only." The complete file is quoted below. It asks for three changes to the shared suite so that an agent interrupts the user less often.

## Extracted Requests

| Request | Input it carries |
|---|---|
| REQ-877 (agents ask only what only the user can answer) | Request 1: replace the ask rule in `communication-style.md`, align or delete contradicting suite text, add a check |
| REQ-878 (add the `chk` and `wrap` aliases) | Request 2: two new entries in the Aliases list |
| REQ-879 (session-start line from the third compaction on) | Request 3: one information line that names `session-handoff` |

## Batch Constraints

- The three requests do not depend on each other. REQ-877 and REQ-878 both edit `communication-style.md`, but that sets no order.
- All three change the shared suite, so every project gets them after `do-work update`, in Claude, Codex and Gemini.
- Capture only. No build in the capture session.
- Pushing and publishing stay with the user.
- No open question was left at capture, so all three are `pending`.

## Full Verbatim Input
> ```
> # Capture: fewer stops for the user (do-work suite)
> 
> Run in: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2`
> 
> Capture three separate requests under one user request. They do not depend on each other. All three change the shared suite, so every project gets them after `do-work update`, in Claude, Codex and Gemini.
> 
> ## Request 1. Agents ask only what only the user can answer
> 
> **What happens today.** From 14 to 25 December 2026, the user answered 108 agent questions by choosing the option marked "Recommended". Those questions were open for 24.2 hours of daytime with the Mac switched on. 36 of the 108 came from Codex, which does not read the user's global Claude rules. The largest groups were "run or fix this now" (8.4 h), "capture these findings" (7.0 h) and "commit, merge, delete or clean up" (6.4 h). Some questions came after the work was finished, so not all of that time blocked work.
> 
> **Why the current rule does not stop it.** `skills/do-work/crew-members/communication-style.md` line 25 sends every decision to the ask-user tool. It mentions the DECIDE & STATE tier only for a choice "whose answer is clear from context". An agent that already has a clear recommendation still asks.
> 
> **Wanted rule.** Replace that bullet with this text, or shorter text with the same meaning:
> 
> > **Ask only what only the user can answer.** If you would mark one option "Recommended" and the user can undo it later, do not ask. Take it, say so in one line with how to undo it, and go on.
> >
> > - Always ask before you delete data or unmerged work, push, deploy, change a live system, spend money, write to other people, or widen the task.
> > - Also ask when the choice is about taste, or when reasonable people would disagree.
> > - Never stop work for one question. First finish everything the question does not block. Then ask all open questions together with the ask-user tool.
> > - When the work is done, do not ask what to do next. List the follow-ups, each with the command to type.
> 
> **Limits.**
> - `crew-members/coding-guardrails.md` stays the one home of the three tiers. Change its DECIDE & STATE wording only if it contradicts the new text.
> - Do not change the rule that a finding below `impact-critical` stays "report only". The agent prints the ready `do-work capture-request:` line instead of asking. It does not capture by itself.
> - Commands whose purpose is to ask, such as `do-work clarify`, keep asking.
> - Search the suite for other places that tell an agent to ask for a reversible choice, and align or delete them. Prefer deleting text.
> 
> **Done when.** The rule has one home, no other suite text contradicts it, and a check in the suite's existing test style fails if the old "every decision goes through the ask-user tool" wording returns.
> 
> ## Request 2. Two short words for two prompts the user types by hand
> 
> **What happens today.** The user typed or pasted these two prompts 64 times from 14 to 25 December 2026.
> 
> **Wanted.** Add two entries to the Aliases list in `communication-style.md`, with the same exact-token rule as the others:
> 
> - `chk`: "Is it implemented? Is it implemented correctly? Is there a simpler, more obvious and robust way to implement it? Are there problems? Do a code review."
> - `wrap`: "Should we capture or update UR/REQ files? What is the best way to handle it? Is there a simpler, more obvious and robust way to implement it? Also do a retrospective."
> 
> Both act on the work of the current thread. If a token already has a meaning in the suite, choose another short word and say so in the hand-back.
> 
> **Done when.** Both words are in the list, and the help text shows them if it shows the other aliases.
> 
> ## Request 3. Offer a new session when a thread becomes too long
> 
> **What happens today.** From 14 to 25 December 2026, agents shortened the history of a long thread 301 times (this is called compaction). Each time took about 80 seconds, 6.9 hours in total. Afterwards the agent reads the same instruction files again. One thread was shortened 52 times in 30 days.
> 
> **Wanted.** When a session starts again after a compaction, the SessionStart hook prints one extra line from about the third compaction on. The line says how many times this session was shortened and names `session-handoff`. The hook code is `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go`.
> 
> **Limits.** One line, information only. It never stops the session and never starts a handoff by itself. If the hook input does not give a reliable count, print nothing. If an agent tool other than Claude Code does not call this hook, record that as a known limit and do not build a second mechanism.
> 
> **Done when.** A test gives the hook a session with two compactions and sees no line, then three and sees the line.
> 
> ## For the session that captures this
> 
> - Capture only. Do not build.
> - Do not wait for an answer. Write an open question into the request as pending-answers.
> - If nothing moves for 20 minutes, stop and report what blocked it.
> - Leave pushing and publishing to the user.
> ```
