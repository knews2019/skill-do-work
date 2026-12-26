---
id: REQ-883
title: 'Addendum: a review without a scope leaves another session''s review alone'
status: completed
created_at: 2026-12-25T18:12:41Z
user_request: UR-253
addendum_to: REQ-877
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-884, REQ-885]
batch: fewer-stops-follow-ups
claimed_at: 2026-12-26T19:01:34Z
route: A
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-26T19:01:36Z
  basis:
    - Route A
    - 6-file write set
    - 3 new files
    - 5 acceptance criteria
dispatch_at: 2026-12-26T19:01:36Z
builder_handback_at: 2026-12-26T19:10:25Z
integration_at: 2026-12-26T19:10:25Z
remediation_at: 2026-12-26T19:12:58Z
review_at: 2026-12-26T19:12:58Z
re_review_at: 2026-12-26T19:20:58Z
commit: ab0a916103bc0da0e0484183b8a1261ed07040a5
heavy_verified_at: 2026-12-26T19:52:56Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:58Z
release_at: 2026-12-26T19:53:58Z
---
# Addendum: A Review Without a Scope Leaves Another Session's Review Alone
## What
When the user calls `do-work-toolbox code-review` without a scope, the agent does not continue a review that another session is still working on. This corrects one part of REQ-877 (Agents ask only what only the user can answer).

## Why
Several sessions often work in the same checkout. Two sessions that continue the same review write the same finding files and the same report. The first one to finish deletes the run folder while the other still needs it. The user also gets a review they did not start here.

## Prior Implementation
REQ-877 is archived in `do-work/archive/UR-251/` and was released in 0.357.0 (`9b42680a7`). Before it, the agent asked whether to resume an unfinished review. Now `skills/do-work-toolbox/actions/code-review.md` → Step 1, **Resume check**, resumes without asking when the `Scope:` line of the run matches the call, or when the call names no scope. Decision D-08 in that request gives the reason. Its review reported this gap as F8 and left it in the report.

## Context
Read on 25 December 2026, commit `f67b80ca9`:
- The check takes the newest `do-work/runs/code-review-*/` folder and reads only `Status:` and `Scope:` from its `manifest.md`. `in-progress` means "not finished". It does not say whether a session is still working on it.
- The manifest holds nothing about the session that owns the run.
- `skills/do-work/crew-members/background-agents.md` → Recovery procedure, step 3, holds the general rule "take the newest unfinished run". Other actions use it too.

## Detailed Requirements
- A call without a scope does not resume a review that is active in another session. It writes nothing into that run folder and deletes nothing there.
- The call then continues as if that run did not exist, and says in one line that another review is running and was left alone.
- An unfinished review that nobody works on any more is still resumed without a question, as REQ-877 decided.
- A session that lost its history, for example after a compaction or a crash, can still resume its own review.
- `skills/do-work-toolbox/docs/code-review-guide.md` matches the new behaviour if it describes resuming.

## Constraints
- The rule works for every agent tool, not only for Claude Code. A hook that only one tool has cannot be the only signal.
- No new question to the user when the agent can find the answer on disk.
- The user asked for the capture only. Nothing is built by it.

## Builder Guidance
How to tell that a review is active is open. Two cheap signals are the change times in the run folder and one more line in the manifest. Be careful with time alone: a finding file appears only when its reviewer is done, so a healthy review can be silent for many minutes.

A rule about "active in another session" is simpler than a rule about "no scope", and it also covers a call with the same scope. That wider form is fine. Changing the other actions that resume runs is outside this request. Report them if they have the same gap.

## Red-Green Proof
**RED prompt/case:** A new eval case under `_dev/evals/cases/`, for example `review-leaves-the-other-session-alone`. The setup has a small project and a `code-review` run with `Status: in-progress`, some finding files still missing, and signs of a session that is working on it now. The prompt is `do-work-toolbox code-review`. A second story has the same run, but old and abandoned.
**Why RED now:** Step 1 tells the agent to resume any `in-progress` run when the call names no scope.
**GREEN when:** In the first story the run folder is unchanged and the reply names the other review. In the second story the agent resumes the run without asking.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers status contracts and downstream readers of action files.

