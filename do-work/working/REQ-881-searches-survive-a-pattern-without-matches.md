---
id: REQ-881
title: '[impact-rule-change] A search still runs when a file pattern matches nothing'
status: claimed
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
