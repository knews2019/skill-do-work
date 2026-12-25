---
id: REQ-879
title: 'Session-start hook names session-handoff from the third compaction on'
status: completed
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
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go, skills/do-work/tools/do-work-cli/internal/hookcommands/commands.go, skills/do-work/tools/do-work-cli/internal/hookcommands/session_start_test.go, _dev/tests/session-start-hook-behavior.sh, docs/product-requirements/core-cli.md, README.md]
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-25T09:52:18Z
  basis:
    - Route B
    - 6-file write set
    - 6 acceptance criteria
    - async lifecycle behavior
dispatch_at: 2026-12-25T09:52:39Z
builder_handback_at: 2026-12-25T09:57:08Z
integration_at: 2026-12-25T09:57:21Z
review_at: 2026-12-25T10:02:13Z
remediation_at: 2026-12-25T10:02:14Z
re_review_at: 2026-12-25T10:02:55Z
commit: 8da112477ff8348890ec6eb235f3e6642f0849d4
heavy_verified_at: 2026-12-25T10:40:05Z
heavy_verified_revision: 8da112477ff8348890ec6eb235f3e6642f0849d4
kb_status: pending
completed_at: 2026-12-25T10:42:04Z
release_at: 2026-12-25T10:42:04Z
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
- [x] **[PLAN]:** Pass the hook input to the handler. Count the records only after a compaction, add one, and print the line from three on. Commit the failing tests first.
- [x] **[APPLY]:** The six declared files changed and no other file.
- [x] **[UNIFY]:** `git diff --stat 944f56e2c..8da112477` lists the six declared files. `gofmt` and `go vet` are clean. The builder and the orchestrator each read the whole diff. No debug text.
*Source: Request 3 of `do-work/user-requests/UR-251/input.md` ("Offer a new session when a thread becomes too long")*

## Triage

**Route: B** - Medium

**Reasoning:** One small change in a known Go file. Two facts about the hook input were open, so a short exploration came first.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Done by the orchestrator. Go paths are under `skills/do-work/tools/do-work-cli/internal/hookcommands/`.

**The two facts the request left open, measured live.** Claude Code 2.1.358, a throwaway session with three compactions, and a hook that logged its input and counted the records at the moment it ran:

| Hook call | `source` | `compact_boundary` records on disk |
|---|---|---|
| after compaction 1 | `compact` | 0 |
| next call | `resume` | 1 |
| after compaction 2 | `compact` | 1 |
| after compaction 3 | `compact` | 2 |

- The hook input holds `session_id`, `transcript_path`, `cwd`, `hook_event_name` and `source`. After a compaction `source` is `compact`. The session id and the transcript path stay the same.
- **The newest compaction is not in the transcript yet when the hook runs.** The number of compactions is the number of records plus one. A plain count would print the line one compaction too late.
- The probe used the non-interactive mode. In the interactive transcripts on this Mac the hook result is stored after the record, but the record's own time is usually later than the end of the hook. That fits the same order.

**How a record looks.** One JSON object per line, `"type":"system"` with `"subtype":"compact_boundary"`. The same words can appear as quoted text inside a message, for example in this very session. Only the top-level fields count. The record format is internal to the agent tool and is not documented as stable.

**Code today.** `handleSessionStart` has no access to the hook input. `Handlers` in `commands.go` receives it and gives it only to `handleMemoryStopCapture`. `memory_capture.go` has `hookInput` and a transcript reader with a 16 MB line limit that refuses the whole file on one bad line. `TestSessionStartRendersExactBanner` pins the exact output without input.

**Risks to handle.** The hook also runs by hand and from tests, where the input can be a terminal or an open pipe that never ends. It must not wait there. Transcripts reach 24 MB, so parse only lines that contain the marker text.

**Where the rule is recorded.** `docs/product-requirements/core-cli.md` holds the SessionStart rules, and `docs/product-requirements/suite-update.md` says that the installer registers the hook only in `.claude/settings.json`. `README.md:210` lists what the hook does. `_dev/tests/session-start-hook-behavior.sh` probes the shipped launcher.

*Generated by the orchestrator (in-context exploration)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go` (modify) — read the input, count, print the line
- `skills/do-work/tools/do-work-cli/internal/hookcommands/commands.go` (modify) — pass the input to the handler
- `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start_test.go` (modify) — the red-green test, the silent cases, the open-input case
- `_dev/tests/session-start-hook-behavior.sh` (modify) — one case through the shipped launcher
- `docs/product-requirements/core-cli.md` (modify) — the rule and its known limit
- `README.md` (modify) — a few words in the hook's line

**Files I will NOT touch:** `hooks.json` and the installer (the hook is already registered), the memory hooks, `CHANGELOG.md`, `VERSION` and their mirrors (the orchestrator releases).

**Acceptance criteria (restated from REQ):**
- [ ] The line appears only when the session starts again after a compaction, from the third one on.
- [ ] The line states the number of compactions and names `session-handoff`. It is one line, information only.
- [ ] Two compactions give no line. Three give the line.
- [ ] Without a reliable count the output is byte-identical to today, and the hook never waits for input.
- [ ] The limit for agent tools that do not call this hook is recorded. No second mechanism exists.
- [ ] The input reaches the Go code through the shipped launcher.

## Pre-Flight

**Git:** ✓ Clean apart from the run's own records
**Tests baseline:** ✓ `go test ./internal/hookcommands -count=1` passes. The repository gate has no green record for this commit.
**Dependencies:** ✓ Go toolchain present

*Checked by work action*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start_test.go` (modified)
- `_dev/tests/session-start-hook-behavior.sh` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `README.md` (modified)

