# Changelog

What's new, what's better, what's different. Recent release entries are here, most recent first.

For the complete release history, read this file and the archives below from newest to oldest. Archives are tracked in git and excluded from the distribution tarball; these GitHub links also work from an installed copy.

- [0.347.0 through 0.366.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-12-26-up-to-v0.366.0.md)
- [0.303.7 through 0.346.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-12-18-up-to-v0.346.0.md)
- [0.121.1 through 0.303.6](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-09-05-up-to-v0.303.6.md)
- [0.110.0 through 0.121.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-07-13-up-to-v0.121.0.md)
- [0.65.0 through 0.109.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-07-07-up-to-v0.109.0.md)
- [0.50.0 through 0.64.1](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-04-13-up-to-v0.64.1.md)
- [0.1.0 through 0.49.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-04-07-up-to-v0.49.0.md)

## 0.386.0 — Slow Tests Return Success Only When Every Group Passes (2026-12-27)

`run-heavy-verification` now exits 1 with `findings` when a group fails, skips or gets interrupted. Scripts should read the results on both exit 0 and exit 1. After a failure or skip, later groups still run.

## 0.385.5 — Keep the Slash in Board Warnings (2026-12-27)

The board again shows “Needs input / Blocked” for an unknown status. It still hides paths outside the repository.

## 0.385.4 — Keep Personal Folders Safe During Voice Updates (2026-12-27)

The Kokoro installer fixes the folder deletion problem reported in 0.385.0. It removes only marked work folders it can identify, keeps indirect commands working and checks an external encoder before replacing a working MLX installation.

If an older installer is still running, the update stops and asks you to try again later. If it stopped midway and left an unmarked backup, the update shows its location and leaves it alone.

Speech errors now show a short explanation. Narration passes on recognized causes and keeps private diagnostics out of the result.

## 0.385.3 — Leave Active Background Work With Its Owner (2026-12-27)

A new session names and skips active runs that belong to another session. It can still resume its own work or an abandoned run without asking. A tidy plan reads eligible findings without changing the saved run.

## 0.385.2 — Resume an Interrupted Commit Safely (2026-12-27)

If a hook interrupts a commit, recovery checks the staged files and the working copies against the saved change before retrying. A second rejection sets that request aside so the queue can continue. If private edits block recovery, the message lists the paths to check.

## 0.385.1 — One Copy of Each Small Helper (2026-12-26)

Several small helpers existed two or more times in the command line program, and some copies gave different results. Each now exists once.

- `claim`, `cancel` and similar commands refuse a folder inside `do-work` that is a link, before they change anything. Before, `cancel` could stop halfway there.
- An empty option value such as `--diff-range ""` or `--upstream-url ""` is an error in every command that shares the new option reader. An option given twice works as before.
- `just do-work-update` works as before.
- Version 0.377.0 still has the old copies.

## 0.385.0 — Set Up the Local Voice With One Command (2026-12-26)

One command installs, updates and repairs `kokoro-say`, the local program that speaks your reports and narrations. Until now you had to prepare it by hand.

- On a Mac with Apple Silicon it uses the graphics chip through Apple MLX, which needs much less processor time. Everywhere else, and when MLX fails, it speaks on the normal processor.
- Your recordings, your `session-audio` folder and files that you added stay. If an update fails or is killed, the old version keeps working or comes back with the next run.
- Changes that you made by hand in the installed scripts are replaced.
- A normal suite update never runs this command. The guide for AI reports shows how to start it.
- Known problem: the installer deletes a folder of yours beside the installation when its name starts with `kokoro.install-`. Rename such a folder first.

## 0.384.0 — Ten Launcher Scripts Are Gone (2026-12-26)

Ten small scripts only passed their arguments on to the command-line program. They are gone, and every action calls the program directly. Nothing changes for you unless your own scripts call one of them.

- Call `tools/do-work-cli.sh <command>` with named options instead, for example `show-commit-diff --commit <hash>`. `tools/do-work-cli.sh help <command>` shows the options.
- `protected-inventory` and `qualify` have a new option `--output-rows`. It prints the plain rows that their scripts printed.
- Version 0.377.0 still has the scripts.

## 0.383.0 — Go 1.25 Is the New Minimum (2026-12-26)

The command line tool now needs Go 1.25.0 or newer when it builds itself. With an older Go, or without Go, it uses the ready-made program from GitHub, as before.

- The board already needed a newer Go, so most computers notice nothing.
- Our own copy of Go's file functions is gone. When a folder is moved during a download, the file lands in the folder that was opened first, never in another one.
- Version 0.365.0 is the last one that builds with Go 1.24.

