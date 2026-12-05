---
id: UR-221
title: 'Follow-ups from coordinated run work-2026-12-05-103058: browser probe order, defer-gate held repair ids, dead reservation snapshot'
created_at: 2026-12-05T17:29:11Z
requests: [REQ-818, REQ-819]
word_count: 17
---

## Summary

The maintainer picked follow-ups from the report-only findings of coordinated run work-2026-12-05-103058 (UR-219 and UR-220, 0.335.42 to 0.335.50). The coordinator's hand-back listed them as F1 to F5:

- F1: `semverMajor` in interview-template migration (`knowledgecommands/interview_commands.go:1527`) still accepts a sign in the major version number (REQ-813 review). Dropped by the maintainer.
- F2: the board's fallback frontmatter parser (`queue-kanban/frontmatter.go`) and `bkb_scan.go` still read a folded `>` value as the text `>` (REQ-809 review). Dropped by the maintainer.
- F3: `defer-gate` refuses a held repair id only by exact id (`defer_gate.go:151`), so `REQ-0005` passes when `REQ-005` is held (REQ-814 review). Captured in REQ-819.
- F4: `RepositorySnapshot.ReservationFiles` and the `ReservationFile` type have no production reader after REQ-816 (REQ-816 review). Captured in REQ-819.
- F5: browser test probes build their page from the live repository before they check whether a browser exists, so the zero-probe lane check timed out at 30 s under load (base gate of the run, standalone test fix `d17009ca`). Captured in REQ-818.

## Full Verbatim Input
> ```
> capture F5 as one REQ, and F3 + F4 as one small REQ; drop F1 and F2.
> ```
