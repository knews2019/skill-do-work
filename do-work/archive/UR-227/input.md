---
id: UR-227
title: 'The final gate stays bound to the tested commit when the branch tip moves'
created_at: 2026-12-06T23:09:21Z
requests: [REQ-833]
word_count: 104
---

## Summary

A consumer project lost most of a day because the final test gate kept restarting. Other sessions committed on the same branch while a 40-minute gate ran, and a green-gate record counts only at the newest commit. An upstream suggestion report asked for a pinned-candidate design. A `validate-feedback` pass confirmed the fault and found a second one: the record is written for the calling checkout's HEAD, not for the commit the gate ran on. The maintainer chose a smaller design than the report's and listed what to leave out.

## Extracted Requests

- REQ-833 (the final gate stays bound to the tested commit when the branch tip moves): the whole request. The three numbered parts are one change, because the rule text of part 3 describes the behavior of parts 1 and 2.

## Batch Constraints

- Leave out: pin file, exact-match mode, per-commit record storage, run-kind label, commits-after list.
- Without the new input nothing changes.

## Full Verbatim Input
> ```
> do-work capture-request: Final gate must not chase the branch tip. (1) Write the green record from the checkout where the gate ran. (2) advance takes the request's merge commit and accepts a green record whose commit contains that merge and is an ancestor of HEAD; without the input nothing changes. (3) Rule text in fan-out-reference.md and the Late attribution paragraph of work-reference.md: a later commit by anyone else never restarts the gate, a new merge of the same request does. Leave out: pin file, exact-match mode, per-commit record storage, run-kind label, commits-after list. Source: upstream report in thread "Pin Final Gate to Candidate Commit".
> ```
