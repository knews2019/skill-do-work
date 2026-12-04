---
id: UR-210
title: 'Lessons-index Tokens become rough estimates; link refusal retry becomes neutral'
created_at: 2026-12-04T13:43:28Z
requests: [REQ-794]
word_count: 208
---
## Summary

The maintainer answered the UR-209 (lessons-index tokens and link-refusal follow-ups) review question with option O1: one REQ. It deletes the exact lessons-index `Tokens` refresh and REQ-793's caller-named retry plumbing. The follow-up message refines the first answer: `Tokens` values become rough order-of-magnitude estimates (`100`, `1,000`, `10,000`), so the "prime audit catches >25%" wording is superseded by an order-of-magnitude check. Findings F2, F3 and F4 are dropped with no work. F1, F5 and F6 disappear with the deletions.

## Extracted Requests

| REQ | Title | Covers |
| --- | --- | --- |
| REQ-794 | Lessons-index Tokens become rough estimates; link refusal retry becomes neutral | O1, the follow-up message, F1, F5, F6 |

## Batch Constraints

- One REQ only (the maintainer asked for one).
- Keep the solution simple: delete precision machinery, add no new machinery to maintain precision.
- The follow-up message wins over the earlier "25%" wording.
- F2, F3 and F4 get no work.

## Full Verbatim Input
> ```
> Question "UR-209 is done (0.335.23 to 0.335.25). The reviews left 6 report-only findings. F1: cleanup's link rewrite in documents skips the lessons-index token refresh, the same bug REQ-792 fixed for retire. F2: an untracked stale run inside a nested Git repo skips the Git root check. F3: the ApplyPlan refusal for callers that pass Commit has no direct test. F4: on rollback, committed stale-run files get a generic label (an older bug). F5: advance/recover refusals name the inner command (claim, finalize), not the one the user typed. F6: retire.md Step 4 does not say that retire refreshes the index tokens. Which ones should I capture and run?"
> 
> Answer: O1: one REQ that deletes exact lessons-index token refresh (make Tokens approximate, prime audit catches >25%) and replaces REQ-793's RetryCommand plumbing with a neutral retry sentence; drop F2-F4.
> 
> Follow-up message:
> Please change the lessons index so its token counts are **rough order-of-magnitude estimates**, rather than precise numbers. For example, use values such as `100`, `1,000`, or `10,000`, as appropriate.
> 
> Remove requirements and code that refresh the count after small edits. Review the audit threshold, lesson-selection budget, documentation, and tests so they consistently treat these numbers as rough estimates. Keep the solution simple and avoid adding new machinery to maintain precision.
> ```
