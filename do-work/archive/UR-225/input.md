---
id: UR-225
title: 'The retire preview ends with a computed what-to-do-next summary'
created_at: 2026-12-06T20:23:15Z
requests: [REQ-830]
word_count: 79
---

## Summary

On 2026-12-06 the retire preview found nothing to remove, and the maintainer asked which feature areas are good candidates for a new baseline. The maintainer's first wording, verbatim: "part of the do-work retire you should also tell me what areas are good candidates to create `do-work-knowledge baseline <area>`", with "first talk with me and confirm if this is a good idea, I also want to know how this relates to the prime files."

The discussion widened the idea. A fresh dry run showed that missing baselines hold only 21 of the 191 held user requests, while 474 work items with no feature area hold 147. The maintainer then sent the request below, which covers all three kinds of next step.

On prime files, as discussed in the session: a work item finds its area through the guides it cites, and a guide that no area lists leaves the item without an area. `retire` reports that and edits no guide. The baseline action owns guides and requirements files.

## Extracted Requests

- REQ-830 (the retire preview ends with a computed what-to-do-next summary): the whole request.

## Full Verbatim Input
> ```
> do-work capture-request: the retire preview ends with a computed "what to do next" summary. It covers three steps, ordered by requests touched: assign work items that have no area (grouped by the guide they cite), finish a baseline that has open questions, create a missing baseline. Each step shows how many requests it frees alone and how many more it blocks with other holds. The program emits counts, the action file speaks them, and ids go at the end.
> ```
