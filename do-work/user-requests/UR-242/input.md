---
id: UR-242
title: 'Retire says success when held requests are only notes, and lists each warned file once'
created_at: 2026-12-10T15:59:21Z
requests: [REQ-866]
word_count: 124
---
## Summary

The maintainer had validate-feedback triage a second upstream suggestion from a consumer repo, `do-work/inbox/2026-12-10_do-work-upstream-suggestion-retire-commits-the-approved-batch.md`. Then they picked a plan through the ask tool. The verbatim input below is that question and answer.

Verdicts: C2 (a held candidate turns every plan and every landed commit into `findings`, exit 1) Accept. C1 (fixed cutoff date) Discuss, declined by this choice. C3 (name live docs with dead paths in the approval question) Push back, except for the one-line "list each warned file once" change the maintainer chose. C4 (drop the covered / not covered area states) Push back, because baseline uses them as its progress list.

The maintainer's choice was to add this to REQ-865 (retire reports success when its commit landed). REQ-865 was claimed by another session before capture, so this is a separate addendum REQ.

## Full Verbatim Input
> ```
> Question: For the retire suggestion from the other project, which plan should I queue?
> Answer: Success fix + one-line warning list
> Chosen option text: Same as the first option, plus one phrase in the retire steps: list each warned file once. Value: a shorter, readable warning list before you say yes. Risk: almost none, but it would not have caught the file the other project missed.
> First option text: Add a note to the queued retire fix: when retire did what you asked, it says success, and held-back requests become notes. Value: scripts can trust the exit code, with a few lines of change. Risk: a yes given on one day and used for a delete the next day can still grow the list.
> ```
