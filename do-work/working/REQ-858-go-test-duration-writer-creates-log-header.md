---
id: REQ-858
title: 'Go-test duration writer creates the log header, so fresh checkouts stop failing heavy lanes'
status: claimed
created_at: 2026-12-08T10:52:39Z
user_request: UR-237
domain: testing
prime_files: [_dev/primes/prime-shell-commands.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
related: [REQ-859, REQ-860]
batch: retro-fixes-2026-12-08
claimed_at: 2026-12-08T11:58:56Z
---
# Go-Test Duration Writer Creates the Log Header

## What

Make every writer of `do-work/test-durations.tsv` leave a valid header. Today the Go-test budget writer appends rows without one, so in a fresh checkout the staged-skills, updater and installer heavy lanes fail at 0 seconds with "test duration log has an invalid header".

## Detailed Requirements

The user chose this from the UR-236 run retrospective on 2026-12-08 (option "Test-timing header fix"):

> Test-timing header fix

Evidence, verified against the code on 2026-12-08:

- `_dev/tests/test-duration-log.sh:12` defines the header `run_id\tfile\tseconds\tother_gate_processes`, creates it only when the file is absent (`:18-20`), and fails when line 1 differs (`:23-24`).
- The Python writer inside `_dev/tests/run-go-tests-with-budget.sh` (about `:128-140`) opens the same log with `open("a")` and writes rows, never a header.
- In a fresh detached checkout, `run-heavy-verification --lane do-work-cli-integrations --lane staged-skills --lane updater --lane installer` ran the Go lane first. It created the file with a data row on line 1, and the three shell lanes then exited 1 at 0s. Rerunning them after writing the header by hand passed (35s, 69s, 34s). This is the third known hit (REQ-505, REQ-570, UR-236's drain).
- Why it matters: `actions/work-heavy-testing-reference.md` treats a red lane as `HEAVY-RUN-LANE-RED`, which deletes `commit:` and sends the REQ to remediation. A false red withdraws good work.

### Capturer's notes, not the user's words

- Smallest fix: the Python writer writes the header line when the file is new or empty. Another option is that `maintainer-verify.sh` creates the header once before any lane. The builder picks one rule that covers every entry point and records it in `## Decisions`; prefer the one that leaves one place owning the header text.
- No shipped file changes, so no release is expected.

## Red-Green Proof

**RED prompt/case:** In `_dev/tests/run-go-tests-with-budget-behavior.sh`, run the budget runner with `DO_WORK_TEST_DURATION_LOG` pointing at a path that does not exist yet (plus the run-id and repo-root variables the writer needs), then source `_dev/tests/test-duration-log.sh` against that same path.
**Why RED now:** The runner creates the file with a data row on line 1, so the header check prints "invalid header" and fails.
**GREEN when:** Line 1 of the new log is the exact header and the header check passes; an existing valid log still gets rows appended with no second header.
**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-shell-commands.md` — 10,000 tokens, `slugged: partial`; matches a change to shipped-style shell tooling. It exceeds the 2,000-token budget, and a partial satellite cannot be selected by family.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-237/input.md` for complete verbatim input.
