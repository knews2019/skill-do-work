---
id: UR-211
title: 'Simplify the feedback-triage remedy wording from REQ-774'
created_at: 2026-12-04T13:49:22Z
requests: [REQ-795]
word_count: 84
---

## Summary

One request from a review of UR-201 (missing-worktree cleanup and triage remedy wording, releases 0.335.9 and 0.335.11) on 2026-12-04. The review asked whether UR-201 was over-engineered. It found that REQ-774's remedy rule is stated in four places in `skills/do-work-toolbox/actions/validate-feedback.md` and adds "never the mechanism", which the user's original rule did not say. The input is the user's answer given through the ask tool.

- **Paragraph 1** becomes REQ-795, an addendum to the archived REQ-774.
- **Paragraph 2** is a scope boundary, not a request: the REQ-773 cleanup tests stay as they are, including the relative-paths subtest and the fallback subtest for older Git. The review had proposed trimming them (S1); the user declined.

## Extracted Requests

| REQ | Part of the input |
| --- | --- |
| REQ-795 | Paragraph 1: state the remedy rule once, remove "never the mechanism" and the repetition, keep short reminders in the output format |

## Batch Constraints

- Do not change the REQ-773 cleanup tests (paragraph 2).
- This changes a shipped file, so it carries a version and a changelog entry.

## Full Verbatim Input
> ```
> do-work capture-request: simplify the REQ-774 feedback-triage wording. State the remedy rule once: describe the condition it applies to and the safe outcome; when there is reason to think another mode or configuration shares the condition, check and name it. Remove the restriction “never the mechanism” and unnecessary repetition, while keeping any short reminders needed in the output format.
> 
> Leave the REQ-773 cleanup tests unchanged for now. In particular, keep the test using Git’s actual relative-path setting and the fallback test for older Git versions.
> ```
