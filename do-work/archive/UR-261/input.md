---
id: UR-261
title: 'Four follow-ups from the queue run of 26 December 2026'
created_at: 2026-12-26T21:31:09Z
requests: [REQ-922, REQ-923, REQ-924, REQ-925, REQ-926, REQ-927]
word_count: 190
---
## Summary

The coordinator of the queue run of 26 December 2026 proposed five follow-ups, C1 to C5. They are points 1 to 5 of `do-work/runs/work-2026-12-26-203800/follow-ups.md`. The user asked to capture C2 to C5. C5 holds three repairs in three different places, so it became three requests.

The user declined C1, an update that deletes a user's own files inside the skill folders. The reason is in the comment on the first quote below.

In the input below, a `quote:` line is text from the coordinator's reply that the user marked. The `comment:` line after it is the user's comment on that quote.

## Extracted Requests

| Request | Outcome |
| --- | --- |
| REQ-922 | C2: `recover` gets the queue moving again after a commit that was killed half way |
| REQ-923 | C3: a fresh session leaves a run alone that another session works on |
| REQ-924 | C4: three repairs for the voice installer, and speech errors that show their cause |
| REQ-925 | C5, first repair: the board warning keeps a lone slash |
| REQ-926 | C5, second repair: the plain-words check accepts a number that is already described |
| REQ-927 | C5, third repair: `run-heavy-verification` does not report success when a lane failed |

## Batch Constraints

Capture only. Nothing is built by it. C1 is declined, and no other request builds it as a side effect. The six requests do not depend on each other.

## Full Verbatim Input
> ```
> [assistant-quote-1] [assistant-quote-2] [assistant-quote-3]
> do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md
> 
> [assistant-quote-1] quote: C1: An update must not delete your own files. If you put your own script inside .claude/skills/do-work/, the next installation deletes it. It shows only as a removed file in a long list of changes. I tested this just now in a scratch project, and two files were gone.
> [assistant-quote-1] comment: thats ok, people should not put files in the skill/do-work skill, no need to fix it.
> [assistant-quote-2] quote: C2: A stopped commit must not block the queue. If a request is being closed and the commit is killed half way, its files stay prepared for the next commit. The recovery command then refuses to work, and does not say which files are in the way.
> [assistant-quote-2] comment: approved, the show must go on
> [assistant-quote-3] quote: C3: A new session must not take over a running one. After a crash, an agent continues the newest unfinished run. It does not check whether another session is still working on it. The code review already has a rule for this, so we can reuse it.
> [assistant-quote-3] comment: ok
> ```
