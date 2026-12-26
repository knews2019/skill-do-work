---
id: REQ-925
title: '[impact-negligible] Review fix: the board warning keeps a lone slash'
status: claimed
created_at: 2026-12-26T21:31:09Z
user_request: UR-261
addendum_to: REQ-902
domain: general
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
write_set: [skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/generate_test.go]
tdd: true
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
related: [REQ-922, REQ-923, REQ-924, REQ-926, REQ-927]
batch: run-follow-ups-2026-12-26
claimed_at: 2026-12-26T23:42:36Z
---
# Review Fix: The Board Warning Keeps a Lone Slash

## What

On the board page, the warning for a request with an unknown status shows "Needs input / Blocked" again. Today it shows "Needs input <path outside this repository> Blocked". This closes finding F4 of REQ-902 (Remove unused fields, checks and page code from the board).

## Prior Implementation

REQ-902 is archived in `do-work/archive/UR-254/` and was released in 0.377.0 (`7547c5d07`). Its repair of F2 sends every warning text through the filter for absolute paths, `remainingAbsolutePath` in `skills/do-work-board/tools/queue-kanban/generate.go`. That filter also takes a lone `/` for a path. The command line shows the right text. The release note of 0.377.0 lists this as a known defect.

## Requirements

- A lone `/` between two words stays as it is.
- A real absolute path outside the repository is still replaced, also a Windows path with either slash.

## Context

The review proposed one line: the pattern asks for at least one character after the slash. No queued candidate in any UR shares this root cause.

## Red-Green Proof

**RED prompt/case:** A test in `generate_test.go` that sends the text `Needs input / Blocked` through the filter.
**Why RED now:** The result is `Needs input <path outside this repository> Blocked`.
**GREEN when:** The text comes back unchanged, and the existing tests for absolute paths still pass.
**Validation:** Inferred during capture

## Finding Provenance

- **Finding:** point 5 of `do-work/runs/work-2026-12-26-203800/follow-ups.md`, first repair. It is F4 in the Review section of REQ-902.
- **Verbatim claim:** "The board shows a wrong phrase for a lone `/` (`remainingAbsolutePath` in `skills/do-work-board/tools/queue-kanban/generate.go`, REQ-902, F4)."
- **Verdict:** Accept. The user asked to capture this point.
- **Evidence:** The pattern was read on 0.385.1. The reviewer of REQ-902 saw the wrong phrase on the page.
- **Queue check:** REQ-918 (Capture the chosen Tinka prototype and its exact version) was queued at capture. It does not share this root cause.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-kanban-board.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers the text of finding details on the board.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. Its prime governs `generate.go`.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*
