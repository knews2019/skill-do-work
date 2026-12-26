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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: do-work capture-request: the three open tool problems*