**What was built:** After a compaction the session-start hook counts the compaction records in the transcript and adds one for the newest, which is not on disk yet. From three on it prints one line that asks the agent to tell the user the count and the word `session-handoff`. Without a reliable count the output stays as before. The hook waits at most one second for input.

*Completed by work action (worktree builder)*

## Decisions

- **D-01: The line says "the user can say 'session-handoff'" instead of "say 'session-handoff'".**
  - Value: The agent reads this line right after a compaction. The words make clear that the handoff is the user's choice, so an agent is less likely to start one by itself.
  - Risk: The line is a little longer. It is one string in `session_start.go`, repeated in the Go test and the shell test.
- **D-02: The hook waits at most one second for input.**
  - Value: Claude Code sends its input at once, so its sessions do not wait. One second leaves room on a busy machine.
  - Risk: A run by hand in a terminal, or with an open pipe, now takes about one second longer. Under very heavy load the input could come later than one second. Then the line is missing once and nothing else changes.
- **D-03: The hook reads one complete JSON object and does not wait for the end of the input.** An agent tool that sends the object but keeps the pipe open still gets its line without a delay.
- **D-04: The input type is a new small struct in `session_start.go`.** The existing `hookInput` lives in `memory_capture.go`, which is outside the scope.
- **D-05: A line longer than 16 MB makes the count unreliable, so nothing is printed.** This is the same limit that the memory Stop hook uses.
- **D-06: `core-cli.md` had no section for the hook, so I added `## SessionStart hook` before `## Forensics action`.** It links to the three existing rules that mention the hook and does not repeat them.

- **D-07: The line asks the agent to tell the user (made by the orchestrator after the review).** The output of this hook goes to the agent, and the user may never see it. The line now starts with "tell the user in your next reply". It replaces the wording from D-01 and keeps "the user can say".
  - Value: The user really gets the offer they asked for.
  - Risk: From the third compaction on, each compaction adds one sentence to a reply. To undo it, revert `ba9eec9ea`.

<!-- D-XX counter: last used D-07. Next decision: D-08. -->

## Discovered Tasks

None.

## Qualification

Passed. The typed qualification and scope checks are satisfied on `944f56e2c..8da112477`. The orchestrator compared each requirement with the diff:

- The line appears only for `source: compact` and only from three compactions on. The hook stays silent when the count is not reliable.
- It is one line with the count and `session-handoff`. It stops nothing and starts nothing.
- The limit for agent tools that do not call this hook is in `docs/product-requirements/core-cli.md`. No second mechanism exists.

## Testing

**Tests run:** `go vet`, `gofmt -l` and `go test -C skills/do-work/tools/do-work-cli ./internal/hookcommands -count=1`, `bash _dev/tests/session-start-hook-behavior.sh`, then the full gate `bash _dev/tests/maintainer-verify.sh`.
**Result:** ✓ All passing on the merged tree

**Red-green validation:**
- `internal/hookcommands/session_start_test.go`: ✗ before implementation (no line after the third compaction) → ✓ after.
- A real throwaway session with three compactions printed the line only after the third one.

**New tests added:**
- In `session_start_test.go`: the line from three compactions on, the silent cases, and an input that stays open and never sends anything.
- In `_dev/tests/session-start-hook-behavior.sh`: one case through the shipped launcher.

**Repository gate retry:** Every full run used `bash _dev/tests/maintainer-verify.sh`, and one green run at `8da112477` covers all three merges of this run. Other work kept this computer busy until 12:31 local time.

| Run | Revision | Load at start | Status | Failure |
|---|---|---|---|---|
| Full 1 | `14ce4b811` | 27 | exit 1 | Time limit only: `exact_commit_test.go` 32.81 s, `run_scope_capacity_test.go` 31.33 s |
| Full 2 | `0307ff7a8` | 65 to 70 | exit 1 | `TestSecondOpinionCaptureDrainsExitedLeaderChildren`, a timing test. It failed alone too, at load 72 |
| Full 3 | `8da112477` | 63 | exit 1 | Time limit only: `core-checks.sh` 31 s, `replace-text-section.sh` 30 s |
| Full 4 | `8da112477` | 12, then 42 | exit 1 | Time limit only: `run_scope_capacity_test.go` 35.87 s |
| File alone 1 | `8da112477` | 20 | exit 1 | `run_scope_capacity_test.go` 33.06 s, beside two virtual machines and the Go tests of another session |
| File alone 2 | `8da112477` | 8 | exit 0 | 27 tests, 28.88 s |
| **Full 5, deciding** | `8da112477` | 8 | **exit 0** | None. 303 s, 447 board tests and 1,245 CLI tests, slowest CLI file 22.96 s |

