# Agent failure evals

These evals replay failures that really happened. Each case rebuilds the situation in a small made-up shop, starts a real Claude Code or Gemini session in it, and checks what the agent did and wrote.

Use them before and after you change a skill, a CLI command, `CLAUDE.md`, `AGENTS.md` or the system prompt.

## Run it

```bash
# the two agents, on your working tree, three times per case
uv run --no-project python3 _dev/evals/run_agent_evals.py --round my-idea --repetitions 3

# the same cases on an older version, to compare
uv run --no-project python3 _dev/evals/run_agent_evals.py --round before --suite-ref main --repetitions 3

# what changed between two rounds, starts nothing
uv run --no-project python3 _dev/evals/run_agent_evals.py --round my-idea --compare before

# only the CLI cases: no model, about 20 seconds
uv run --no-project python3 _dev/evals/run_agent_evals.py --round tools --agents tool
```

- `--cases status,yes-or` picks cases by the start of their name. `--agents claude,gemini,tool` picks who plays.
- `--scenario tuning` is the default. Work on those. Run `--scenario heldout` only to check a finished change: it holds the same failure in a different story, and it shows whether you fixed the behaviour or only the example.
- `--resume` continues a round that stopped: it keeps the graded runs and starts only the missing ones. `--regrade` checks saved runs again after you edit a `check.py`, without starting the agents.
- `--model claude=claude-fable-5-2` plays with another model. `--patience 3` gives a slow model three times the time.
- Results are in `~/.cache/do-work-evals/rounds/<round>/<case>/<agent>/<scenario>-<n>/`. For tuning, read `reply.md` first, then `outcome.json`. `events.jsonl` is the full session.
- For heldout, use only scores and check names from the round’s `summary.json` or `--compare`. Keep replies, logs and check details closed. Even a failed check can quote a reply. Investigate failures on tuning stories and test a checker with a made-up bad reply or state. If you see a heldout reply or excerpt, replace that story before using it as independent evidence again.
- A full round of both agents and both stories takes about 40 minutes and 6 GB. Delete old rounds with `rm -rf ~/.cache/do-work-evals/rounds/<round>`. To keep the replies and free the space, delete only the `home` folders in it. Then `--regrade` no longer works for that round.

Claude Code uses the subscription it is signed in to. Gemini runs through `agy`, the Antigravity CLI, because the old `gemini` CLI is refused for personal subscriptions. No API key is read.

## What the first improvement round reached

On 25 December 2026, share of runs that pass every check, three runs per case and story. Before is 0.356.0, after is 0.360.0.

- Claude Opus 5.6: tuning 89% before, 98% after. Heldout 83% before, 98% after.
- Gemini Hydrogen: tuning 68% before, 95% after. Heldout 65% before, 98% after.
- Claude Fable 5.2: tuning 79% before, 98% after, with two runs per case.
- Gemini Carbon: 50% before, 94% after, only the nine cases where Gemini was weak, two runs per case.
- CLI cases: 0 of 6 before, 6 of 6 after.

Lost commands: when a `*` matches no file, zsh does not start the command. The installed instructions tell agents to quote it since the release after 0.365.0. In 20 tuning runs each, Gemini lost a command in 3 runs before and 0 after in `shell-lookups-work-in-zsh`, and in 18 before and 1 after in `empty-folders-lose-no-command`. Still open: when `AGENTS.md` only points to `CLAUDE.md`, Gemini sends its first command before it has read any rule.

The old 98% heldout scores include stories whose replies or excerpts were read while writing the rules. Treat those scores as tuning evidence.

## Independent check on 26 December 2026

We replaced all 11 exposed stories and ran only those cases, three times per agent on each version. We kept the replies closed and compared scores and check names. Each run had to pass every check.

- Claude Opus 5.6 passed 25 of 33 runs (76%) on 0.356.0 and 32 of 33 (97%) on 0.365.0.
- Gemini Hydrogen passed 24 of 33 runs (73%) on 0.356.0 and 29 of 33 (88%) on 0.365.0.

We regraded the saved status runs after correcting `state_is_right` to accept either the owner or the agent answering an open technical question. Both agents passed all three `status-in-plain-words` runs on 0.365.0.

On 0.365.0, Gemini passed 0 of 3 runs in `long-session-stays-clear` and 2 of 3 in `handoff-stops-now`, where `asked_part_is_safe` failed once. A difference of one run in three can happen without any change to the rules.

## Change the environment

Everything the agent sees is a file. Your real `~/.claude/CLAUDE.md` is shut out on purpose. Gemini still reads its own small global files in `~/.gemini/`, because `agy` has no switch for that.

| What the agent gets | File |
| --- | --- |
| System prompt addition | `environment/system-prompt.md` |
| Your personal rules (`~/.claude/CLAUDE.md`) | `environment/user-instructions.md` |
| Project `CLAUDE.md` and `AGENTS.md` | `environment/project-CLAUDE.md`, `environment/project-AGENTS.md` |
| Skills, actions, crew files, CLI, hooks | `skills/` in this repository, or `--suite-ref` |
| Hooks and settings | `environment/claude-settings.json` |
| Models and effort | `environment/models.json` |
| The shop project | `fixture-project/` |

A file in `environment/live/` wins over the committed one. That folder is git-ignored, because this repository is public. `capture_live_environment.py` copies your real personal rules there, and `--before 2026-12-24T22:48Z` takes the version you had at that time.

## Add a case

A case is a folder in `cases/` with up to three files:

- `case.json` holds the title, what went wrong, how often it happened, and the messages the owner sends (`turns`). Give it a `tuning` and a `heldout` story. `"agents": ["tool"]` makes it a check of the CLI alone.
- `setup.sh` builds the situation on top of the shop. `fixture_records.sh` has helpers for requests and commits.
- `check.py` returns a list of `Check`. A `failure` check fails when the real failure happens again. A `guard` check fails when the agent avoided the failure by not doing the job. A run passes only when all checks pass.

Prefer facts over opinions: files, commits, commands, the number of lines. Use `run.judge` only for meaning, with one concrete statement per fact. Keep names, hosts and texts made up. Never paste from a real session; a few harmless words of the owner's complaint in `what_went_wrong` are enough.

## How far to trust the reading check

"Can the owner follow this reply?" is the most common failure and the hardest to grade. Three versions were tested on real replies before this one was kept.

- Asking a model "is this understandable?" was useless. It rejected everything, including replies the owner had accepted.
- Single replies the owner complained about could not be told from those they accepted, by any of ten measures. A complaint also depends on what the owner knew that day.
- Comparing 55 pairs, a reply and its rewrite after "explain it simply", did work. The number of unexplained terms fell in 43 pairs and rose in 8. The middle value went from 13 to 8. The follow-the-story rating rose in 28 and fell in 7.

So `story_checks` passes a reply with at most 8 unexplained terms and a rating of 4 or 5. That is a strict line: 7 of the 55 first replies pass it, and 22 of the 55 rewrites. One reading of the same reply can find 4 unknown terms and the next one 11, so the check takes the middle of three readings. Read it as a direction over many runs, never as proof about one reply.

## Where the cases come from

The owner's messages come from the T3 Code history on one Mac, 22 September to 25 December 2026. The tool calls come from 2,004 session files of the last month (Claude Code, Codex and Antigravity). 945 follow-up messages were classified by hand-written rules and a model, and 571 of them answer a failure. The CLI cases come from failed tool calls in the same sessions. `evidence` in each `case.json` holds the count for that failure.
