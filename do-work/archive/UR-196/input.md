---
id: UR-196
title: 'Repair the 0.334.0 fan-out run scope change and finish its reporting'
created_at: 2026-12-02T12:29:01Z
requests: [REQ-765, REQ-766]
word_count: 34
---

## Summary

Two REQs from the code review of release 0.334.0 (fan-out ceiling and fixed run scope, commits `5816077a` and `539af142`). REQ-765 fixes review findings F1 to F4 in `queue_commands.go`. REQ-766 adds the missing exit-summary rows and a test for the coordinator's periodic check, and runs after REQ-765.

## Batch Constraints

- Do not build this UR with `do-work run --coordinate --fan-out`: finding F1 is a defect in that mode. Use the serial `do-work run UR-196`.
- REQ-766 depends on REQ-765, because its rows and its test must use the stop reason REQ-765 introduces.

## Full Verbatim Input

> ```
> do-work capture-request: fix F1 to F4 from the 0.334.0 code review of queue_commands.go as one REQ, and add exit-summary rows for outside_scope and capacity pause plus a coordinator periodic-check test as a second REQ
> ```
