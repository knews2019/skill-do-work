---
id: UR-197
title: 'Simplify the fan-out run code after the 0.334 retrospective'
created_at: 2026-12-02T14:03:28Z
requests: [REQ-767]
word_count: 55
---

## Summary

One REQ from the retrospective of 2026-12-02 over releases 0.334.0 to 0.334.2 (fan-out ceiling, fixed run scope, their repairs and the exit-summary rows). The retrospective found that the code and text around the ceiling have more named states and more copied state than the behaviour needs. REQ-767 removes them and keeps the behaviour.

## Extracted Requests

| REQ | Part of the input |
| --- | --- |
| REQ-767 | All five parts: the continuation carries member ids only and state is read from the folders; two stop values (`wait`, `done`) instead of six; delete the two tests that pin no failure; replace exit-summary row 11 with a pointer to the handoff action; decide whether the `unfinished-claims` refusal is still needed |

The five parts stay in one REQ because they change the same function, the same test file and the same sentences in the instruction files. Separate REQs would be a serial chain over one diff.

## Batch Constraints

- Keep what releases 0.334.0 to 0.334.2 made true for a user: the ceiling, the fixed scope, `--continuous`, the protection of other sessions' claims, and a run that is never reported finished while its builds are running.
- A continuation saved by 0.334.0 to 0.334.2 must still replay.
- The change must remove more code and text than it adds.

## Full Verbatim Input

> ```
> do-work capture-request: simplify the fan-out run code: continuation carries member ids only and state is read from the folders, two stop values (wait, done) instead of six, delete the two tests that pin no failure, replace exit-summary row 11 with a pointer to the handoff action, and decide whether the unfinished-claims refusal is still needed
> ```
