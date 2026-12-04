---
id: UR-207
title: 'Close the two link-rewrite gaps left by REQ-785'
created_at: 2026-12-04T10:30:02Z
requests: [REQ-788, REQ-789]
word_count: 73
---
## Full Verbatim Input
> ```
> Answer to the question "The run is done (4 REQs, 0.335.17 to 0.335.19). Reviews left report-only findings. Which should I capture as new REQs?" (asked after run work-2026-12-04-091316, UR-205 and UR-206): F1 + F2 (Recommended)
> 
> Quoted report-only finding lines (REQ-785 integration report):
> - F1: clarify's UR closure and defer-gate (`internal/publication/answer.go:400,988`, `defer_gate.go:200`) move records without the rewriter.
> - F2: a dirty document in `commit_paths` refuses a closing finalization, and prepare's error drops the paths.
> ```
