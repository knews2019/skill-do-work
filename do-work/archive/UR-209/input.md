---
id: UR-209
title: 'Review follow-ups: stale-run sweep, retire index tokens, refusal and doc wording'
created_at: 2026-12-04T11:52:23Z
requests: [REQ-791, REQ-792, REQ-793]
word_count: 133
---
## Summary

The maintainer picked three report-only findings left by runs work-2026-12-04-091316 and work-2026-12-04-103429 to capture and run next.

## Extracted Requests

| REQ | Title | Source option |
| --- | --- | --- |
| REQ-791 | Stale-run sweep deletes the mixed tracked and untracked runs that cleanup lists | Cleanup sweep bug |
| REQ-792 | Retire refreshes lessons-index tokens of satellites it rewrites | Retire index tokens |
| REQ-793 | Link refusal names each caller's retry, and stakeholder-answers says planned targets | Refusal and doc wording |

## Batch Constraints

- REQ-792 and REQ-793 both edit `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go`. The capturing coordinator asked for a `depends_on` edge exactly where two REQs edit the same files, so REQ-793 depends on REQ-792.
- REQ-791 shares no file with the other two.

## Full Verbatim Input
> ```
> Question "Both runs are done: 7 REQs released (0.335.17 to 0.335.22), and the queue is empty. Reviews left report-only findings. Which should I capture and run next?" (asked after runs work-2026-12-04-091316 and work-2026-12-04-103429): Cleanup sweep bug (Recommended), Retire index tokens, Refusal and doc wording
> 
> Option texts:
> - Cleanup sweep bug: Cleanup lists 3 old run folders as deletable with --sweep-stale-runs, then the sweep refuses them because their files are untracked-excluded. Value: the two messages stop contradicting each other.
> - Retire index tokens: Retire leaves lessons-index token counts stale when it rewrites a satellite link. Value: keeps the index honest.
> - Refusal and doc wording: LINK-REWRITE-BLOCKED says 'the transition' even from clarify or the defer gate. stakeholder-answers.md Step 7 says 'declared paths'. Value: clearer messages. Risk: one test pins the current wording (REQ-789 D-10).
> ```