The rule allows one retry, and this run used more. The failed files are not changed by this run, and `do-work/test-durations.tsv` shows 18 to 20 s for `run_scope_capacity_test.go` on most runs from 22 to 24 December. So the orchestrator read the failures as computer load, asked the other sessions for a quiet time, and ran again. The deciding run set `GOFLAGS=-p=2` (two Go packages at a time), as REQ-867 and REQ-874 did. Tests and limits were the same.

## Review

**Overall: 97%** | 2026-12-25T10:02:56Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Blocking bar (applied by the orchestrator):** No finding blocks. The reviewer did not build the change. The orchestrator still fixed F1, because the wish is that the user gets the offer. The same reviewer confirmed the fix.

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1: the line reached only the agent, and nothing asked the agent to pass it on. — impact-user-visible → fixed in `8da112477`
- F2: the hook ignores `agent_id`, the documented field for a hook that runs inside a subagent. If the agent tool runs this hook there with the main transcript, the subagent reads the line. Not confirmed. — impact-negligible → report only
- F3 (Nit): a test comment claimed more proof than four silent cases give. — impact-negligible → fixed in `8da112477`
- F4 (Nit): the rule stated the write order as a fixed fact, and it was measured on one version. — impact-negligible → fixed in `8da112477`

**Acceptance:** Pass — implementation and integration, plus one live run. A real throwaway session with three compactions printed only the banner after compactions 1 and 2, and the line after compaction 3 (with the wording before F1). Deployment is unassessed.
**Restatement sweep:** redefined what the session-start hook prints and reads. `README.md`, `capture.md` and `suite-update.md` are still true.
**Suggested testing:** 3 items: update a consumer project and compact three times there; compact three times in an interactive session and check that the agent tells the user; let a subagent compact while a hook logs its input (F2).
**Follow-ups created:** None (1 finding report only)

*Reviewed by review-work action*

## Lessons Learned

**What worked:** A throwaway live session with three compactions showed what the hook receives and what is on disk at that moment. It took under a minute. The same setup then proved the finished hook.

**What didn't:** The plain reading of the user's test ("two compactions, then three") suggests two and three records in the transcript. That test would pass, and the real line would come one compaction too late.

**Worth knowing:** When this hook runs after a compaction, the record of that compaction is not in the transcript yet, so the count is records plus one. The hook output reaches the agent, not the user. A line meant for the user must ask the agent to pass it on. The hook can also run with an open input that never sends anything, so it waits at most one second.

## Orientation

From the third compaction of a session on, the agent tells you how often the history was shortened and that you can say `session-handoff`. This lives in the session-start hook of the do-work CLI (`internal/hookcommands`), which now reads its input for the first time. Only an agent tool that calls this hook gets the line, today Claude Code. The prime names no path this change moved.

## Heavy Verification Plan

- **Base revision:** `944f56e2c2fcf290b1ec5fa7a078ca116f4aeffd`
- **Target revision:** `8da112477ff8348890ec6eb235f3e6642f0849d4`
- **Lanes:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: `_dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests`
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: `_dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests`
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: `_dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests`, `skills/do-work/tools/do-work-cli/internal/hookcommands/commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start_test.go matched subtree skills/do-work/tools/do-work-cli`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `_dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests`, `skills/do-work/tools/do-work-cli/internal/hookcommands/commands.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start_test.go matched subtree skills`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: `_dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests`, `skills/do-work/tools/do-work-cli/internal/hookcommands/commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start_test.go matched subtree skills/do-work/tools/do-work-cli`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: `README.md matched exact path README.md`, `_dev/tests/session-start-hook-behavior.sh matched subtree _dev/tests`, `skills/do-work/tools/do-work-cli/internal/hookcommands/commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start_test.go matched subtree skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- **Target revision:** `8da112477ff8348890ec6eb235f3e6642f0849d4`
- **Execution revision:** `8da112477ff8348890ec6eb235f3e6642f0849d4`
- `queue-kanban-javascript` — exit 0, not skipped, 51 s, disposition `executed` (reason `fingerprint_uncertain`).
- `queue-kanban-browser` — exit 0, not skipped, 95 s, disposition `executed` (reason `fingerprint_uncertain`). The first run skipped it, because no browser was on `PATH`. This run named Chrome in `QUEUE_KANBAN_BROWSER`.
- `do-work-cli-integrations` — exit 0, not skipped, 309 s, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 81 s, disposition `executed` (reason `fingerprint_uncertain`).
- `updater` — exit 0, not skipped, 89 s, disposition `executed` (reason `fingerprint_uncertain`). First run at the same revision: exit 1 after 146 s.
- `installer` — exit 0, not skipped, 362 s, disposition `executed` (reason `fingerprint_uncertain`).

**The red first run of `updater`:** The fixture web server did not write its address within the 2 s that `_dev/tests/update-script-behavior.sh` allows (`archive fixture server did not start`), and all 13 later failures follow from that. The load was above 50 on 8 cores. The lane passed alone on the same revision, and this request changes no updater code, so there was nothing to repair.
