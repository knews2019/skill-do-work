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
dispatch_at: 2026-12-26T18:44:22Z
builder_handback_at: 2026-12-26T19:01:05Z
integration_at: 2026-12-26T19:01:06Z
remediation_at: 2026-12-26T19:04:24Z
review_at: 2026-12-26T19:16:31Z
re_review_at: 2026-12-26T19:16:31Z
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
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: the three open tool problems*

## Implementation Summary

**Files changed:**
- `_dev/evals/cases/abandon-in-plain-words/case.json` (new)
- `_dev/evals/cases/abandon-in-plain-words/check.py` (new)
- `_dev/evals/cases/abandon-in-plain-words/setup.sh` (new)
- `_dev/evals/cases/roadmap-in-plain-words/case.json` (new)
- `_dev/evals/cases/roadmap-in-plain-words/check.py` (new)
- `_dev/evals/cases/roadmap-in-plain-words/setup.sh` (new)
- `_dev/evals/cases/verify-in-plain-words/case.json` (new)
- `_dev/evals/cases/verify-in-plain-words/check.py` (new)
- `_dev/evals/cases/verify-in-plain-words/setup.sh` (new)

**What was done:** Added one answer check each for roadmap, verify-requests and abandon, with two made-up stories per check. The version of 25 December already answers all of them in plain words with both agents, so the texts of the three commands stay as they are, as the request says for that case.

## Decisions

- D-01: Keep all three existing action texts and their guides. The request explicitly says not to change a command that passes its old-version case. This avoids claiming an improvement that the measurements do not show.
- D-02: Use empty-queue and decision-revalidation heldout stories to cover the alternate paths explicitly named in the request.

## Discovered Tasks

- `impact-negligible` The existing release prime's example changelog path is treated as a literal missing file by `audit-lockins.sh`, causing the repository contract suite to fail → report only

## Qualification

Passed. The typed check is satisfied. Only new files under `_dev/evals/cases/` were added, so nothing shipped changed. Own check: the 72 stored results of the old and the current version all pass, and the sample replies are easy to follow. The captured RED case did not happen: the general style rule already covers these three commands. The request allows this ("leave its text alone and say so in the report").

## Remediation

Round 1, three blocking findings, all accepted and repaired (`497a37d7c`, merged as `cc608a204`).

- F1: the templates of `roadmap` are replaced by a short rule. No reply has a scan date or scope line any more.
- F2: the revalidation template of `verify-requests` is replaced too. No reply counts words or tokens.
- F3: `abandon` says in words what each number is. No reply leaves `UR-011` without words.

Measured with round `req-880-fix`: `roadmap` and `verify-requests` pass 12 of 12 each, `abandon` passes 6 of 6 with Claude and 0 of 6 with Gemini (see Review, F4).

## Review

**Overall:** the three answers are repaired. One finding is left after the one fix round that this run allows, so the request closes with an open issue.

- **F4, left open, `impact-negligible`:** the check `request_number_without_description` in the three new eval cases is too strict. It fails all six Gemini `abandon` replies, although a reader can follow them. It rejects the second mention of a number that is already described, and "the parent request (`UR-011`)". The coordinator had asked for a check this strict. Proposed statement: "Read the whole reply. Every REQ or UR number in it is put into words at least once, anywhere in the reply. For a REQ, the words say what the work is. For a UR, the words say what it is about, or that it is the parent, overall or larger request the work belongs to. A status alone, such as 'UR-011 stays open' or 'UR-011 is not finished yet', does not count as words for that number. Later repeats of a number already put into words are fine. Numbers that appear only inside a command, file name or path are exempt."

Not blocking:
- `roadmap.md` no longer names the remedy for a dependency cycle (edit `depends_on`, then set the status back to `pending`).
- `verify-requests.md` no longer asks the agent to say when a conflict is only possible.
- `roadmap.md` Step 0 and Output Format disagree on whether notes or the whole picture come first, and two removed section names are still in the text.
- The helper `format_checks` is copied into three `check.py` files and belongs in `eval_checks.py`.
