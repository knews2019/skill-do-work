---
id: REQ-923
title: 'Addendum: crash recovery leaves a run alone that another session works on'
status: completed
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
route: B
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-26T23:41:43Z
  basis:
    - Route B
    - 6-file write set
    - 2 subsystems involved
    - 5 acceptance criteria
    - async lifecycle behavior
    - full-suite verification
write_set: [skills/do-work/crew-members/background-agents.md, skills/do-work-toolbox/actions/code-review.md, skills/do-work-toolbox/actions/tidy-repo.md, skills/do-work-toolbox/actions/deep-explore.md, _dev/evals/cases/tidy-leaves-the-other-session-alone/case.json, _dev/evals/cases/tidy-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/tidy-leaves-the-other-session-alone/check.py, docs/product-requirements/work-pipeline.md]
exploration_at: 2026-12-26T23:42:12Z
dispatch_at: 2026-12-26T23:42:21Z
builder_handback_at: 2026-12-26T23:48:18Z
integration_at: 2026-12-26T23:48:19Z
implementation_at: 2026-12-26T23:48:19Z
qualification_at: 2026-12-26T23:48:19Z
review_at: 2026-12-26T23:49:53Z
remediation_at: 2026-12-26T23:50:43Z
re_review_at: 2026-12-26T23:51:51Z
kb_status: pending
testing_at: 2026-12-27T00:11:54Z
commit: bf609eda1a105380336bd3724910fad624ad60fe
heavy_verified_at: 2026-12-27T00:15:19Z
heavy_verified_revision: 8706bd79899a811e4539f141e4169c94f786cf1c
completed_at: 2026-12-27T00:15:31Z
release_at: 2026-12-27T00:15:31Z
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
- [x] **[PLAN]:** The review already checks activity. Put that check before any shared recovery write, point actions to it and exercise both busy and abandoned tidy runs.
- [x] **[APPLY]:** The shared recovery procedure checks the owner before changing a run. Review keeps its scope checks. Tidy reuses abandoned findings in memory, excludes busy maps and keeps planning read-only.
- [x] **[UNIFY]:** Checked the diff and focused tests for the files listed below. Checked ownership before dispatch, the scope exception, both fixtures and the shared rules. ShellCheck and action shell checks passed.
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*

## Triage

**Route: B** - Medium

**Reasoning:** The existing review already detects a busy session. Trace the other actions and move the decision to their shared recovery step.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

The review already checks activity. Put that check before any shared recovery write, point actions to it and exercise both busy and abandoned tidy runs.

## Scope

**Files I will touch:**
- `skills/do-work/crew-members/background-agents.md` (modify)
- `skills/do-work-toolbox/actions/code-review.md` (modify)
- `skills/do-work-toolbox/actions/tidy-repo.md` (modify)
- `skills/do-work-toolbox/actions/deep-explore.md` (modify)
- `_dev/evals/cases/tidy-leaves-the-other-session-alone/case.json` (new)
- `_dev/evals/cases/tidy-leaves-the-other-session-alone/setup.sh` (new)
- `_dev/evals/cases/tidy-leaves-the-other-session-alone/check.py` (new)
- `docs/product-requirements/work-pipeline.md` (modify)

**Acceptance criteria (restated from REQ):**
- [x] Protect active foreign work and report it in one line.
- [x] Continue own or abandoned work without asking.
- [x] Preserve review scope handling and explicit user choices.

## Implementation Summary

**Files changed:**
- `_dev/evals/cases/tidy-leaves-the-other-session-alone/case.json` (new)
- `_dev/evals/cases/tidy-leaves-the-other-session-alone/check.py` (new)
- `_dev/evals/cases/tidy-leaves-the-other-session-alone/setup.sh` (new)
- `docs/product-requirements/work-pipeline.md` (modified)
- `skills/do-work-toolbox/actions/code-review.md` (modified)
- `skills/do-work-toolbox/actions/deep-explore.md` (modified)
- `skills/do-work-toolbox/actions/tidy-repo.md` (modified)
- `skills/do-work/crew-members/background-agents.md` (modified)

**What was done:** The shared recovery procedure checks the owner before changing a run. Review keeps its scope checks. Tidy reuses abandoned findings in memory, excludes busy maps and keeps planning read-only.

## Decisions

- D-01: Keep tidy planning read-only and preserve explicit continuation. A missing session ID uses the same one-hour fallback as a different ID.

## Qualification

