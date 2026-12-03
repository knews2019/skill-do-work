---
id: UR-199
title: 'Seven accepted findings from the external review of cleanup Pass 5 and queue-mode advance'
created_at: 2026-12-03T16:30:00Z
requests: [REQ-769, REQ-770]
word_count: 24
---

## Summary

Two REQs from a `do-work validate-feedback` triage of 2026-12-03. The triage input was nine pasted review comments (P1 to P3) on the do-work CLI at release 0.335.1. The comments cite the installed copy of the skill in `/Users/t2/Desktop/sa2-sentence-aligner2/.claude/skills/do-work/`. The three cited Go files are byte-identical to this repository at `6fa86cf8`, so the triage verified here.

Verdicts of the triage:

| Finding | Severity | Verdict | Lands in |
| --- | --- | --- | --- |
| F1, tracked edits that Git status does not report | P1 | Accept | REQ-769 |
| F2, fan-out ceiling at claim time | P1 | Push back | no work |
| F3, request state read only from the primary checkout | P1 | Accept | REQ-769 |
| F4, targeted run has no path to `done` | P2 | Accept | REQ-770 |
| F5, folded gate repair outside the targeted UR | P2 | Accept | REQ-770 |
| F6, admitted repair claimed after an ordinary sibling | P2 | Accept | REQ-770 |
| F7, legacy `--fan-out 1` continuation | P2 | Push back | no work |
| F8, offline locked worktree aborts cleanup | P2 | Accept | REQ-769 |
| F9, estimate totals after a parent is excluded | P3 | Accept | REQ-770 |

The two push-backs, so a later review can cite them:

- **F2.** The race needs two `advance` calls running at once in one checkout. `skills/do-work/actions/work-reference.md` → **Execution Model — Claim Anywhere, One Releaser** says claims use "no lock, no lease" and that two sessions in one working tree are outside the contract. A serialized claim is the lock that model removed.
- **F7.** A legacy `--fan-out 1` continuation has the same argv as today's targeted serial continuation (`--dispatch-bound 1`, no `--active-ceiling`). `TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue` requires such a replay to claim the next member while the first is still in `do-work/working/`. The ceiling shipped in 0.334.0 on 2026-12-02; older runs had no standing limit.

## Extracted Requests

| REQ | Part of the input |
| --- | --- |
| REQ-769 | F1, F3 and F8: the three findings in cleanup Pass 5 (stale worktree removal) |
| REQ-770 | F4, F5, F6 and F9: the four findings in queue-mode `advance` |

The seven findings are two REQs because each group changes one small area of code. F1, F3 and F8 change the worktree checks of one Go package. F4, F5, F6 and F9 change one function and its helpers in `queue_commands.go`. Seven REQs would be two serial chains over two diffs.

## Batch Constraints

- No lock, lease or other coordination state is added (the F2 push-back).
- The legacy one-slot continuation keeps its current reading (the F7 push-back).
- Each finding keeps its verbatim claim, severity, evidence, surface-cost result and remedy in its REQ.
- Both REQs change shipped files, so each carries a version and a changelog entry.

## Full Verbatim Input

> ```
> do-work capture-request: accepted findings F1, F3, F4, F5, F6, F8, F9 from this triage, each with its verbatim claim, severity, evidence, surface-cost and remedy
> ```
