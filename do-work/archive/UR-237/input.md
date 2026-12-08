---
id: UR-237
title: 'Fix the gaps found in the UR-236 run retrospective: test-timing header, CLI-built release payloads, restart starting commit'
created_at: 2026-12-08T10:52:39Z
requests: [REQ-858, REQ-859, REQ-860]
word_count: 52
---
## Summary

After the UR-236 run (three review fixes, released as 0.342.4 to 0.342.6), a retrospective found three gaps. The user picked all three to capture, and chose that the CLI builds release payloads itself. The verbatim input is the two questions asked and the answers picked.

## Extracted Requests

- REQ-858 (the Go-test duration writer writes the log header, so fresh checkouts stop failing heavy lanes): option "Test-timing header fix".
- REQ-859 (`finalize --auto-manifest` builds the release part from a changelog-entry file): options "Release payload tooling" and "CLI builds it".
- REQ-860 (a resumed session recovers the REQ's starting commit from its first merge in every resume path): option "F3 restart starting commit".

## Batch Constraints

- The three are independent: no ordering between them.
- Another session is active in this checkout, so builds run in worktrees.

## Full Verbatim Input
> ```
> "Which new requests should I capture from this run? (Existing UR/REQ records stay as they are.)"="Test-timing header fix (Recommended), Release payload tooling, F3 restart starting commit", "If release payload tooling is captured, which shape should it take?"="CLI builds it (Recommended)"
> ```