## 0.382.0 — Honest Next Steps in the Command Output (2026-12-26)

Commands no longer invent a next step. A finding names the next command only when that command really helps.

- An error in how you typed a toolbox command no longer points to the same command, which would give the same error.
- The JSON output has no `next_just_recipe` any more. The text output still shows the `just` command.
- `audit-metrics` prints its tables as text only, and it says so when you ask for JSON.
- An empty list is always `[]` and never `null`.
- Version 0.365.0 still has the old output.

## 0.381.0 — Finished Texts Are Read in Full (2026-12-26)

When you ask for audio of a finished explanation, `do-work-toolbox narrate` now reads all of it, with its examples and reasons. "Read your last answer aloud" works the same way.

- Long raw material still becomes a short summary. The summary keeps dates and exceptions, also when they stand in the last line.
- When a fact is missing that could change your decision, the summary says so. In a full reading nothing is added; the reply names the gap.
- Say "short version" or "read all of it" when you want the other form.
- The voices, the speed and the speech program are unchanged.

## 0.380.0 — Shorter Toolbox Instructions (2026-12-26)

The instructions of the toolbox say each rule once. What the actions do for you stays the same.

- `inspect` and `ui-review` are clearly shorter. `inspect` still changes nothing and never opens a secret file. `ui-review` takes its design rules from the shared file.
- `architecture-report-preflight --publish` has no `--dry-run` and no `--commit` any more. Commit the report yourself.
- `do-work-toolbox install ideation-adhd` is gone. An installed copy stays where it is.
- Version 0.365.0 still has all of this.

## 0.379.0 — Shorter Instructions for the Core Commands (2026-12-26)

The instructions for the core commands say each rule once, in the step where it matters. What the commands do for you stays the same, and agents read about 1,170 lines less.

- `roadmap` and `forensics` are much shorter. Their separate guide pages are gone.
- A review no longer gives percentages. It says what was tested, what blocks the work and how risky the change is.
- The steps for adding lessons to a knowledge base are loaded only when you ask for it.
- The example of an archived request and the page about standing preferences are gone. Version 0.365.0 still has all of this.

## 0.378.0 — Commands And Fields Nobody Used Leave The CLI (2026-12-26)

The command line tool loses about 670 lines that nothing called. What you type every day works as before.

- The commands `capture-screenshot` and `archive-collision` are gone. Capture stores screenshots through `capture-files`, and a run still holds a request whose number is already archived.
- `complete --commit` makes one commit. It writes a commit hash into the request only with `--implementation-hash`. To add the hash later, use `record-commit-hash`; the command line guide shows how.
- A saved green test run no longer stays valid after a commit that holds only gate logs.
- Version 0.365.0 still has all of this.

## 0.377.1 — Shorter Comments in the Board Code (2026-12-26)

The comments in the board code and in the installer code now say the current rule and the mistake it prevents. The stories of old bugs, one-day measurements and earlier versions are gone.

- About 1,060 lines fewer in 39 files. Only comments changed, so nothing works differently.
- Version 0.365.0 still has the long comments, and the Git history keeps the stories.

## 0.377.0 — The Board Loses Code That Nothing Used (2026-12-26)

The board carried checks, data fields and page code that nothing needed. They are gone, and the views look and work as before.

- `queue-kanban verify` no longer reports a doubled request number, a request file in a wrong place or an unknown status. `do-work forensics` reports them, and it also finds an empty status now. The board page still warns about them.
- The Activity view says "the last 48 hours" instead of "last 2 days".
- The Timeline no longer checks its size 20 times a second.
- Version 0.365.0 still has the old checks.
- Known defect: for a request with an unknown status, the warning on the board page shows a wrong phrase in place of "Needs input / Blocked". The command line shows it right.

## 0.376.0 — A Simpler Setup for a Knowledge Base (2026-12-26)

`bkb-init` creates the same 15 files as before with a quarter of the code. It still never overwrites a file, refuses links, and completes a half-finished knowledge base with `--fill-gaps`.

- `bkb-init --commit` is gone. Commit the new files yourself.
- A knowledge base outside any Git repository no longer gets its own repository. Run `git init` there if you want a history.
- The decision-log prompt looks in `do-work/archive` first.
- Version 0.365.0 still has the old setup.

## 0.375.0 — Each Agent Rule File Exists Once (2026-12-26)

The toolbox and the knowledge package carried their own copies of the rule files for agents, and 15 copies had drifted from the original. Now every command reads the one file in the core package, so a changed rule reaches all commands at once.

