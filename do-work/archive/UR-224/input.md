---
id: UR-224
title: 'Three follow-ups from the core CLI review'
created_at: 2026-12-06T12:19:15Z
requests: [REQ-826, REQ-827, REQ-828]
word_count: 230
---

## Summary

Record three corrections found in the core CLI review.

## Extracted Requests

- Protect staged additions from deletion (REQ-826, addendum to REQ-815).
- Replace the entire multiline summary (REQ-827, addendum to REQ-659).
- Refuse new request numbers after an incomplete scan (REQ-828, addendum to REQ-814).

## Batch Constraints

Capture only. Each task links to its archived original. The maintainer promoted the incomplete-scan finding from report-only to queued work.

## Full Verbatim Input
> ```
> do-work capture-request: Capture one user request with three follow-up tasks from the core CLI review. I’m promoting the duplicate-number finding from report-only to queued work. Link each task to its archived original using `addendum_to`. Capture only.
> 
> 1. **Protect staged Git work.** When a newly added file is staged and its working copy is deleted, `stage-exact-deletion` must refuse in both dry-run and real mode. The staged bytes must survive both calls. Keep ordinary tracked deletions and already-staged deletions working. Use the same precheck for both modes. (Addendum to REQ-815.)
> 
> 2. **Replace the whole multiline summary.** When `frontmatter set` changes a multiline scalar to one line, replace the full span of the old value. Use the block boundaries the parser already records. Test by replacing a summary with `new`, then reading the saved file with a YAML reader. The value must be exactly `new`, and the neighboring field must stay intact. (Addendum to REQ-659.)
> 
> 3. **Prevent duplicate request numbers after an incomplete scan.** When a folder that can hold requests is unreadable, both `capture-files` and `defer-gate` must refuse to issue a new number before writing anything. Use the existing repository scan and report which folder it could not inspect. Test with an existing request inside an unreadable archive subfolder. Verify that neither command creates a request or a reservation marker. (Addendum to REQ-814. This supersedes the report-only decision in UR-222, finding H6.)
> ```
