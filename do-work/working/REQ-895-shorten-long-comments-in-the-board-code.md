---
id: REQ-895
title: '[impact-negligible] Shorten comments in the board code that retell old bugs'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:28:26Z
---
# Shorten comments in the board code that retell old bugs
## What
The board code has more than 100 comment blocks of 8 lines or more. Many retell an old bug, an earlier version or a rejected idea. Keep the rule and the one trap, drop the story.

## Why
Comments are 29 percent of the Go files. The git log and the request records already hold the history.

## Detailed Requirements
- Read each block in `queue-kanban/*.go` and `web/*` and shorten it to what the code does now and the failure it prevents.
- **Do not use a fixed line limit.** Both reviewers found blocks with several rules that still bind, for example `classifyWorktreeLeftover` in `verify.go`, `buildCalendar` in `model.go`, and `board-timeline.js` 1973-2006. The notes list more.
- Do the same for the remarks about the old shell, Python and jq versions in the installer packages.
- Leave short "why" comments and the comments of regression tests alone.

## Red-Green Proof
**RED prompt/case:** The comment above `schemaFieldContract` in `model.go`

**Why RED now:** It says seven fields and stands above an unrelated group, while the table has 12 rows.

**GREEN when:** Only comment lines change: the code without comments is identical before and after, and the board tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Expect 400 to 700 lines together, not a target.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
The judgement per block is with the builder. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C7, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Long comments above the code | 615 | They retell old bugs. Keep the rule, drop the story"
- **Verdict:** Accept
- **Evidence:** The files are unchanged between v0.355.3 and v0.360.0.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-895-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C7 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*
