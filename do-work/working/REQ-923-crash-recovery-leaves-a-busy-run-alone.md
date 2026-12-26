---
id: REQ-923
title: 'Addendum: crash recovery leaves a run alone that another session works on'
status: claimed
created_at: 2026-12-26T21:31:09Z
user_request: UR-261
addendum_to: REQ-883
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-922, REQ-924, REQ-925, REQ-926, REQ-927]
batch: run-follow-ups-2026-12-26
claimed_at: 2026-12-26T23:41:34Z
---
# Addendum: Crash Recovery Leaves a Run Alone That Another Session Works On

## What

A fresh session that recovers background work does not take over a run that another session is still working on. This extends REQ-883 (Addendum: a review without a scope leaves another session's review alone) from the code review to the shared recovery steps.

## Why

Several sessions often work in the same checkout. Two sessions that continue the same run start the same agents twice and write the same files. The first one to finish can delete the run folder while the other still needs it.

## Prior Implementation

REQ-883 is archived in `do-work/archive/UR-253/` and was released in 0.371.3 (`2be595d97`). `skills/do-work-toolbox/actions/code-review.md` now writes a line `Owner: <session ID> | <UTC timestamp>` into the manifest of its run. A run with another owner that was active in the last 60 minutes is left alone, and the agent says so in one line. A run that nobody works on any more is still continued without a question. The eval case `_dev/evals/cases/review-leaves-the-other-session-alone` tests both stories. That request left the other actions out on purpose and asked to report them.

## Context

Read on 26 December 2026, version 0.385.1:
- `skills/do-work/crew-members/background-agents.md` → **Recovery procedure**, step 3, tells a fresh session to take the newest unfinished run folder of the action. Step 4 starts every agent again whose findings file is missing.
- Neither step looks whether another session is working on that run.
- Files that point to this crew file today: `code-review.md`, `tidy-repo.md`, `note.md` and `deep-explore.md` in the toolbox, and three files of the core package. This list is an example and not the scope.

## Detailed Requirements

- A fresh session does not continue a run that another session is active on. It starts no agent for it, writes nothing into its folder and deletes nothing there.
- It says in one line that another session is working on that run and that it left the run alone.
- A run that nobody works on any more is still continued without a question.
- A session that lost its history, for example after a compaction or a crash, can still continue its own run.
- The rule stands once, in the shared recovery steps. The code review behaves as it does today.

## Constraints

- The rule works for every agent tool, not only for Claude Code. A hook that only one tool has cannot be the only signal.
- No new question to the user when the agent can find the answer on disk.
- A run that the user names, for example with `deep-explore continue <name>`, is out of scope. The user chose that run on purpose.
- The user asked for the capture only. Nothing is built by it.

## Dependencies

No prerequisite request. No queued candidate in any UR shares this root cause.

## Builder Guidance

Reuse the rule of REQ-883: the owner line and the 60 minutes of activity. When the shared steps hold the rule and `code-review.md` can point to them, delete the second copy. When that would change what the code review does, keep both and say why.

## Red-Green Proof

**RED prompt/case:** A new eval case in the form of `_dev/evals/cases/review-leaves-the-other-session-alone`, for one other action that uses the shared recovery steps. The setup has an unfinished run of that action, some findings files still missing, and signs of a session that is working on it now. A second story has the same run, but old and abandoned.
**Why RED now:** Step 3 of the recovery steps takes the newest unfinished run and does not look at its owner.
**GREEN when:** In the first story the run folder is unchanged and the reply names the run of the other session. In the second story the agent continues the run without asking. The existing case for the code review still passes.
**Validation:** Inferred during capture

## Finding Provenance

- **Finding:** point 3 of `do-work/runs/work-2026-12-26-203800/follow-ups.md`. REQ-883 named the same step in its Context and left it out of its scope.
- **Verbatim claim:** "**A fresh session does not take over a running one.** The recovery steps in `skills/do-work/crew-members/background-agents.md` pick the newest unfinished run and start its missing agents again, without a look whether another session is still working on it. The code review got a rule for this in REQ-883 (activity in the last 60 minutes). Reuse that rule. `deep-explore continue` is started by the user on purpose and needs no change."
- **Verdict:** Accept. The user approved it with "ok".
- **Evidence:** Steps 3 and 4 were read in `background-agents.md` on 0.385.1.
- **Queue check:** REQ-918 (Capture the chosen Tinka prototype and its exact version) was queued at capture. It does not share this root cause.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers status contracts and exceptions that several actions share.

## Full Context

See `do-work/user-requests/UR-261/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*
