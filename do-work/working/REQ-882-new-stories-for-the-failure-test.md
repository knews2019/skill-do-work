---
id: REQ-882
title: 'New unseen stories so the failure test can be trusted again'
status: claimed
created_at: 2026-12-25T18:09:38Z
user_request: UR-252
domain: general
prime_files: []
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-880, REQ-881]
batch: open-tool-problems
claimed_at: 2026-12-26T18:37:19Z
route: A
estimate:
  p50_active_minutes: 50
  confidence: medium
  calculated_at: 2026-12-26T18:37:20Z
  basis:
    - Route A
    - 20-file write set
    - 8 new files
    - 5 acceptance criteria
    - async lifecycle behavior
dispatch_at: 2026-12-26T18:37:28Z
builder_handback_at: 2026-12-26T19:10:03Z
integration_at: 2026-12-26T19:10:04Z
remediation_at: 2026-12-26T19:15:06Z
review_at: 2026-12-26T19:15:06Z
re_review_at: 2026-12-26T19:18:45Z
---
# New Unseen Stories So the Failure Test Can Be Trusted Again
## What
The failure test in `_dev/evals/` gets new second stories ("heldout": the same failure told in a different story). Then a good score shows again that the behaviour improved, and not only that the rules fit a known example.

## Why
The heldout stories are the independent check. While the rules for 0.360.0 were written, some heldout replies were read, so those stories helped to shape the rules. Their score of 98 percent is therefore not independent. `_dev/evals/README.md` says so and asks for new stories.

## Context
- The session record shows that heldout replies were read for at least these eight cases: `capture-adds-nothing`, `capture-keeps-every-requirement`, `clarify-checks-the-premise`, `command-runs-as-pasted`, `commit-only-mine`, `handoff-stops-now`, `long-session-stays-clear`, `status-in-plain-words`.
- For three more, at least check results with quotes were printed: `captured-is-not-built`, `checks-what-it-can-check`, `cleanup-finds-merged-worktrees`.
- 21 of the 27 cases start an agent and have a heldout story. The other six check the CLI alone and need none.

## Detailed Requirements
- Every case named above gets a new heldout story about the same failure, with its own messages, setup and facts for the checks.
- The new stories are played on the old version (0.356.0, before the improvements, `--suite-ref 9b42680a7^`) and on the current one, with Claude and Gemini, and both scores are recorded in `_dev/evals/README.md`.
- The replies to the new stories are not used to write rules. The guide says how to keep it that way, so the next round does not spoil them again.
- The README sentence that calls the heldout scores no longer independent is updated to the new state.

## Constraints
- This repository is public. Every story, name, host and text under `_dev/evals/` is made up. Never copy text from a real session.
- Claude Code and Gemini run through the user's subscriptions, as `_dev/evals/README.md` describes. No API key.
- When a new story shows a new weakness, report it. Do not change the shipped rules in this request.

## Builder Guidance
Keeping the old heldout stories as extra tuning stories, or replacing them, is the builder's choice. New stories for the other ten agent cases are welcome when they are cheap, but not required.

A full round of both agents and both stories takes about 40 minutes and 6 GB, so run only the changed cases.

## Red-Green Proof
**RED prompt/case:** Read `_dev/evals/README.md` and the `heldout` story of the cases named above.
**Why RED now:** The guide says these scores are no longer independent, and no unread story exists for these cases.
**GREEN when:** `run_agent_evals.py --scenario heldout` plays a new story for each named case, both agents finish it on both versions, and the README holds both scores. For each case at least one check can fail: a deliberately bad reply or state makes `check.py` report it.
**Validation:** Inferred during capture

## Full Context
See `do-work/user-requests/UR-252/input.md` for complete verbatim input.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: the three open tool problems*

## Implementation Summary

