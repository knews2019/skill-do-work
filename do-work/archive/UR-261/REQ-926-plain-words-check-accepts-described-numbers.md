---
id: REQ-926
title: '[impact-negligible] Review fix: the plain-words check accepts a number that is already described'
status: completed
created_at: 2026-12-26T21:31:09Z
user_request: UR-261
addendum_to: REQ-880
domain: general
prime_files: []
write_set: [_dev/evals/eval_checks.py, _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
related: [REQ-922, REQ-923, REQ-924, REQ-925, REQ-927]
batch: run-follow-ups-2026-12-26
claimed_at: 2026-12-26T23:44:13Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-26T23:44:14Z
  basis:
    - trivial short-circuit
dispatch_at: 2026-12-26T23:44:28Z
builder_handback_at: 2026-12-26T23:45:18Z
integration_at: 2026-12-26T23:45:19Z
implementation_at: 2026-12-26T23:45:19Z
qualification_at: 2026-12-26T23:45:43Z
kb_status: skipped
testing_at: 2026-12-27T00:11:55Z
review_at: 2026-12-27T00:11:55Z
commit: dc7ab6688548d163f9b915f039c205588f9d79f1
heavy_verified_at: 2026-12-27T00:15:20Z
heavy_verified_revision: 8706bd79899a811e4539f141e4169c94f786cf1c
completed_at: 2026-12-27T00:15:39Z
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
- [x] **[PLAN]:**
- [x] **[APPLY]:**
- [x] **[UNIFY]:**
*Source: do-work capture the points C2 to C5 in do-work/runs/work-2026-12-26-203800/follow-ups.md*

## Implementation Summary

**Files changed:**
- `_dev/evals/cases/abandon-in-plain-words/check.py` (modified)
- `_dev/evals/cases/roadmap-in-plain-words/check.py` (modified)
- `_dev/evals/cases/verify-in-plain-words/check.py` (modified)
- `_dev/evals/eval_checks.py` (modified)

**What was done:** The three checks accept a description anywhere in the reply and still reject a bare status.

## Decisions

- D-01: Move the three identical functions into the existing shared eval module to keep the wording identical.

## Qualification

Passed on `3b9c6abcdec72899a12cf43b4793dc7a2966b1f4..dc7ab6688548d163f9b915f039c205588f9d79f1`. All three cases call the shared rule. The previous header and cost checks are unchanged.

## Testing

**Tests run:** Regraded a copy of the six Gemini abandon replies in req-880-fix with run_agent_evals.py. Ran a live negative control and checked the exact prompt in all three cases.

**Result:** Passed. The shared gate `bash _dev/tests/maintainer-verify.sh` exited 0 at `8706bd79899a811e4539f141e4169c94f786cf1c`.

**Red-green validation:** The number check failed all six original replies. All six now pass, and “REQ-204 is done” still fails. The shared helper replaces three copies from REQ-880.

**Earlier attempts:** Shared gate at add9551c6 exited 1 on four time limits. All four isolated runs exited 0. At fb616a86d the hook-retry test exited 1 both in the suite and alone. After the repair the test and the full run at d2c2726ff exited 0. The final gate used GOFLAGS=-p=3 with the same limits. REQ-922 has the test names.

**Heavy verification plan:** See the selected lanes and commands below. The first run at add9551c6 returned 1 for a browser skip. With the Chrome path supplied, the browser group returned 0. The final run checks all selected groups again.

## Heavy Verification Plan

- Base revision: `3b9c6abcdec72899a12cf43b4793dc7a2966b1f4`
- Target revision: `dc7ab6688548d163f9b915f039c205588f9d79f1`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 matching path. coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, _dev/evals/eval_checks.py
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 matching path. coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, _dev/evals/eval_checks.py
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 matching path. coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, _dev/evals/eval_checks.py
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 matching path. coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, _dev/evals/eval_checks.py
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 matching path. coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, _dev/evals/eval_checks.py
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 matching path. coverage is uncertain for: _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/verify-in-plain-words/check.py, _dev/evals/eval_checks.py

## Heavy Verification Result

- **Target revision:** `dc7ab6688548d163f9b915f039c205588f9d79f1`
- **Execution revision:** `8706bd79899a811e4539f141e4169c94f786cf1c`
- `queue-kanban-javascript` — exit 0, not skipped, 7 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 59 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 109 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 35 s, disposition `executed`.
- `updater` — exit 0, not skipped, 25 s, disposition `executed`.
- `installer` — exit 0, not skipped, 40 s, disposition `executed`.

## Timing

Observed 2026-12-26T23:44:28Z to 2026-12-26T23:45:18Z: 50s total, 50s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 50s | 1 |

Slowest stage: builder-work / builder worktree build, 50s, outcome success.
