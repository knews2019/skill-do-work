---
id: UR-200
title: 'Fix and simplify queue-mode advance and cleanup after the review of 0.335.2 and 0.335.3'
created_at: 2026-12-03T20:36:56Z
requests: [REQ-771, REQ-772]
word_count: 316
---

## Summary

Two addendum REQs from two reviews on 2026-12-03. A code review of the UR-199 range (`f4c6fc40..483159e7`, releases 0.335.2 and 0.335.3) found findings F1 to F6. A read-only simplification review of queue-mode `advance` and `cleanup` then found the Q and C items. The maintainer chose to fix by deleting branches instead of adding cases.

Codes used in the input:

| Code | Source | What it is | Lands in |
| --- | --- | --- | --- |
| F1 | code review | With several target tokens, a repair is not claimed first | REQ-771 |
| F2 | code review | A fresh `UR-` run does not fold in a repair that another UR owns | REQ-771 (closed by Q3) |
| F3 | code review | A failing clean filter in `git hash-object` fails the whole `worktree status` report | REQ-772 |
| F4 | code review | A change to only the executable bit of a flagged file is not dirt | REQ-772 |
| F5 | code review | A missing assume-unchanged-only file is skipped as a sparse entry | REQ-772 |
| F6 | code review | A stale invoking-checkout copy of `do-work/` keeps a finished lane | report only |
| Q1 to Q6 | simplification review | queue-mode `advance` | REQ-771 |
| C1, C3, C4, C5 | simplification review | `cleanup` and `worktree` commands | REQ-772 |
| C2 | simplification review | one safety rule for `worktree cleanup` | rejected by the maintainer (decision D3) |

Maintainer decisions on 2026-12-03, taken through the ask tool:

- **D1:** one `fixedScope` value computed at parse time (not the bolder "serial loop is a `--continuous` run with bound 1").
- **D2:** delete the parsing of continuations saved by 0.335.3 and older; such a continuation fails with `ADVANCE-USAGE`.
- **D3:** keep the narrower safety rule of `worktree cleanup`; do not make it refuse ignored files or an in-progress operation.

The coordinator decided alone that cleanup Pass 5 picks the integration branch the same way the `worktree` commands do.

## Extracted Requests

| REQ | Part of the input |
| --- | --- |
| REQ-771 | REQ A: Q1, F1, Q2, Q3 (closes F2), Q4, Q5, Q6 in queue-mode `advance` and its action prose |
| REQ-772 | REQ B: the flag rule (closes F3, F4, F5), C1, C3, C4, the Pass 5 integration-branch rule, C5 in `cleanup` and its action prose |

The two REQs touch different Go packages and different action files, so they can be built in parallel. Neither depends on the other.

## Batch Constraints

- Fix by deleting branches, not by adding cases. A change that adds a new mode check, flag or special case needs a written reason in the REQ.
- Every behavior change named in the input is accepted. Any other behavior change is out of scope.
- F6 stays report-only.
- `worktree cleanup` keeps its narrower safety rule (D3).
- Both REQs change shipped files, so each carries a version and a changelog entry.

## Full Verbatim Input
> ```
> do-work capture-request: addendum to REQ-770 and REQ-769 from the code review and simplification review of 0.335.2/0.335.3; fix by deleting branches, not adding cases. REQ A (addendum_to REQ-770, queue-mode advance): Q1 compute one fixedScope value at parse time and use it at queue_commands.go:65, :323, :427, :702 and next_selection.go:86, fixing advance --simple and --wave runs that freeze excluded requests and never end; F1 dispatchOrder ranks repository-gate repairs first among ready members, keeping blocked members in place; Q2 delete holdDeferredParents and let selection hold a gate_deferred request with unmet depends_on even when named by its own REQ token (work-reference.md:334 already says so); Q3 delete FoldedGateRepairs and gateRepairsByDeferredParent, appendFoldedGateRepairs reads each parent's depends_on from the snapshot so fresh UR- runs and replays use one rule (closes F2), and gateRepairsForMembers also requires gate_deferred; Q4 delete --frozen-member and --dispatch-bound compatibility parsing (old continuations fail with ADVANCE-USAGE, accepted); Q5 delete the dead continuationArgv guard, the rebuilt options struct, the continuation field and appendQueueFailure; Q6 trim the hand-kept suppressed-parent and repair-closure lists in work-reference.md:334, work-exploration-reference.md:47 and the Run scope continuation-lifetime prose to what the agent must do. REQ B (addendum_to REQ-769, cleanup): replace the hash-object comparison in worktreeDirtyPaths with a flag rule (present flagged file = dirt, missing S/s = sparse and skipped, missing h = dirt), closing F3, F4, F5 and reversing the "equal to index entry is not dirt" half of REQ-769 F1; C1 replace resolveGroupDependencies in cleanup_apply.go:194-253 with a flat check, since cleanup_plan.go:175 is the only producer and links are one level deep; C3 the handoff survey in corehelpers/handoff.go:91 reuses worktreeDirtyPaths and OwnedWorktreeLinks is dropped; C4 parse the worktree list once via allWorktrees and inline parseWorktrees and recoverGitContent; Pass 5 picks the integration branch the same way the worktree commands do; C5 trim the cleanup.md lines that restate what the command enforces (:136 detail, :284, :305, :316, :330). Keep worktree cleanup's narrower safety rule as it is (decided). F6 stays report-only.
> ```
