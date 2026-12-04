---
id: UR-214
title: 'YAGNI fixes from the 2026-12-04 retrospective'
created_at: 2026-12-04T15:22:53Z
requests: [REQ-798, REQ-799, REQ-800]
word_count: 55
---
## Summary
Source: one line the maintainer approved with "capture it" in a side chat of the coordinator thread for run `work-2026-12-04-145905` (UR-212, the board finish-gap warning). It names three fixes from that day's retrospective. The coordinator's side-chat proposal added context for each item; that context is not the maintainer's words, so it lives in the REQs (each marked "coordinator context") and every claim in it was checked against the code at capture.

Dropped on purpose by the coordinator's proposal, and not captured: retrospective F3 (Route A rigor), F6 (per-REQ pre-flight baseline), and the closing-finalization archive-path retry. The expectation for the whole UR is net smaller, not larger.

## Extracted Requests
| REQ | Title | Depends on |
| --- | --- | --- |
| REQ-798 | Report-only findings default to "fix none"; offer "remove the rule" when one rule keeps spreading | none |
| REQ-799 | One shared coordinator guide and helper folder, with no per-run copies | none |
| REQ-800 | The qualify and scope-drift checks read a backticked token as a path only when it looks like one | none |

## Capture Decisions
- **Three REQs, not one.** `actions/capture.md` treats a single REQ from an input with 3+ distinct requests as under-splitting (Red Flags; Common Rationalizations). The three items are distinct and touch disjoint files: shipped review prose (REQ-798), maintainer-only run material under `_dev/` (REQ-799), and Go checks in `do-work-cli` (REQ-800). Splitting also lets REQ-799, which ships nothing, finish without a release.
- **No `depends_on`.** The items are independent. REQ-799 and REQ-800 share one note (the backtick trap in the coordinator guides), which each REQ handles in whichever order they land; shared text implies no ordering edge (`actions/capture-reference.md` → Populating `depends_on`).

## Batch Constraints
- Net smaller, not larger: each REQ should leave fewer lines, rules, or copies than it found, except for the one sentence REQ-798 adds.

## Full Verbatim Input
> ```
> do-work capture-request: YAGNI fixes from the 2026-12-04 retrospective: (1) report-only findings default to "fix none" and offer "remove the rule" when one repeats, (2) one shared coordinator guide and helper folder with no per-run copies, (3) the qualify check treats a backticked token as a path only if it has a slash or file extension
> ```
