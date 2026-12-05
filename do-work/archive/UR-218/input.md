---
id: UR-218
title: 'Board live cache and tester-name limit fixes from the kanban-board baseline'
created_at: 2026-12-04T23:20:42Z
requests: [REQ-806, REQ-807]
word_count: 121
---
## Summary

While writing the kanban-board product rules (`docs/product-requirements/kanban-board.md`, `do-work-knowledge baseline kanban-board`), two places where the code disagreed with its own rule went to the owner. The owner chose to fix the code in both cases. REQ-806 makes a live-board cache hit rebuild every time-based field. REQ-807 makes the Testing API count the tester-name and feedback limits in characters.

## Full Verbatim Input
> ```
> Board baseline (kanban-board area), owner answers on 2026-12-05.
> 
> Q: The live board caches parsed files between page reloads. On a cache hit it refreshes the clock and the Timeline, but keeps the Recently done column and the future-stamp warnings from the last full rebuild, until some file changes. So a REQ can stay in Recently done after its window ends. The maintainer prime says every time-based field must be rebuilt. Which is right?
> A: Prime is right: fix code (Recommended)
> 
> Q: Tester names are limited to 80 characters and feedback to 10000. The browser counts characters, but the server counts bytes, so it refuses a 50-letter Cyrillic name the browser accepted. Which should the limit count?
> A: Characters: fix server (Recommended)
> ```
