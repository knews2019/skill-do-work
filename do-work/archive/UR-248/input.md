---
id: UR-248
title: 'Keep AI report narration matched to the current page'
created_at: 2026-12-22T14:09:00Z
requests: [REQ-873]
word_count: 6
---
## Summary

The user approved one upstream follow-up to REQ-870 (voice narration for AI reports) after a review reproduced stale audio on rewritten pages. A reader should hear the current story or see a readable page without narration controls.

## Extracted Requests

| Request | Outcome |
| --- | --- |
| REQ-873 (keep AI report narration matched to the current page) | One publisher owns the controls and checks playback. Cover fresh, rewritten and failed recordings. |

## Batch Constraints

The user asked for a durable, simple fix and said “I don’t want to revisit it continuously (that is a fragile solution).” Reuse the current renderer and browser checks. The agreed scope excludes cleanup of orphaned MP3 files and new infrastructure.

## Full Verbatim Input
> ```
> go ahead and capture it upstream
> ```
