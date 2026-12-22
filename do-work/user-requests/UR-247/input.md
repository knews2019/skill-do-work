---
id: UR-247
title: 'Retire deletes the deliverables of the requests it removes'
created_at: 2026-12-22T13:53:04Z
requests: [REQ-872]
word_count: 226
---
## Summary

While REQ-871 (cleanup lists old deliverables) was verified, the user asked to include these files in `do-work retire`. A follow-up question settled what that means: `retire` deletes a request's deliverables together with the request, and `cleanup` lists the rest.

UR-202 (the request that created `retire`) first asked for this too. Its triage on 2026-12-03 dropped it, "because git already keeps tracked files". The user's answer replaces that decision.

## Extracted Requests

| Part of the answer | Request | Outcome |
| --- | --- | --- |
| `retire` removes a request's deliverables in the same commit, after a yes | REQ-872 (retire deletes the deliverables of the requests it removes) | Captured. |
| `cleanup` still lists the rest | REQ-871 (cleanup lists old deliverables), under UR-246 | Already queued. REQ-872 waits for it. |
| Files stay while an open request mentions their request number | REQ-871 and REQ-872 | In both. |

## Batch Constraints

- Nothing is deleted without the user's yes.
- A file that Git does not track is listed and never deleted.
- `cleanup` deletes no deliverable.

## Full Verbatim Input
> ```
> Question 1, asked by the agent while verifying REQ-871:
> The new cleanup list will show old files in do-work/deliverables/. Say REQ-090-review.md belongs to a finished request, REQ-090, but a request that is still open mentions REQ-090 in its text. Should cleanup list that file as old? The note can be read both ways, and the answer changes what you see in the list.
> 
> Answer 1, by the user:
> include it to do-work retire
> 
> Question 2, asked by the agent:
> You answered "include it to do-work retire". What should `do-work retire` do with the files in do-work/deliverables/ that belong to an old finished request? Today `retire` deletes the request file itself, after you say yes, in one commit that can be undone. It ignores do-work/deliverables/. In every option below, files stay while an open request still mentions their request number.
> 
> Answer 2, chosen by the user:
> Retire deletes, cleanup lists (Recommended)
> 
> Text of the chosen option:
> When `retire` removes an old request, it removes that request's deliverables in the same commit, after your yes. `cleanup` still lists the rest. I add this as a second request that waits for REQ-871 (the cleanup list). Value: the folder stops growing. Risk: a finished product, such as a video project, can be deleted too. Files that Git does not track are only listed, because no commit could bring them back.
> ```
