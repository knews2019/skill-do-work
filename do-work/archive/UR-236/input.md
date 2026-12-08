---
id: UR-236
title: 'Fix three findings from the 2026-12-08 code review of the retire, handoff and parallel-removal requests'
created_at: 2026-12-08T09:57:41Z
requests: [REQ-855, REQ-856, REQ-857]
word_count: 42
---
## Summary

After a code review of four released requests (retire by age, session-handoff survey, removal of the parallel instructions, removal of the parallel command-line limits), the user picked three findings to fix. The verbatim input is the question asked and the three options picked.

## Extracted Requests

- REQ-855 (handoff survey checks the main checkout's own commits and caps each commit list): option "Handoff survey bugs".
- REQ-856 (delete the unreachable serial-remainder branch from queue selection): option "Delete dead serial branch".
- REQ-857 (restart and remediation never mistake an earlier merge for an empty hand-back): option "Restart skips fix build".

## Batch Constraints

- The three are independent: no ordering between them.
- The user asked for the build to run in a separate worktree, because another session is active in this checkout.

## Full Verbatim Input
> ```
> "Which review findings should I turn into fixes now? I would capture them as queued requests and build them in a separate worktree, because another session is active in this checkout."="Handoff survey bugs (Recommended), Delete dead serial branch, Restart skips fix build"
> ```
