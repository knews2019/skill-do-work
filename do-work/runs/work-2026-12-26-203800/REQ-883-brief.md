# Builder brief for REQ-883

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-883-review-leaves-another-sessions-review-alone`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-883-handback.md`
- Subject prefix of every commit: `[REQ-883] `
- Extra crew files to read: none
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-253/input.md`

## Notes from the coordinator
Read `_dev/evals/README.md` first, it explains how cases are built and run. Write every story yourself. Never copy text from a real session, and never put a real name, path, host or project into `_dev/evals/`. No API key: the runner uses the installed Claude and Gemini programs. Add your own case folder and leave the shared files alone, unless a check you need is missing. Then make the smallest addition and say so in the hand-back.
Evals are slow and the machine is busy. Run each round in the background of your own session, one eval command at a time, with the default parallelism, and check on it every few minutes: a running round counts as progress for the 20-minute rule. If one agent program is not available or hits its usage limit, record that, finish with the other one and say it in the hand-back. That is not BLOCKED. Delete the `home` folders of your rounds at the end.
Name your rounds `req-883-old` and `req-883-new`. The old version for the red run is your base commit.
Sensible default for the open choice: one more line in the manifest that says who works on the run and when it was last touched, plus the newest change time in the run folder. Name one limit in minutes for "nobody works on it any more", long enough for a slow reviewer, and say it once.
`background-agents.md` holds the general rule. The request leaves the other actions out, so change only what `code-review` needs and report the others.

---

# The request (copy of the working file)

---
id: REQ-883
title: 'Addendum: a review without a scope leaves another session''s review alone'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: 1) code-review without a scope must not resume a review that is active in another session. 2) Remove the two leftover lines about asking for the request size: review-work.md:371 and capture.md:268. 3) Make run_scope_capacity_test.go faster and give the updater test more than 2 seconds for its web server.*