- A code review names the rule files that it loads. Security and supply-chain rules are always checked when they apply.
- The unused rule files `approach-directives`, `caveman` and `interviewer` are gone, and so is the `caveman` field. An old request that still has the field stays readable.
- Version 0.365.0 still has the copies.

## 0.374.0 — Only the Decision Log Is Left of the Prompt Library (2026-12-26)

The knowledge package shipped 17 ready-made prompts. Nobody had started 16 of them, so they are gone, together with the `prompts` command, its index and its guide.

- `do-work-knowledge adr` creates or continues your decision log as before. It no longer takes the way over the library.
- A prompt file in your own project is still followed only after you agree.
- Version 0.365.0 still has all 17 prompts.

## 0.373.1 — Searches Keep Running When a Folder Is Empty (2026-12-26)

On a Mac, the command `head do-work/queue/*.md` did not start at all when the folder held no such file. An agent could read the missing output as "nothing is there". The instructions that do-work installs in your project now tell every agent how to avoid this.

- In our tests with Gemini, runs with a lost command fell from 18 of 20 to 1 of 20.
- `roadmap` no longer shows the form that fails.
- Run `do-work update` to get the new instructions. When `AGENTS.md` only points to `CLAUDE.md`, Gemini can still send its first command before it has read them.

## 0.373.0 — The Memory Trial Is Closed (2026-12-26)

The experimental memory store is gone: `do-work-knowledge memory`, `memory-value`, `setup-memory`, the `memory-*` commands and recipes, and the two memory hooks. Its trial never started, because no project ever stored anything in it.

- The check that shows whether your knowledge base is used stays. It is now `do-work-knowledge bkb usage-audit`.
- `do-work-knowledge dream` without a path now looks in `docs/kb/wiki` first, and in `./memory` last.
- A `memory/` folder in your project stays as it is. Version 0.365.0 still has the memory store.
- If you turned the memory hooks on, delete the entries with `memory-session-start.sh` and `memory-stop-capture.sh` from `.claude/settings.json`. Otherwise the update after this one removes them.

## 0.372.0 — The Portfolio and Video Tools Are Gone (2026-12-26)

`do-work-toolbox present-work`, which wrote a portfolio of all finished work, and `present-video`, which made a Remotion video project, are removed. So are their guides, the command `publish-portfolio-summary` and its `just` recipe.

- No other command replaces them. Version 0.365.0 still has both.
- Portfolio files and video folders in your projects stay as they are.

## 0.371.3 — A Code Review Leaves Another Session's Review Alone (2026-12-26)

Before, `do-work-toolbox code-review` without a scope could take over a review that another session was still working on, and delete its findings at the end.

- The agent now looks for activity in the last 60 minutes. A busy review is left alone, and the agent says so in one line.
- A review that nobody works on any more is still continued without a question. Say "start fresh" for a new one.

## 0.371.2 — Roadmap, Verify and Abandon Answer in Plain Words (2026-12-26)

`do-work roadmap`, `do-work verify-requests` and `do-work abandon` no longer fill in a technical report. They say in plain words what the work is, what happened to it and what you can do next.

- `roadmap` starts with the whole picture and what is ready. The scan date and the scope line are gone, also when the queue is empty.
- `verify-requests` still says what it repaired and how to undo it. With `--against` it names the conflict and the sentence it found, and no longer counts words and tokens.
- `abandon` says what was cancelled, what happens to the work that depended on it, and that the record is kept.

## 0.371.1 — Less Copying When a Request Record Is Written (2026-12-26)

- `answer` writes the stakeholder history lines itself. An agent no longer copies two exact sentences, and can add a remark with `stakeholder_note`.
- The `answer` and `release` manifests no longer repeat what the command can work out: the stakeholder evidence, archive paths, closure flags and lists of owned files. Old manifests with these fields still work for one release. The result of `answer` says which status and place the request got, and says when old stakeholder evidence was ignored.
- A heading that a text only mentions no longer attracts new answer notes or history lines.
- Gone: the defence against somebody swapping a Markdown file during a write, and the second check of a calibration row that was just built. The calibration log is still written. Version 0.365.0 still has all removed parts.

## 0.371.0 — Sixteen Shell Launchers Make Room for the Commands Behind Them (2026-12-26)

Sixteen scripts only started `do-work-cli` under an older name. They are gone, together with the unused command `fetch-archive`. `do-work update` and both `just` update recipes work as before. Version 0.365.0 still has all of them.

Run `tools/do-work-cli.sh --repo-root <project-root>` with the command on the right:

