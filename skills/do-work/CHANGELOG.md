# Changelog

What's new, what's better, what's different. Recent release entries are here, most recent first.

For the complete release history, read this file and the archives below from newest to oldest. Archives are tracked in git and excluded from the distribution tarball; these GitHub links also work from an installed copy.

- [0.303.7 through 0.346.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-12-18-up-to-v0.346.0.md)
- [0.121.1 through 0.303.6](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-09-05-up-to-v0.303.6.md)
- [0.110.0 through 0.121.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-07-13-up-to-v0.121.0.md)
- [0.65.0 through 0.109.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-07-07-up-to-v0.109.0.md)
- [0.50.0 through 0.64.1](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-04-13-up-to-v0.64.1.md)
- [0.1.0 through 0.49.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-04-07-up-to-v0.49.0.md)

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

## 0.366.0 — Narration Requests Reach the Narration Tool (2026-12-26)

`do-work narrate`, `do-work narrate --list-voices` and `do-work spoken summary` now start the narration tool. Before, `do-work` could store them as a new request. The help list also names `narrate` and `agent-instructions`.

## 0.365.2 — One Answer No Longer Releases a Request With Open Questions (2026-12-26)

A request with several open questions could go back to the queue after the first answer. This happened when an earlier sentence in it mentioned the `## Open Questions` heading. It now waits until every question is answered.

## 0.365.1 — Agents Judge the Request Size Themselves (2026-12-26)

Agents no longer get a hint to ask you how big a request is. They judge the size, or leave the field empty when judging is not possible.

## 0.365.0 — Choose the Colours of the New Board Lenses (2026-12-26)

Triage, Split pane and UR tracks can now have their own look. A Colours list in each of them offers Like the board, Warm paper, Cool light and Dark blue.

- One choice covers all three lenses, and the browser remembers it. Columns and every other view keep their colours.
- Like the board is the default and follows the light or dark setting of the computer. The other three look the same on every computer.
- UR tracks no longer says "waits for" on a card that is claimed, finished or cancelled.

## 0.364.0 — UR Tracks Shows How Far Each Request Is (2026-12-26)

A user request with many cards was hard to follow across the columns. The new UR tracks button draws one row for each active user request, with its goal, its progress and how many cards wait on you.

- Cards stand in stages from left to right. Selecting a card marks the cards it depends on and the cards that wait for it.
- Finished cards are folded behind their count, and one click opens them.
- Split pane no longer says that a claimed or finished card is blocked.

## 0.363.0 — Split Pane Reads Cards Beside the List (2026-12-26)

Going through many cards meant opening and closing the drawer each time. The new Split pane button keeps the list in place and shows the selected card next to it.

- The arrow keys move through the list. The pane shows the summary, the facts, what blocks the card and the next command to copy.
- "Full record" opens the drawer in place of the pane. On a narrow window the parts stand one under the other.
- Status and user request lists at the side show how many cards each click leaves.

## 0.362.0 — Triage Lens Puts What Needs You First (2026-12-26)

The board sorted work by status, so the cards that wait for an answer stood beside everything else. The new Triage button on the Board page sorts the same cards by who has to act.

- What needs you stands on the left, running and queued work in the middle, finished work on the right. A card in progress shows how far it is, and a card that needs you shows its first open question or its reason, with a command to copy.
- Clear, filters, search, the drawer and links to one card work as in the other lenses. Columns stays the first view, and no existing view was replaced.

## 0.361.0 — One Rules File for Every Agent Tool (2026-12-26)

Projects that keep their rules in `CLAUDE.md` left Codex and other tools with a pointer, or with a second copy that drifted. `do-work-toolbox agent-instructions` now puts all the text in `AGENTS.md` and leaves `CLAUDE.md` as the single line `@AGENTS.md`.

- When both files hold rules, the command merges them, checks that no line was lost, and asks only when two rules contradict each other. It stops when a project setting locks `CLAUDE.md`.
- Suite updates refresh the do-work section in `AGENTS.md` when `CLAUDE.md` imports it, so an update does not put a second copy back.

## 0.360.2 — Faster Git Transactions and Reliable Heavy-Load Tests (2026-12-25)

Two tests in the maintainer suite no longer fail when other sessions keep the machine busy, and `do-work-cli` spawns about half as many Git processes during guarded lifecycle mutations.

- Batched per-path `git ls-files` and `git status` checks inside `gittransaction`, skipped redundant staged-index and ancestry queries when earlier output already proves the state, and short-circuited Markdown link scans when no external Markdown files are tracked.
- Reused a shared Git fixture template and in-process command runtime in `lifecycleadvance` tests, cutting `run_scope_capacity_test.go` from about 24 seconds to about 12 seconds while keeping all 27 tests under the 30-second budget.
- Raised the updater test's fixture web-server startup wait from 2 seconds to 15 seconds with early crash detection and cleanup on timeout.

## 0.360.1 — Keep Concept Context in Standalone Narration (2026-12-25)

Long summaries from `do-work-toolbox narrate` dropped background detail, making unfamiliar ideas hard to follow while listening. Standalone narration now keeps the setup and plain-word explanations needed for the main point to stand on its own.

