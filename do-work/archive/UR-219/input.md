---
id: UR-219
title: 'Core CLI fixes from the core-cli baseline'
created_at: 2026-12-05T10:19:49Z
requests: [REQ-808, REQ-809, REQ-810, REQ-811, REQ-812, REQ-813, REQ-814, REQ-815, REQ-816]
word_count: 175
---
## Summary

While writing the core-cli product rules (`docs/product-requirements/core-cli.md`, `do-work-knowledge baseline core-cli`), the shared core of `do-work-cli` disagreed with its docs in 18 places. The owner chose to fix the docs where the code is right, and to fix the code in the rest. REQ-808 to REQ-815 fix the code defects, and REQ-816 deletes two tested functions no command calls.

## Full Verbatim Input
> ```
> Core CLI baseline (core-cli area), owner answers on 2026-12-05.
> 
> Q: Where should the core-cli area end?
> A: Shared core only (Recommended)
> 
> Q: C1-C7: seven places where the code looks right and a doc, guide or test comment is out of date. What should I do with them?
> A: Code is right: fix docs (Recommended)
> 
> Q: B1-B7: seven code defects I confirmed (frontmatter set writes alias names, out-of-set values and unquoted risky scalars; audit-archive-timestamps report-only exits 0 on an unrepairable stamp; the not-a-Git-repository finding names a placeholder command; the version reader accepts a sign; capture-files reuses a number an existing REQ or the retired list holds; stage-exact-deletion stages content before it checks). How should they be fixed?
> A: Capture REQs, run them now (Recommended)
> 
> Q: FindRepositoryRoot and ReserveNextRequestID are tested Go functions that no command calls. What should happen to them?
> A: Delete both (Recommended)
> 
> Q: do-work-cli --format json now succeeds but carries no time, and a folded key: > frontmatter value reads back as just >. How should they be handled?
> A: Fix both (Recommended)
> ```
