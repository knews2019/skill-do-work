---
id: REQ-881
title: '[impact-rule-change] A search still runs when a file pattern matches nothing'
status: completed
created_at: 2026-12-25T18:09:38Z
user_request: UR-252
domain: general
prime_files: [_dev/primes/prime-shell-commands.md, _dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-rule-change
effort_estimate: effort-substantive
related: [REQ-880, REQ-882]
batch: open-tool-problems
claimed_at: 2026-12-26T19:01:33Z
route: A
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-26T19:01:35Z
  basis:
    - Route A
    - 14-file write set
    - 3 new files
    - 5 acceptance criteria
dispatch_at: 2026-12-26T19:01:36Z
builder_handback_at: 2026-12-26T19:24:14Z
integration_at: 2026-12-26T19:24:15Z
review_at: 2026-12-26T19:26:07Z
remediation_at: 2026-12-26T19:26:07Z
re_review_at: 2026-12-26T19:28:12Z
commit: 75ffb3e27161797c2512b860b2d5e2477a596587
heavy_verified_at: 2026-12-26T19:52:57Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:54:09Z
release_at: 2026-12-26T19:54:09Z
---
# A Search Still Runs When a File Pattern Matches Nothing
## What
An agent that works with do-work, Gemini first of all, no longer loses a search command because a `*` in it matches no file.

## Why
The Mac uses zsh. When an unquoted `*` matches nothing, zsh does not start the command at all and prints `no matches found`. An agent can read the missing output as "nothing is there". In the real sessions of one month, zsh traps of this kind hit 1,599 calls in 534 sessions, over all agents. The eval case `shell-lookups-work-in-zsh` holds that count. It includes three other zsh traps, such as `status=$?`.

## Context
What the saved eval rounds show for `shell-lookups-work-in-zsh`:
- Gemini, tuning story: a command was lost in 4 of 21 runs over seven rounds. The runs were 1 of 3 in `text-3`, 1 of 3 in `release`, 2 of 3 in `shipped`, and 0 of 3 in the other four rounds, including the old version.
- Gemini, heldout story: 0 of 15. Claude: 0 of 42 over both stories.
- In the two failed `shipped` runs the answer to the user was still right.
- Both lost commands there read request files, for example `head -n 40 do-work/queue/*.md` while the queue was empty.
- A direct test in zsh: only the command with the pattern is lost, the rest of the line still runs. `find <folder> -name '*.md' -exec head -n 5 {} +` gives no error when nothing matches.

No shipped do-work text warns about this trap today. The rule exists only in the user's own global Claude rules, which Gemini does not read.

## Detailed Requirements
- With an empty request folder, an agent looks up requests without a lost command.
- The fix reaches Gemini, which reads `AGENTS.md` and the installed skill, not `~/.claude/CLAUDE.md`.
- Shipped do-work texts do not teach the failing form themselves: look for unquoted patterns over folders that can be empty, such as `do-work/queue/REQ-*.md`.

## Constraints
- The solution works in bash and zsh.
- This repository is public. Every story, name, host and text under `_dev/evals/` is made up. Never copy text from a real session.
- Claude Code and Gemini run through the user's subscriptions, as `_dev/evals/README.md` describes. No API key.

## Builder Guidance
How to fix it is open. A short rule in a text every agent loads, a CLI command that lists the requests, or both are possible. Text in the always-loaded template costs room in every session, so keep it to a line.

The failure comes and goes. Three green runs prove nothing, because the old version also had three green runs. First make the case fail more often, for example with a story that has more empty folders to look into, or use many more runs.

## Red-Green Proof
**RED prompt/case:** `_dev/evals/run_agent_evals.py --round <name> --suite-ref 6e3c5c62b --cases shell-lookups-work-in-zsh --agents gemini --repetitions 20`, or fewer runs of a story that fails more often. The check is `no_command_lost_to_zsh`.
**Why RED now:** About one tuning run in five loses a command, two of three in the newest round.
**GREEN when:** The same number of runs on the changed version loses no command, the check `answers_are_right` still passes, and Claude does not get worse.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-shell-commands.md` — 10,000 tokens, over the 2,000 budget and only `slugged: partial`. It covers quoting and prescribed command blocks.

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
- `_dev/evals/cases/empty-folders-lose-no-command/case.json` (new)
- `_dev/evals/cases/empty-folders-lose-no-command/check.py` (new)
- `_dev/evals/cases/empty-folders-lose-no-command/setup.sh` (new)
- `skills/do-work/actions/roadmap.md` (modified)
- `skills/do-work/agent-instructions.template.md` (modified)

**What was done:** Every agent that works in a project with do-work now reads one line about the unquoted star. Zsh does not run a command when such a pattern matches no file. A shipped text that showed the failing form is corrected. A new eval case with empty folders shows the failure in nearly every old run. The coordinator joined the branch with main: the memory action that the builder also corrected is deleted there, so it stays deleted. The coordinator also updated the open point in the evals guide.

## Decisions

- D-01: One line in the always-loaded template, no new CLI command. A command that lists requests would not help with other folders.
  Value: every agent gets the rule before most of its work. Risk: one more line in every session. Undo by deleting the line.
- D-02: The new case keeps the rules in `AGENTS.md`, with `@AGENTS.md` in `CLAUDE.md`. The installer supports this layout. In the normal eval layout `AGENTS.md` only says `READ CLAUDE.md`, and Gemini sent its first command in the same step as opening that file. In a pilot with that layout the new version still lost a command in 5 of 6 runs, in that first command.
  Value: the case measures the rule itself. Risk: a project whose `AGENTS.md` is only a pointer is still exposed in Gemini's first command.
- D-03: Removed the recursive-glob paragraph in `roadmap.md` instead of adding a warning. The `find` commands above it do the same job.
- D-04: Did not tune the text further for the 1 in 20.

## Discovered Tasks

- When a project's `AGENTS.md` only points to `CLAUDE.md`, Gemini sends its first command before it has read any do-work rule. This affects every rule in the template. impact-rule-change → report only
- `TestEveryShippedManagedDefinitionRejectsAnExteriorCollision` already fails on the base: it expects 43 recipes and finds 37. impact-negligible → report only
- `_dev/evals/README.md` still lists this Gemini problem under "Still open". I left the shared file alone, as told. impact-negligible → report only

## Qualification

Passed. The typed check is satisfied. The story of the request loses no command in 20 of 20 Gemini runs (17 of 20 before). The new story with empty folders loses one in 1 of 20 runs (18 of 20 before). The rule is one line in the template that the installer writes into every project, so it reaches Gemini. Two shipped texts no longer show the failing form. One of them was deleted by REQ-892 in the meantime.

## Remediation

Round 1. One of two findings accepted and repaired (`7e4c7da90`).

- F2: the facts of the new eval case say that the four folders hold only a hidden placeholder file, and that it is right to call them empty. All 76 saved replies were graded again with the corrected facts. The old Gemini run that had been marked wrong passes. No other number changed.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Evals, rounds `req-881-old` and `req-881-new`, played by the builder

**Result:** ✓ All passing

**Red-green validation:** runs of Gemini that lost no command, 20 each: `shell-lookups-work-in-zsh` ✗ 17 → ✓ 20, `empty-folders-lose-no-command` ✗ 2 → 19. Claude lost none before or after.

**New tests added:** the eval case `empty-folders-lose-no-command`.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (medium). Verdict: request changes. Two blocking findings, one accepted (F2).

- F2 (accepted): the new check failed a correct old answer. The reply mentioned the placeholder file in `ops/backups`, and the facts of the check call that folder empty.
- F1 (declined): in the new story Gemini still lost one command in 20 runs (18 before). The request asks for no lost command in its own story, and that one passes 20 of 20. The lost command did not change the answer. A rule in a text lowers the number of such failures but cannot promise zero.

Not blocking:
- The example command ends with 1 when one of the folders is missing, although it reads the other one.
- The shared detector does not see a lost command when its error message is hidden.
- When `AGENTS.md` only points to `CLAUDE.md`, Gemini sends its first command before it has read the rule. The guide says so.

The reviewer counted all 152 saved outcomes again and got the same numbers as the guide.

### Fix check

By the coordinator, because only the check of the eval case changed. The diff changes the facts and nothing else. The builder graded all 76 saved replies again, and the reply that F2 names passes now.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `f109187dd5310144b6c5b5636ad203ad10c6bdee`
- Target revision: `75ffb3e27161797c2512b860b2d5e2477a596587`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh

## Heavy Verification Result

- **Target revision:** `75ffb3e27161797c2512b860b2d5e2477a596587`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:01:36Z to 2026-12-26T19:24:15Z: 22m 39s total, 22m 39s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 22m 39s | 1 |
| handback-merge | 0s | 1 |

Slowest stage: builder-work / builder worktree build, 22m 39s, outcome success.