- Summaries of long raw material keep essential context and explain unfamiliar terms on first use, cutting filler and unrelated history instead.
- Explanations already written by the user or another action stay intact with their context unless you ask to shorten them.

## 0.360.0 — Replies the Owner Can Follow (2026-12-25)

Agents answered in builder words, ended with a menu, and built things you had only asked them to check. The rules that load in every session now stop this. They were tested on replays of 27 real failures, with Claude Code and Gemini.

- The first sentence is the answer. A report says in everyday words what works, what does not work yet, whether it is committed and live, and what waits for you. It ends with one next step and has no tables.
- `validate-feedback`, `clarify` and capture never build. A yes covers the step that was offered, not the steps after it.
- Before a stored question reaches you, the agent checks in the code whether the problem is real, and closes the question with the reason when it is not.
- Agents search the project before they ask you, fill in every value of a command, and do not suggest a push you did not mention.
- `do-work status` tells you the state in plain words. The table is still there with `--watch`.
- Capture keeps your whole message, also the parts that become no request.
- Every `do-work-cli` command explains its input when a call is refused. Six refusals that sent agents in circles are gone, and a check that ends very fast is no longer reported as broken.

## 0.359.0 — A Long Session Suggests a Fresh One (2026-12-25)

When the history of a session has been shortened three times or more, the agent now tells you the count and that you can say `session-handoff` to continue in a fresh session. It only informs you: the session goes on, and no handoff starts by itself.

- Works in agent tools that call the session-start hook, today Claude Code.
- Without a reliable count, nothing is printed.

## 0.358.0 — Two Short Words: chk and wrap (2026-12-25)

Two prompts you typed by hand now have one word each. Send the word alone, and it acts on the work of the current thread.

- `chk` asks whether the work is implemented, correct and as simple as it can be, and does a code review.
- `wrap` asks what to capture or update in the request files and how to handle it best, and does a retrospective.

## 0.357.0 — Agents Ask Only What Only You Can Answer (2026-12-25)

Agents no longer stop for a choice they already recommend and you can undo. They take it, say so in one line with how to undo it, and go on. They still ask before they delete, push, deploy, spend, write to other people or widen the task, and when it is about taste.

- The rule is in the communication rules that load in every session, and open questions now come together at the end.
- `verify-requests` repairs clear gaps in unclaimed requests by itself and lists each repair with how to undo it.
- `run-simple-reqs`, `present-work`, `code-review` resumes, repeat `maintainability-audit` runs and `prime create` go on without a confirmation.
- `trace`, `ui-review`, `slop-check`, `folder-structure` and the lessons handoff print the command or the words for the next step, and they no longer ask for it.

## 0.356.0 — Earlier Reports Stay With Their Updates (2026-12-24)

The gallery puts earlier versions under the latest report and opens matching versions when you search. The catalog lists them together, and each version keeps its own links, design and feedback.

## 0.355.3 — A Designer QA Message That Worked (2026-12-24)

The designer QA guidance now links to the original New Year message and the designer’s reply. You can open the example when useful and choose your own format.

## 0.355.2 — Flexible QA Requests for Designers (2026-12-24)

A quick visual check can be a single question. For more involved reviews, the drafting guidance suggests when a checklist, preview links or setup notes might help.

## 0.355.1 — Reports Double the Tempo After Recording at Normal Speed (2026-12-24)

Reports now use the same 2× narration as standalone recordings. Kokoro speaks at 1× to keep sentence openings clear, then FFmpeg doubles the tempo. This also applies to revisions, gallery candidates and second opinions. Existing recordings stay unchanged.

## 0.355.0 — Standalone Narration Defaults to 2× From Normal Speech (2026-12-24)

`do-work-toolbox narrate` now records at 1× and doubles the tempo with FFmpeg to keep sentence openings clear. The default and `--speed 2` produce the same result.

- Use `--speed 1` for normal speech, including when your favorites contain only Kore, Puck or Sarah.
- The default needs the shared Kokoro installation and its bundled FFmpeg. Other wrappers deliver 1× and explain why.
- Intermediate speeds and report narration keep their existing settings.

## 0.354.1 — Standalone Narration Falls Back to 1× With Other Kokoro Wrappers (2026-12-24)

If you ask for faster narration with a separate `kokoro-say` wrapper, you now get a 1× MP3. The result explains why the speed changed, and both filenames show `1x` and the voice ID.

- The fallback uses your normal-speed favorites, including Kore, Puck and Sarah.
- Reports still skip audio on those wrappers and explain why. The shared Kokoro installation keeps its existing speed settings.

## 0.354.0 — Narrate at Normal Speed, or Choose a Faster One (2026-12-23)

A standalone recording at 2× was hard to follow, and you could not change the speed. `do-work-toolbox narrate` now records at 1×. Add `--speed` and a number from 1 to 2 for a faster recording, for example `narrate --speed 1.5 notes.md`. Any other value is refused before speech is generated.

A recording faster than 1× is spoken at voice speed 1.25 and then sped up to the chosen speed. Reports, revisions, gallery candidates and second opinions stay at 2× and use the same method. A file can be about 3% off the speed in its name.

