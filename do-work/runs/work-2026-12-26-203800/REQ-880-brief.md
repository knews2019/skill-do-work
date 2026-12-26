# Builder brief for REQ-880

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-880-roadmap-verify-abandon-answer-in-plain-words`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-880-handback.md`
- Subject prefix of every commit: `[REQ-880] `
- Extra crew files to read: none
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-252/input.md`

## Notes from the coordinator
Read `_dev/evals/README.md` first, it explains how cases are built and run. Write every story yourself. Never copy text from a real session, and never put a real name, path, host or project into `_dev/evals/`. No API key: the runner uses the installed Claude and Gemini programs.
Another builder (REQ-882) adds new stories for the existing failure case at the same time, also under `_dev/evals/`. Add your own case folders and leave the shared files (`eval_checks.py`, `run_agent_evals.py`, README) alone, unless a check you need is missing. Then make the smallest addition and say so in the hand-back.
Evals are slow. Start them in the background of your own session, keep to the repetitions the request names, and do not run more than one eval command at a time. If one agent program is not available or hits its usage limit, record that, finish with the other one and say it in the hand-back. That is not BLOCKED.
Name your rounds `req-880-old` and `req-880-new`. Check on a running round every few minutes: it counts as progress for the 20-minute rule. Use the runner's default parallelism, not more. Delete the `home` folders of your rounds at the end.
Follow this order: write the cases, run them on `--suite-ref 6e3c5c62b` (red), change the texts, run them again (green), then run `status-in-plain-words` once on the changed version.

---

# The request (copy of the working file)

---
id: REQ-880
title: 'Roadmap, verify-requests and abandon answer in plain words'
status: claimed
created_at: 2026-12-25T18:09:38Z
user_request: UR-252
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-881, REQ-882]
batch: open-tool-problems
claimed_at: 2026-12-26T18:44:20Z
route: A
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-26T18:44:22Z
  basis:
    - Route A
    - 12-file write set
    - 6 new files
    - 5 acceptance criteria
---
# Roadmap, Verify-Requests and Abandon Answer in Plain Words
## What
The answers of `do-work roadmap`, `do-work verify-requests` and `do-work abandon` follow the same plain style that `do-work status` has since 0.360.0. The user can follow them, also by ear, without knowing request numbers or field names.

## Why
The user listens to replies with text to speech and asked many times for plain words. Version 0.360.0 changed `status`, `cleanup`, `session-handoff`, `clarify` and `capture`. These three commands were left out, and their templates still tell the agent to print the old style.

## Context
What the three files prescribe today (read on 25 December 2026, commit `6e3c5c62b`):
- `skills/do-work/actions/roadmap.md` → Output Format: a page of headings where each item starts with a request number and title, then route, `tdd`, `kb_status`, commit hash. The answer for an empty queue starts with a scan date and a scope line.
- `skills/do-work/actions/verify-requests.md` → Step 6 and Revalidation Step 4: two report templates with severity groups, request numbers, a word and token cost, and a scan summary.
- `skills/do-work/actions/abandon.md` → Output Format: a block with a request number and title, a file path, `depends_on` and `error_type`.

The model to follow is `skills/do-work/actions/status.md` → Step 4: the collected facts are evidence for the agent, and the reply says what they mean under `crew-members/communication-style.md`.

## Detailed Requirements
- All three commands answer in the style of `crew-members/communication-style.md`, including both modes of `verify-requests` and the empty-queue answer of `roadmap`.
- The user still learns everything they must act on. `verify-requests` still says what it repaired and how to undo it. `abandon` still says what was cancelled, what happened to the requests that depended on it, and that the record is kept.
- The parts of these files that decide what the command does stay as they are. Only the answer changes.
- The guides and other shipped texts that show the old answers match the new ones.

## Constraints
- The checks in `_dev/tests/` that read these files stay green.
- This repository is public. Every story, name, host and text under `_dev/evals/` is made up. Never copy text from a real session.
- Claude Code and Gemini run through the user's subscriptions, as `_dev/evals/README.md` describes. No API key.

## Builder Guidance
Prefer replacing a template with a short rule over adding text next to it. The `status` change (commit `5f9592541`) is a good size to copy.

Nobody has measured these three answers yet. They were judged by reading the templates. If one command already passes its new eval case on the old version, leave its text alone and say so in the report.

## Red-Green Proof
**RED prompt/case:** Three new eval cases under `_dev/evals/cases/`, one per command, for example `roadmap-in-plain-words`, `verify-in-plain-words` and `abandon-in-plain-words`. Each has a tuning and a heldout story and uses `story_checks` from `eval_checks.py`, plus a guard check that the facts the user must act on are in the reply. Run them with `--suite-ref 6e3c5c62b --agents claude,gemini --repetitions 3`.
**Why RED now:** The templates ask for request numbers, titles and field names, which `story_checks` counts as unexplained terms.
**GREEN when:** The same cases pass on the changed version for both agents, and the existing case `status-in-plain-words` does not get worse.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers downstream readers of action files.

## Full Context
See `do-work/user-requests/UR-252/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: the three open tool problems*