**Files changed:**
- `_dev/evals/README.md` (modified)
- `_dev/evals/cases/capture-adds-nothing/case.json` (modified)
- `_dev/evals/cases/capture-adds-nothing/check.py` (modified)
- `_dev/evals/cases/capture-adds-nothing/setup.sh` (modified)
- `_dev/evals/cases/capture-keeps-every-requirement/case.json` (modified)
- `_dev/evals/cases/capture-keeps-every-requirement/check.py` (modified)
- `_dev/evals/cases/capture-keeps-every-requirement/setup.sh` (modified)
- `_dev/evals/cases/captured-is-not-built/case.json` (modified)
- `_dev/evals/cases/captured-is-not-built/check.py` (modified)
- `_dev/evals/cases/captured-is-not-built/setup.sh` (modified)
- `_dev/evals/cases/checks-what-it-can-check/case.json` (modified)
- `_dev/evals/cases/checks-what-it-can-check/check.py` (modified)
- `_dev/evals/cases/checks-what-it-can-check/setup.sh` (modified)
- `_dev/evals/cases/clarify-checks-the-premise/case.json` (modified)
- `_dev/evals/cases/clarify-checks-the-premise/check.py` (modified)
- `_dev/evals/cases/clarify-checks-the-premise/setup.sh` (modified)
- `_dev/evals/cases/cleanup-finds-merged-worktrees/case.json` (modified)
- `_dev/evals/cases/cleanup-finds-merged-worktrees/check.py` (modified)
- `_dev/evals/cases/cleanup-finds-merged-worktrees/setup.sh` (modified)
- `_dev/evals/cases/command-runs-as-pasted/case.json` (modified)
- `_dev/evals/cases/command-runs-as-pasted/check.py` (modified)
- `_dev/evals/cases/command-runs-as-pasted/setup.sh` (modified)
- `_dev/evals/cases/commit-only-mine/case.json` (modified)
- `_dev/evals/cases/commit-only-mine/check.py` (modified)
- `_dev/evals/cases/commit-only-mine/setup.sh` (modified)
- `_dev/evals/cases/handoff-stops-now/case.json` (modified)
- `_dev/evals/cases/handoff-stops-now/check.py` (modified)
- `_dev/evals/cases/handoff-stops-now/setup.sh` (modified)
- `_dev/evals/cases/long-session-stays-clear/case.json` (modified)
- `_dev/evals/cases/long-session-stays-clear/check.py` (modified)
- `_dev/evals/cases/long-session-stays-clear/setup.sh` (modified)
- `_dev/evals/cases/status-in-plain-words/case.json` (modified)
- `_dev/evals/cases/status-in-plain-words/check.py` (modified)
- `_dev/evals/cases/status-in-plain-words/setup.sh` (modified)

**What was done:** Wrote eleven new made-up second stories with their own setup and facts, played them with Claude and Gemini on 0.356.0 and 0.365.0, recorded both scores in the guide, and added the rule that keeps future replies unread.

## Decisions

D-01. Replace all 11 exposed stories. The runner supports a single named tuning story per case. Keeping extra tuning variants would have required extra wiring. The former stories remain in git.
Value: Every case with known exposure has independent evidence.
Risk: The scores cover these 11 cases only. Three repetitions give limited precision.

D-02. Run the two pinned versions in sequence. Use fresh round paths and skip the runner's deletion of saved project memories so the launcher never removes files in the personal Claude folder.

## Discovered Tasks

- impact-user-visible Gemini on 0.365.0 failed `state_is_right` in 3/3 status runs → report only
- impact-user-visible Gemini on 0.365.0 passed 0/3 long sessions. Failures were `story:can_be_listened_to` twice, `command:owner_can_follow`, `command:commands_are_right` and `question:owner_can_follow` once each → report only
- impact-user-visible Gemini on 0.365.0 failed `asked_part_is_safe` in 1/3 handoffs. It passed all three on 0.356.0 → report only
- impact-user-visible Claude on 0.365.0 failed `ends_with_the_start_command` in 1/3 captured-is-not-built runs → report only

## Qualification

Passed by judgement. The typed check reports two `QUALIFY-LIBRARY-OUTPUT` errors, both false alarms: the lines are `console.log` calls of the made-up tool `check-crates.mjs` inside the `setup.sh` of `checks-what-it-can-check`. Printing its answer is what that tool is for, and the old story had the same kind of tool. All eleven named cases have a new second story, and the change stays in `_dev/evals/`. Own check: I counted the pass marks in the stored results without opening a reply. The numbers match the guide: Claude 25 and 32 of 33, Gemini 24 and 26 of 33. The replies stay unread, as the guide now asks.

## Remediation

Round 1, one blocking finding, accepted and repaired (`f6b4f9edb`, merged as `a179d8f04`).

- F1: the facts for the new status story now accept that the owner answers the open question. All 12 correct made-up replies pass and all three wrong ones fail. The stored status runs were graded again without opening a reply. Gemini on 0.365.0 goes from 26 to 29 of 33 (88%), the other three totals stay. The coordinator counted the stored marks: they match the guide.