Kore, Puck and Sarah lose first words at voice speed 1.25, so they narrate 1× recordings only. Faster recordings and reports pick from the other seven voices. Recordings these three already made stay valid. If `DO_WORK_NARRATION_VOICES` names only these three, a faster recording stops and a report is delivered without audio. The message names the voices to add. `narrate --list-voices` shows both rotations, and its JSON output marks each voice with `faster_recordings`.

Faster recordings and report audio now need the shared Kokoro installation under `~/.local/share/kokoro`. Another `kokoro-say` still makes 1× standalone recordings. A report made with it is delivered without audio and shows the reason.

## 0.353.1 — No Keychain Popup From Report Checks (2026-12-22)

On macOS, checking a report with `HOME` set to a folder without a login keychain opened a "Keychain Not Found" dialog and stalled the check for 30 seconds. The headless browser now uses a mock keychain, so the dialog no longer appears and your real keychain is left alone.

## 0.353.0 — Recognize Your Favorite Narrators (2026-12-22)

Each new narration picks one of ten English voices at random. The result names the voice, and both the MP3 and speech file include its ID. Reports also show the voice next to the player. Run `do-work-toolbox narrate --list-voices` to see the choices. Set `DO_WORK_NARRATION_VOICES` to a comma-separated selection of favorites to narrow the rotation.

On the shared Kokoro setup, speech is recorded at normal speed and then sped up to 2×. This keeps sentence openings clearer.

## 0.352.0 — Share Report Audio Without Committing MP3s (2026-12-22)

AI reports keep a descriptive MP3 locally and save the exact spoken script beside it as `.speech.txt`. Git keeps the script and skips the audio. Standalone `narrate` returns both files locally.

To make report audio available from a fresh checkout, review the publishing offer or run `do-work-toolbox ai-report publish-audio <page.html>`. Each deployment needs your approval because it republishes the entire shared Cloudflare Pages site. The player and download switch to the public URL once the hosted MP3 matches your local copy.

## 0.351.2 — One Speed for Every Narration (2026-12-22)

New AI reports, revisions, gallery candidates and second opinions now use the same 2× speech speed as standalone recordings. The speed is built into the MP3, so keep playback at 1×.

## 0.351.1 — Faster Standalone Narration (2026-12-22)

`do-work-toolbox narrate` now records at 2× speed. Leave your player at 1× to hear the faster reading. Automatic AI report narration stays at 1.25×.

## 0.351.0 — Listen Without Creating a Report (2026-12-22)

Run `do-work-toolbox narrate notes.md` to get a link to a standalone MP3. Local Kokoro makes the recording and leaves the source unchanged.

- You can also supply text, a request ID or an existing report.
- Short text gets a reading. Long documents get a short spoken summary by default, so some details are left out.

## 0.350.1 — Listen to the Current Report (2026-12-22)

A rewritten report could play an older version of the story. The publisher now gives each page one player and a download for its own recording.

- Revisions, gallery candidates and second opinions leave the original recording alone.
- When a browser is available, the publisher checks that playback advances. If speech generation or playback fails, you get a readable page without listening controls and a reason in the summary.

## 0.350.0 — Retire Deliverables with Their Requests (2026-12-22)

The retirement preview now shows which deliverables would go, how much space they occupy and why others stay. Check the list before approving it, especially for finished video projects.

- Only unchanged, tracked files can go. The whole entry stays if it has an open mention, a local edit, an untracked file or a reference from outside `do-work/`.
- The action checks your approved list before removal. A single `git revert` restores the requests and their deliverables together.

## 0.349.0 — See Old Deliverables During Cleanup (2026-12-22)

You can now see how much space old reports, logs and other deliverables occupy. Cleanup lists each entry after the run folders and leaves it in place.

- The list covers entries unchanged for 14 days whose requests have stopped. An open mention or checkpoint claim keeps an entry off the list.
- Even a finished video can appear here. The stale-run sweep leaves deliverables alone.

## 0.348.0 — Listen to AI Reports (2026-12-21)

Open a new report and press Play to hear the takeaway and the evidence behind it. The MP3 travels with the report, so you can listen offline or save a separate copy.

- Report writers use the local Kokoro voice when available. Revisions and verified second opinions get fresh recordings.
- If speech generation fails or the tool is missing, the writer explains why it skipped audio and delivers the text without broken controls.

## 0.347.1 — Green Repair Gates Check the Cause First (2026-12-21)

A repair for a flaky gate failure no longer closes as fixed just because the gate passed once.

- When a repair's gate is already green before any edit, the run now looks for the cause of the recorded failure first.
- If the cause is still in the code, the repair builds the fix, with a test that fails every time without it.
- If a later commit removed the cause, or no cause is found, the repair still closes with no change. Its Testing section names that commit, or says the failure may return.

## 0.347.0 — Catch-Up Checks What Landed Upstream (2026-12-18)

Catch-up can now spot an upstream fix, overlapping work or a changed API before you resume an old plan.

- It checks the Git remote and GitHub independently when available, including a pull request’s base when it differs from the default branch.
- With limited access, you still get a local briefing that identifies any missing evidence. No login is required.

