---
id: UR-223
title: 'Five follow-ups to the retire action after its first real run'
created_at: 2026-12-06T12:01:44Z
requests: [REQ-821, REQ-822, REQ-823, REQ-824, REQ-825]
word_count: 16
---

## Summary

The `retire` action ran for real in this repository for the first time on 2026-12-05. Commit `9ada6ea8` removed 30 user requests: 78 work items and 116 files. The maintainer then compared the shipped `retire` and `baseline` actions with a wider proposal for one large "compact-history" action. Most of the proposal already exists. The session found five small gaps and wrote them into the capture prompt `docs/run-prompts/2026-12-06-retire-follow-ups.md` (commit `4bdfb025`). The maintainer ran that prompt with the input below.

The five requests are the session's proposals, which the maintainer adopted by running the prompt. The maintainer's own words in the session were "how does it compare this this?" and "show me the plan, and prepare it for do-work capture-request".

## Extracted Requests

- REQ-821 (the retire plan names each member that did not close cleanly): request 1 of the prompt.
- REQ-822 (each lookup line in `retired.md` records the outcome): request 2. One open question on the old lines.
- REQ-823 (the retire action runs the project's tests after the commit): request 3.
- REQ-824 (one check of the Kanban board baseline by a fresh reviewer): request 4.
- REQ-825 (a mention that nothing reads stops blocking retirement): request 5. One open question on the mechanism. It depends on REQ-823.

## Batch Constraints

- The large "compact-history" action of the compared proposal is not wanted. Each REQ asks for the smallest change that closes its gap.
- Out of scope, rejected in the session: one index file per month, a folder size inventory, and an age rule based on "later material activity".
- Out of scope, because they are runs of the existing `do-work-knowledge baseline` action: assigning the unmapped work items to feature areas, and writing the requirements file for `suite-releases`.
- The prompt asked for an unattended capture. The two open choices are recorded as open questions with a recommended answer, and nothing was asked at capture time.
- Order: REQ-825 runs after REQ-823. The other three have no order.

## Full Verbatim Input
> ```
> do-work capture-request: capture the five requests in docs/run-prompts/2026-12-06-retire-follow-ups.md, following its "How to run this prompt" section
> ```