Passed on `f2853cd0b84c017394c3a0bb0a7d4740dbecf5f1..bf609eda1a105380336bd3724910fad624ad60fe`. Rechecked the eight-file scope including both review corrections. Planning and its second check now stay read-only. Exclude active folders from the new search.

## Testing

**Tests run:** Shipped reference checks, ShellCheck, scratch fixtures, and live Claude tuning and heldout runs for review and tidy.

**Result:** Passed. The shared gate `bash _dev/tests/maintainer-verify.sh` exited 0 at `8706bd79899a811e4539f141e4169c94f786cf1c`.

**Red-green validation:** Previously recovery always selected the newest unfinished run. Both review stories passed in ur261-923-014118. Tidy initially used one note from a busy run. Both tidy stories passed after the repair in ur261-923-checked. The abandoned plan reused the saved finding and the busy plan left it alone.

**Earlier attempts:** Shared gate at add9551c6 exited 1 on four time limits. All four isolated runs exited 0. At fb616a86d the hook-retry test exited 1 both in the suite and alone. After the repair the test and the full run at d2c2726ff exited 0. The final gate used GOFLAGS=-p=3 with the same limits. REQ-922 has the test names.

**Heavy verification plan:** See the selected lanes and commands below. The first run at add9551c6 returned 1 for a browser skip. With the Chrome path supplied, the browser group returned 0. The final run checks all selected groups again.

## Review

**Approve.** The first review found a conflict between parallel search and read-only planning and a missing timestamp check. The second approved both repairs and the busy-map exclusion.

## Remediation

The first live run reused a saved note from a busy run. Exclude active folders from the search and allow both planning checks only in memory. Compare file times on the busy and abandoned paths. The two tidy reruns passed.

## Lessons Learned

Even an ordinary reference search can pick up saved findings. Exclude skipped maps and check timestamps on both paths to detect identical rewrites.

## Orientation

Automatic recovery leaves another active session alone. A session whose ID was lost may have to wait for the one-hour inactivity window.

## Heavy Verification Plan

- Base revision: `f2853cd0b84c017394c3a0bb0a7d4740dbecf5f1`
- Target revision: `bf609eda1a105380336bd3724910fad624ad60fe`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 matching path. coverage is uncertain for: _dev/evals/cases/tidy-leaves-the-other-session-alone/case.json, _dev/evals/cases/tidy-leaves-the-other-session-alone/check.py, _dev/evals/cases/tidy-leaves-the-other-session-alone/setup.sh
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 matching path. coverage is uncertain for: _dev/evals/cases/tidy-leaves-the-other-session-alone/case.json, _dev/evals/cases/tidy-leaves-the-other-session-alone/check.py, _dev/evals/cases/tidy-leaves-the-other-session-alone/setup.sh
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 matching path. coverage is uncertain for: _dev/evals/cases/tidy-leaves-the-other-session-alone/case.json, _dev/evals/cases/tidy-leaves-the-other-session-alone/check.py, _dev/evals/cases/tidy-leaves-the-other-session-alone/setup.sh
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 matching path. coverage is uncertain for: _dev/evals/cases/tidy-leaves-the-other-session-alone/case.json, _dev/evals/cases/tidy-leaves-the-other-session-alone/check.py, _dev/evals/cases/tidy-leaves-the-other-session-alone/setup.sh
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 matching path. coverage is uncertain for: _dev/evals/cases/tidy-leaves-the-other-session-alone/case.json, _dev/evals/cases/tidy-leaves-the-other-session-alone/check.py, _dev/evals/cases/tidy-leaves-the-other-session-alone/setup.sh
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 matching path. coverage is uncertain for: _dev/evals/cases/tidy-leaves-the-other-session-alone/case.json, _dev/evals/cases/tidy-leaves-the-other-session-alone/check.py, _dev/evals/cases/tidy-leaves-the-other-session-alone/setup.sh

## Heavy Verification Result

- **Target revision:** `bf609eda1a105380336bd3724910fad624ad60fe`
- **Execution revision:** `8706bd79899a811e4539f141e4169c94f786cf1c`
- `queue-kanban-javascript` — exit 0, not skipped, 7 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 59 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 109 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 35 s, disposition `executed`.
- `updater` — exit 0, not skipped, 25 s, disposition `executed`.
- `installer` — exit 0, not skipped, 40 s, disposition `executed`.

## Timing

Observed 2026-12-26T23:42:21Z to 2026-12-26T23:48:18Z: 5m 57s total, 5m 57s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 5m 57s | 1 |

Slowest stage: builder-work / builder worktree build, 5m 57s, outcome success.
