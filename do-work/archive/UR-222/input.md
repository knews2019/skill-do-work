---
id: UR-222
title: 'Delete the two rules added on 2026-12-05 that caused new defects: the folded-value refusal and the leading-zero quoting rule'
created_at: 2026-12-05T20:10:24Z
requests: [REQ-820]
word_count: 220
---

## Summary

The maintainer asked for a code review of the day's fixes (range `2c32a47f..351dd84b`, REQ-808 to REQ-819, 0.335.41 to 0.335.52). The review found eleven items, H1 to H11. The maintainer kept only the two defects that the day's fixes created, and chose to remove them by deleting the two rules that cause them. REQ-820 does that. Everything else stays report-only by the maintainer's choice.

- H1: since REQ-809 (0.335.43) the frontmatter reader refuses a folded value (`summary: >-`). Every caller reads a parse error as a broken file, so `doctor` reports a healthy record as `BLANKED-RECORD` and names `cleanup --restore-blanked <path>`, which replaces the record with an older Git revision. Reproduced. Captured in REQ-820.
- H2: since REQ-808 (0.335.41) the scalar writer single-quotes an all-digit value with a leading zero, so `record-commit-hash` writes `commit: '0123456'` and its `--verify` fails with `PROVENANCE-VERIFY-PATCH`. Reproduced. Captured in REQ-820.
- H3: cleanup Pass 5 protects only the branch named `main` (`cleanup_linked_worktrees.go:54`). Report-only.
- H4: number-like values such as `4296e11` are still written bare and the board reads them as numbers (`request_model.go:698`). Report-only.
- H5: a folded value inside a list or a nested field reads as `>` (`request_model.go:534`). Report-only.
- H6: the capture held-number check passes when a folder cannot be read (`capture_files.go:207`). Report-only.
- H7: the held-number check matches frontmatter ids strictly (`capture_files.go:225`). Report-only.
- H8: `DELETION-STAGE-VERIFY-FAILED` covers two states (`git_helpers.go:130`). Report-only.
- H9: lifecycle commands outside a Git repository still print a `just` recipe line (`state_apply.go:140`). Report-only.
- H10: six new tests carry no comment naming the failure they pin. Report-only.
- H11: `_dev/tests/contracts/core-checks.sh:270` still probes `git add -u`. Report-only.

## Full Verbatim Input
> ```
> Code review of 2c32a47f..351dd84b (REQ-808 to REQ-819), owner answers on 2026-12-05.
> 
> User: is it implemented? is it implemented correctly?
> are there problems? do a code review.
> 
> Q: The code review of today's 12 fixes found 2 new defects, 3 older gaps and 6 minor notes (the list I just sent). The review changed nothing. Which of them should I record as tasks and fix now?
> A: why would we want stricter number check? didn't I say that all numbers added in this skill should be on the order of magnitude level? I don't want with every little change to keep changing files just for the sake of changing. I need a simple and robust architecture.
> 
> Q: Two of today's fixes each created a new defect: the restore command can overwrite a healthy record with an older version, and recording a commit hash fails for about 1 hash in 270. Should I fix these two, with the smallest change that removes each cause?
> A: Fix the two (Recommended)
> 
> User: is the solution proposed over-engineered? yagni
> 
> Q: Two rules added today cause the two new defects: the reader refuses a folded header value (`summary: >-`), and the writer quotes a digits-only value with a leading zero. You approved both this morning. How should I remove the defects?
> A: Delete both rules (Recommended)
> ```
