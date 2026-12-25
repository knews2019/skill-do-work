---
id: REQ-879
title: 'Session-start hook names session-handoff from the third compaction on'
status: claimed
created_at: 2026-12-25T09:22:21Z
user_request: UR-251
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-877, REQ-878]
batch: fewer-user-stops
claimed_at: 2026-12-25T09:52:05Z
---
# Session-Start Hook Names Session-Handoff From the Third Compaction On
## What
When a session starts again after a compaction, the SessionStart hook prints one extra line from about the third compaction on. A compaction is when the agent tool shortens the history of a long thread. The line says how many times this session was shortened and names `session-handoff`.

## Why
From 14 to 25 December 2026, agents shortened the history of a long thread 301 times. Each time took about 80 seconds, 6.9 hours in total. Afterwards the agent reads the same instruction files again. One thread was shortened 52 times in 30 days. The user wants the suite to offer a new session when a thread becomes too long.

## Detailed Requirements
- The hook code is `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go`.
- Print the line only when the session starts again after a compaction, from about the third one on.
- The line states the number of times this session was shortened and names `session-handoff`.
- If an agent tool other than Claude Code does not call this hook, record that as a known limit.

## Constraints
- One line, information only. It never stops the session and never starts a handoff by itself.
- If the hook input does not give a reliable count, print nothing.
- Do not build a second mechanism for agent tools that do not call this hook.
- Batch: independent of REQ-877 (agents ask only what only the user can answer) and REQ-878 (the `chk` and `wrap` aliases). Pushing and publishing stay with the user.

## Context
Seen at capture, at commit `2707abdfd`:

- `handleSessionStart` does not read the hook input today. `Handlers` in `internal/hookcommands/commands.go` passes the input only to the memory Stop hook, which already reads `transcript_path` from it (`internal/hookcommands/memory_capture.go`).
- Claude Code transcripts on the user's Mac hold one record per compaction: `"type":"system"` with `"subtype":"compact_boundary"`. One transcript held three of these records under one session id. The repository has a captured example in `_dev/experiments/REQ-718/claude/live-events.jsonl`.
- Not checked at capture: which fields the SessionStart hook input carries after a compaction, and whether the newest record is already in the transcript when the hook runs.
- The largest of these transcripts was 24 MB, and the hook runs at every session start.
- The installer registers the hook only in `.claude/settings.json` (`docs/product-requirements/suite-update.md:98`). That points to the known limit for Codex and Gemini.

## Dependencies
None.

## Builder Guidance
- Certainty: firm on the behavior and the limits. "About the third" is approximate in the wish, but the test in the proof below fixes it: two compactions give no line, three give the line.
- The count source is the builder's choice. Counting the records in the transcript that the hook input names fits "a session with two compactions" in the user's test. Confirm the two unchecked facts above first.
- When the count cannot be trusted, the output stays exactly as it is today.

## Red-Green Proof
**RED prompt/case:** A Go test in `internal/hookcommands/session_start_test.go` gives the hook a session with two compactions, then a session with three.
**Why RED now:** The hook prints no compaction line for any session, so the case with three fails.
**GREEN when:** Two compactions give no line. Three give one line with the count and `session-handoff`.
**Validation:** User confirmed

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — about 10,000 tokens, over the 2,000-token budget, and `slugged: partial`, so it cannot be narrowed. Matching reason: it is the lesson file of the Go module that holds the hook code.

## Full Context
See `do-work/user-requests/UR-251/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: Request 3 of `do-work/user-requests/UR-251/input.md` ("Offer a new session when a thread becomes too long")*
