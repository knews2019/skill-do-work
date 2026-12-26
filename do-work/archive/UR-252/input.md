---
id: UR-252
title: 'The three open tool problems'
created_at: 2026-12-25T18:09:38Z
requests: [REQ-880, REQ-881, REQ-882]
word_count: 7
---
## Summary
The user asked to write down the three problems that were still open after the failure test and the 0.360.0 improvements. "The three open tool problems" points to this part of the agent's previous message:

> Still open in the tools: the roadmap, verify-requests and abandon commands still answer in the old style. Gemini sometimes loses a search command when no file matches. The test also needs some new stories, because I have already read part of the ones I kept aside.

## Extracted Requests
| Request | What it covers |
| --- | --- |
| REQ-880 | Plain answers from roadmap, verify-requests and abandon |
| REQ-881 | A search that still runs when a file pattern matches nothing |
| REQ-882 | New unseen stories for the failure test |

## Batch Constraints
- The user gave no order, and none of the three needs another one first.
- This repository is public, so everything under `_dev/evals/` stays made up.
- The user asked for the capture only. Nothing is built by it.

## Full Verbatim Input
> ```
> do-work capture-request: the three open tool problems
> ```
