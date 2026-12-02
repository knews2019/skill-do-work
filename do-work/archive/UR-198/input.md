---
id: UR-198
title: 'Three fixes in queue-mode advance from the 0.335.0 code review'
created_at: 2026-12-02T16:20:32Z
requests: [REQ-768]
word_count: 56
---

## Summary

One REQ from the code review of 2026-12-02 over release 0.335.0 (REQ-767, the simplification of the fan-out run code). The review found one state where the stop reason `done` is false, one state where a blocked member is left with no finding, and one rule with no test. REQ-768 fixes the three and records three smaller findings as accepted.

## Extracted Requests

| REQ | Part of the input |
| --- | --- |
| REQ-768 | All four parts: an empty `stop_reason` when a hold or claim was refused; a blocked member's finding also when the ceiling is full; a test that an explicitly named request with an unmet dependency is still claimed on a replay; findings F4 to F6 recorded as accepted |

The parts stay in one REQ because the three fixes change about 40 lines of one function and its test files. Separate REQs would be a serial chain over one diff. The accepted findings are a record, not work.

## Batch Constraints

- No new stop value and no new finding code.
- `wait` and `done` keep their meaning for every pass that was not refused.
- The archived REQ-767 file is not edited.

## Full Verbatim Input

> ```
> do-work capture-request: in queue-mode advance, leave stop_reason empty when a hold or claim was refused, report a blocked member's finding also when the ceiling is full, and add a test that an explicitly named request with an unmet dependency is still claimed on a replay; record F4 to F6 from the 0.335.0 code review as accepted
> ```
