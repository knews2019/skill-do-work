---
id: REQ-926
title: '[impact-negligible] Review fix: the plain-words check accepts a number that is already described'
status: claimed
created_at: 2026-12-26T21:31:09Z
user_request: UR-261
addendum_to: REQ-880
domain: general
prime_files: []
write_set: [_dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
related: [REQ-922, REQ-923, REQ-924, REQ-925, REQ-927]
batch: run-follow-ups-2026-12-26
claimed_at: 2026-12-26T23:44:13Z
---
# Review Fix: The Plain-Words Check Accepts a Number That Is Already Described

## What

The check `request_number_without_description` in three eval cases no longer fails a reply that a reader can follow. This closes finding F4 of REQ-880 (Roadmap, verify-requests and abandon answer in plain words).

## Prior Implementation

REQ-880 is archived in `do-work/archive/UR-252/` and was released in 0.371.2 (`fd1b352bf`). It added the eval cases `roadmap-in-plain-words`, `verify-in-plain-words` and `abandon-in-plain-words` under `_dev/evals/cases/`. Each `check.py` holds the check `request_number_without_description`. In the round `req-880-fix` it failed all six Gemini replies for `abandon`. It rejects the second mention of a number that is already described, and it rejects "the parent request (`UR-011`)". The request closed as `completed-with-issues` for this reason.

## Requirements

- The three cases use the statement that the review proposed: "Read the whole reply. Every REQ or UR number in it is put into words at least once, anywhere in the reply. For a REQ, the words say what the work is. For a UR, the words say what it is about, or that it is the parent, overall or larger request the work belongs to. A status alone, such as 'UR-011 stays open' or 'UR-011 is not finished yet', does not count as words for that number. Later repeats of a number already put into words are fine. Numbers that appear only inside a command, file name or path are exempt."
- A reply with a bare number, for example "REQ-204 is done", still fails.

## Context

- These are maintainer files. No shipped file changes, so this request needs no release.
- The saved replies of the round `req-880-fix` are under `~/.cache/do-work-evals/rounds/` on the machine of that run. They are not in Git. When they are missing, run the cases again.
- Grade a copy of the round. `--regrade` writes into the round that it grades.
- No queued candidate in any UR shares this root cause.

## Red-Green Proof

**RED prompt/case:** `python3 _dev/evals/run_agent_evals.py --regrade` on the saved replies of the round `req-880-fix` for `abandon-in-plain-words`.
**Why RED now:** 0 of 6 Gemini replies pass, all by this one check.
**GREEN when:** The Gemini replies that a reader can follow pass. A reply with a bare number still fails.
**Validation:** Inferred during capture

## Finding Provenance

- **Finding:** point 5 of `do-work/runs/work-2026-12-26-203800/follow-ups.md`, second repair. It is F4 in the Review section of REQ-880.
- **Verbatim claim:** "The evaluation check `request_number_without_description` is too strict (REQ-880, F4)."
- **Verdict:** Accept. The user asked to capture this point.
- **Evidence:** The reviewer of REQ-880 read the six failed replies and found that a reader can follow them.
- **Queue check:** REQ-918 (Capture the chosen Tinka prototype and its exact version) was queued at capture. It does not share this root cause.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*