- `scripts/capture-screenshot.sh`: `capture-screenshot --staged --source <file> --destination <path>`, or `--keep-source`
- `scripts/cleanup-req-reservations.sh`: `cleanup-req-reservations`
- `scripts/run-blocked-check.sh`: `run-blocked-check --probe-file <file>`
- `tools/checks/archive-collision.sh`: `archive-collision REQ-NNN`
- `tools/checks/associate-files.sh`: `associate-files --paths-file <file>`
- `tools/checks/blanked-req-scan.sh`: `doctor`
- `tools/checks/preflight.sh`: `preflight`
- `tools/checks/record-commit-hash.sh`: `record-commit-hash --request-path <file> --implementation-hash <hash>`
- `tools/checks/scope-drift.sh`: `scope-drift --request-path <file>`. A request without a Scope section is now a usage error.
- `tools/checks/uncommitted-inventory.sh`: `uncommitted-inventory`
- `tools/do-work-update.sh`: `update-suite`
- `tools/fetch-upstream-archive.sh`: `install-suite` or `update-suite`, which fetch the archive themselves
- `tools/replace-text-section.sh`: `replace-section --target <file> --section-file <file>`
- `tools/select-simple-reqs.sh`: `next --simple`
- `tools/validate-suite-manifest.sh`: `validate-manifest --root <archive-root>`
- `tools/do-work-cli-preamble.sh`: nothing, call `tools/do-work-cli.sh --format text`

## 0.370.2 — Cleanup Leaves Foreign do-work Folders Alone (2026-12-26)

`cleanup` no longer moves a folder named `do-work` from another place in the project into your queue. It names the folder in one warning and changes nothing in it.

- Loose `CONTEXT-*.md` files in the archive also stay where they are.
- Four maintainer notes about the Go tools are no longer installed. They stay in the suite repository, and version 0.365.0 still ships them.

## 0.370.1 — Recovery Leaves Your Own Edits Alone (2026-12-26)

`recover` could put a private edit into a commit of an old request when the summary of that request named the same file. It now finishes only work that left its own record of an interrupted close.

- `doctor` names a finished request without a commit hash and shows the Git command to look for it. If an old record has no hash to find, commit an empty `commit:` line in it to stop the message.
- `recover-finalization` no longer has `--discover` and `--assume-sole-releaser`. Version 0.365.0 still has them.

## 0.370.0 — Old Records Are Repaired by Hand (2026-12-26)

`cleanup --metadata-repairs` is gone, together with its JSON file. When an old record lacks details, ask the agent. It shows the changes first, edits the record and names the evidence in the commit message.

- Plain `cleanup` works as before.
- Version 0.365.0 still has the option.

## 0.369.2 — One Direct Check for the List of Suite Packages (2026-12-26)

The installer compares `suite/modules.tsv` with the four rows it may contain, in any order. A missing, extra, repeated or changed row is still refused before any file is written. Version 0.365.0 still has the 13 separate error messages.

## 0.369.1 — Suite Test Files Stay Out of Your Project (2026-12-26)

Installs and updates no longer copy the 236 Go test files and test data files of the suite into `.claude/skills/`. An update also removes the ones that an older version installed.

- If a check or recipe in your project runs `go test` inside `.claude/skills/`, remove that step. It would print "no test files", pass, and check nothing.
- Version 0.365.0 still ships the test files.

## 0.369.0 — The Board Program Loses Four Duplicate Commands (2026-12-26)

`next-req`, `next-version`, `now` and `frontmatter` are gone from the board program. No action or recipe used them.

- For the time and for request fields, use `do-work-cli now` and `do-work-cli frontmatter get`.
- `capture` gives out request numbers, and `do-work-cli release` writes versions.
- Version 0.365.0 still has the four commands.

## 0.368.0 — The Interview Tool Is Gone (2026-12-26)

The knowledge package no longer has the `interview` request, its template, its interviewer persona and the six `interview-*` commands and Just recipes. No project had ever started an interview.

- Files you already have under `do-work/interview/` stay as they are.
- Version 0.365.0 still has the tool.

## 0.367.0 — Narrate a Commit or a Question About the Repository (2026-12-26)

Ask for a narration of "the last commit", a commit hash or "Which files changed in the last commit?". The agent reads the Git history first and speaks a checked summary.

- Nothing in Git or in your files changes.
- Start with `text:` to have the exact words read aloud.

## 0.366.1 — Player Advice Stays Out of the Recording (2026-12-26)

A narration still speaks the next steps from its source. The advice about playback speed now appears once in the reply and is no longer spoken.
