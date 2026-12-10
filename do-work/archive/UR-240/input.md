---
id: UR-240
title: 'Two fixes from the code review of REQ-859: refuse an emit path inside the repository, delete the fence scanner'
created_at: 2026-12-10T15:27:26Z
requests: [REQ-864]
word_count: 41
---
## Summary

A code review of the UR-237 run (REQ-858, REQ-859, REQ-860) on 2026-12-10 found REQ-858 and REQ-860 correct. REQ-859 (`finalize --auto-manifest --changelog-entry` builds release payloads) works but has one real gap and one piece of code this repository does not need. The user picked both fixes. The verbatim input is the question asked and the answer picked.

## Extracted Requests

- REQ-864 (changelog-entry releases refuse an `--emit` path inside the repository, and the fenced-code-block scanner is deleted): options "F1 emit guard" and "F2 delete fence scanner".

## Full Verbatim Input
> ```
> Question: Which REQ-859 (release payloads from a changelog entry file) fixes should I capture as a request? F1 = refuse an --emit path inside the repository; F2 = delete the fenced-code-block scanner.
> Answer: F1 emit guard (Recommended), F2 delete fence scanner
> ```
