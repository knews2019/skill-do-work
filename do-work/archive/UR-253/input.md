---
id: UR-253
title: 'Three follow-ups of the fewer-stops work'
created_at: 2026-12-25T18:12:41Z
requests: [REQ-883, REQ-884, REQ-885]
word_count: 50
---
## Summary
The user asked to write down three follow-ups that the agent listed at the end of UR-251 (fewer stops for the user, released as 0.357.0 to 0.359.0). The first two correct texts that this work changed. The third is about two tests that failed only because the computer was busy.

## Extracted Requests
| Request | What it covers |
| --- | --- |
| REQ-883 | Point 1: a review without a scope leaves a review of another session alone |
| REQ-884 | Point 2: the two leftover lines about asking for the size |
| REQ-885 | Point 3: the slow test file and the short wait in the updater test |

## Batch Constraints
- The user numbered the points but gave no order, and none needs another one first.
- The user asked for the capture only. Nothing is built by it.

## Full Verbatim Input
> ```
> do-work capture-request: 1) code-review without a scope must not resume a review that is active in another session. 2) Remove the two leftover lines about asking for the request size: review-work.md:371 and capture.md:268. 3) Make run_scope_capacity_test.go faster and give the updater test more than 2 seconds for its web server.
> ```
