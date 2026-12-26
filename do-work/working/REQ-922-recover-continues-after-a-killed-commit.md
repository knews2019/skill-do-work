---
id: REQ-922
title: 'Recover continues after a commit that was killed half way'
status: claimed
created_at: 2026-12-26T21:31:09Z
user_request: UR-261
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-923, REQ-924, REQ-925, REQ-926, REQ-927]
batch: run-follow-ups-2026-12-26
claimed_at: 2026-12-26T23:40:03Z
---
# Recover Continues After a Commit That Was Killed Half Way

## What

When a request is being closed and its commit is killed inside the pre-commit hook, the next `recover` gets the queue moving again. Today it refuses and does not say which files are in the way.

## Why

The user approved this with the words "the show must go on". One interrupted close must not stop every other request in the queue.

## Context

Read on 26 December 2026, version 0.385.1:
- `finalize` stages the files of the request and then commits. When the process dies inside the pre-commit hook, those files stay staged.
- `recover` then returns `FINALIZATION-DIRTY-INDEX` with the text "finalization requires an empty existing index". The code is in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go`.
- The review of REQ-886 (`recover` stops committing edits that it only guesses about) reports that the list of blocked paths in this refusal is empty. The queue stays stopped until somebody resets the index by hand.
- REQ-886 was released in 0.370.1 (`ca932d9f4`). Since then `recover` finishes only work that left its own record of an interrupted close. Its review calls this fault older than that change and left it in the report.

## Detailed Requirements

- After a commit that was killed inside the pre-commit hook, the next `recover` needs no reset of the index by hand. It finishes that close exactly once or sets the request aside. After that the next ready request can be claimed.
- Files that the interrupted close staged itself do not count as foreign work. Its own record of the close says which files these are.
- Staged files that the interrupted close did not stage are still refused. A private edit of the user is never committed. The guarantees of REQ-886 stay.
- When `recover` still refuses, the finding names every path in the way and the command that clears it. The list of paths is never empty.

## Constraints

- The user asked for the capture only. Nothing is built by it.

## Dependencies

No prerequisite request. No queued candidate in any UR shares this root cause.

## Builder Guidance

Whether `recover` completes the commit or takes the files out of the index and sets the request aside is open. Choose the simpler way that keeps the rule "exactly once". The hook that killed the commit can fail again, so a second failure must also end in a named finding and not in a loop. Prefer no new option and no new command when the record of the interrupted close is enough to decide.

## Red-Green Proof

**RED prompt/case:** A scratch repository with one claimed request, one more ready request and a pre-commit hook that kills the `finalize` process. Run `finalize`, then `recover`, then `advance`.
**Why RED now:** `recover` refuses with `FINALIZATION-DIRTY-INDEX` and names no path. `advance` cannot claim the next request.
**GREEN when:** A new test in `internal/lifecycleadvance` or `internal/finalization` runs this case. After `recover` the request is closed exactly once or set aside with a finding, the index holds none of its files, and `advance` claims the next ready request. A second case also stages one foreign file: `recover` refuses, and the finding names that path and the command that clears it.
**Validation:** Inferred during capture

## Finding Provenance

- **Finding:** point 2 of `do-work/runs/work-2026-12-26-203800/follow-ups.md`. First reported in the review of REQ-886 as not blocking.
- **Verbatim claim:** "**A stopped commit does not block the queue.** When `finalize` is killed inside the commit hook, its files stay staged. `recover` then refuses and gives an empty list of paths, so nobody sees what to clear."
- **Verdict:** Accept. The user approved it with "approved, the show must go on".
- **Evidence:** The refusal code and its text are in `finalization_apply.go` on 0.385.1. The case itself was not run again at capture.
- **Queue check:** REQ-918 (Capture the chosen Tinka prototype and its exact version) was queued at capture. It does not share this root cause.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers the order of commit checks and recovery that must be complete.

## Full Context

See `do-work/user-requests/UR-261/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*