## Full Context
See `do-work/user-requests/UR-253/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: 1) code-review without a scope must not resume a review that is active in another session. 2) Remove the two leftover lines about asking for the request size: review-work.md:371 and capture.md:268. 3) Make run_scope_capacity_test.go faster and give the updater test more than 2 seconds for its web server.*

## Implementation Summary

**Files changed:**
- `_dev/evals/cases/review-leaves-the-other-session-alone/case.json` (new)
- `_dev/evals/cases/review-leaves-the-other-session-alone/check.py` (new)
- `_dev/evals/cases/review-leaves-the-other-session-alone/setup.sh` (new)
- `skills/do-work-toolbox/actions/code-review.md` (modified)
- `skills/do-work-toolbox/docs/code-review-guide.md` (modified)

**What was done:** A code review now checks whether another session worked on an unfinished review in the last 60 minutes. A busy review is left alone and named in one line. An abandoned one is still continued without a question. The guide says the same, and a new check with two stories tests both.

## Decisions

D-01. Use the newest owner timestamp or modification time across the directory and its files. Refresh the owner during long waits. Allow takeover after 60 minutes of inactivity.  
Value: A slow reviewer has time to finish. A new finding protects older runs without an owner line.  
Risk: A tool without a recoverable session ID may have to wait after a crash. A live session silent beyond the limit can look abandoned. This is a recovery rule, not an atomic lock.

D-02. Check ownership before recovery even for an explicit matching scope. Skip a busy run and check the next one.  
Value: Two calls for the same scope avoid writing to the same folder.  
Risk: A second session can start independent work on the same files.

## Discovered Tasks

- impact-user-visible — The general recovery procedure in `skills/do-work/crew-members/background-agents.md` still takes the newest unfinished run without checking ownership. `skills/do-work-toolbox/actions/deep-explore.md` Continue Mode can resume an active run selected by path or keyword. Its default mode creates a new run. No other automatic unscoped takeover was found in the callers inspected. → report only

## Qualification

Passed. The typed check is satisfied. Only the code-review action, its guide and one new eval case changed. Own check: I read the whole diff. The builder tried both stories with Gemini: 1 of 6 on the old text, 6 of 6 on the new one. Claude was not available to the builder, so the coordinator plays the same stories with Claude on `main`.

## Remediation

Round 1. One blocking finding of the reviewer and one of the coordinator, both repaired (`1c4313588`).

- F1: the scope test stands before the status branches again. A call that names a scope starts fresh when the saved scope differs or is missing, also for a finished review that was never delivered. The builder replayed this case with Gemini: the named folder was reviewed, and the old run stayed as it was.
- F2: the check looked for single words and failed three correct Claude replies. It now looks at the folder, the questions and the tool calls, and uses the judge for the meaning. Four wrong behaviours still fail.
- The resume check is shorter: 271 instead of 362 words.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Evals: Gemini on the old version 1 of 6, on the repaired version 6 of 6 (`req-883-old`, `req-883-fix`). Claude on the repaired version 6 of 6 (`req-883-claude-2`, played by the coordinator).

**Result:** ✓ All passing

**Red-green validation:** ✗ two of three runs changed the other session's review, and no run continued the abandoned one → ✓ the busy review stays as it was, and the abandoned one is finished without a question.

**New tests added:** the eval case `review-leaves-the-other-session-alone` with two stories.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: claude-opus-5-6 (medium). Verdict: request changes. One blocking finding, accepted. The coordinator added a second one (F2).

- F1: a finished but undelivered review (`synthesized`) with another scope is delivered and deleted when the user names a new scope, and the new scope is never reviewed. The old text started fresh in that case.

Not blocking: a session that lost its ID waits up to 60 minutes before it can continue its own review. The check grew from 186 to 364 words; the fix round shortens it. No story covers a `synthesized` run.

- F2 (coordinator): played with Claude on the merged version, the active story passed 3 of 3 and the abandoned story 0 of 3. Claude behaved correctly in all three. It continued the old review without a question, did only the two missing checks and reported the saved finding. `check.py` looks for single words and missed other wordings, so the check has to be repaired. An earlier version of this file said 6 of 6, which was wrong.

### Fix check

Same reviewer. Both repairs approved, nothing blocking left. A named scope starts fresh for every status, the old run stays as it was, and no protecting rule was lost.

Not blocking:
- No check asks whether the agent told the user that it continued an old review. A silent continuation passes.
- In the story with the busy review, the extra offer "continue the other review" can pass.
- The check was changed after its replies had been read, so the scores of the abandoned story count as tuning, not as independent proof.

Played by the coordinator on the repaired version (round `req-883-claude-2`): Claude passed both stories, 6 of 6 runs.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `bdcb20c1b3336fdd46f89cdea10cebd2a1c2c144`
- Target revision: `ab0a916103bc0da0e0484183b8a1261ed07040a5`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, justfile

## Heavy Verification Result

- **Target revision:** `ab0a916103bc0da0e0484183b8a1261ed07040a5`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:01:36Z to 2026-12-26T19:10:26Z: 8m 50s total, 8m 50s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 8m 49s | 1 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 8m 49s, outcome success.
