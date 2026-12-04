---
id: UR-205
title: 'UR-202 run follow-ups: release guard reads every merge of a REQ, UR closure repoints links, retire second-run append test'
created_at: 2026-12-04T09:01:00Z
requests: [REQ-784, REQ-785, REQ-786]
word_count: 266
---
## Summary

After run work-2026-12-03-222020 (UR-202, retiring old archived requests, plus UR-203 and UR-204) the maintainer chose to capture three of its four report-only findings as new requests. F3 (the periodic check's repair lookup ignores `retired.md`, but fails safe) was not chosen and stays report only.

## Extracted Requests

| REQ | Finding | Title |
|-----|---------|-------|
| REQ-784 | F1 | Release guard judges every merge of a REQ, not only the last one |
| REQ-785 | F2 | Closing a UR rewrites links to the moved records in the same commit |
| REQ-786 | F4 | Test pins that a second retire run appends to retired.md |

## Batch Constraints

- Each request fixes the condition its finding names. Other findings of the same family stay report only.
- No ordering was stated between the three. They share no prerequisite, so none carries `depends_on`.

## Full Verbatim Input
> ```
> Answer to the question "The UR-202 run is done. Reviews left four report-only items: F1 (the release guard refuses a REQ whose last merge adds only maintainer files), F2 (closing a UR broke lesson links twice, fixed by hand each time), F3 (the periodic check's repair lookup ignores retired.md, but fails safe) and F4 (no test covers a second retire run appending to retired.md). Which should I capture as new REQs?" (asked after run work-2026-12-03-222020): Capture F1, F2, F4 (Recommended)
> 
> Quoted report-only finding lines:
> 
> - F1 (the release guard refuses a REQ whose last merge adds only maintainer files). Source, REQ-782 Discovered Tasks: Integrator: the release guard (`finalization_release_guard.go` `implementationPathsForRelease`) reads only the supplied commit's first-parent diff, so a REQ re-merged with a maintainer-only fix after a first merge with shipped changes is refused as "maintainer-only" (D-10) → report only.
> - F2 (closing a UR broke lesson links twice, fixed by hand each time). Sources, REQ-774 integration report: The UR close moved REQ-773's archive and broke its link in `lessons-do-work-cli.md:52`. Fixed in `a9c03529` (`[REQ-774] fix lesson link`), index tokens 28091. REQ-780 integration report: Closing the UR broke 5 lesson links (REQ-775, 776, 777, 778, 781). Fixed in `7b8c388b` with index tokens refreshed. The link fix `7b8c388b` also touches the shipped `lessons-do-work-cli.md` after the release.
> - F4 (no test covers a second retire run appending to retired.md). Source, REQ-776 review M2: `cleanup/retire_apply.go:163-168` (`retire_test.go:248-320, 516-546`) — Second-run append path (`plan.retiredExisted == true`, `listKind = "append"` at `retire_commands.go:117-119`, and rollback restoring pre-existing `retired.md`) is untested; all commit tests start without `retired.md`. Small, recommended test addition — `impact-user-visible` -> report only
> ```
