# Builder brief for REQ-879 (a session-start line that suggests a handoff from the third compaction)

You are the builder for one request of the do-work skill suite. The orchestrator claimed the request, explored the code and declared the scope. You implement it on your own branch and hand that branch back. You do not merge.

"Compaction" means that the agent tool shortens the history of a long session and goes on in the same session.

## Where you work

- Worktree (your only place to edit): `/Users/t2/2code/skill-do-work2-worktrees/worktree-agent-REQ-879-session-start-line-from-third-compaction`
- Branch (already checked out there): `worktree-agent-REQ-879-session-start-line-from-third-compaction`
- Hand-back file (the only main-tree path you may write): `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-25-092740/REQ-879-handback.md`
- Never write anywhere else under `/Users/t2/2code/skill-do-work2`. Never read or write any `do-work/` path inside the worktree: it is a stale copy. The request text you need is in this brief.
- Never read or edit anything under `~/.claude/`. The facts you need from there are in `## Exploration`.

## Read before you edit (paths inside the worktree)

1. Crew rules in `skills/do-work/crew-members/`: `coding-guardrails.md`, `shared-principles.md`, `communication-style.md`, `testing.md`, `go-style.md`, and `backend.md` if it exists.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`. In `lessons-do-work-cli.md` beside it, only the bullets tagged `interruptible-blocking-io` and any bullet that names `session-start`.
3. `CLAUDE.md` at the worktree root: keep it simple, focused tests only, two-word names for anything with reach.

## What to build

1. Pass the hook input to `handleSessionStart`, in the way `Handlers` already does for the memory Stop hook.
2. Only when `source` is `compact` and `transcript_path` names a readable file: count the top-level `compact_boundary` records and add one for the compaction that has just happened. Say in a short comment why the one is added, with the measured fact.
3. From three on, print one line at the end of the hook output. It states the count and names `session-handoff`. Suggested text: `do-work: this session has been shortened 3 times. To continue in a fresh session, say 'session-handoff'.` Better wording is fine. The other lines of this hook start with `do-work: `.
4. In every other case the output stays byte-identical to today: no input, bad JSON, another `source`, no path, an unreadable file, fewer than three.
5. The hook must never wait for input that does not come. A terminal or an open pipe with no data must not hold up the session start. One small mechanism that covers both is enough. Do not add options or settings.
6. Read the transcript line by line. A line that is not valid JSON must not count, and quoted marker text inside a message must not count. If a line is too long for the reader or the read fails, the count is not reliable: print nothing.
7. Never print or log anything else from the input or the transcript.

Write the rule once in `docs/product-requirements/core-cli.md` beside the other SessionStart rules, in the same Rule / Reason / Proof shape. Include the known limit: only an agent tool that calls this hook and sends these fields gets the line, today Claude Code. Add a few words to the hook's line in `README.md`.

## Tests

- **Test first.** Write the failing Go test first, run it and keep the failure output. The target is `## Red-Green Proof`: a session with two compactions gives no line, a session with three gives one line with the count and `session-handoff`. Build the fixture as the disk really looks when the hook runs: one record less than the number of compactions.
- One table test is enough for the silent cases, including quoted marker text and `source: resume`. One test proves that open input without data does not hold the hook up.
- Add one case to `_dev/tests/session-start-hook-behavior.sh` that sends the input through the shipped launcher, so that the input really reaches the Go code in an install.
- No sleeps longer than needed. Each test file must stay far below 30 seconds.

## House rules

- **Stay inside the declared scope.** Any other file: stop and report it in the hand-back instead of writing it.
- **Do not touch** `CHANGELOG.md`, `VERSION` or any version mirror (the orchestrator writes the release).
- Shipped files under `skills/` never cite `CLAUDE.md`, `AGENTS.md` or `_dev/`.
- Do not start a handoff, add a second hook, or add a mechanism for other agent tools.
- Decisions the request does not dictate are recorded as `D-01`, `D-02`, … A choice the user would feel also gets a `Value:` and a `Risk:` line.
- Three failed attempts on one problem: stop and report. Nothing moves for 20 minutes: stop and report what blocked it.
- The machine is busy. Run only the checks below, and no full test suite.

## Commits

- Commit on your branch only, by exact path. Never `git add -A`, never `git commit -a`, never push.
- Every subject starts with `[REQ-879] `. Commit the failing tests first, alone, then the code.
- End each message with: `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`

## Checks before you hand back (from the worktree root)

1. `gofmt -l skills/do-work/tools/do-work-cli/internal/hookcommands` prints nothing, and `go vet -C skills/do-work/tools/do-work-cli ./internal/hookcommands ./cmd/do-work-cli` passes.
2. `go test -C skills/do-work/tools/do-work-cli ./internal/hookcommands -count=1`
3. `bash _dev/tests/session-start-hook-behavior.sh`
4. By hand: run `bash skills/do-work/hooks/session-start.sh` once with a prepared input of three compactions, once with `< /dev/null`, and once with an open pipe that sends nothing (`sleep 20 | bash …`). Report the output and the time of each.
5. `git status --short` is clean and `git diff --stat aa17e5161..HEAD` lists only scope files.

## Hand-back file

Write the full hand-back to the absolute path above and return only a short status. Use these headings: `# REQ-879 hand-back` (branch, commits), `## File Manifest`, `## P-A-U` (`PLAN:`, `APPLY:`, `UNIFY:`), `## Red-Green Evidence` (each test, its failure line before and its pass after), `## Decisions`, `## Discovered Tasks` (or "None"), `## Hand Checks`, `## Lesson Evidence`, `## Integration Seams` (or "None").

---

# The request (copy of the working file; the orchestrator's sections included)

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
