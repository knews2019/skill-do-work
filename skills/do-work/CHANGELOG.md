# Changelog

What's new, what's better, what's different. Recent release entries are here, most recent first.

For the complete release history, read this file and the archives below from newest to oldest. Archives are tracked in git and excluded from the distribution tarball; these GitHub links also work from an installed copy.

- [0.121.1 through 0.303.6](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-09-05-up-to-v0.303.6.md)
- [0.110.0 through 0.121.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-07-13-up-to-v0.121.0.md)
- [0.65.0 through 0.109.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-07-07-up-to-v0.109.0.md)
- [0.50.0 through 0.64.1](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-04-13-up-to-v0.64.1.md)
- [0.1.0 through 0.49.0](https://github.com/knews2019/skill-do-work/blob/main/docs/changelog/CHANGELOG-2026-04-07-up-to-v0.49.0.md)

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

## 0.346.0 — Catch Up on an Old Thread (2026-12-18)

Use `do-work catch-up` to see what the task was, where it stands, what remains and one recommended next step.

- Add a REQ or UR id to focus the briefing. Without one, catch-up uses the conversation and checkout.
- It checks local code and request history against old instructions. It leaves files, Git and the queue alone.

## 0.345.2 — Retirement Count Passes the Folder Structure Check (2026-12-12)

`folder-structure-check` no longer flags the installed `do-work-retire-count` recipe. The recipe calls a shared script to count eligible requests without deleting files.

## 0.345.1 — Cleanup Report Is Easier to Read (2026-12-12)

Text output now prints the shared `fixability`, `stopped` and `verify` lines once for a run of findings with the same code, and blank lines separate the groups. Stale-run findings show a short reason and a size such as `4.2 MB` instead of `bytes=4450418`.

## 0.345.0 — Count Requests Ready for Retirement (2026-12-12)

Run `just do-work-retire-count` to see how many individual REQs qualify for retirement without deleting anything. The recipe requires `jq`.

## 0.344.4 — Retire Says Success When Some Requests Are Only Held (2026-12-10)

A retire plan or commit with held requests no longer looks like a failure to a script.

- `retire` and `retire --dry-run` now report `success` (exit 0) when the plan was built without a refusal, even if some candidates are held. Every `RETIRE-HELD-*` and `RETIRE-WARN-CODE-REFERENCE` finding stays in the result.
- `retire --commit` reports `success` with `RETIRE-COMMITTED` when its commit lands, even when other candidates were held.
- Refusals and failures keep their outcomes and exit 1.
- The retire action's approval step lists each file named by a code-reference warning once, with the candidates that name it.

## 0.344.3 — Retire and Cleanup Report Success When Their Commit Landed (2026-12-10)

When a retire or cleanup commit lands but a check after the commit fails, the command no longer says the work is at risk. It reports what happened.

- `retire --commit` and `cleanup --commit` now report `success` when their commit landed and its id is known. One warning finding (`RETIRE-COMMIT-WARNING`, `CLEANUP-COMMIT-WARNING`) carries the reason and the exact `git revert <sha>` to undo it. Retire also removes the emptied archive folders, as on the clean path.
- A change is labelled `applied` only when its result is really there: a deleted file is gone, a moved file left its source and reached its destination. A change that did not land is named in the warning instead.
- `cleanup --commit` keeps `success` and exit 0 when the commit warning is its only finding.
- A commit whose id cannot be found still reports `committed_state_risk` and points to `git reflog`.
- Known gap: if a hook drops the archive copy from a cleanup commit while the file stays on disk, the move is still labelled `applied`.

## 0.344.2 — Changelog Entry Releases Refuse an Emit Path Inside the Repository (2026-12-10)

A release built from a changelog entry can no longer write its manifest into the repository and then stop `recover`.

- `finalize --auto-manifest --changelog-entry` now refuses an `--emit` path that is the repository root, inside the repository, a directory, or a symlink, with `FINALIZATION-AUTO-INPUT` naming the path. The refusal comes before any release folder, planner scratch file or manifest is written.
- The path is resolved through symlinks before the check, so a link that points into the repository is refused too. An `--emit` outside the repository still builds a manifest that finalizes.
- The fenced-block scanner for changelog entries is gone. An entry file with a second `## X.Y.Z` line is refused whether that line sits in a fenced example or not, and a new entry is inserted above the first release heading.

## 0.344.1 — Exact-Path Commits Identify Their Own Commit in Two More Cases (2026-12-10)

The shared commit helper used by retire, finalization and other committing commands now names its own commit in two cases where it named none, or named the wrong one.

- A repository with the HEAD reflog turned off (`core.logAllRefUpdates=false`) no longer gets every commit reported as unidentified with no revert command. The helper's own commit always writes its reflog entry.
- When another session commits just before the helper and a pre-commit hook resets or stashes, the helper no longer names the other session's commit for revert.

## 0.344.0 — Reviews Block Only on Real Defects, and Review Findings Never Fail a Request (2026-12-10)

A strict reviewer can no longer stall a run on small findings. The orchestrating agent now decides which findings block approval.

- A new **Blocking bar** in `actions/review-work.md` is the one rule for every review: the ordinary review, each AI-Evaluation-Loop seat, and every fix check. A finding blocks approval only when it shows wrong behavior, an unmet requirement, data loss or damage, or a broken entry path.
- Findings below the bar stay in the Review section as report only, with the reviewer's own rating kept. A request-changes verdict that rests only on such findings no longer blocks approval.
- The review score is now a record only. A low score or an `Acceptance = Fail` label no longer starts a fix round by itself; blocking findings do.
- Review findings never mark a request `failed`. Blocking findings left after the allowed fix round end the request `completed-with-issues`, and a coordinated run's prompt cannot override this.

## 0.343.0 — Go Style Rules Load Whenever a Task Writes Go (2026-12-09)

Go code written by do-work now follows one written style, adapted from the Laravel Go starter app and framework.

- The new `crew-members/go-style.md` loads when a REQ writes or changes Go, in the plan agent, at implementation, and in the toolbox code review when `.go` files are in scope.
- Formatting, comments, handler order, input, context, errors, database and test rules apply to every Go change.
- The App Shape section (folder layout, the seven handler names, `services.From(ctx)`) applies only to a new Go service or one that already uses it. An existing Go project keeps its own layout.
- Naming rules: a package-qualified Go name such as `billing.Charge` now counts as the two words that names with reach need.

## 0.342.12 — The Commit Helper Finds Its Own Commit by a Reflog Marker and Writes Exact Index Entries (2026-12-08)

Replaces the two guessing steps that 0.342.10 and 0.342.11 added after a commit, and closes their known issues.

- The helper marks its `git commit` call in git's reflog and finds its own commit by that marker. It no longer reads the commit message, so a sign-off hook, a prefix hook or git's message cleanup cannot make a valid commit look unidentified, and another session's commit is not mistaken for its own.
- The helper writes exact index entries in one git call that refuses a conflicting entry. Another session's staged files below or above an owned path are never dropped, and a refusal changes nothing.
- Finalization no longer stops in manual hold in a repository with a commit-message hook.

Known issue, report only: when another session commits within milliseconds before the helper's own commit and a pre-commit hook resets or stashes, the risk message can name that other commit.

## 0.342.11 — Index Repair Keeps Another Session's Staged Files in Two More Cases (2026-12-08)

Follow-up to 0.342.10. After a commit, the CLI's commit helper brings its own staged files in line with the new commit.

- A file that another session staged at a parent path of an owned file, or below a deleted owned path, is now kept. The command reports a risk result that names the path.
- The commit id comes from git's history, not from the text git prints, so a UTF-16 log encoding no longer breaks it.

Known issues, queued as one request: a commit-message hook that changes the message (for example a sign-off) makes the helper report that it cannot identify its commit, which can stop finalization in manual hold. Entries that git's diff does not list below an owned path can still be dropped.

## 0.342.10 — Retire and Exact-Path Commits Take Only Their Own Files (2026-12-08)

The CLI's two commit helpers now commit only the paths they own. Files that another session has staged stay staged and are never swept into the commit. Before, such a file either rode along into the commit or made the command refuse.

- Retire, cleanup, timestamp repair, finalization and the publish commands no longer require an empty index. Their checks look only at their own paths.
- When a pre-commit hook reformats an owned file, the staged copy is brought in line with the commit, so no reverse change stays staged.
- When a retire commit lands but its check fails, the message names that commit for `git revert`. When the commit cannot be identified, it points to `git reflog` and gives no revert command.
- The architecture publish refuses before it creates folders when a merge is unfinished.

Known issue, queued as its own request: the step that realigns the staged copy can drop another session's staged file at a parent path of an owned file.

## 0.342.9 — The CLI Builds a Release From One Changelog Entry File (2026-12-08)

Finalization no longer needs a hand-built release manifest for an ordinary release. Write the changelog entry to a file and pass it with `finalize --auto-manifest --changelog-entry <entry.md>`.

- The CLI reads the current version, accepts only the next patch or minor version in the entry heading, finds every version mirror and changelog copy, and writes the payloads and checksums into a fresh folder beside the `--emit` path.
- It refuses an entry on a failed request, an entry with two release headings, and both release flags together. A refusal removes only the folder that run created.
- The hand-built `--release-manifest` stays for a major bump, another heading convention, or a lockfile or `package.json` payload.

Known issue: the scan that skips code blocks in a changelog mishandles unusual fences (mixed backtick and tilde markers, four-space indents).

## 0.342.8 — Delete Three Uncalled Highest-Number Helpers (2026-12-08)

Removed three helper functions that read the highest retired request number and had no caller, two in the command-line tool and one in the board tool. Their tests now use the remaining lookup. Nothing a user runs behaves differently.

## 0.342.7 — Every Resume Recovers the Merge Range From the First Merge (2026-12-08)

The restart rule from 0.342.6 covered only a crash right after the merge commit. A session that crashed after a review fix landed, but before the re-merge, could still take the wrong starting commit.

- Late discovery and worktree isolation step 1 now say the same thing for every resume: when a merge commit for the request already exists, the range starts at the commit before the first merge.

## 0.342.6 — Restarts and Review Fixes No Longer Read an Earlier Merge as an Empty Hand-Back (2026-12-08)

Two cases in the work loop merged a builder branch that was already merged, got `Already up to date.`, and stopped on a false empty hand-back.

- After a failed review, the first hand-back is renamed aside before the fix build, so the fix is really built and merged.
- A session that crashed after the merge commit now resumes at the Implementation Summary with the existing merge range instead of merging again.

## 0.342.5 — Remove an Unreachable Queue-Selection Branch (2026-12-08)

Deleted the serial-remainder branch that 0.342.0 added to queue selection. It could never run, because a plain queue pass already excludes the only case it handled. Queue selection behaves exactly as before.

## 0.342.4 — Session Handoff Surveys the Main Checkout's Own Commits (2026-12-08)

The session-handoff survey now lists commits on the main checkout's own branch that the integration branch does not have, as it already did for every linked worktree. Before, work committed on a feature branch in the main checkout was missing from the handoff.

- Each commit list stops at 20 commits and states the full count, so a long-lived branch no longer floods the handoff.

## 0.342.3 — Hidden Secret Files Under `do-work/` Are Protected Again (2026-12-08)

0.342.1 dropped every untracked hidden file under `do-work/`, so a hidden `.env` there no longer made new files ambiguous, and a plain-named copy of it could be committed. Protected inventory now drops a hidden file under `do-work/` only when it is not secret-shaped, or when it is an editor's hidden copy of a request record.

- A vim swap file beside a credential-named request record still does not block finalization.
- Restored the hidden `.env` inventory test that 0.342.1 removed, and added a finalization test for the copy case.

## 0.342.2 — Report Dates on Gallery Cards (2026-12-08)

Each repository report card in the gallery now shows its date under the title, with the time when the report's folder name has one. You no longer need to open a report to learn when it was built.

- A report without a dated folder name shows no date line.

## 0.342.1 — Drop Hidden Editor Swap Files Under `do-work/` (2026-12-08)

Protected inventory again drops all untracked hidden files under `do-work/` as editor or operating-system metadata, so opening a credential-named request record in an editor no longer blocks finalization.

- Keep the strict request-record exception, rename/copy origin checks, and protection for real secret-shaped files intact.

## 0.342.0 — Serial CLI Queue Claims (2026-12-07)

Queue advance claims one request per pass. Saved runs still resume through their member IDs, and continuous runs can admit newly eligible work.

- Removed the `--fan-out` and `--active-ceiling` CLI flags and the queue capacity and dispatch-bound fields.
- Archive duplicates still enter a hold before the pass claims eligible work.

## 0.341.3 — Serial Worktree Runs Resume from Existing Hand-backs (2026-12-07)

The work instructions now guide each request through an isolated branch or worktree and a verified merge. A resumed run can merge an existing hand-back without rerunning the builder or counting time between sessions as builder work.

- Removed the parallel run instructions and maintainer guides.
- Kept the linked-worktree survey and queue continuation in `session-handoff`.

## 0.341.2 — Retire Old Archived Requests Without a Coverage Check (2026-12-07)

Old, finished request groups and standalone requests can now retire regardless of product-area coverage or mapping. An absent or invalid area map no longer stops the preview.

- Preview still lists eligible requests, their ages, and any holds or warnings.
- Deletion still requires explicit approval and `--commit`. Retired records remain available through `do-work show`.

## 0.341.1 — Session Handoff Shows Commits in Every Linked Worktree (2026-12-07)

A fresh session can see committed work in any linked checkout before reading the integration branch history. Keep using `do-work handoff`, or invoke the renamed action with `session-handoff`.

- The survey lists each linked checkout's ahead count and unmerged commits, including detached checkouts and branches with custom names.
- A status failure produces a warning for that checkout and the survey continues.

## 0.341.0 — Find the last passing repository check with Git (2026-12-07)

After a passing repository check is recorded, the local tag `do-work-last-green` points to the exact commit tested. It is shared across linked worktrees and can be read with `git show do-work-last-green`.

## 0.340.9 — Preserve behavior coverage when trimming tests (2026-12-07)

The testing guide and audit now ask which defect a test catches and which coverage would survive its removal. Slow tests with unique coverage stay in place.

## 0.340.8 — Rerun the failing test before repeating the whole suite (2026-12-07)

A reproducible failure can be diagnosed on its own. If the isolated check passes, or the failure cannot be run alone, one full rerun decides the result. Pre-flight skips retries for commands that could not start.

## 0.340.7 — Stop test descendants when a test run is interrupted (2026-12-07)

Stopping a timed test command stops its process group and records the signal status. An interrupted heavy check can resume while retaining checks that already finished.

## 0.340.6 — Remove the session-start test runner (2026-12-07)

Starting a session still reports queue status. The hook no longer starts a background test suite that could save its result against a later commit.

## 0.340.5 — Skip the full test suite before ordinary builds (2026-12-07)

Ordinary requests can start building as soon as their focused checks finish. The full suite still runs on the completed change.

- Pre-flight reuses a matching result when one exists. It refuses to save a passing status supplied for an ordinary request.
- When the finished change fails and its starting commit has no matching result, the agent tests that starting commit in a separate checkout to find out whether the failure was already there.

## 0.340.4 — Finalization protects excluded file contents (2026-12-07)

Finalization checks the protected inventory before reading declared file preimages and uses a private Git object store for prospective commits.

- Refuse excluded manifest paths with typed evidence before writing a fresh journal.
- Recheck after lifecycle writes so newly excluded additions roll back without leaving Git objects.
- Preserve recognition of a primary commit that already landed before its journal phase was recorded.

## 0.340.3 — Calendar shows the retired work-item total (2026-12-07)

The Kanban Calendar shows the number of distinct retired work items alongside its unfiltered status totals.

- Count retired requests and exclude retired user-request groups. Retired items stay out of daily cards.
- Read updated counts when a live board reloads or a static board is regenerated.
- Omit the count when it is zero or the retirement list cannot be read. An unreadable list still produces a warning.

## 0.340.2 — Credential-named requests keep their filenames (2026-12-07)

Request records that mention credentials or secrets can now finalize under their existing filenames. Genuine secret-shaped files and their rename or copy destinations retain protection.

- Keep strict request-record names eligible for archival and subsequent work in the same run.
- Include hidden secret-shaped files in the inventory and keep the rule that excludes ambiguous additions.

## 0.340.1 — Browser Copy Tests Keep Their Historical Inputs (2026-12-07)

Browser copy checks now keep their historical inputs and run in installed projects even after the original requests are retired. Package checks distinguish those fixtures from current instructions.

## 0.340.0 — Retire Standalone Archived Requests (2026-12-07)

Retirement now includes older requests that have no parent. They use the existing age, completion, requirements-coverage and approval checks, preserve neighboring evidence files, and remain recoverable through Git.

## 0.339.0 — Repair Older Archive Records From Supported Evidence (2026-12-07)

Cleanup can repair missing historical fields using evidence from requests, related records and Git. It previews inferred values and remaining holds, preserves valid information and original text, and gathers misplaced members under their existing parent.

## 0.338.1 — Historical Parser Fixtures Stay Out of Documentation Checks (2026-12-07)

The shipped parser keeps its original legacy request sample without treating old citations inside that sample as current documentation links.

## 0.338.0 — Final Gates Stay Valid After Unrelated Commits (2026-12-06)

A coordinated integration can finish using the test result from its detached checkout even when new work lands on the branch during testing.

- The final check accepts a tested commit that includes the request's latest merge and still belongs to the branch history. Merging a fix for the request requires fresh tests.

## 0.337.2 — Board Timeline Comments State That the Forecast Runs in REQ Number Order (2026-12-07)

The Timeline forecast places waiting REQs in number order and does not copy the work loop's priority ranking. The code comments said the opposite and now match the rule. No behavior changed.

## 0.337.1 — Baseline Action Reads the Requirements File Path From the Area Map (2026-12-07)

The baseline action and the retirement preview now agree on where an area's requirements file lives: the `Requirements` cell of the area map names it. When the cell says `none`, the action writes `docs/product-requirements/<area>.md` and records that path in the cell.

## 0.337.0 — Simplify Retirement Preview Recommendations (2026-12-06)

The retirement preview names the baseline file to create or finish. Each guide group counts requests waiting only for area assignments, including requests that appear under several guides. Summary rows omit request IDs and question counts.

## 0.336.0 — Rank the Next Steps in the Retirement Preview (2026-12-06)

The retirement preview ranks area assignments and baseline work by the number of user requests each step touches. It shows which requests depend only on that step and which have other holds.

## 0.335.61 — Stop Request Number Issuance When a Folder Is Unreadable (2026-12-06)

Capture and gate-repair creation now report the folder that prevented a complete number check. This keeps a request hidden in an unreadable folder from being issued a second time.

- Both commands stop before creating the request or reserving its number.
- Warnings from unrelated folders still allow publication, and an existing repair can still accept another parent.

## 0.335.60 — Replace Multiline Request Fields In Full (2026-12-06)

`frontmatter set` now removes all lines of an old literal or folded YAML value when replacing it with a single line.

- Preserves neighboring fields, standalone comments, line endings, and request body bytes.

## 0.335.59 — Protect Staged Additions from Deletion (2026-12-06)

A staged file keeps its indexed content if its working copy disappears.

- `stage-exact-deletion` refuses missing staged additions in both dry-run and mutation modes. Ordinary tracked deletions and already-staged deletions remain supported.

## 0.335.58 — Retirement previews warn about archive path references (2026-12-06)

Retirement previews list tracked files that mention eligible archive paths so you can check for live reads before approving deletion.

- Text mentions leave eligibility intact. Independent holds, including embedded Markdown assets, still apply.

## 0.335.57 — Retired Work Items Show Their Final Status (2026-12-06)

The retired list now shows which work items completed, completed with issues, or were cancelled.

- Each new work item line copies the archived status immediately after the path.
- The 78 work items retired on December 5 now carry the outcomes recorded in Git.

## 0.335.56 — Retire Plans Show Exceptional Member Outcomes (2026-12-06)

Retirement plans surface completed-with-issues and cancelled members before you approve removing their archived records.

- The dry-run report gives each eligible exceptional member's ID, title and status.

## 0.335.55 — Project Tests Run After Retirement Commits (2026-12-06)

A project test can catch a dependency on a retired file even when the path is assembled at runtime.

- Run the project's test command once after retiring records. If a removed path breaks a test, show the exact revert command and ask whether to run it.

## 0.335.54 — Board Duration and Citation Tests Survive Archive Retirement (2026-12-06)

Retiring old requests no longer breaks the board’s checks for historical durations and citation handling.

- Duration tests verify the July 31 and August 15 medians against the original timestamps and count measurable completions in the current checkout.
- The browser test opens the historical requests in both static and live boards, copies them, and checks the references on both surfaces against the original lists.

## 0.335.53 — Folded Frontmatter Values Parse Again and Leading-Zero Hashes Are Written Bare (2026-12-05)

Two rules added earlier today are removed, because each one broke a neighbour. The folded-value refusal from 0.335.43 made `doctor` report a healthy record as blanked and name a restore to an older revision; the leading-zero quoting from 0.335.41 made `record-commit-hash --verify` reject a hash such as `0123456`.

- **What changes for an installed copy:** a record whose frontmatter holds a folded value such as `summary: >-` parses again (the field reads as its header, as before 0.335.43), so `doctor`, `cleanup` and the periodic check no longer call it `BLANKED-RECORD`. An all-digit value with a leading zero, such as the hash `0123456`, is written bare again, so the provenance check matches it. A leading `-`, a leading `:` and a trailing `:` are still single-quoted.
- **Tests:** `TestParseDocumentAcceptsFoldedBlockScalar` replaces the test that pinned the refusal, and the `0123` writer case now expects bare `0123`.

## 0.335.52 — Board Browser Probes Skip at Once When No Browser Is Installed (2026-12-05)

Each queue-kanban browser probe now looks for a browser before it builds its page. Before, 26 of the 39 probes built their page first, and the live-repository builds took 2 to 2.7 s each before the skip, which pushed the zero-probe strict-lane check past its child timeout on a loaded machine.

- **What changes for an installed copy:** nothing at run time. The board's test suite skips its browser probes in about 0 s instead of about 2 s each on a machine with no browser; the no-browser strict-lane child went from 23 s to under 1 s.
- **Tests:** a new ordinary-suite test, `TestBrowserProbesLookUpTheBrowserFirst`, reads the package's test files and fails when a `TestBrowserBehavior*` probe does not start with the browser lookup, or when it finds no probes. The zero-probe check keeps its 120 s child timeout as a ceiling; its comment now says why.

## 0.335.51 — Defer-Gate Refuses a Repair Number Already Held at Another Digit Width (2026-12-05)

`defer-gate` now refuses a new repair REQ whose number any existing REQ file holds, at any digit width. Before, it matched only the exact id, so repair `REQ-0005` was planned while `REQ-005` existed, and two REQs with one number break every reader keyed on the number.

- **What changes for an installed copy:** in create mode, a repair number held by a REQ file in `queue/`, `working/` or `archive/`, by filename or frontmatter id, stops with `DEFER-GATE-REPAIR-COLLISION` and names every holding file. It uses the same check as `capture-files`. Finding codes, exit codes and the order of the other checks are unchanged.
- **Cleanup:** the repository snapshot no longer collects or sorts reservation markers, because nothing read them after 0.335.50. The discovery walk still enters `do-work/.req-reservations/`, so `doctor` keeps reporting a REQ-named file in a folder inside it as a stray path.
- **Tests:** a new Go test refuses repair `REQ-0005` against an archived `REQ-005`, a frontmatter-only hold and a filename-only hold. The discovery test now pins the stray path and drops the marker assertions.
- **Docs:** the CLI product rules for which files count as REQs and for snapshot order no longer promise that discovery reads and orders reservation markers.

## 0.335.50 — Remove the Unused Root Search and REQ Number Allocator from the CLI (2026-12-05)

The CLI's shared repository package no longer holds `FindRepositoryRoot` or `ReserveNextRequestID`. No command called either one, so they only looked like features: the root is always `--repo-root` or the current folder, and new REQ numbers are reserved by `capture-files`.

- **What changes for an installed copy:** nothing a command does. The two functions, five private helpers used only by the allocator, and two now-unused imports are gone from `internal/repositorymodel/repository_model.go`.
- **Tests:** the four tests that pinned only the allocator are deleted. The allocator's retired-list refusal test becomes `TestDiscoverRepositoryRefusesUnreadableRetiredFile`, which keeps the discovery checks for a `retired.md` that is a folder or a symlink.
- **Docs:** two lines in the CLI lessons file no longer say the package allocates REQ numbers or imports `atomicfile`.

## 0.335.49 — Capture Refuses a REQ Number That a Record Still Holds (2026-12-05)

`capture-files` now refuses a new REQ whose number an existing REQ file or the retired list still holds. Before, it checked only reservation markers and its own exact destination paths, so once the reaper removed a committed REQ's marker, a manifest could issue the same number again under another slug.

- **What changes for an installed copy:** a capture manifest with a new REQ number held by a REQ file in `queue/`, `working/` or `archive/` (any digit width, by filename or frontmatter id) stops with `CAPTURE-COLLISION`, names the holding file and writes nothing. A number listed in `do-work/archive/retired.md` refuses the same way, and an unreadable retired list refuses with `CAPTURE-INSPECTION-FAILED`. Addenda and folds are unaffected, and a capture with no new REQ does not read the tree.
- **Tests:** four new Go tests: a held number is refused for an archived file, a four-digit working filename and a frontmatter-only id; a retired number is refused; an unreadable retired list refuses; an addendum and fold for a held number still pass.
- **Docs:** the CLI product rule "Any spelling of a number blocks a new capture or repair" names the new tests, and its Known gap line is gone. With no Known gap line left, the `core-cli` row of the product-requirements area map is now `covered`.

## 0.335.48 — Stage-Exact-Deletion Checks the Path Before It Changes the Index (2026-12-05)

`stage-exact-deletion` now refuses a modified file or a folder before the Git index changes. Before, a real run ran `git add -u` first and checked afterwards, so a refused path left its file content staged, which the commit action's rule that protected paths are never staged does not allow.

- **What changes for an installed copy:** a real run checks that the path is exactly one unstaged tracked deletion before it stages, and stages with `git rm --cached` on that one literal path, which removes only the index entry and cannot stage file content. A refused path leaves `.git/index` byte-identical, also when a file was only touched. A path that is not in the index now gets `DELETION-STAGE-VERIFY-FAILED` instead of a usage error; the exit code stays 2. An already-staged deletion and `--dry-run` behave as before.
- **Tests:** three new Go tests: a modified tracked file and a tracked folder are each refused with an empty cached diff, and a refused stage of a touched but unchanged file leaves the index bytes unchanged.
- **Docs:** the commit action's Step 5 and the CLI product rule "stage-exact-deletion stages one exact deletion" describe the new staging; the rule's Known gap line is gone.

## 0.335.47 — Cleanup Never Removes the Main Worktree or Deletes the Main Branch (2026-12-05)

`do-work-cli cleanup` no longer removes a linked worktree that has `main` checked out, and no longer deletes `refs/heads/main`, when the primary checkout sits on another branch that already contains `main`. Since 0.335.5, Pass 5 compared with the primary checkout's branch, and that change had also dropped the old protection for `main`.

- **What changes for an installed copy:** Pass 5 never lists a linked worktree on `main` as a removal candidate, so it never runs `git worktree remove` on it or deletes the branch. The comparison base is still the branch checked out in the primary checkout. `worktree cleanup` is unchanged.
- **Tests:** a new Go test puts the primary checkout on `feature`, one commit ahead of `main`, with a clean linked worktree on `main`, runs a real cleanup, and checks that the folder and `refs/heads/main` are still there.

## 0.335.46 — A Report-Only Archive Timestamp Audit Exits 1 When It Cannot Repair a Stamp (2026-12-05)

`audit-archive-timestamps` without `--fix` now exits 1 when it prints `FAILED to repair`, the same as with `--fix`. Before, it exited 0 when no repair was planned, so a caller that checks the exit code missed a stamp that Git blame cannot source.

- **What changes for an installed copy:** a report-only run of `do-work-cli audit-archive-timestamps` or `scripts/audit-archive-timestamps.sh` ends with outcome `findings` and exit 1 when an archived REQ has a stamp Git blame cannot source. The printed text is unchanged. A clean archive and a permanently refused value still exit 0. `--fix`, `--dry-run` and `repair-req-timestamps` behave as before.
- **Tests:** a Go test and a new shell case run the report-only audit on an untracked archived REQ with a future `created_at` and expect exit 1; the Go test also checks that a clean archive ends with success.
- **CLI product rules:** the Known gap line of the rule "audit-archive-timestamps reports first and fixes on request" is gone, because the code now meets it.

## 0.335.45 — The Not-a-Git-Repository Refusal Gives Rerun Guidance Instead of a Placeholder Command (2026-12-05)

When a write command runs outside a Git repository, do-work-cli no longer suggests the command `do-work-cli --repo-root <git-repository> <command>`. A caller cannot run that command as written, and the program cannot know which repository was meant.

- **What changes for an installed copy:** the `GIT-NOT-GIT-REPOSITORY` finding now has an empty `next_argv`. Its stop reason says "rerun with --repo-root set to the root of a Git repository", and its verification command stays `git rev-parse --show-toplevel`. Text output shows the stop reason and the verification command with no `next:` line.
- **Tests:** a test now rejects any `<…>` placeholder token in the next or verification command of every declared Git transaction failure.
- **CLI product rules:** the Known gap line of the rule "Each failure becomes one complete finding" is gone, because the code now meets it.

## 0.335.44 — The now Command Returns Its UTC Instant in JSON (2026-12-05)

`do-work-cli --format json now` now returns the current UTC instant in a top-level `utc_instant` string. Before, it reported success with no time in it, so a JSON caller got an empty answer.

- **What changes for an installed copy:** the JSON result of `now` carries `utc_instant` as `YYYY-MM-DDTHH:MM:SSZ` (UTC, whole seconds), the same value the text form prints. The text output is unchanged: the instant and one newline. Any argument still exits 2 with `HELPER-USAGE`. No other command's JSON changes.
- **CLI product rules:** the Known gap line of the rule "`now` prints the current UTC instant" is gone, because the code now meets it.

## 0.335.43 — The Frontmatter Reader Refuses a Folded Block Value Instead of Misreading It (2026-12-05)

The frontmatter reader inside `do-work-cli` now refuses a folded block value such as `title: >` instead of reading it as the single character `>`. A wrong value read without a warning was worse than a refusal, and the suite's quoting rule never allowed folded values.

- **What changes for an installed copy:** a REQ or UR field whose unquoted value starts with `>` (`>`, `>-`, `>+`, with or without an indent digit) fails the parse with an error that names the field and its line. Discovery lists that file as a damaged record, and `frontmatter get` on it exits non-zero. Rewrite the value as a `|` literal block or a single-quoted value. Quoted values such as `'>'` and values with `>` later in the text read as before.
- **CLI product rules:** the Known gap line of the rule "Lists, nested maps and literal blocks are read" is gone, because the code now meets it.

## 0.335.42 — The Shared Version Reader Refuses a Plus or Minus Sign (2026-12-05)

The version reader inside `do-work-cli` now accepts only ASCII digits in each part of `major.minor.patch`, as its rule always said. Before, `+1.0.0` was read as `1.0.0` and `-0.0.0` as `0.0.0`, so a release or mirror check could pass on a version it should have called unreadable.

- **What changes for an installed copy:** the release version check and the release-mirror check report a version with a `+` or `-` sign in any part as unreadable. Bare versions such as `0.335.41` behave as before.
- **CLI product rules:** the Known gap line of the rule "Versions compare strictly" is gone, because the code now meets it.

## 0.335.41 — frontmatter set Refuses Old Field Names and Non-Canonical Values, and Quotes Values YAML Would Misread (2026-12-05)

`do-work-cli frontmatter set` now writes only what the Schema Read Contract allows: the current field name and, for a field with a fixed set of values, exactly one of those values. Values a YAML reader would turn into syntax or a number are now single-quoted.

- **What changes for an installed copy:** `frontmatter set` refuses an old field name such as `dependencies` with `FRONTMATTER-FIELD-ALIAS` and names the current one. It refuses a value such as `domain back_end`, `Backend` or `urgent` with `FRONTMATTER-VALUE-NOT-CANONICAL`, naming the value to write or listing the allowed ones. Both exit 1 and leave the file unchanged. A value of `-`, a value that starts with `-` or `:`, a value that ends with `:`, and digits with a leading zero such as `0123` are now written in single quotes. Stamps, plain numbers, kebab-case values and paths stay bare.
- **Docs that now match the code:** the cleanup action's step for restoring blanked REQ files runs `cleanup --restore-blanked <path>` (the old steps called `blanked-req-scan --restore`, which the command refuses). The forensics guide gives the stale-REQ info limits and the real hotspot and missing-qualification rules. `builder_decided` is read in any letter case. New REQ numbers are reserved only inside `capture-files`.

## 0.335.40 — Board Testing Page Accepts Names and Feedback Written in Non-Latin Letters Up to the Stated Limits (2026-12-05)

The Testing page's tester name (80) and returned feedback (10000) limits now count characters on the server, as the browser input and the error messages always said. Before, the server counted bytes, so a 50-letter Cyrillic or Greek name passed the browser and was then refused with "must be at most 80 characters".

- **What changes for an installed copy:** `POST /api/testing/profile` and `POST /api/testing/status` accept up to 80 letters in a tester name and up to 10000 letters of feedback in any script. Latin-only input behaves as before.
- **Board product rules:** the kanban-board rules have no Known gap left, and the area map marks the area `covered`.

## 0.335.39 — Live Board Drops Old Recently Done Cards and Stale Future-Stamp Warnings Without a File Change (2026-12-05)

The live board (`do-work-board board serve`) now moves a REQ out of Recently done when its completion leaves the window, and drops a `⚠ future stamp` flag and its warning once the stamp is no longer ahead of the clock. Before, both stayed until some `do-work/` file changed, so the live board could disagree with a fresh static board for hours.

- **What changes for an installed copy:** on a cached response the live board rebuilds Recently done and the future-stamp flags and warnings from the same instant as its generated-at time. The verify findings and request activity read the same fresh Recently done list. Parsing and Markdown rendering stay cached.
- **Warning order:** future-stamp warnings now come last in the warning banner, sorted like the cards, on both the live and the static board.

## 0.335.38 — Board Guide, Board Action and Durations Page Text Match What the Board Does (2026-12-05)

The board's user guide, its action file and the Durations page now describe what the board really does. Writing the board's product rules found ten places where the text had fallen behind the code. Board behaviour does not change.

- **Board guide.** A done card's span is labelled `wall time …` and starts at the REQ's earliest work stamp, not at `claimed_at`. `last activity` no longer claims credit for builder commits inside a merge. Copy keeps code exact, while plain quoted prose gains titles like other prose.
- **Board action.** A `depends_on` id recorded in `do-work/archive/retired.md` counts as met with no warning. The Blocked drawer rows appear on any card that has `blocked_by`.
- **Testing writes.** One board makes its testing writes one at a time. There is still no file locking against other programs.
- **Durations page.** Its summary and empty-state text say "completed REQ", because a sample can come from any completed REQ with a work stamp and a completion stamp, archived or not.
- **Board prime.** The prime states that `generate` output is build output, not one of the three places the tool writes project files, and that `frontmatter get` also needs no project. Its Stakes lines link to the board's product rules in the repository.

## 0.335.37 — Update Guide Names Every File an Update Writes, and the Updater Prime Links Its Product Rules (2026-12-05)

The version guide now lists everything an update writes. Before, it said an update changes nothing outside the skill folders, the Just section and the hook settings.

- **Two missing writes named.** `actions/version.md` now says the update also refreshes the marked do-work section of `CLAUDE.md`, and regenerates the report gallery page after a verified install that changed files. A gallery failure is only a warning. Both behaviours already shipped, so nothing changes in what an update does.
- **The updater prime points at its rules.** `tools/prime-do-work-update.md` no longer restates the update rules. Its scope sentence, its do-not-edit list and its Stakes lines link to the suite-update product rules in the repository, each with a reason and a named test.

## 0.335.36 — Handoff Shorthand Renamed to run-parallel-handoff So the AI Stops Reading It as a Typo (2026-12-05)

The shorthand that stops a session and hands off to a fresh one is now `run-parallel-handoff`. The AI read the old name `phandoff` as a typo of "handoff" and never looked it up.

- **A name that reads as a command.** `run-parallel-handoff` is listed in the Aliases of `crew-members/communication-style.md` and routes to `actions/restart-with-parallel-handoff.md`. The old name `phandoff` still works.
- **Not caught by `run`.** The handoff routing row in `SKILL.md` now sits above the bare `run` row, so the new name never starts a queue run.
- **Aliases first, typo second.** The Aliases list now says to check it before reading a standalone token as a typo.

## 0.335.35 — Board Verify Finish-Gap Line Ignores a Completion Stamp Dated in the Future (2026-12-04)

The board's `verify` command (the VERIFY panel) no longer hides its "claimed, none finished" line because of one completion stamp dated in the future. Before, a `completed_at` written in local time with a `Z` suffix could hide the line for hours.

- **Same skew rule for both stamps.** When `verify` decides how long claims have waited without a finish, it now skips a `completed_at` more than 2 minutes ahead of the clock, the same way it already skipped a future `claimed_at`.
- **A new test pins it.** A board with a claim 6 hours old, a completion 3 hours ago and a completion stamped 4 hours ahead reports `none finished for 3h0m`.

## 0.335.34 — Report Gallery Sample Designs Collapse Like the Month Groups (2026-12-04)

The static report gallery now puts its sample designs in one "Sample designs · N designs" group styled like a month row. After 0.335.31 closed every month of repository reports, the always-open sample grid had become the longest part of the page.

- **Closed after the reports, open without them.** The sample group starts closed when the repository has reports and open when it has none, so the samples stay the main content of an empty gallery. A gallery with reports and no samples keeps its plain "No samples yet." section.
- **In-page links open their group.** The **Sample designs** nav link, a sample **Permalink** and a worked report's **#** link each open the closed group that holds their target, on page load and on a click.
- **Search and previews unchanged.** The report search filters only the month groups and leaves the sample group alone. The sample cards, copy-name buttons, previews and starters are unchanged.
- **What changes for an installed copy:** regenerate the gallery (`do-work-toolbox ai-report gallery`) to get the collapsible sample group.

## 0.335.33 — Route A Records No Longer Need Triage, Plan or Orientation Sections (2026-12-04)

A simple (Route A) REQ now ends with a shorter record. `advance` stops asking it for `## Triage`, `## Plan` and `## Orientation`, and it accepts the `review_at` stamp as proof that the review ran.

- **Review evidence moves to the stamp.** For Route A, `advance` accepts `review_at` or a `## Review` section. A clean review writes only the stamp; a review that leaves a finding still writes the section.
- **A re-claimed REQ reviews again.** A `review_at` older than the re-claim (recovery keeps every stamp) does not count, so the new attempt writes a `## Review` section.
- **One place states the Route A record.** work.md (**Request Files as Living Logs**) lists what a Route A record holds, and the triage, plan, review and orientation steps point to it. The Plan Skip Note is Route B only, and the Triage template drops its `**Planning:**` line.
- **Mechanical captures use the Simple template.** An `effort-mechanical` REQ no longer carries the Complex sections.
- **Old records stay valid.** A Route A record that still has the old sections advances and finalizes as before. Routes B and C keep every requirement.

## 0.335.32 — A Stale Restatement Found in Review Is Deleted to a Pointer, Never Reworded (2026-12-04)

A review that finds a stale copy of a rule now has one fix: delete the copy down to a pointer to the rule's home. Before, review-work.md said such a copy was a finding but not how to fix it, so fixes reworded the copy and it could drift again.

- **The remedy lives in one place.** review-work.md Step 6, Restatement Sweep item 3, now says the fix deletes the stale copy to a pointer, widens the home when the pointer's case is missing there, and never rewords the copy. A lesson bullet is history, so it is annotated instead.
- **Two callers point instead of restating.** work-review-reference.md (**Restatement sweep (MUST)**) and fan-out-reference.md (**Restatement sweep and wave-end set-aside**) are now one pointer sentence each to Step 6. The fan-out section also drops a wrong citation of work.md Step 7.
- **Shorter files.** The three action files lose 169 words and gain 62.

## 0.335.31 — Report Gallery Cards Share One Size, Grouped by Month with a Search Box (2026-12-04)

In a repository with hundreds of reports, the gallery was one long grid of bare titles, and Markdown reports showed unreadable screenshots of raw text. Now every card shows its report at one size, and reports sit in closed month groups with a search box.

- **One cover size for every card.** An HTML report shows its screenshot. A Markdown report shows its opening text in the page font, and an older Markdown screenshot is ignored. A report with no screenshot yet shows a quiet placeholder with its title and kind.
- **Missing screenshots are captured for you.** `ai-report gallery` now screenshots HTML reports that have no preview yet, and never re-captures an existing one. Without Chromium it still writes the page and prints one warning with the number of missing previews. `do-work update` never starts a browser, and `--capture-previews` now skips Markdown reports.
- **Month groups and search.** Repository reports sit in one closed group per month, newest first, each with a report count, and undated reports come last. A search box filters cards by title, path and kind and shows "N of M" per month. Escape or an empty box restores the closed groups. Without JavaScript the box stays hidden and the groups still open by click.
- **Cleaner cards.** Card titles stop at three lines, with the full title on hover. The light page is white, the "Design unavailable." line is gone, and the dark theme is unchanged.
- **After updating an installed copy:** the first `do-work update` to this version keeps the old gallery page and prints one gallery warning. Run `ai-report gallery` once to regenerate it.

## 0.335.30 — Qualify and Scope Drift Ignore Function Names, Flags and Versions in Backticks (2026-12-04)

A REQ that named a function, flag, finding code or version in backticks beside its file paths was refused by the qualify or scope-drift check, because every backticked token counted as a path. Now only tokens that look like paths count, so builders no longer have to keep identifiers out of backticks.

- **One path rule.** On a `## Scope` "Files I will touch" bullet or an `## Implementation Summary` bullet, a backticked token is a path when it contains a slash, ends in a lowercase file extension such as `.go` or `.md`, or names an existing file at the repository root such as `VERSION` or `justfile`.
- **What no longer raises a finding.** Tokens such as `renderThing`, `--dry-run`, `os.Lstat`, `0.335.28` and `RETIRE-LESSONS-INDEX-BLOCKED` no longer cause `QUALIFY-CLAIMED-PATH-MISSING`, `QUALIFY-PATH-NOT-IN-DIFF`, `SCOPE-UNDECLARED-TOUCH` or `SCOPE-DECLARED-NOT-TOUCHED`. The `advance` gates and file association use the same rule.
- **Unchanged.** A bare path without backticks is still not read, and the unmatched-backtick refusals, finding codes and severities stay the same.
- **Known limit.** On a case-insensitive disk such as the macOS default, a backticked lowercase `version` still matches the root `VERSION` file.

## 0.335.29 — Review Recommends "Fix None" for Report-Only Findings (2026-12-04)

Fixes were being queued for findings nobody needed fixed, and one small rule kept spreading into new places with each fix. Now review-work recommends fixing nothing by default, and suggests deleting a spreading rule instead of patching it again.

- **"Fix none" is the recommended option.** When report-only findings are offered to the maintainer as a choice, `actions/review-work.md` Step 10 makes "fix none" the recommended option.
- **"Remove the rule that causes it" is also offered** when the findings come from one small rule that has already spread into a third caller.
- **Routing is unchanged.** Only `impact-critical` findings auto-queue, and every other finding still ends `→ report only` and creates no REQ. Actions that defer to Step 10, such as the toolbox `code-review`, inherit the new default.

## 0.335.28 — Board Verify Says When Nothing Has Finished, and Flags a Single Claim Only After 8 Hours (2026-12-04)

On a slow but healthy day the board's VERIFY panel showed one warning for every REQ claimed longer than 3 hours, and when the whole run stopped finishing it said nothing new. Now verify reports a stalled run once, and a single claim only when it is really old.

- **One line when nothing finishes.** `do-work-board` verify and the board's VERIFY panel add one `claims-without-recent-finish` line when REQs are claimed and none has completed for 2 hours. The clock starts at the newest completed REQ or the oldest claim, whichever is later, so the first claim of the morning does not trip it. A cancelled REQ does not reset the clock.
- **A single claim is reported after 8 hours, not 3.** The `claim-needs-attention` threshold is now 8 hours. Its code comment no longer says it mirrors a Crash Recovery time, because Crash Recovery names none. `open-work --format json` reports 480 in `stale_claim_threshold_minutes`, and `do-work status` class C7 follows it.
- **Reports only.** Both lines authorize nothing: verify's exit code rule and recovery are unchanged.
- **Status guide.** The C7 row reads "claim past threshold" instead of naming 3 hours.

## 0.335.27 — Feedback Triage States the Remedy Rule Once (2026-12-04)

`validate-feedback` stated its Accept remedy rule in five places and forbade naming the mechanism, which the original rule never said. It now states the rule once, in the user's words, so a triage writer reads one instruction instead of five slightly different ones.

- **One statement.** The Step 5 Accept verdict asks for the remedy in one line: the condition it applies to and the safe outcome. When there is reason to think another mode or configuration shares the condition, the triage checks it and names it.
- **"Never the mechanism" is removed.** A remedy may name the mechanism when that helps.
- **Short reminders only.** The Step 6 Accept option points back to Step 5, and the Output Format's `Remedy (if Accept)` line keeps a one-line reminder. The separate other-modes paragraph, its example and the Verification Checklist item are deleted.

## 0.335.26 — Lessons-Index Token Counts Become Rough Estimates, and Link Refusals Stop Naming a Command (2026-12-04)

The `Tokens` value in `do-work/lessons-index.md` is now a rough order-of-magnitude estimate, so no command has to keep it exact after a lesson edit. Every new writer of a lesson satellite had to refresh an exact count, and each one that forgot it left a stale value.

- **Tokens is the nearest power of ten.** The value is the nearest power of ten of `ceil(bytes / 4)`, written as `100`, `1,000` or `10,000`. It is written when the row is created and changed only when the prime audit flags it. The required-lessons budget stays 2,000 tokens and selects the same satellites.
- **The prime audit flags only a factor-of-ten miss.** `LESSONS-INDEX-ESTIMATE-DRIFT` now fires when a satellite's measured size is at least ten times the indexed value, or at most a tenth of it. Old exact counts in a project stay inside that range, so they need no migration.
- **The refresh is gone.** Moves, retire and finalization no longer rewrite the index. The `RETIRE-LESSONS-INDEX-BLOCKED` refusal and retire's `refresh-lessons-tokens` change kind are removed.
- **One neutral link refusal.** `LINK-REWRITE-BLOCKED` now says "commit or restore them, then run the same command again" for every caller, instead of naming a command per caller. Finalize still adds its own "run finalize again" line.
- **Baseline wording.** `baseline` Step 7 now says a removed lesson bullet refreshes the row's families and coverage, not its size.

## 0.335.25 — Link-Rewrite Refusals Name the Command to Run Again (2026-12-04)

When a command moves a file and a document that links to it has uncommitted changes, the `LINK-REWRITE-BLOCKED` refusal told every caller to "run the transition again", a command that clarify, the defer gate and finalize do not have. Now the refusal names the command that refused.

- **Each caller names its own retry.** The answer command, the defer-gate command, the lifecycle command (for example complete) and the finalize command each appear in their own refusal. When the refusal fires, which paths it names and its finding code are unchanged.
- **Stakeholder answers wording.** `stakeholder-answers` Step 7 now says the answer command stages only its planned targets, which include link rewrites.
- **Cleanup prose matches 0.335.24.** `cleanup.md`, the cleanup guide and one CLI lesson no longer say that mixed tracked and untracked stale runs are refused; they describe the split sweep and the `git restore` hint.

## 0.335.24 — Stale-Run Sweep Deletes the Mixed Tracked and Untracked Runs That Cleanup Lists (2026-12-04)

`cleanup --dry-run` listed old run folders that hold both committed files and an untracked hand-back as stale, and `cleanup --sweep-stale-runs` then refused the same folders with `CLEANUP-GROUP-REFUSED`. Now the listing and the sweep run one check, so every run the listing offers is one the sweep deletes.

- **Mixed runs are swept whole.** Committed files are deleted through the guarded Git transaction and can be restored from Git. Untracked files, ignored or not, are deleted after that and have no Git recovery, as before.
- **Dirty runs are held, not offered.** A run whose committed files carry uncommitted edits is listed as `CLEANUP-STALE-RUN-HELD` with a reason that names the file.
- **Late changes still stop the sweep.** Every run is re-checked before the Git transaction, and its untracked part again before removal. A run that changed after planning is refused and keeps its files; a refusal after the transaction names the `git restore` command that brings the committed files back.

## 0.335.23 — Retire Refreshes the Lessons-Index Token Count of Satellites It Rewrites (2026-12-04)

`retire` rewrote links inside lesson satellites but left their `Tokens` cell in `do-work/lessons-index.md` at the old value, so capture's lesson budget read a wrong size. Now retire refreshes that cell in the same commit, through the same helper lifecycle moves use.

- **One token-refresh helper.** Lifecycle moves, clarify, the defer gate and retire all compute `Tokens` with the same code, so the rule and the table parsing have one copy.
- **The index change is part of the retire plan.** It goes through retire's plan check, transaction and rollback like every rewritten document. A dirty `do-work/lessons-index.md` stops the commit with `RETIRE-TRANSACTION-FAILED`, and the dry-run change list labels the entry `refresh-lessons-tokens`.
- **A broken row refuses.** When the satellite's row does not line up with the table header, retire refuses with `RETIRE-LESSONS-INDEX-BLOCKED` in both `--dry-run` and `--commit` and changes nothing. No index, no `Tokens` column or no row for the satellite still means no index change.
- **Known gap.** `cleanup`'s documentation-link rewrite does not refresh the index yet.

## 0.335.22 — Auto-Manifest Refuses a Bad Earlier Merge as Input Before Its Dry Run (2026-12-04)

`finalize --auto-manifest` checked provenance only after its dry run, so with a release manifest a bad `--earlier-merge-hash` was refused by the release guard with a message that did not name the bad field. Now it is refused first, as an input error that names `earlier_merge_hashes`, and nothing is written.

- **Provenance is checked before the dry run.** An invalid or unresolved `--earlier-merge-hash`, or `--provenance primary_commit` with an earlier merge, now returns `FINALIZATION-AUTO-INPUT` with the validator's message instead of `FINALIZATION-PREPARE-REFUSED`. An unknown provenance mode or a bad `--implementation-hash` also gets this code now. Valid input behaves as before.
- **One provenance check for every entry path.** The manual manifest, the auto-manifest and journal resume all call the same function, so the messages are identical.
- **New tests** cover a valid-hex earlier merge that names no commit, and an earlier merge whose only shipped change is a version-only `package.json` edit (refused with `RELEASE-WITHOUT-SHIPPED-CHANGE`, with a dependency change as the accepted control).

## 0.335.21 — Closing Finalization Accepts a Listed Dirty Lessons Index and Names Refused Paths (2026-12-04)

A closing finalization that had to rewrite a dirty linking document refused with a message that named no file, even when the manifest listed that document for the commit. The REQ's own lesson edit then had to go in by a separate commit after finalization, which the Step 9 contract does not allow. Now the lesson edit and the link rewrite land in the one finalization commit.

- **A listed dirty document is accepted.** When a document the closure must rewrite has uncommitted changes and the manifest lists it in `commit_paths` (for example through `finalize --auto-manifest --extra-path`), prepare records its current bytes by digest and the finalization commit carries your edit plus the rewrite.
- **A refusal names its paths.** Every finalization refusal from the lifecycle plan that carries paths now lists them in `affected_paths` and adds the next step: commit or restore each named path, or list it in `commit_paths`, then run finalize again. The refusal text itself is unchanged.
- **An unlisted dirty document still refuses** and changes nothing.

## 0.335.20 — Clarify Answers and Gate Deferrals Rewrite Links to the Records They Move (2026-12-04)

0.335.18 made request-state moves rewrite links to the records they move, but three other commands still moved records and left dead links: a clarify answer that archives a REQ, the same answer when it closes the UR, and a repository-gate deferral that returns a REQ to the queue. Now all of them rewrite those links in the same commit as the move, or refuse and change nothing.

- **Every publication plan that moves a file plans the rewrite.** The plan finalizer reads the plan's moves and repoints links in tracked Markdown outside `do-work/`, so no command needs its own code. The lessons-index Tokens cell of each rewritten document is refreshed in the same commit.
- **A dirty linking document refuses first.** If a document that needs the rewrite has uncommitted changes, the command refuses `LINK-REWRITE-BLOCKED` before any write and names that document.
- **One move-link planner.** Request-state transitions and publication commands now call one shared planner. Each caller keeps its own rule for which uncommitted changes it accepts.

## 0.335.19 — A Question Only the User Can Answer Never Holds a Claim (2026-12-04)

A coordinator kept two REQs claimed for about 10 hours, waiting for the maintainer to answer a question. The rule it read said a blocking question becomes a `pending-answers` follow-up, but not what happens to the REQ itself. Now one rule says it: the REQ finishes on its default and the user confirms later.

- **One home for the rule.** Work-selection Step 3.5 now covers every question only the user can answer, whether it comes from capture, the build or the integration. When the question has a defensible default, the REQ finishes on it, records it as an escalated decision with value and risk, and Step 8 opens a Confirm follow-up. A REQ never holds a claim while it waits for a person.
- **The coordinator shape points to Step 3.5.** `actions/fan-out-reference.md` no longer restates the rule in a shorter form.
- **Intent failure needs no defensible choice.** The Intent row in `actions/work-reference.md` Failure Classification applies only when no defensible choice exists, so failing and recapturing is not an option for a question that has a default.
- **Step 3.5's skip line skips only the Open Questions scan.** A REQ with no Open Questions section still follows the step's first paragraph when a question comes up later.

## 0.335.18 — Closing a UR Rewrites Links to the Records It Moves, in the Same Commit (2026-12-04)

Closing a UR moves its archived REQs into the UR's archive folder, and until now every link to the old paths broke: twice in one run, lesson links went dead and one released lessons file shipped with a broken link. Now the move rewrites those links in the same commit, or refuses and changes nothing.

- **Every lifecycle move repoints its links.** When claim, complete, cancel or another transition moves a tracked record, links to the old path in tracked Markdown outside `do-work/` are rewritten to the new path in the commit that moves the record. Each link keeps its form and its `#fragment`.
- **Blob URLs are covered.** A link written as this repository's own GitHub blob URL is rewritten as a blob URL. Owner and repository come from the `origin` remote; with no GitHub origin, only relative links are rewritten.
- **The lessons index stays exact.** When a rewritten file is a lesson satellite, its row in `do-work/lessons-index.md` gets the new token count in the same commit.
- **Unsafe rewrites refuse.** A dirty or unreadable linking document stops the transition with `LINK-REWRITE-BLOCKED`, before any file changes. Commit or restore the document, then run the transition again.
- **One link rewriter.** `cleanup`, `retire` and lifecycle moves now share one link model, so `cleanup` and `retire` also repoint first-party blob URLs. `actions/cleanup.md` and `actions/retire.md` say so.
- **Hand-written finalization manifests list the rewritten documents.** They belong in `commit_paths`; prepare names any that are missing, and `finalize --auto-manifest` adds them itself.

## 0.335.17 — Finalizing a REQ That Reached Main in Two Merges Counts Both Merges (2026-12-04)

When a REQ reached main in two merges and the last one added only maintainer files, the release guard refused the release, so the integrator had to archive the older merge instead of the revision the heavy lanes verified. The integrator can now name the REQ's earlier merges, and the guard counts each of them without counting other work that landed in between.

- **New manifest field `earlier_merge_hashes`.** A finalization manifest with `supplied_commit` provenance can list the REQ's earlier merges, oldest first, next to the last merge in `implementation_hash`. `finalize --auto-manifest` fills it from one `--earlier-merge-hash` flag per merge.
- **Each merge is read on its own.** The release guard reads every listed merge by its own first-parent diff with the same shipped-root rule as before, so a commit from other work between the merges never makes a maintainer-only REQ releasable.
- **Bad lists are refused.** An entry that is not on the last merge's first-parent line, repeats, is the last merge itself, or is not a commit hash is refused, and so is the field under `primary_commit`. Each message names the field.
- **The refusal points to the fix.** `RELEASE-WITHOUT-SHIPPED-CHANGE` now tells an integrator whose REQ reached main in more than one merge to list the earlier merges. `actions/work-reference.md` and `actions/work-finalization-reference.md` describe the field and the flag.

## 0.335.16 — do-work-cli Test Binaries Remove the CLI Temp Folders They Build (2026-12-04)

Each run of the do-work-cli tests left a 19 MB CLI build folder in the temp directory, and one maintainer machine had 55 of them (about 1 GB) after three hours. The test binaries now remove those folders when they exit, pass or fail. Nothing in the skill's behavior changes.

- **Three test packages clean up after themselves.** The lifecycleadvance, nextselection and finalization test binaries record the folder they build the CLI into and remove it after the tests run, whatever the exit status, the same way suiteinstall already did.
- **Half-built finalization templates are removed too.** Finalization's two lazy repository templates are recorded right after they are created, so a failing `git add` during setup no longer leaves a partial template behind.
- **Each package proves it.** New tests re-run the package's own test binary with a private temp directory, once passing and once failing, and fail if anything is left behind. The finalization and nextselection checks run only with `DO_WORK_HEAVY_TESTS=1`.
- **Lesson links fixed.** Links in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` that pointed at old archive paths now point at the folders their user requests were archived into.

## 0.335.15 — Deleting Old Requests Routes to Retire, and Run Rules Name the Gate-Deferred Exception (2026-12-04)

Asking to delete old requests used to land on `cleanup`, which said it never deletes work items and pointed nowhere. That request now reaches `retire`, and the prose that still contradicted this release wave now matches what shipped.

- **"Delete old requests" routes to `retire`.** The router sends `delete old requests` and `remove old requests` to `actions/retire.md`. Both of `cleanup`'s "does not delete work items" statements now name `retire` as the one action that removes old finished work items.
- **Naming a gate-deferred REQ no longer reads as a dependency bypass.** `do-work run REQ-NNN` skips `depends_on` for a named REQ, except one that a red gate deferred behind a repair: that REQ keeps all of its `depends_on`. The run options, the simple-REQ runner, the blocked-dependency message and the work guide now say so, matching what `claim` and selection already do.
- **Background-agent rules name the stale-run sweep.** `crew-members/background-agents.md` (all three packages) said cleanup deletes only `consumed` runs. It now says that is what cleanup does on its own, and that any other run goes only when the user passes `--sweep-stale-runs`.

## 0.335.14 — Retire Removes Old Covered Requests From the Archive (2026-12-04)

Nothing in the suite removed a finished work item, so the archive only grew and old REQs kept showing up in every search. The new `retire` action removes old finished URs once the baseline covers their areas, and Git keeps every removed file.

- **`do-work retire` removes old, covered user requests.** `do-work-cli retire [--older-than Nd]` plans which archived UR folders are safe to remove: every REQ finished, the newest `completed_at` older than the limit (default 30 days), not under `archive/hold/`, and every area the REQs map to marked `covered` in `<project-root>/docs/product-requirements/areas.md`. Each held UR is listed with every reason.
- **Nothing is deleted without `--commit`.** The bare command and `--dry-run` only print the plan. `--commit` rechecks the plan on a fresh read, deletes the files, writes one line per removed id to `do-work/archive/retired.md`, repoints relative links in repo docs to those lines (absolute URL links stay as they are), and makes one commit that `git revert` undoes. Any failure rolls everything back.
- **A repository without an area map is refused.** `retire` names the `baseline` action and changes nothing.
- **`do-work-cli show REQ-NNN` prints a removed file.** It reads the file from the batch commit its `retired.md` line names, byte for byte.

## 0.335.13 — Claim Waits for a Gate Repair, and the Board Sees Hidden Worktree Edits (2026-12-04)

Two entry points kept their own copy of a rule that the run already shared, so they could disagree with it. Naming a gate-deferred REQ to `claim` no longer skips its repair, and the board no longer calls a builder worktree clean while cleanup would ask before removing it.

- **An explicit claim of a gate-deferred REQ waits for its repair.** `claim REQ-NNN --provenance explicit-req` on a REQ that a red gate deferred behind a repair now refuses with `CLAIM-DEPENDENCY-FAILED` and leaves the REQ in the queue until the repair is done. An explicit claim of any other REQ still bypasses `depends_on`. Claim and run selection now call the same rule.
- **The board's `verify` counts edits that Git hides.** A file flagged assume-unchanged or skip-worktree in a builder worktree is now reported as uncommitted work, the same as cleanup decides, so `verify` no longer offers that worktree as safe to remove. A skip-worktree file that is missing in a sparse checkout is still not counted.
- **An unreadable index is reported as unknown.** When `verify` cannot read the worktree's index flags, it reports the worktree's state as unknown and asks for a manual check, never as clean.

## 0.335.12 — Closing a REQ That Changes a Rule Updates Its Requirements File (2026-12-04)

A product-requirements baseline stays true only if every rule change reaches it. The Lessons-Capture Phase now tells the closing agent to edit a changed rule in its one home, so the baseline no longer lags behind the REQs that changed it.

- **A changed rule is edited where it lives.** When a REQ changed a rule in force, the closing agent edits that rule in the area's requirements file under `docs/product-requirements/`, found through `areas.md`, in the same commit as the change.
- **A missing area file is reported, not created.** If the feature area has no requirements file yet, the hand-back says so.
- **A late rule edit is committed at finalization.** An edit made after the implementation commit goes into the finalization manifest with the lesson paths.
- **Projects without a baseline see no change.** With no `docs/product-requirements/` folder, the step is skipped silently.

## 0.335.11 — Feedback Triage Remedies State Their Condition and Safe Outcome (2026-12-04)

Three follow-up bugs from one earlier review came from remedies that prescribed a mechanism, or named only the mode the reviewer tried. `validate-feedback` now writes each accepted remedy as the condition it applies to and the safe outcome when that condition holds.

- **An Accept remedy names its condition and safe outcome, never the mechanism.** It still fits one line. The Output Format's `Remedy (if Accept)` line and the Verification Checklist ask for the same thing.
- **Accept checks other modes and configurations.** When there is reason to think another mode or configuration shares the condition, the triage checks it and names it on the Remedy line.
- **A Discuss item answered Accept follows the same rule.** The Step 6 Accept option asks for the condition, the safe outcome, and each mode or configuration that shares the condition.

## 0.335.10 — Archive Readers Treat a Retired Id as Resolved (2026-12-04)

The coming retire command removes finished request files and lists their ids in `do-work/archive/retired.md`. Without this release, a REQ that depends on a retired id would never become ready, and cleanup and the board would report the id as missing.

- **A retired dependency is met.** A `depends_on` id with no request file and a line in `retired.md` counts as met in next-selection, claim, queue-mode advance and the board. A request file on disk is always judged by its own status, even if `retired.md` also lists its id.
- **Cleanup stays quiet about retired ids.** Pass 1 no longer reports a retired id in a UR's `requests:` array as "found nowhere". Pass 2 leaves a loose archived REQ of a retired UR in place without a warning. Pass 4 counts a retired REQ named in a run manifest as finished, so that run can become stale.
- **The board knows retired ids.** Its verify checks skip retired ids in the checkpoint, worktree-leftover and calibration checks. Cards, the drawer and Copy say "retired" instead of "not found". Calendar, Durations and Timeline say they cover only request files still on disk, and the live board refreshes when only `retired.md` changes.
- **An unreadable `retired.md` resolves nothing.** Every reader then treats the id as missing, as before, and the board shows one warning that names the file.
- **Commands that act on one named request still answer "not found"** for a retired id, because there is no file to act on.

## 0.335.9 — Cleanup Leaves an Unreadable Missing Worktree Untouched, and Worktree Cleanup Removes Only Its Own Record (2026-12-04)

One linked worktree whose folder was missing and whose Git records cleanup could not match, for example a moved worktree created with `git worktree add --relative-paths`, stopped cleanup Pass 5 with `WORKTREE-ENUMERATION-FAILED`, so no other worktree was cleaned. Separately, `do-work-cli worktree cleanup` ran a repository-wide `git worktree prune`, which also deleted the records of unrelated missing worktrees, for example one on an unmounted disk.

- **Cleanup leaves that worktree untouched and cleans the others.** Locked or not, it is reported as `WORKTREE-RETAINED`, or as `WORKTREE-REQUIRES-CONSENT` for an unlocked `worktree-agent-*` lane, and its branch stays protected. Only `--discard-worktree <name>` removes an unlocked builder lane, as before, and a locked worktree is never removed.
- **`worktree cleanup` removes only its own record.** It runs `git worktree remove -- <path>` (folder present or missing) and then `git branch -d`, with no `git worktree prune`.
- **The by-hand cleanup steps match.** `fan-out-reference.md` and `work-reference.md` no longer end the one-worktree cleanup with `git worktree prune`.

## 0.335.8 — Cleanup Lists Stale Run Directories and Deletes Them Only With --sweep-stale-runs (2026-12-03)

Pass 4 of `cleanup` swept a run directory only when its manifest said exactly `Status: consumed`, so runs that ended without that stamp stayed forever; this repository had 67 of them and a consumer had 5.2 GB. Cleanup now lists each stale run with its size and the reason, and deletes stale runs only when the user asks for it.

- **A stale run meets four conditions.** Every REQ id in its root `manifest.md` is one archived request with a stopped status, no queue or working request names the run or those ids, no checkpoint claim holds them, and nothing in the run changed for 14 days. Age alone never qualifies a run, and a run with no manifest, or with any input cleanup cannot read, is kept.
- **Every cleanup call reports, none deletes on its own.** Each stale run is listed as `CLEANUP-STALE-RUN` with its path, total bytes and reason, and old runs that stay are listed as `CLEANUP-STALE-RUN-HELD`. The reports never change the exit status, and with no stale run Pass 4 output is unchanged. The report names the deleting command only in its stop reason, never in `next_argv`, so an agent that follows `next_argv` cannot delete anything.
- **`cleanup --sweep-stale-runs` deletes, after a final check.** Preview with `--dry-run --sweep-stale-runs`; the flag is refused with `--commit`. Just before deleting, cleanup checks each run again on a fresh read and compares every file and directory with the plan, and keeps any run that changed, gained a claim or became tracked.
- **The `Status: consumed` sweep is unchanged.**

## 0.335.7 — Id Allocators Never Reuse a Retired REQ or UR Id (2026-12-03)

A later retire command will move finished request records out of the archive and list their ids in `do-work/archive/retired.md`. Without this release, every REQ id allocator and the UR rule would hand out a retired id again once its file was gone, so each one now reads that list first.

- **One line grammar for `do-work/archive/retired.md`.** A record line starts at column 0 with `- REQ-N` or `- UR-N`, followed by a space, a tab or the end of the line. Every other line is ignored. The do-work CLI and the board each parse it, and both tests embed the same fixture text, so the two parsers cannot drift apart unnoticed.
- **Every REQ allocator skips retired ids.** The CLI's `ReserveNextRequestID` and the board's `next-req` start counting above the highest retired REQ number. `defer-gate` refuses a repair id that the list already holds, and its scan instructions in `work-reference.md` name the file.
- **Capture's id rule names the file.** `capture.md` counts the `- REQ-N` and `- UR-N` lines in `retired.md` for the next REQ and UR numbers.
- **Absent changes nothing, unreadable stops.** A missing file changes nothing. A symlink, a directory, or a file that cannot be read stops the allocation before any reservation marker is written, because a guess could reuse an id.

## 0.335.6 — Knowledge Baseline Action Writes One Feature Area's Product Rules (2026-12-03)

A long-lived project had no home for the rules its product must follow; the only record of a rule was the request that introduced it. The new `baseline` knowledge action gives each feature area one requirements file, and the area map it keeps is what a later retire command will check before it removes old request records.

- **`do-work-knowledge baseline areas`** drafts `docs/product-requirements/areas.md`. The file holds an area table (requirements file, prime, archived prime names, `covered` or `not covered`) and a request table for requests no area row can map. A parse contract and a mapping rule fix both shapes exactly.
- **A new `do-work-cli baseline-areas` command** counts every request's `prime_files` and written `domain` values. It reports prime names whose file is gone, the request ids behind each name, requests with no prime, and requests whose frontmatter does not parse. A name listed twice in one request counts once.
- **`do-work-knowledge baseline <area>`** writes one area's rules into `docs/product-requirements/<area>.md`, each once, with its reason and its proof. It works top-down from code, tests and the prime, and reads old requests only for decisions, exceptions and rejected alternatives. A disagreement between intent and behaviour becomes a pending question for the owner and keeps the area `not covered`.
- **One home per rule.** In the same commit, the prime and lessons copies of each written rule become one-line pointers. When an area has a requirements file, a prime's Stakes `Req:` line links to the rule instead of restating it, in `prime` create and audit and in both `general.md` crew members.
- The knowledge router, both help menus and the package lists in `README.md` and both `SKILL.md` files name the baseline. The staged-skills contract registers the action and accepts `docs/product-requirements/` as a consumer path.

## 0.335.5 — Cleanup Asks Before Removing Any Checkout With a Flagged File, and One Rule Picks the Integration Branch (2026-12-03)

0.335.2 compared each assume-unchanged or skip-worktree file with its index blob to decide whether a builder checkout held a hidden edit. That needed Git's clean filters and still missed two edits. Cleanup now decides by the index flag alone, and the machinery that only served the comparison is gone.

- **A flagged file present on disk asks for consent.** Cleanup Pass 5, `worktree remove` and `worktree status` treat a present assume-unchanged or skip-worktree file as dirt, even when it equals its index entry, so an executable-bit-only change is no longer lost. A deleted assume-unchanged file asks for consent too. A skip-worktree file absent from disk is still a sparse-checkout gap, and a clean sparse checkout is still removed.
- **`worktree status` no longer fails the whole report** when a flagged file's clean filter cannot run (for example `filter=lfs` without `git-lfs`). It lists every worktree and marks that one dirty.
- **The handoff survey sees hidden edits.** `handoff-state-survey` reads the same dirt reader, so it reports a flagged file; such a finding carries `flag=<tag>` and a `git ls-files -v` check command. Its dirty findings no longer carry the two-letter `git status` code.
- **Pass 5 compares with the branch checked out in the main tree**, through the same helper the `worktree` commands use. Before, it preferred local `main`. A bare-repository layout works, and a detached main tree is reported with a plain reason.
- **Simpler internals.** The recursive group-dependency resolver became a flat lookup, the worktree list is parsed once, and two one-caller helpers are inlined. The cleanup action lost five sentences that restated what the command enforces.
- **Tests.** New tests cover a hidden mode change, a hidden deletion, an equal flagged file, an unrunnable filter, a hidden edit in the survey, and the integration branch in three main-tree layouts. The non-test Go code is about 157 lines shorter.

## 0.335.4 — Queue-Mode Advance Uses One Scope Rule and Claims a Repair First (2026-12-03)

Queue-mode `advance` decided in five places, each with its own flags, whether a run keeps a member list, and three review rounds in a row found bugs where those places disagreed. One value now decides all five, and the branches that existed only to patch the gaps are gone.

- **Every run except the plain serial loop keeps a member list and ends on `done`.** This now includes `--wave` and `--simple` runs, which freeze only the requests their own filter selected. Before, they also froze requests the filter excluded, and their replay never emptied.
- **A repository-gate repair takes a free slot first in every run shape.** This includes several `UR-` tokens and mixed `REQ-` and `UR-` tokens. Before, a ready repair from a later token waited behind ordinary members of an earlier one, which then met a gate already known to be red.
- **A fresh `UR-` run folds in another UR's repair the same way a replay does.** Before, only a replay did, so a fresh run whose member waited on such a repair said `done` while the repair was ready. `next UR-NNN` lists that repair too.
- **`advance REQ-NNN` or `next REQ-NNN` on a gate-deferred parent waits for its repair.** Before, a fresh call claimed the parent against the red gate.
- **An untargeted `--fan-out` run covers the requests ready at its start.** A request that waits on one of them is reported in `outside_scope` and waits for the next run; the plain serial loop still builds it in the same run. A fresh untargeted `--wave` or `--simple` selection over unfinished claims is now refused, as `--fan-out` already was.
- **The plain serial loop now holds an archive-collision request** as `blocked-archive-collision`, as every other run already did.
- **A continuation saved by 0.335.3 or older no longer parses.** `--dispatch-bound` and `--frozen-member` are gone, so such a continuation fails with `ADVANCE-USAGE` (or `ADVANCE-GATE-USAGE` when its first token is a `REQ-` that already left the queue), and nothing changes. Start the run again with its original targets.
- **The instruction files lost the hand-kept session sets.** The work action no longer tracks suppressed parents or a repair closure: the parent's `depends_on` holds it and `advance` decides which repair the run admits. *Run scope* now says only what the agent does: replay the continuation until it is empty and read `stop_reason`.
- **Tests.** Four new tests reproduce the four failures, and one checks that an old continuation fails with `ADVANCE-USAGE`. The non-test Go code is 99 lines shorter.

## 0.335.3 — A Targeted Run Ends on Done, a Gate Repair From Another UR Joins, and a Repair Is Claimed First (2026-12-03)

Four fixes in queue-mode `advance`, from the code review of 0.335.1. Before them, a run started with `REQ-` or `UR-` tokens had no command that could end it, and a replay could send ordinary work to a repository gate known to be red.

- **A targeted run ends on `done`.** A run started with `REQ-` or `UR-` tokens and no `--fan-out` keeps its continuation on the pass that claims its last member. A replay while that member is built says `wait`, and a replay after it is finished says `done`. Before, that pass returned an empty continuation and no stop reason. The serial loop with no token is unchanged.
- **A gate repair that another UR owns joins a `UR-` run.** When a member of the run went back to the queue with a gate deferral that points at a queued repair of another UR, a replay evaluates that repair with the run's own requests. A ready repair is claimed, and a waiting one is reported with its blocker. Nothing else of the other UR joins. A parent named by its own `REQ-` token still does not admit its repair. Before, the replay said `done` while the repair was ready.
- **A repair is claimed before an ordinary member.** A replay claims the run's ready members in the order selection ranked them, so a repair takes a free slot first. Membership and the place of each blocked member are unchanged.
- **Estimate totals follow the selected list.** When a replay holds back a gate-deferred parent, `total_estimated_minutes` and `unknown_estimate_count` count only the requests still selected. Before, they still counted the held parent.
- **The instruction files state these rules.** *Run scope* in the work-selection reference states all four. The work reference and the exploration reference point to it for repair admission, and the work reference now says a targeted run also resumes a deferred parent by replaying its continuation.
- **Tests.** Four new tests reproduce the four failures. A fifth checks that a member with no gate deferral does not bring in another UR's repair.

## 0.335.2 — Cleanup Keeps a Checkout With Hidden Edits and Passes an Offline Locked Worktree (2026-12-03)

Three fixes in cleanup Pass 5, the pass that removes stale linked worktrees and builder branches, from the code review of 0.335.1. The first one stops a real data loss: cleanup could delete the only copy of a local edit.

- **A hidden tracked edit keeps the checkout.** Git status does not report an edit to a file marked skip-worktree or assume-unchanged. Cleanup now compares each such file on disk with its index entry, and a different file keeps the checkout. A flagged file that is missing from disk, as in a sparse checkout, or equal to the index does not count, so a clean sparse checkout is still removed.
- **`worktree remove` and `worktree status` see the same edit.** They use the same check, so `worktree remove` refuses that checkout with `WORKTREE-DIRTY`, and `worktree status` reports it as dirty.
- **A claim in the checkout that runs cleanup protects its lane.** Cleanup reads the request state from the primary checkout and from the checkout that runs it. A builder lane is kept when either one holds its request as claimed. Before, only the primary checkout was read.
- **An offline locked worktree no longer stops cleanup.** A locked worktree whose folder is missing, for example on an unmounted disk, is kept and reported as retained. The other stale worktrees are still cleaned. Before, cleanup reported `WORKTREE-ENUMERATION-FAILED` and cleaned nothing.
- **Known limit.** A change to only the executable bit of a skip-worktree or assume-unchanged file is not detected. File content is never lost in that case.
- **Tests.** Three new tests reproduce the three failures. A control checks that a checkout is still removed when its flagged files are missing from disk or equal to the index.

## 0.335.1 — A Refused Advance Pass Gives No Stop Reason, and a Full Ceiling Still Names a Blocked Member (2026-12-02)

Three fixes in queue-mode `advance`, from the code review of 0.335.0.

- **A refused pass no longer says `done`.** When a hold, an unblock or a claim is refused, or the repository cannot be read again, the pass has an empty `queue_advance.stop_reason`. Its refusal finding is the answer. Before, the pass said `done` while its member was still ready, and `done` sends a session to its exit. `wait` and `done` keep their meaning for every other pass.
- **The instruction files say what an empty stop reason means.** Step 1 of the work-selection reference: a pass with no claim and no stop reason was refused, its finding is handled as a stuck run, and the continuation is replayed after that. The work and finalization references now say that only a `done` pass ends the run.
- **A blocked member is named at a full ceiling.** A pass with no free slot still reports the blocker finding of each member that selection excluded, and it claims nothing. Before, such a pass could end `done` with a blocked member in its continuation and no finding for it.
- **More passes at a full ceiling exit 1.** A pass at a full ceiling that also has a blocked or waiting member now carries that member's finding, so its exit status is 1. It was 0 before. Read `stop_reason` and the findings from the JSON result, not the exit status.
- **A refused pass beside a running build carries only its refusal.** It no longer reports `wait` or `QUEUE-MEMBERS-IN-FLIGHT`.
- **Tests.** New checks cover a refused claim, a refused unblock and a refused hold, a blocked member at a full ceiling, and an explicitly named request with an unmet dependency that is claimed on a replay.

## 0.335.0 — A Run's Continuation Carries Member Ids Only, and a Pass That Claims Nothing Says Wait or Done (2026-12-02)

The fan-out run code of 0.334.0 to 0.334.2 is simpler. It does the same job with less carried state and fewer names. The change removes more lines than it adds.

- **Member ids only.** The continuation that `advance` returns names each member as `--run-member REQ-NNN`. It no longer carries a path, a provenance and a consumed flag for each member. Every pass reads where a member is from the queue folders. `queue_advance.frozen_members` is now a list of ids.
- **Older continuations still replay.** A continuation saved by 0.334.0 to 0.334.2, in a run manifest or a handoff, is accepted as it is. Only its ids are read.
- **Two stop values in place of six.** `queue_advance.stop_reason` is `wait` or `done`. `wait`: claims this checkout holds come first, so finish one and replay. `done`: the run has ended. The finding says which wait it is: `QUEUE-CAPACITY-PAUSED`, `QUEUE-MEMBERS-IN-FLIGHT` or `QUEUE-UNFINISHED-CLAIMS-FIRST`. A script of your own that read one of the six old names must read the two values.
- **The refusal of a fresh `--fan-out` selection over unfinished claims stays.** It is the only guard in the command against a fresh selection that widens a run while a slot is free. It now reports `wait`.
- **The wait rule is written once.** Step 1 of the work-selection reference holds it. The finalization, fan-out and work references point there.
- **The exit summary has no unfinished-claims section.** A session that stops before its run has ended follows the handoff action, which writes the continue line for each claim and the resume command.
- **A request that is already held does not stop a run.** A request held for an archive collision or a dependency cycle before the run starts is skipped and stays listed in `excluded`. Before, the first pass refused and claimed nothing.
- **A claimed request that returns to the queue with an open question stays in the run.** It is reported on each pass like a blocked member. Before, the run ended without naming it.
- **A queue file that reuses the id of a finished member is held.** A replay applies the archive-collision hold, as a fresh run does. Before, a replay ignored the file.
- **Tests.** Two tests that pinned no failure are deleted. New checks cover a replay of a 0.334.2 continuation, a replay beside a held member, the end of a continuous run, and an older serial continuation replayed during the last build.

## 0.334.2 — The Exit Summary Lists Work Outside a Run and the Claims That Hold It (2026-12-02)

The summary a run prints when it stops now covers the fixed-scope run that release 0.334.0 introduced.

- **Requests outside the run are listed.** A request that entered the queue after a `--fan-out` or targeted run fixed its members gets its own section, with the command that builds it. Before, the summary had no place for `outside_scope`.
- **A session that stops with builds unfinished says so.** A new section lists the claims that hold the run and gives the line that resumes it. It covers the three stop reasons that name unfinished claims: `capacity-paused`, `members-in-flight` and `unfinished-claims`.
- **A finished run has a true first line.** `This run's requests are finished.` leads when every request of the run has been built, also when other work is still queued. An exit that no other first line describes says `This run has nothing more it can claim.`
- **`--continuous` is described exactly.** It admits work that enters the queue after the run's first selection. A request that was already in the queue is a member from the start, ready or not.
- **New test for the coordinator's periodic check.** It replays a run's continuation through the states a check meets, and fails if a replay claims outside the run or reports the end during a build.

## 0.334.1 — A Fan-Out Run Ends Only When Its Requests Are Finished (2026-12-02)

A `--fan-out` run that is asked for more work while its builds are still running now answers "wait", not "finished".

- **New stop reason `members-in-flight`.** When nothing can be claimed and the run still waits for claims in this checkout, `advance` reports `stop_reason: members-in-flight` and names those claims. Release 0.334.0 reported `scope-complete` there, which the work loop reads as the end of the run, so a periodic check could close a run in the middle of its builds.
- **A request behind a failed repair is reported, not claimed.** A request that a gate deferral sent back to the queue waits for its repair request. If the repair fails, the run ends as `no-claimable-member` and names the waiting request. Before, a request named with `REQ-` was claimed again.
- **A damaged request file stays in the run.** A member whose queue file loses its `id` line or its frontmatter is reported, and the requests behind it are still claimed. Release 0.334.0 dropped it without a message and called the run complete.
- **A finished run returns no continuation.** Another unfinished claim in the same checkout no longer keeps a finished run open.

## 0.334.0 — Fan-Out Runs Keep Their Size and Their Scope (2026-12-02)

`do-work run --fan-out N` holds at most N unfinished claims, and it builds only the requests that were ready when it started.

- **N is a ceiling, not a count per call.** A claimed request keeps its slot until it is archived, and claims left by an earlier session count. Asking for more work before a claim finishes claims nothing and reports `stop_reason: capacity-paused` with the claims to finish. Before this release each call could claim N more: one consumer run ended with thirteen claimed requests under `--fan-out 5`.
- **The run's members are fixed at its first selection.** A request captured while the run is working stays queued and is listed in `outside_scope`. A member that goes back to the queue, and the repair request a gate deferral creates for it, still belong to the run.
- **`--continuous` is the explicit way to let later work join.** The serial `do-work run` is unchanged: it picks the next request after each one finishes.
- **A new `--fan-out` run does not start on top of unfinished claims.** `advance` refuses it and names the claims. Finish them with `advance REQ-NNN`, resume the saved continuation, name the requests or user requests to run, or pass `--continuous`.
- **Handoffs resume the same run.** The restart prompt carries the run's saved continuation in place of a bare `do-work run --fan-out N`, which would have started a new run over the whole queue.

After updating, a project that holds more claims than its ceiling loses nothing: continue each claim with `advance REQ-NNN`, and new claims start again once the count is below the ceiling.

## 0.333.1 — Cleanup Finds Stale Linked Worktrees (2026-11-26)

`do-work cleanup` checks linked worktrees of any name and leftover T3 branches. It recognizes squash-merged work by comparing the files a merge would produce with those already on main. The dry run lists eligible removals and explains which candidates need attention.

## 0.333.0 — Product Launch Brief Joins the Report Gallery (2026-11-26)

Use Product Launch Brief to show a product trial and the team decisions needed to launch it.

- The City Postcards example follows one collectible from the interactive trial into the newsroom workflow. The gallery includes a two-face preview and a reusable design starter.

## 0.332.7 — Static Galleries Use the Installed Layout After an Upgrade (2026-11-26)

Version-changing updates refresh the static report gallery with the installed layout. Projects coming from an older updater can refresh their existing gallery once with the command in the AI report guide.

## 0.332.6 — Complex Capture Creates Asset Directories During Publication (2026-11-26)

A refused complex capture leaves the previous user request available to verify.

- Asset files stay in private staging until `capture-files` publishes them with the request.

## 0.332.5 — Board Restarts Match Exact Executable Names (2026-11-26)

`just run-kanban` leaves unrelated port listeners running.

- Automatic restart applies to the exact executable names `queue-kanban` and `go-bin-queue-kanban`. A lookalike such as `queue-kanban-helper` keeps running.

## 0.332.4 — Repository Reports Come First in the Gallery (2026-11-26)

The report gallery opens with the current repository’s reports in date order, newest first.

- Clearly labeled sample designs follow the repository reports, or appear first when the repository has no reports.

## 0.332.3 — Capture Verification on Request (2026-11-26)

You can run captured work as soon as you're ready. Use `do-work verify-requests` when you want to check the capture first.

- Verification reports the original clause, its destination, what changed or went missing, and the proposed correction or open question.
- After repair, the report shows what was applied and which questions still need an answer.
- `validate-feedback --capture` still verifies before an optional run. Important, Minor, or Ambiguous gaps stop the run.

## 0.332.2 — Capture Preserves Requirements and Builder Discretion (2026-11-26)

Capture keeps examples flexible and preserves firm constraints, even when they appear once.

- The final reread checks outcomes, constraints, supplied checks, and builder discretion.
- The closing checklist verifies that every folded request names its destination.

## 0.332.1 — Capture Asks Only About Choices That Change the Work (2026-11-26)

Capture carries your stated checks into the request and chooses a suitable example when you leave verification to the builder.

- Questions name the affected project, artifact, or workflow and explain what your answer changes.
- Capture verification accepts an inferred check when it demonstrates the outcome you requested and respects your constraints.

## 0.332.0 — Reports Use White Paper and Cards Filled with Role Color (2026-11-23)

Every new report is brighter and easier to scan, because color now fills the things it describes.

- Cards are filled with the color of their role, and role labels and step badges are solid.
- The page is plain white with neutral greys. The blue-tinted paper and its dot grid are gone.
- Steps you have not selected are dimmed only slightly, so the page keeps its color.
- The dark theme uses neutral dark greys. Existing reports keep the look they were written with.

## 0.331.6 — Schematics Sit on a Plain Sheet (2026-11-23)

A `schematics` second opinion now draws on a plain white sheet, or a plain dark grey sheet in the dark theme. Frames, lines and text use neutral greys, and a frame has no fill, so only the parts and the arrows carry color.

## 0.331.5 — Schematics Number the Steps and Color Parts by Kind (2026-11-23)

A `schematics` second opinion now shows the order of the actions, not only where the parts sit.

- Arrows are numbered in run order, and a step list under the drawing repeats the numbers.
- Every arrow has a level label, and each request a part accepts is named on its arrow.
- Box fill shows the kind of part, and arrow color shows the kind of flow. A dashed outline or a dashed line repeats the signal for readers who cannot rely on color.

## 0.331.4 — Detect Committed and Ignored Second-Opinion Changes (2026-11-20)

Second-opinion runs now reject outside-report edits even when the backend commits them or Git ignores the affected files. Checks compare the isolated checkout with a snapshot taken before model probes, while preserving finished refusal pages and leaving unrelated user edits alone.

## 0.331.3 — Clean Up Read-Only Second-Opinion Assets (2026-11-20)

Second-opinion runs now remove their temporary worktrees when report assets are in readable, read-only directories. Cleanup preserves original file permissions and works after success, failure and cancellation.

## 0.331.2 — Second Opinions Allow Uncommitted Work (2026-11-20)

Second opinions can run while unrelated project files have uncommitted changes.

- Subprocess backends use a temporary detached worktree containing the current report. Validated new files return to the report folder.
- Worktrees are cleaned up after success, failure, timeout and interrupt. Cleanup errors are reported.
- Session reviews keep checking report preservation while allowing edits elsewhere in the project.

## 0.331.1 — Preview Every Report in the Gallery (2026-11-19)

All 55 reports in the project gallery now show screenshots of their actual pages. Click any preview to open the original report.

- Newly written reports save their preview outside the report bundle, keeping reviewed report bytes intact.
- Capture reports a browser error if the screenshot fails or the report page returns an HTTP error.

## 0.331.0 — Generate Reports from Gallery Feedback (2026-11-19)

Generate a report design with GPT-6.2-astra in T3 Code and carry saved report and figure feedback into a new variation.

- Each variation records its evidence source, parent, feedback and design changes.
- Choose a fact-checked parent for the next variation. Copy any candidate’s design from its gallery card.

## 0.330.0 — Copy a Starter Prompt for Any Report Design (2026-11-19)

Open **Use this design** to copy a prompt that applies the named layout to your next report. Starters are available for shipped samples, project samples and generated reports, including older reports.

- The live gallery puts each report's starter and its report and figure feedback on one card.
- A report written without a named design still picks the best match for its evidence.

## 0.329.0 — Save Report and Figure Feedback (2026-11-19)

Run `just run-report-gallery` to like or dislike a report or one of its figures and leave an optional note. Reopen the gallery to pick up where you left off.

- The gallery saves feedback in `do-work/report-gallery-feedback.json` for the next report round to read.
- The suite installer adds the same recipe to the project's managed Just recipes.

## 0.328.1 — Browse Worked Reports by Kind (2026-11-18)

Scan the worked report gallery by kind. The two diagnostic examples share a group, and the presets and sample submission command remain directly accessible.

## 0.328.0 — The Gallery Opens Ten Real Reports (2026-11-18)

Open an actual report from its screenshot, or copy its short name and link directly to its card. A capture command reproduces the ten previews from their source pages.

## 0.327.0 — Ten Report Designs with Full-Page Previews (2026-11-18)

The gallery now includes ten worked reports. Enlarge a screenshot to inspect the page, open the interactive report, or click its design name to copy it.

- Each design has a starter prompt that selects it by name. Add a request ID to use it for specific work.
- Each gallery card has a stable link. Project samples get the same copy and preview controls.

## 0.326.1 — Visual Previews Across the Report Gallery (2026-11-18)

The four worked examples now open from labelled chart previews. On a wide screen all four sit in one row. Each sample shows the question it answers, with its borrowing notes available on demand.

- Saved project images appear on their sample cards. Preview and example links work from disk.

## 0.326.0 — Report Writer Matches Gallery Samples (2026-11-18)

New AI reports match gallery samples to the question and the evidence. The best fit shapes the report, and the summary explains the choice.

- Completed-work reports, proposal and root-cause briefs, and revisions each make a fresh match.
- The closing band offers up to two fitting gallery layouts as second-opinion prompts, or a layout tailored to the report. It also includes a teaching prompt.

## 0.325.0 — Report Gallery with Four Worked Examples (2026-11-18)

Open `docs/report-gallery/index.html` to compare four ways to present evidence, find a real report by kind, or browse second-opinion presets.

- Run `ai-report gallery add` with an image, link, or HTML file to save a project sample. Its record explains when to use it and which presentation choices to borrow.
- Fresh installs and gallery-aware updates build the page. When upgrading from a version without gallery support, run the same Just update command a second time or run `ai-report gallery`. The first update installs the samples and leaves a hand-made page in place silently.

## 0.324.3 — Second-Opinion Header Keeps a Side Margin on Phones (2026-11-16)

The short header that `ai-report second-opinion` writes above a directed page no longer touches the screen edge on a phone.

- The header gets 16 px of side padding on pages that do not style it themselves. On the report kit and on pages with no body margin, its text now starts 16 px from the edge at 390 px wide (was 0); a page that keeps the browser's default body margin shows about 24 px.
- A page with its own rule for the header keeps its own look: the padding sits in a zero-specificity CSS rule that any page rule beats.
- What changes for an installed copy: every page that `ai-report second-opinion` builds with a preset or an editor direction gets the side margin. The head metas and the fold are unchanged, and pages already published keep their old header until a new pass rebuilds them.

## 0.324.2 — Relation-Map Preset Keeps Titles Readable After a Phone Click (2026-11-16)

On a phone, a click on a box in a relation-map page no longer zooms the map out until titles are 4 to 7 px tall. This removes the phone-click limit that 0.324.0 listed; 0.324.1 already removed the other one.

- Below 600 px wide, a click keeps the clicked title and every related title in the frame at about 12 px. The detail panel lists each related box with a Show button that brings that box into view on the map.
- On a phone, the map frame starts in the top half of the first screen, and the first view puts the main boxes at the frame's top.
- At every width, a relation word stays wholly inside the frame and never covers an arrowhead.
- At desktop width, a click still fits the clicked box and every related box in the frame, as before.
- What changes for an installed copy: a page made with `ai-report second-opinion --preset relation-map` follows the three changed checks of that preset. Pages already published are not rebuilt, and nothing else changes.

## 0.324.1 — Second-Opinion Pages Fold the Full Direction Under a Short Header (2026-11-16)

A directed second-opinion page now opens with a two-line header instead of the whole direction text. On a phone, the relation-map page's map now starts on the first screen (y = 830 on an 844 px screen, was 2,069), which removes the "map starts on the third screen" limit that 0.324.0 listed.

- The header shows the iteration line with its parent link, then "▸ Preset: <name> (full direction)". A click, or Enter on that line, opens the full direction with its line breaks. It works without JavaScript, and the report kit neither restyles it nor opens it with "Open all details".
- What changes for an installed copy: every page that `ai-report second-opinion` builds with a preset or an editor direction gets the short header; the head metas are unchanged, and pages already published keep their old header until a new pass rebuilds them.

## 0.324.0 — Relation-Map Preset for ai-report Second Opinion (2026-11-15)

A report can now be read as one zoomable map of its items and the relations the report states between them. `ai-report second-opinion --preset relation-map` asks the editor for that page.

- The map runs left to right: what is known, then what is proposed or decided, then what tests or limits it. The first view shows about nine main boxes with the words of their relations on the lines, and a click opens a box's sources and relations.
- The preset turns the defects found while building the first map pages into checks: relation words never cover a box or break inside a word, a click keeps the related boxes in view, keyboard focus keeps the box in view, the phone view needs no sideways pan, and the page still works without JavaScript.
- Known limits: on a phone, a click zooms the map out far enough to keep every related box in view, so box titles become very small; the list under the map still names every relation. The preset text is printed above the page, so on a phone the map starts on the third screen.
- The ai-report guide lists the new preset.

## 0.323.0 — Numeric-Target and Redesign Rules Apply in Every Session; Action Rules Win Over the Ask and Model Rules (2026-11-15)

Two rules that 0.322.0 put in `coding-guardrails.md` loaded only during implementation. They now live in the always-on `communication-style.md`, so every session in an installed project reads numbers in a request as approximate and keeps existing UI during a redesign.

- `communication-style.md` gains the two rules: read a number in the request (a size, a count, a time) as approximate unless the user says strict, and never remove existing UI while redesigning unless the user asked for it. Both lines leave `coding-guardrails.md` in the `do-work` and `do-work-toolbox` packages, so each rule is stated once.
- The ask-user rule in `communication-style.md` now applies unless the action in use says how to ask, so an action that prints its own menu no longer contradicts it.
- The model rule in `background-agents.md` now keeps the session model for planning, review and build agents unless the action names another model. All three package copies match.
- `commit.md` gains one rule: never revert, stash or discard a change you did not make, because another session or the user may own it.
- The model-per-agent rule stays only in `background-agents.md`. It still loads only when an action fans work out to agents.

## 0.322.1 — Toolbox Help Shows the --page Option of ai-report judge (2026-11-15)

The `do-work-toolbox help` menu now shows how to check one named page of a report bundle. The option shipped in 0.319.0, but the menu listed only the whole-bundle form.

- The toolbox `help.md` lists `ai-report judge <dir> [--page <file.html>]`, the same form `ai-report.md` documents. Help text only; no behaviour changes.

## 0.322.0 — Crew Files Carry the Rules for Status Explanations, User Decisions and Pasted Commands (2026-11-15)

Rules that lived only in one maintainer's local agent instructions now ship in the crew-member files, so every machine and every installed project gets them. `communication-style.md` is always on, so its new lines change how an agent talks in every session, not only inside a work loop.

- `communication-style.md` gains five rules. Explain state with the big picture first, and define every status word the first time. Send a decision for the user through the agent's ask-user tool, never as a prose list of questions. Write a command the user will paste for their login shell, with every value filled in, and put logic longer than about 5 lines in a committed script. Read a bug report as a request to fix the code. Write a prompt for another session as a committed file in the run-prompts folder, reply with a paste block of 3 lines or fewer, and make the prompt run unattended with a 20-minute stall check.
- `clear-questions.md` puts the recommended option first and gives each option its value and its risk.
- `coding-guardrails.md` reads a number in a request as approximate unless the user says strict, and never removes existing UI during a redesign unless the user asked for it.
- `background-agents.md` runs lookups, searches and file sweeps on the cheapest model tier that can do them. Planning, review and build agents keep the session model.
- The `do-work-toolbox` and `do-work-knowledge` copies of those three files get the same lines.

## 0.321.1 — Archive-Collision Check Ignores Evidence Files in Assets Folders (2026-11-15)

`do-work-cli archive-collision REQ-NNN` no longer reports an evidence file inside an `assets/` folder as an archived copy of the REQ. Before, a file such as `do-work/archive/UR-001/assets/REQ-001-evidence.md` made the check report a collision that did not exist.

- The check skips every folder named `assets` under `do-work/archive`, the same rule cleanup got in 0.318.1 and the queue model already used.
- A real archived record is still reported, also when it sits next to an `assets/` folder. `tools/checks/archive-collision.sh` calls the same command, so it gets the fix too.

## 0.321.0 — New Reports Remind You to Rebuild the Catalog (2026-11-15)

After an ordinary `ai-report`, the closing summary now prints the `ai-report index` command while the new report is missing from `ai-reports/catalog.json`. Before, a new report stayed out of the catalog with no sign, until someone happened to rebuild it.

- `ai-report-index --check ai-reports/<folder>` is new. It reads only `ai-reports/catalog.json` and prints one rebuild line when the bundle is not listed, or when the catalog is missing or unreadable. It prints nothing when the bundle is listed, and it never writes.
- `ai-report` Step 8 runs it after the organize check and prints its line just before the final bundle-path line. A revise skips it, because a revise already regenerates the catalog.
- Creating a report still never rebuilds or commits the catalog.

## 0.320.0 — Report Catalog Lists Each Bundle's Second-Opinion Pages (2026-11-15)

`ai-report index` now lists each bundle's second-opinion pages, so a page such as `index-v1c01-<name>.html` can be found from the catalog. Before, the catalog showed one entry per bundle and nothing else.

- `ai-reports/catalog.json` gains a `second_opinions` array on every bundle (empty when it has none). Each item has `page`, `tree_id`, `preset`, `model` and `date`, read from the page's `ai-report-second-opinion-*` meta tags and left empty when a tag is absent. Every existing field keeps its name and meaning.
- `ai-reports/index.html` shows the pages as a short list under the bundle's title. A page without a tree id, such as an older plain page, is listed by its file name.
- The catalog still never writes into a bundle. The next `ai-report index` run in a project picks up the pages.

## 0.319.0 — Render Check Takes One Named Page of a Bundle (2026-11-15)

`ai-report-judge --page <file.html>` render-checks one page of a report bundle where it sits. Before, checking a second-opinion page such as `index-v1c01-<name>.html` meant copying the whole bundle and writing that page over the copy's `index.html`.

- The command serves the bundle as before and opens the named page, a path relative to the bundle. `served_url` in `judge.json` ends with that page.
- A page that is missing, outside the bundle (by `..`, an absolute path or a symlink), or not an `.html`/`.htm` file is refused with `AI-REPORT-JUDGE-PAGE` (exit 2). A refusal starts no browser and writes no `judge.json`.
- A run without `--page` renders `index.html` exactly as before. The second-opinion finalize path keeps its own render step and its verdicts.

## 0.318.3 — ai-report-judge States Where a Relative --out Starts (2026-11-15)

The judge's usage text and the ai-report judge step now say which folder a relative path starts from. Before, a run with `--repo-root` pointing at another copy put the captures inside that copy, and nothing told the caller why.

- A relative `<bundle-dir>` or `--out` starts at `--repo-root`, not the current folder. The usage line and Step 7 of `ai-report.md` now state this rule.
- Behavior is unchanged. An absolute `--out` works as before, and the judge still refuses an output folder inside the bundle.

## 0.318.2 — Board Test Accepts a Blocked REQ That Waits on a Dependency (2026-11-15)

The board's own live-queue test no longer fails when the queue holds a blocked REQ that also waits on a dependency. The board itself is unchanged.

- The board shows such a REQ under Pending, in the waiting group, and has done so since 0.275.3. One test assertion still expected it in the Needs input column.
- Only a test file changed. An installed board behaves the same as before.

## 0.318.1 — Cleanup Ignores Evidence Files in Assets Folders (2026-11-14)

`do-work cleanup` no longer reports evidence files in a user request's `assets/` folder as damaged records. Before, a file such as `assets/REQ-001-evidence.md` came back as `BLANKED-RECORD-UNRECOVERABLE` and cleanup exited 1, even when every real record was healthy.

- Pass 6 (blanked-record repair) now skips every folder named `assets`, as the rest of the tool already did.
- A real request record that was emptied is still reported and can still be restored.

## 0.318.0 — Agents Suggest Another Approach to a Bad Idea (2026-11-14)

An agent now objects when you propose an idea that looks bad, and it suggests another approach before it does the work. Before, the always-on communication rules only told it to correct wrong facts.

- `crew-members/communication-style.md` has one new rule next to "Challenge incorrect assumptions".
- Capture is unchanged: it still records your final wording exactly.

## 0.317.0 — Tinka Canvas Offer Removed (2026-11-14)

Reports no longer end with a Tinka canvas offer, and the guide no longer holds its recipe. A real canvas showed each report page as a thin strip that cannot be read, so it did not help with reviewing a report.

- The closing band is back to two suggestions: another layout and a teaching method.
- The guide section "Review on a Tinka Canvas" is gone. Its text stays in Git history at version 0.316.1.

## 0.316.1 — Tinka Canvas Opens in the Browser (2026-11-14)

A canvas built with the 0.316.0 recipe did not open: Tinka's browser page answered "This board address is invalid."

- The recipe now builds the canvas id from the bundle folder name in lowercase with every `_` replaced by `-`. Tinka's page accepts only lowercase letters, digits and hyphens.
- Step 10 gives the user the canvas address itself, not only the start page.

## 0.316.0 — Every Report Offers a Tinka Canvas (2026-11-14)

Every AI report now ends with an offer to review its pages side by side on a Tinka canvas, with the pros and cons of building that canvas for the report, so you can decide per report.

- The closing band gains a third block after the layout and teaching-method suggestions: the offer, a Pros line, a Cons line and one line an agent can follow.
- The ai-report guide gains "Review on a Tinka Canvas", a 13-step hand recipe. Tinka is optional and pinned to one commit. The recipe checks for it first and downloads it only after your yes.
- Everything the recipe writes goes into a `.tinka/` folder that the local Git exclude file hides. Report bundles are never edited, and no report command starts Tinka.

## 0.315.5 — Prime Audits Measure Bytes (2026-11-12)

Prime audits now flag files above about 6,000 bytes as well as the existing line budget. Oversized primes retain required rules while relocatable detail moves to lesson satellites.

## 0.315.4 — Installed Instructions Ask for Emojis (2026-11-11)

The always-on Communication Style block the installer writes into a project's agent instructions now says "Use emojis when you talk with me."

- The communication-style crew member no longer lists emoji under Patterns to Avoid, so the two files agree.
- The next install or update rewrites the managed block in an installed project.

## 0.315.3 — Work Procedures Load by Phase (2026-11-10)

Work now loads planning, exploration, implementation, testing, review and finalization procedures when their phase applies. Shared rules and recovery routing remain in the work entry point.

- Preserve existing checks, lesson discovery and reference contracts in adjacent phase companions.
- Assess instruction reading in UTF-8 bytes as well as lines, with reproducible simple-fix, complex-change and review-only walkthroughs.

## 0.315.2 — Bootstrap Runs the Packaged Installer; Root tools/ Copies Removed (2026-11-10)

The README install block now runs the installer from `skills/do-work/tools/` inside the downloaded archive, and the five duplicate scripts in this repository's root `tools/` folder are gone.

- `install-do-work-suite.sh --print-bootstrap-command` prints the new `source/skills/do-work/tools/` path.
- Updates from older versions are unaffected: an installed updater never runs a script from the downloaded archive.
- A saved copy of the old README block stops with "No such file or directory" before it writes anything. Copy the current README block.

## 0.315.1 — Board Recipes Call Shipped Scripts in One Line (2026-11-10)

The `run-kanban` and `kanban-static` recipes are now one-line calls to scripts shipped with the board, so the suite's own recipes no longer show up as `FOLDER-STRUCTURE-JUST-LOGIC` gaps in `folder-structure-check`.

- The logic moved unchanged into `.claude/skills/do-work-board/tools/run-kanban.sh` and `kanban-static.sh`: the same port check, the same stop of a stale board on the port, the same messages. `do-work update` rewrites the managed recipe block and installs the scripts in the same step.
- `just` now prints the one-line script call when a recipe starts, in place of the long inline shell.
- This repository's dated changelog archives moved to `docs/changelog/`; the archive links at the top of this file point there. Installed copies never held the archives.

## 0.315.0 — Knowledge Base and Decision Log Live Under docs/ (2026-11-09)

The suite now keeps its knowledge base in `docs/kb/` and its decision (ADR) log in `docs/decisions/`, so an installed repository has two fewer root folders.

- A new knowledge base is created in `docs/kb/`. The knowledge commands (`bkb-init`, `bkb-status`, `bkb-lint-structure`, `dream-scan`, the interview and memory commands) look there first when you give no `--kb`.
- An existing root `kb/` or `decisions/` keeps working. The commands use it and print the one-line move: `mkdir -p docs && git mv kb docs/kb`. A warning names both folders when both hold a knowledge base. An explicit `--kb` is always taken as written.
- `just bkb-init`, `just bkb-status` and `just bkb-lint-structure` now pass their arguments straight to the command, so `just bkb-init --fill-gaps` works.
- The ADR-log prompt follows the same order: `docs/decisions/` first, a root `decisions/` log if you already have one.

## 0.314.1 — Layout Check Sees Recipes with Default Parameter Values (2026-11-09)

`folder-structure-check` now counts the body lines of every justfile recipe. Before, a recipe whose parameters had default values, such as `run-kanban $port="8090":`, was skipped, so its logic was never reported.

- The check reuses the justfile scanner the suite already ships for its managed recipe block, so quoted, triple-quoted and backtick defaults are read correctly.
- In a repository that installed the suite, the check now also reports the suite's own `run-kanban` recipe. A later release moves that logic into a script.

## 0.314.0 — Audit the Folder Structure from Core and Get Capture Prompts (2026-11-09)

`do-work audit-current-folder-structure` now works in every repository that runs the suite update. It audits the folder layout with you and ends with ready `do-work capture-request:` prompts.

- The audit runs the layout check, skips gaps an open REQ already covers, and asks you about each remaining gap: align it, keep it as an exception, or leave it for later.
- It then writes one standalone capture prompt per change, in a safe order, with the paths, the layout rule, the references to rewrite and how to verify. It captures them only when you say so.

## 0.313.0 — One Folder Layout with a CI-Ready Layout Check (2026-11-09)

`do-work-toolbox folder-structure` now holds one concrete layout instead of generic web-app advice, and a new command checks a repository against it.

- The layout: `cmd/` for every script the justfile runs, `src/<role>-<tech>/` per app (for example `src/be-golang/` and `src/fe-node/`), `data/<app>/` for everything apps store, all docs under `docs/` with `docs/spec/` and `docs/inbox/`, and `tests/` only for tests that span apps.
- `do-work-cli folder-structure-check` reports root clutter, misnamed app folders, SQLite files outside `data/`, committable files in `data/`, justfile recipes that hold logic, and unsorted inbox files. It exits 1 on any gap, so a project can run it in CI. `--allow` keeps a root file a tool requires.
- The action sorts each gap into a `tidy-repo` move, a REQ for anything that changes code, or an exception.

## 0.312.0 — Folder-Structure Action Describes a Target Layout (2026-11-09)

`do-work-toolbox folder-structure [path]` describes how a repository should be laid out and lists where it differs today. It moves nothing.

- The target covers the repository level (root, `docs/`, `scripts/`, reports, `apps/` and `packages/` for several deployables) and, for a web application, `src/` grouped by feature: `features/`, `shared/` and `config/` beside the framework's own folders.
- Each gap is sorted into a repo-level move for `tidy-repo`, an in-code move captured as one REQ so import rewrites run with tests, or an exception that a framework or project rule explains.
- `tidy-repo` now drafts its target from this layout instead of inventing one each run.

## 0.311.0 — AI Reports Suggest a Teaching Method for a Second Opinion (2026-11-09)

Every AI report now also names the one teaching method that would best help you understand or present its subject, with a ready command that builds that version as a new page.

- Ten teaching presets ship for `ai-report second-opinion --preset <name>`: `eli5`, `80-20`, `sticky-notes`, `feynman`, `mindmap`, `quizme`, `visual-studyguide`, `first-principles`, `socrates` and `schematics`.
- The report's closing band keeps its layout suggestion and adds the method, why it fits, and its command. The presets are a starting menu: when a better method fits, the command uses `--editor-direction` instead.
- A test loads every shipped preset through the real launcher, so a missing or broken preset fails the build.

## 0.310.1 — phandoff Stops Agents at Once and Commits All Work (2026-11-06)

Typing `phandoff` now stops the session fast. It no longer waits for a running subagent to finish.

- The handoff first stops every agent this session started, without waiting for a reply.
- Uncommitted work from this session is committed where it stands, builder edits as a WIP commit on their branch, so a fresh session can resume from any checkout.
- A handoff no longer waits for a merge, review or green gate. Restartable now means every change is committed and every claim has a continue line.

## 0.310.0 — Optional AI-Evaluation-Loop Modes (2026-11-05)

Choose Sol or a three-provider council to review a change through the AI-Evaluation-Loop. Ordinary runs keep their existing review behavior.

- Record findings and verified model identities; approval covers the current change only.
- Stop after five total rounds or two consecutive stalled rounds, preserve a recoverable checkpoint, and report unresolved work explicitly.
- Add an optional Gemini advisory reviewer with `--jester`; its score never counts toward approval.
- Installed help includes invocation examples, recovery behavior and review evidence requirements.

## 0.309.8 — Every AI Report Ends With a Suggested Different Layout (2026-11-02)

The report kit is one way to tell a story, not a proven best one. Every new AI report now suggests one different layout for its own content, so styles beyond the kit get tried.

- The kit skeleton closes with a "Try another layout" band: one layout unlike the kit, why it might fit this report better, and the `ai-report second-opinion --editor-direction` line that builds it as a new page in the same folder.
- The `ai-report` summary prints the same suggestion and line.
- Known limit: the line names the report folder as it was when the report was written, so it goes stale after `ai-report organize` moves that month.

## 0.309.7 — do-work commit Judges a recover Refusal Instead of Stopping (2026-11-02)

`do-work commit` no longer stops when its safety check cannot tell who owns a changed file. It looks at each named file and commits your own leftover work.

- `actions/commit.md` Step 1 applies the run's existing "Stuck Runs Hand Off to Judgment" rules to a `recover` refusal.
- Shared request state whose owner is unclear stays uncommitted, and the report names the command that resolves it.

## 0.309.6 — Recover Leaves do-work Notes Alone So do-work commit Can Commit Them (2026-11-02)

`do-work commit` can now commit an inbox note or a handoff note. Its first step, `recover`, used to refuse on any uncommitted file under `do-work/`, so the note blocked the very commit meant for it.

- `recover` counts only the places where request records live as unfinished finalization work: the queue, working, archive and user-request folders, REQ reservation markers, run records, `CHECKPOINT.md` and `calibration-log.tsv`. Any other file under `do-work/` (an inbox note, a `HANDDOWN-*.md` note, `lessons-index.md`) is left in place for `do-work commit`.
- Unfinished finalization work next to such a file still refuses or settles as before, and the refusal now names only the record file.

## 0.309.5 — Answers Follow Plain-English Sentence and Step Rules (2026-11-02)

Answers are easier to read for a non-native reader: short sentences, one name per thing, and steps that warn before they act.

- `crew-members/communication-style.md` adds about 20 words per sentence (a target), one idea per sentence, one word for one thing, a plain explanation for a technical term on first use, and numbered steps that start with a verb with warnings placed before their step.
- "Answer first" and "the last line is read first" become one rule: answer first, next action last.
- Code, commands, paths, error messages and quotes keep their exact form, and a requested creative or styled text follows the request.

## 0.309.4 — Archive Rule Lets ai-report organize Repair Report Links (2026-11-02)

The archive's no-edit rule now names the one change `ai-report organize` makes there: fixing a path to a report it moved. Before this, the rule and the command contradicted each other.

- `actions/capture.md` § Immutability Rule gains a third exception, report link repair, beside review annotations and timestamp repair.

## 0.309.3 — Install, Update and New Reports Recommend Organizing Finished Months (2026-11-02)

Each new month leaves last month's reports loose under `ai-reports/` until someone runs `ai-report organize`. The suite now says when that is due, and it never runs organize for you.

- While a finished month's reports are still loose (or a month folder's count is stale), suite install, `do-work update`, `ai-report index` and every new report (each ai-report form that writes a bundle, architecture-report, stakeholder-report) print one line: `Finished months in ai-reports/ need organizing: run do-work-toolbox ai-report organize (add --dry-run to preview).`
- Nothing prints when there is nothing to organize. A failed check prints nothing and never changes a result or exit status.
- Install and update print the line with their progress output on stderr, so the result on stdout is unchanged. Report writers print it just before their last line, so callers that read the bundle path from the last line still get it.
- New `ai-report-organize --check` prints the line or nothing and writes nothing; the report actions call it.
- Known limit: the first `do-work update` into this release prints nothing, because the older installed updater runs it. Later updates and every fresh install print.

## 0.309.2 — Report Organizer Files Finished Months Into Counted Folders and Fixes Every Link (2026-11-02)

A busy `ai-reports/` folder becomes readable by month without breaking a link: `ai-report organize` files each finished month's reports into one folder whose name shows how many reports it holds, and fixes every link to a moved report.

- New `do-work-toolbox ai-report organize [--dry-run]`, backed by the do-work-cli verb `ai-report-organize`. Finished months move into `ai-reports/YYYY-MM_N-reports/` (`YYYY-MM_1-report` for one report). The current month stays directly under `ai-reports/`, and report writers are unchanged.
- Every run recounts: a stale count or a plain `YYYY-MM` folder is renamed, and a current-month folder is emptied back to the top. A second run changes nothing. Undated folders, loose files and symbolic links stay and are listed.
- Links: `ai-reports/<report>/...` mentions in every text file Git lists (requests, docs, history, GitHub `blob/main/` and `file://` links) and relative `href`, `src` and Markdown links between reports are rewritten, so a link that opened before still opens. A link that was already broken, or still opens, keeps its bytes. The catalog is regenerated.
- Safety: `--dry-run` prints the whole plan and writes nothing. Organize refuses when a path it would move or rewrite has uncommitted changes, never renames onto an existing path (that month is skipped and listed), and prints the exact `commit paths:` the action commits. Nothing is pushed, and nothing runs organize automatically.
- Not covered: binary and Git-ignored files, symbolic links to a report, CSS `url()`, `srcset`, script-built links, percent-encoded paths, Markdown reference links, relative paths in plain prose, and copies outside this checkout. A mention of another repository's report with the same name is rewritten too.

## 0.309.1 — Report Tools Find Reports Filed in Month Folders (2026-11-02)

A project with many reports can file each finished month in its own folder, and the report tools still find every report. Before this release the catalog listed such a folder as one broken report, and second-opinion refused every report inside it.

- `ai-report index` and `find` read a month folder directly under `ai-reports/` (`YYYY-MM_N-reports`, `YYYY-MM_1-report`, or a plain `YYYY-MM`) as a container: each report inside it is listed with its full path, and the folder itself is never listed. A repository without month folders gets a byte-identical catalog.
- `ai-report revise` accepts a report inside a month folder, a revision chain resolves between a filed report and a newer one, and new revisions are still written directly under `ai-reports/`.
- `ai-report second-opinion` accepts a report inside a month folder, and `latest` can pick it. A month folder itself, or one reached through a symbolic link, is refused.
- The architecture-report pre-flight finds the previous architecture report when it was filed in a month folder, so the next report keeps its "changed since the last report" baseline.

## 0.309.0 — AI Reports Become Cause-and-Effect Presentations (2026-11-02)

Every ai-report now explains its change the same way: the verdict in one line, then a colored chain of causes and effects, a diagram that lights up step by step, and the proof, with every detail folded below. A new kit ships the look, so reports are no longer styled one at a time.

- New `docs/ai-report-kit/` in the toolbox: `presentation.css`, `presentation.js` and `skeleton.html`. Each report copies the two asset files into its bundle and starts `index.html` from the skeleton.
- Report Design Rules now ask for three depths (one line, the story, folded details), one meaning per color (cause, problem, change, effect, proof), a receipt on every claim, and a plain definition on hover or tap for every technical word. Nothing moves until the reader clicks or presses a key, dimmed steps are never hidden, and D switches the report into deck mode.
- The per-report palette and "one aesthetic direction" rules are gone. Tailwind leaves the CDN allowlist. Mermaid stays, for flows too large to step through.
- `--kind proposal|root-cause` briefs use the same depths. `stakeholder-report` pastes the kit CSS inline and stays one file.

## 0.308.0 — Periodic Checks with Portable History (2026-10-29)

Run a project's recurring checks and see its last attempt, completed run, and clean result across synchronized checkouts.

- Full, quick, and read-only status modes use a project-owned checklist; incomplete checks never imply clean coverage.
- Optional repair capture reuses existing requests and links confirmed recurrences without running fixes.
- Permanent per-run evidence, a security example, a slash-command adapter, and hosted-agent guidance share one workflow.

## 0.307.0 — Supply-Chain Crew Member: Go-First Services, Script-Free Installs, Minimal Images (2026-10-23)

A dependency is code that runs on every developer machine at install time and in every build. The skill now decides dependencies at planning time, defaults new services to Go, and never runs package scripts on install.

- New `crew-members/supply-chain.md` loads at Route C planning, at implementation, and in `code-review` when a REQ creates a new service, app, package, or deployable, changes a dependency, or touches install, build, or image configuration. A plan written with it names the language, every direct dependency with its rejected alternative, the install method, the image base, and the SBOM step.
- Write before you import: a part you can write and read in one sitting is written, not installed. Cryptography, TLS, parsers, and drivers stay. Existing PHP, Python, and Node apps get dependencies cut, not rewritten.
- New HTTP + JSON + database services default to Go: standard library plus one driver, shipped as one static binary. A greenfield or polyglot project gets the choice recorded; a single-stack project in another language gets it escalated with value and risk.
- Frontends keep npm, hardened: hash-pinned lockfile, script-free installs, one framework, no plugin sprawl, a few days' cooldown on new versions, distroless Node image.
- `general.md` gains an always-on rule: every install the agent runs resolves from the lockfile and skips lifecycle scripts (`npm ci --ignore-scripts`, `pip install --require-hashes --only-binary=:all:`, and the like), on every REQ.
- Runtime images are minimal (scratch or distroless, no shell or package manager), and every build that produces an image or binary emits an SBOM.
- `coding-guardrails.md` § 2, `security.md` A06, `backend.md`, and `frontend.md` point at the new file; the toolbox copies carry the same edits.

## 0.306.9 — Cancelled-Commit Tests No Longer Fail on a Busy Machine (2026-10-21)

Only the tests changed. The two Git cancellation tests used to fail when many test suites ran at once, and now they pass.

- `TestCancelledCommitThatLandsReportsCommittedRisk` and `TestCancelledCommitKillsTermDeafHookBeforeReturning` now wait up to 15 s, not 3 s, for git to start its pre-commit hook and for the cancelled call to return. The 3 s wait failed with "no process id was recorded" in the parallel `do-work-cli-integrations` heavy lane.
- The 15 s limit stays under the hooks' 30 s sleep, so a cancellation that never reaches the hook still fails the test.

## 0.306.8 — Second Opinions Build a Linked Iteration Tree (2026-10-21)

You can now run a second opinion on top of an earlier one and walk through every iteration from the original report. Directed pages now carry a tree id in their names.

- `ai-report second-opinion` accepts a page path as its target: `index.html` or a tree page such as `index-v1c01-codex-gpt-5-bold.html`. The page names both the bundle and the page the editor rewrites. Other pages, including the older second-opinion pages, are refused as a base.
- Every directed run (`--preset` or `--editor-direction`) and every run on a tree page gets a tree id. `index.html` is `v1`, its passes are `v1c01`, `v1c02`, and a pass on `v1c01` is `v1c01c01`. The id is in both names (`index-v1c01-codex-gpt-5-bold.html`, `v1c01-codex-gpt-5-bold-reply.md`), so a byte-order listing (`LC_ALL=C ls`) shows the tree in order. Directed names from 0.306.6 change shape. Plain runs keep their old names.
- Each tree page's header links its parent page, and its head carries `ai-report-second-opinion-id`, `-base`, `-model` and `-date` metas. Copied launcher metas are now stripped in either attribute order.
- The editor must open a tree page with a "Changed in this iteration" list whose `#rev-<n>` links reach sections marked `changed`. A missing list or a link without its target is an `AI-REPORT-SECOND-OPINION-CHANGE-LIST` judge finding: the page is kept and `index.html` is not touched.
- After judge `pass`, one launcher-owned iteration list on `index.html` shows every tree page (id, preset, model, date). Tree pages get this list instead of the per-filename banner.
- Result rows gain `tree_id` and `base_page`.

## 0.306.7 — Your Second-Opinion Presets Live in the Report Bundle (2026-10-20)

Your own second-opinion preset now sits inside the report it steers, so it needs no commit before a run, and the run reads nothing outside the bundle.

- `--preset <name>` looks in `<bundle>/second-opinion-presets/<name>.md` first, then in the presets that ship with the toolbox. A bundle preset wins over a shipped preset of the same name, and `preset_file` names the bundle file.
- The shared folder `ai-reports/second-opinion-presets/` is no longer read. A name found only there is an unknown preset, and the refusal lists the bundle and shipped presets it did find.
- `ai-report index`, `find`, `judge` and `latest` no longer skip `ai-reports/second-opinion-presets/`. If you made that folder under 0.306.6, move each preset into the bundle you use it with and delete the folder.
- A new revision does not carry a preset over, and a run on a superseded report uses its current revision: after `ai-report revise`, copy the preset into the new bundle.

## 0.306.6 — Second Opinions Accept Presets and Your Own Direction (2026-10-20)

You can now steer a second opinion instead of always getting the one fixed clarity pass, and every directed page says what it was asked to do: in its file name, at the top of the page and in the result row.

- `ai-report second-opinion` accepts `--preset <name>` and `--editor-direction '<text>'`, alone or together, in the session (`--prepare`), targeted and batch forms. Together means the preset text first, then your words. `--finalize` takes neither flag and reads them from the prepare record.
- Two shipped presets: `bold` (add motion, add more sections, go further) and `visual` (diagrams and charts first). A committed `ai-reports/second-opinion-presets/<name>.md` wins over a shipped preset of the same name. An unknown name is refused with the list of presets found. A new project preset must be committed before a run, because the run refuses uncommitted changes outside the report bundle.
- The prompt gains a DIRECTION paragraph: the direction overrides the editorial role, goal, rules and process, never the output file, the backlink, the file boundary or the final reply. It asks the editor for a `Variation slug:` line, and Rule 8 now asks to honor `prefers-reduced-motion`.
- Directed pages are named `index-<cli>-<model>[-unverified]-<preset|custom>[-<slug>][-N].html` with a matching reply, carry `ai-report-second-opinion-preset` and `ai-report-second-opinion-direction` meta tags and a marker-wrapped header block, and result rows gain `preset`, `preset_file` and `editor_direction`.
- Plain runs keep today's names and behavior. `ai-report index`, `find`, `judge` and `latest` skip the project presets folder.

## 0.306.5 — Second-Opinion Launcher Shows Progress While Codex, Gemini or AGY Runs (2026-10-19)

A foreign-backend second opinion no longer sits silent for up to 16 minutes. While the backend runs, the launcher prints heartbeats and the backend's own output on stderr, so a working backend can be told apart from a stuck one. stdout still carries only the typed JSON.

- Every 30 seconds while a backend subprocess (probe or generation) or the render judge runs, stderr gets `[second-opinion] <cli> <phase> running <elapsed>, page <N bytes|not written yet>`. A page size that stops growing is the stall signal.
- Every line the backend writes is mirrored to stderr as it arrives, prefixed `[<cli> stdout] ` or `[<cli> stderr] `. The in-memory capture still receives every byte for model identity and the reply.
- The 16 MB capture cap now works. The capture buffer embedded `bytes.Buffer`, so `io.Copy` used its `ReadFrom` and skipped the capping `Write`. A runaway backend was buffered without limit, and "backend output exceeded capture limit" never fired. A test now pins the cap.
- The process supervisor is unchanged: closed stdin, the fd 3 completion status, group termination before reaping, and the 16-minute bound.
- `ai-report.md` § Second-opinion form and the toolbox guide each say where the progress appears.

## 0.306.4 — Second Opinion From the Session Model Runs Where the User Can Watch It (2026-10-19)

When an agent asks for a second opinion from its own model, the CLI no longer runs that agent's CLI as a hidden subprocess that sits silent for minutes. The editorial pass runs in the session, or in a background subagent or workflow the agent starts, and the CLI keeps every launcher guarantee around it.

- `ai-report-second-opinion --prepare --backend <cli> --model <slug> [<bundle-dir>|latest]` checks the bundle and outside-bundle Git status, reserves the dotfile staging page and the asset prefix, and returns one `runs[]` row with `state: prepared`, `staging_page`, `staging_reply`, `asset_prefix` and the filled `prompt` (`{{OUTPUT_FILE}}` is the absolute staging path). It never looks up or runs a backend.
- `ai-report-second-opinion --finalize <staging-page>` reads the prepare record, re-checks outside-bundle Git status and preservation, requires the backlink and a non-blank reply, publishes `index-<cli>-<model>[-N].html` with `<cli>-<model>[-N]-reply.md`, runs the render judge and inserts the pass-gated banner, exactly as the launcher path does. Only a never-written staging page is removed; any other refusal keeps the page and names it.
- The prepare record is a `<stem>.json` sidecar beside the staging page holding mode and sha256 digests of every bundle file, never bytes, so preservation is proven across the process boundary.
- Session rows carry `model_evidence: session-declared` (the model the session declared, never CLI-verified); launcher rows carry `model_evidence: native`.
- The launcher path for codex, gemini, agy, and for `claude` when another agent targets it, is unchanged; its publication tail is now shared with finalize, and a reply-publish failure after the page publish now keeps the staging page instead of removing it.
- The action's § Second-opinion form and the toolbox guide describe the prepare, do-the-prompt, finalize sequence, with the page and the final reply written to the two reserved paths in every variant; the prompt template is unchanged.

## 0.306.3 — Second-Opinion Page Survives a Failed Model Check (2026-10-19)

A finished second-opinion page is no longer deleted because the backend's model could not be confirmed afterwards, and a subagent's model in Claude's usage map no longer counts as ambiguity. A 12-minute generation that an Explore subagent made look ambiguous is the case this fixes.

- `ai-report second-opinion` keeps the staged page on every refusal after the backend wrote it; the failure reason names the kept file. Only an empty staging file, or one already published, is removed.
- When the model cannot be verified after the page is written, the page and reply are published as `index-<cli>-<model>-unverified[-N].html` and `<cli>-<model>-unverified[-N]-reply.md`, run state `unverified`, no banner, no judge, with the typed finding `AI-REPORT-SECOND-OPINION-UNVERIFIED` naming the requested model and every model seen. An unverifiable model with no page written stays a plain failure.
- For `claude` and `gemini`, the requested model wins when the native usage map lists it; extra entries land in the new `seen_models` row field.
- The action file and the toolbox guide describe the unverified name.

## 0.306.2 — ai-report Commits the Bundle as the Project's Rules Say (2026-10-19)

A report written by `ai-report` now reaches the deployed site when the project expects it to: the revise form no longer forbids committing, and both forms follow the project's own commit instructions.

- `ai-report` Step 8 states the commit rule once: inside a `do-work run` the run commits; invoked directly, commit the new bundle by exact path when the project's instructions ask for completed increments to be committed, otherwise print the exact commit command. Never stage anything outside the bundle, never push.
- The revise form applies that rule at its step 7, after the catalog regenerates, and commits `ai-reports/catalog.json` and `ai-reports/index.html` with the bundle. Its "Do not commit" step is gone.
- The summary names the commit hash or the exact commit command.
- The render check reports one expected `AI-REPORT-JUDGE-BROKEN-LINK` finding per `href` into the prior bundle (an anchor link counts separately); the five sentences that said "one" now say so, matching the judge.
- The toolbox guide says the same.

## 0.306.1 — KB Handoff Explains Its Optional Lessons Offer (2026-10-15)

The KB handoff now identifies new lessons from the completed work and makes clear that saving them is optional for using the feature or result.

- Distinguishes the offer from an existing inbox backlog.
- Clarifies that deferring keeps lessons in the REQ without adding inbox files or ingestion work.

## 0.306.0 — Second Opinions for Existing AI Reports (2026-10-15)

Ask another model to check and clarify an existing AI report, keeping its version beside the original. Session, targeted, and sequential batch forms report the actual model, saved reply, and render verdict for every backend.

- Existing bundle files are checked for changes, new pages and replies receive unique names, and only a passing render judge permits the launcher to add a link to the original.
- The action stops when the active session model is unknown; targeted runs never substitute another backend or model.

## 0.305.119 — Board Keeps Tickets That Move During a Read (2026-10-11)

A request being claimed or archived stays visible when it moves between the board’s directory walk and file read. The board retries the full read once for a vanished REQ or UR, preventing false missing-dependency warnings and checkpoint findings.

## 0.305.118 — Capture Refuses Claim and Other Lifecycle Stamps on a New REQ (2026-10-11)

A REQ captured by folding older REQs could copy their `claimed_at`. The claim step keeps an existing `claimed_at`, so the board's verify check reported the new REQ as claimed before it was created.

- `do-work-cli capture-files` refuses a new REQ that carries any `*_at` field other than `created_at` (and `blocked_at` when the status is blocked), with `CAPTURE-REQ-SCHEMA-INVALID`.

## 0.305.117 — worktree status and cleanup Handle a Deleted Worktree Folder, and Dirt Checks Ignore the Links worktree new Created (2026-10-10)

A builder worktree folder deleted by hand made `worktree status` and `worktree cleanup` stop with an error, so one stale record hid every row. And every dirt check except the worktree command itself counted the `do-work/worktree-links` symlinks as uncommitted work, so a finished worktree always asked for consent.

- `do-work-cli worktree status` lists a worktree whose folder is gone as `missing` (JSON `missing: true`) and exits 0. `worktree cleanup REQ-N` then prunes the record and deletes the merged branch.
- Cleanup Pass 5, `handoff-state-survey` and the board's verify check ignore owned links: configured paths that are symlinks to the same path in the main tree. Pass 5 deletes those links (never their targets) before its non-forced `git worktree remove`.
- An unreadable or invalid `do-work/worktree-links` filters nothing, so those checks still report dirt and ask for consent.
- `actions/cleanup.md` Pass 5 and `actions/fan-out-reference.md` describe both behaviors, and the by-hand cleanup in `actions/fan-out-reference.md` deletes the owned links before `git worktree remove`.
- `do-work-toolbox tutorial` and `docs/roadmap-guide.md` send "stuck" questions to `do-work status` and keep `do-work forensics` for broken or failed work.

## 0.305.116 — run-status Names a Missing Run Folder and Stops Recommending do-work run While an Integrator Works (2026-10-10)

A mistyped `--run` used to read as "no run": landed hand-backs counted as absent, rows turned from hand-back landed into stale claim, and nothing said which folder was read. And a REQ that an integrator was working on was still told to run `do-work run`, which invites a second orchestrator.

- `run-status` text now prints `run: <folder>` above the `next:` line. When the folder does not exist, that line and JSON `run_directory` end with `(not found; run fields absent)`, and the hand-back and manifest fields are absent instead of false. There is still no refusal and no exit-code change. The `--watch` form is unchanged.
- A C3 (hand-back landed) row whose last activity is in phase integration, review, remediation or re-review, less than 20 minutes ago, has no `next_argv` and says an integrator is working on it now.
- The C3 rows in `actions/status.md` and `docs/status-guide.md` name this exception, `actions/status.md` tells the agent to relay the `run:` line, and the coordinator stall loop in `actions/fan-out-reference.md` no longer briefs a second integrator for a C3 row that already has one.

## 0.305.115 — req append-section Refuses a Body That Would Hide Later Sections, and frontmatter set Refuses status and id (2026-10-10)

A section body that left a code fence or HTML comment open used to hide every section written after it, so `advance` read the REQ's phase wrong. Both request writers now refuse the inputs that broke the lifecycle record.

- `req append-section` refuses `SECTION-WRITE-FAILED`, writing nothing, when the `--from` body leaves a fence or comment open. This covers a body inserted before an existing `## Review` and a body appended at the end, where the next section would be hidden. The refusal names the `--from` file and says that a line starting with three or more of one punctuation character, such as three backticks or `...`, opens a fence.
- The existing check still refuses an append into a request file that already ends inside an open fence.
- `frontmatter set` refuses `status` and `id` with the new code `FRONTMATTER-FIELD-OWNED`, before the file is read. The refusal names the owner: the lifecycle commands (`advance`, `unblock`, `finalize`) for `status`; an `id` is never rewritten.

## 0.305.114 — Forensics and the README Send "Is It Stuck" Questions to do-work status, and clarify.md States the Full Fence Rule (2026-10-10)

The previous run changed two rules but left older text that still said the opposite, so a session could copy the wrong one. Six lines now match the current rules.

- `actions/forensics.md` and `README.md`: a question about quiet in-flight work points at `do-work status`; forensics stays the tool for failed or broken work.
- `actions/clarify.md`: the outside-text containment fence is one backtick longer than the longest backtick run, never shorter than three, with no info string, the same rule the Go writers and `capture-reference.md` apply.
- `actions/capture.md`: the queued-addendum example uses a bare three-backtick fence.
- Test text only: the retired-trigger fixture header and the staged-skills contract fail message name the validate-feedback forward-row exception.

## 0.305.113 — do-work run --coordinate Keeps the Main Session a Coordinator, With Run Rules, a Preflight and a Stall Check (2026-10-10)

About 13 sessions started with a pasted directive telling the main session to coordinate and not integrate. One flag, or the phrase "drive the queue", now does that, and the run rules that lived only in a memory note are in the skill. The rules make stalls and load-only failures visible and shorter; they do not prevent them.

- `do-work run --coordinate [--fan-out N] [REQ-NNN ...]`: the main session dispatches builders, writes briefs and reports. It never builds, merges or runs the span from the hand-back merge through Step 9; no integrator pushes; a blocking question becomes a `pending-answers` follow-up. Bare `--coordinate` implies `--fan-out`. Plain `--fan-out` is unchanged. Routed from "drive the queue", "use the main session as a coordinator" and `run --coordinate`, and shown in the argument hint.
- Run rules whenever the coordinator shape is used: each builder and integrator appends to `REQ-NNN-progress.log`; one full suite at a time under `full-gate.lock`; a red full gate reruns the failed suites alone first; three new `manifest.md` columns (takeover-to-finalization minutes, full gates run, stall restarts); a hand-back coverage check. Neither file is queue state or a liveness claim.
- A four-line preflight before the first spawn (board disk level, leftover processes, stale locks, optional `do-work/run-policy.md` copied into every brief) and a stall check every 15 to 20 minutes that reads `do-work status --watch` and the progress logs. An integrator silent about 20 minutes, and not inside a long command such as a full gate, is replaced by a fresh one through `advance REQ-NNN`, never `recover`.
- A handoff from a coordinated run resumes with `do-work run --coordinate --fan-out N` and hands leftover claims to integrators. The coordinator writes one on its own, in a writing gap and once per run, when the harness reports high context use. Teardown stops idle background agents and lists merged worktrees without removing them.
- `do-work status` no longer offers an `rm` line for a `full-gate.lock`. Stale restatements fixed at the end of the wave: two cleanup step pointers now say Step 9, and the ai-report Input sentence, guide and architecture-report row now name the `--kind` form for open work.

## 0.305.112 — do-work trace Shows How Much of a Spec Is Already Captured and Built Before Anything Is Captured Again (2026-10-10)

Asking "is this captured, and how much of it is built?" about a ticket page, a screenshot, pasted text or a UR used to mean a hand search, and shipped asks were sometimes captured twice. `do-work trace` answers it with one table and a dated verdict per ask, and captures only the gaps, and only when you say go.

- New action `do-work trace <url|image|text|UR-NNN>` (`actions/trace.md`, details in `actions/trace-reference.md`). It splits the source into asks A1, A2, ..., searches URs, REQs, credited commits, code and tests for each ask, and prints one row per ask: the matched REQ, the commit, the criteria with evidence (`N of M + GREEN yes|no`), the verdict `complete`, `partial`, `not started` or `unverified` with the date, the gap, and any open question.
- Read-only until go: the transcription stays in a temporary directory outside the repo, so `git status --porcelain` is unchanged after a no-go trace. A URL fetch that returns only a site name is never judged; trace asks for a paste or a screenshot instead.
- On go, trace makes one `capture-request:` call with only the `partial` and `not started` rows. A partial match on an archived REQ becomes an addendum REQ with the commit in `## Prior Implementation`, and an external ticket id starts the UR title and the transcription's first lines.
- New read-only board subcommand `queue-kanban request-commits [--repo-root DIR] REQ-NNN...` lists every commit the board credits to each REQ (a bracketed `[REQ-NNN]` subject token or a touched REQ file), with hash, date, the count of paths outside `do-work/`, and subject. It uses the same attribution helper as the board's activity lines, so the two cannot disagree.
- Routing: "is this captured", "already implemented", "how much of it is implemented", "didn't we have a request", `trace`, and "coverage" together with a spec, URL, image or UR now go to trace, from a row above the capture fallback. Also added to the argument hint and the help menu.

## 0.305.111 — do-work status Shows Each In-Flight REQ's Class, ETA and Remedy in One Table (2026-10-10)

Asking "is it stuck?" used to mean rebuilding the answer by hand from REQ files, the run manifest, builder branches and the run directory. `do-work status` now answers it in one table, from the same facts the board shows. It reports ages and never says a run or builder is dead.

- New action `do-work status [REQ] [--watch]` (`actions/status.md`, `docs/status-guide.md`), routed from "status", "status and ETA", "eta", "is it stuck", "stuck", "how do I unblock" and "why is REQ-N taking so long" or "why is REQ-N in". The bare word "blocked" still routes to clarify.
- New `do-work-cli run-status --board-facts FILE [--run DIR] [--req REQ-NNN] [--watch]`: one finding per claimed, blocked, waiting or earmarked REQ, in the same shape doctor uses. Each row gets one class from C1 to C8 (first match wins: C8, C3, C4, C5, C6, C7, C2, C1), an ETA from the frozen p50 estimate ("over estimate by N min" once past it, never negative), and a `run_status` block with ages, the run-manifest row, whether the hand-back landed, the builder branch, and run-directory files labelled "run-local, not interpreted".
- A claim older than the board's 3-hour threshold offers the read-only `git log --full-history` as its next command. `run-with-recovery` is named only in the explanation, with what it destroys and when it is safe.
- `queue-kanban open-work --format json` prints the board's open tickets with column, placement reason and last activity. The text digest is unchanged.
- `/loop 15m /do-work status --watch` prints a compact tick of about 10 lines for 8 open REQs and writes nothing.

## 0.305.110 — ai-report Writes a Decision Brief for Unfinished Work With --kind proposal or root-cause (2026-10-10)

Proposal and "why did this fail" reports were written from scratch each time, because `ai-report` accepted only completed work. Two opt-in kinds now give them a fixed, decision-first shape. Without `--kind`, the report works as before.

- `do-work-toolbox ai-report --kind proposal <topic|REQ-NNN|UR-NNN>` writes a brief that opens with the decision, then two to four options (O1..On) with benefit, risk and cost, a recommendation with its reason, an evidence ledger, limits, open questions (Q1..Qn) and one `do-work capture-request:` line per option. The action prints the capture lines and never runs them.
- The options always include the smallest-change option, such as deleting the mechanism or doing nothing extra, priced like the others.
- `--kind root-cause` puts "what happened, why, what to change" in place of the decision and options. It also accepts a failed or cancelled REQ.
- Both kinds accept a free topic, an open REQ or an open UR, and never present that work as shipped. The default kind keeps its completed-work check unchanged.
- Bundles are named `yyyy-mm-dd_hhmm_<kind>-<topic>` and carry `<meta name="ai-report-kind">`, so the report catalog can show the kind. Every mockup is labelled "MOCKUP — proposal" and kept in `generated/`, apart from real screenshots.
- Routing adds `proposal report`, `root cause report` and `options report`; the toolbox help and the ai-report guide list the new form.

## 0.305.109 — validate-feedback Can Capture, Verify and Run the Accepted Findings, and Core do-work Routes to It (2026-10-10)

Accepting review findings used to take two to five hand-typed prompts after the triage, and a review written for another repo could be triaged against the wrong code. One opt-in flag now carries the accepted findings into the queue, verifies them, and can start the run.

- `do-work-toolbox validate-feedback --capture [--run]` (or "then capture the accepted ones" / "capture and run" in the same request) asks one Accept / Park / Drop question per Discuss item, captures every accepted finding as one REQ under one new UR with its finding id and source, runs verify-requests on that UR, and prints one combined report. With `--run` and no Important, Minor or Ambiguous gap it continues into `do-work run UR-NNN`; with a gap it stops and prints the two commands to run after the fix. `--run` alone prints a usage line.
- With `--capture`, a wrong-repo check stops before any triage or write when more than half of the cited paths are not in this repo.
- The action reads a file path as input and records the path as each finding's source.
- Core `do-work` now routes `validate-feedback` and `triage feedback` to the toolbox action instead of capturing the text as a new request. `capture.md` accepts the validate-feedback hand-off as an explicit promotion.
- Without the flag the action stays read-only and its report is unchanged.

## 0.305.108 — capture-files Prints a Fill-In Example Manifest With Payload Templates, and the Capture Reference Shows the Fence Capture Accepts (2026-10-10)

A session writing a capture no longer has to read Go source to learn the manifest keys, and copying the reference UR example no longer fails the first dry run. One command prints a manifest and both payloads that pass `capture-files --dry-run` once the placeholders are filled.

- New `do-work-cli capture-files --example [--raw-input <file>]`. It prints the manifest, a UR template and a REQ template, each after a `==> <path> <==` line that names the file to write it to. With `--raw-input`, the UR template already holds the exact Full Verbatim Input block built from the file's bytes, `raw_input` names the file, and a header line says to leave that block as printed. It writes nothing and refuses under `--format json`.
- `actions/capture-reference.md`: the UR example now uses a bare three-backtick fence. The paragraph after it states the real rule once (one backtick longer than the longest backtick run, never shorter than three, no info string, every line prefixed `> `) and points at the new command.
- `actions/capture.md` Step 5 names the command as the way to get a valid manifest.
- The test that checks the published capture examples now runs the UR example through the raw-input check, so a wrong fence can no longer ship green.

## 0.305.107 — ai-report Revises a Report by Writing a New Linked Revision and Never Editing the Old One (2026-10-10)

You can now update an existing report without breaking the rule that a published report never changes. `ai-report revise <dir|latest> [what changed]` writes a new report next to the old one, and the catalog links the two.

- New form `ai-report revise <dir|latest> [what changed]`. It re-checks the old report's claims against the current repository, then writes a sibling bundle named `<date>_<time>_<same-slug>-rev<N>` through the normal collision-safe path. `latest` is the newest bundle in the catalog; if that bundle was already revised, the form follows the chain to the newest revision.
- The new report opens with a "rev-N (date)" block (Changed, Still to do, a link to the old report) and names the old folder in an `ai-report-supersedes` meta tag. The catalog is regenerated, so the old report shows "superseded by" the new one. The old bundle's bytes never change, and nothing is committed.
- A revise of a report that is not about completed work, such as a deploy guide, keeps that report's own sections. The render check reports the link back to the old report as broken, because it serves only the new folder; for a revise that one finding is expected.
- Report Design Rules: a report with more than six top-level sections or about 1,500 words gets a table of contents near the top.
- Every run that writes a report now ends with the report's path and a `file://` link to open it.
- The guide, the help list and the routing phrases (`revise the report`, `update the report`) name the new form.

## 0.305.106 — ai-report Render-Checks a Report Bundle With One Command at Phone and Wide Widths in Light and Dark (2026-10-10)

The report render check is now one shipped command instead of prose each session retyped. It catches a report that scrolls sideways on a phone, or links to a missing image, before a stakeholder opens it.

- A new toolbox CLI verb, `do-work-cli ai-report-judge <bundle-dir> [--out <dir>] [--browser <path>]`, serves the bundle on a free local port and renders `index.html` in a headless Chromium-family browser at 1440x1000 and 390x844, in light and dark.
- It fails on horizontal overflow (`scrollWidth > innerWidth`) and on any same-origin `href` or `src` that answers 400 or more. Other origins and `mailto:`, `data:` and `javascript:` links are never fetched.
- It writes `judge.json` and four full-page captures to `--out` or a fresh temporary directory outside the bundle, and stops its server and browser on every exit path. Verdicts: `pass` (exit 0), `fail` and `skipped` (exit 1), `error` (exit 2). With no browser found the verdict is `skipped`, never `pass`.
- `ai-report` Step 7, `stakeholder-report` Step 5 and `architecture-report` Step 5 call the command. `ai-report judge <dir>` is routed, listed in help and described in the ai-report guide. In `architecture-report`, the link back to the previous report is checked after publication, because the judge serves only the draft folder.

## 0.305.105 — ai-report Lists Every Report Bundle in One Catalog and Finds Reports on a Topic (2026-10-10)

Sessions in three repositories asked "is there an ai-report on X" and answered it by reading folder names. One built an index page by hand. `ai-report index` and `ai-report find <topic>` now answer it with one command, whatever folder naming style a project has used.

- A new toolbox CLI verb, `do-work-cli ai-report-index`, treats every directory under `ai-reports/` as a report bundle and skips loose files beside them. It picks the entry file (`index.html`, `index.md`, `README.md`, `prompt.md`, `report.md`, then the first `.html`, then the first `.md`) and records path, entry, title, date, kind, linked UR/REQ ids, verdict, `supersedes` and `superseded_by`.
- It writes `ai-reports/catalog.json` and a static `ai-reports/index.html`, grouped by kind and newest first, with superseded reports greyed and linked to the report that replaced them. A rerun over an unchanged folder writes the same bytes.
- Kind, verdict and the replaced report come from the optional `ai-report-kind`, `ai-report-verdict` and `ai-report-supersedes` meta tags. Without a kind tag, a known kind word in the folder name is used, else `unknown`.
- `--find <topic>` matches the topic against each folder name, title, kind, verdict and linked id, prints the matching bundle paths newest first, replaced reports included, and writes nothing. An id such as `REQ-412` also matches `REQ-0412`.
- A `catalog.json` or `index.html` that the command did not write is refused (`AI-REPORT-INDEX-HAND-MADE`) and never overwritten.
- The ai-report action, its guide, the toolbox router and the help list the two new forms.

## 0.305.104 — do-work-cli Builds the Finalization Manifest From the Judged Inputs and Checks the Tree First (2026-10-10)

Sessions hand-built the finalization manifest about 171 times in 15 days and learned the required commit paths by reading refusals. The CLI now fills every mechanical field and runs the finalizer's own checks before anything is written. This closes the CLI-ergonomics batch (UR-145).

- `do-work-cli finalize --auto-manifest REQ-NNN --emit <path>` takes the judged inputs (`--transition`, `--terminal-status` or `--failure-type` with `--failure-error-file`, `--message-file`, `--provenance` with `--implementation-hash` for `supplied_commit`, optional `--release-manifest`, and `--extra-path` for each extra path). It fills the request path, both digests, `completed_at`, `release_at`, the writer label and the planner's required `commit_paths`.
- It refuses with exit 1 and writes nothing when a judged input or `--emit` is missing, the index has staged paths (it lists them), an unfinished journal exists (it names `recover-finalization`), or the release version is stale (`RELEASE-PREIMAGE-STALE`).
- The emitted file goes to `advance --finalization-manifest` unchanged. The command never finalizes by itself, so the `advance` phase gate always applies. Hand-built manifests stay valid.
- `actions/work.md` Steps 8 and 9 and the work-reference Commit procedure name the command and say which fields are judged and which are filled.

## 0.305.103 — do-work-cli Writes REQ Stamps and Sections and Refuses What the Schema Forbids (2026-10-10)

Agents stamped `review_at` and `integration_at` and appended `## Testing` with hand-written scripts, and nothing enforced the append-only or section-order rules: one upstream report counted 112 such scripts in 13 days. Two new commands now do these writes and refuse what the REQ schema forbids.

- `do-work-cli frontmatter set <file|REQ-N> <field> (<value> | --at now)` writes one scalar field on a REQ in `do-work/working/` or `do-work/queue/`, quoted the same way as every other frontmatter write. It refuses to overwrite any `*_at` stamp that already has a value, accepts a stamp only in `YYYY-MM-DDTHH:MM:SSZ` form, refuses list or nested fields, and prints the value it wrote.
- `do-work-cli req append-section REQ-N --section <name> --from <file>` inserts a lifecycle section in canonical order. Running it again with the same body changes nothing and exits 0. A different body, a second copy, a name outside the canonical list, or a `--from` file that contains its own `## ` heading is refused.
- `advance` and the new writer read one shared section order, so the writer cannot put a section where `advance` would refuse it.
- `actions/work.md` and `actions/work-reference.md` name the two commands where stamps and sections are written. Writing by hand stays valid.

## 0.305.102 — One do-work-cli Command Creates, Merges and Removes Builder Worktrees (2026-10-10)

Sessions typed `git worktree add`, `ln -s`, merge and cleanup commands by hand for every builder: one upstream report counted 85 hand-run `git worktree add` calls in 14 days. `do-work-cli worktree` now runs the steps `actions/fan-out-reference.md` already defines, and it refuses before any change when a step is unsafe. It never passes `--force` or `-D` to git.

- `worktree new REQ-NNN [--from <branch>]` names the branch and worktree `worktree-agent-REQ-NNN-<slug>` from the request filename, adds `-2`, `-3` when the name is taken without deleting anything, creates the worktree in the sibling `<repo>-worktrees/` directory, and symlinks each path listed in an optional `do-work/worktree-links` file (for example `node_modules`).
- `worktree status` lists each builder worktree with commits ahead and behind the integration branch, dirty or clean, and the age of its last commit.
- `worktree merge REQ-NNN [--name <operative_name>]` runs hand-back merge steps 1 to 4: it refuses a staged index, an empty hand-back and any builder commit under `do-work/`, then merges with `--no-ff`, commits `[REQ-NNN] merge builder branch <name>`, and reports `pre` and `merge_hash`. A conflict stops with the merge in progress and lists the conflicted paths.
- `merge` also refuses a builder commit that touches a linked path. A `node_modules/` ignore line does not match the symlink, so `git add -A` in the worktree can commit it, and merging that commit would delete the main tree's `node_modules/` directory. `new` now warns when a link is not ignored; the ignore line must be `node_modules` without the slash.
- `worktree cleanup REQ-NNN [--name <operative_name>]` refuses an unmerged branch or uncommitted work, then removes the links it created, the worktree and the branch, and prunes.
- The hand sequences in `fan-out-reference.md` stay valid for agents that cannot run the command.

## 0.305.101 — Lessons Record How to Clear a Stuck Finalization Journal After a Revert, and Comments Name Their Real Readers (2026-10-10)

An upstream report asked for code in three places. The triage answered each with a short written fact instead, so the next reader does not have to ask again. This also closes the upstream-report batch (UR-152).

- `lessons-do-work-cli.md` now says what to do after a performed and verified `git revert` of a finalization's primary commit: delete the stuck journal `.git/do-work-finalization/REQ-N.json` and its payloads folder by hand, because `--discard-journal` accepts only phase `prepared`.
- A comment above `Handlers()` in `heavy_commands.go` says the three fast-stage commands are called only by `_dev/tests/maintainer-verify.sh`.
- The comment in `git_transaction.go` about the literal commit ID "HEAD" now names the callers that read a non-empty commit ID (`cleanup_apply.go`, `doctor_repair.go`, `publication_commands.go`) instead of the wrong reader.
- Two comments in the Timeline scroll browser probe now say three probes share the helper and point at the test that measures the first child.
- The 0.305.46 wording fix was not made: release rules allow link edits to past entries, not rewording what they claim.

## 0.305.100 — A Hidden Timeline No Longer Redraws When You Scroll Another Board View (2026-10-10)

After you opened the Timeline once, every scroll in Board, Calendar, Activity or Testing rebuilt the Timeline's invisible rows, because all views share one scroll area. In Testing that was about one frame of work per scroll. The Timeline now ignores those scrolls while it is hidden.

- `renderVisibleRows` returns at once when the Timeline panel is hidden. A missing panel counts as visible, so the Node-lane test page still works.
- Arriving at the Timeline sends one scroll event, so a Timeline left scrolled down and returned to after a short view clamped the position still redraws its top rows. The guard alone would have left the old rows on screen.
- Two browser probes pin both behaviors: zero row changes over ten scrolls in Testing (2330 before the fix), and the top rows back after the clamped return.
- The Node-lane test page gained a `dispatchEvent` stub for the new arrival line.

## 0.305.99 — Transaction Rollback Reuses the Repository Folder It Already Opened, and the Second Rollback Path Is Gone (2026-10-10)

A git transaction opens the repository folder once and holds it until it ends, but rollback opened the same folder a second time and kept a near-copy of its own code for the case where that second open failed. That case cannot happen, because the first open already stops the transaction before any change. The copy and its two tests are deleted, about 200 lines in all. Rollback behavior does not change.

- `rollbackFailure` now receives the open folder from `ExecuteTransaction` as a required argument and uses the rooted rollback only. Removed: `rollbackWithoutRoot`, the `openRollbackRoot` test hook, the open-and-fallback branch, and the two tests that forced the fallback (`TestRollbackWithoutRootHandleUnstagesRestoresFromHeadAndReportsTheRest` and the "root unavailable" case of `TestCreationIntentPreservesForeignIndexBeforeTransactionStaging`).
- The empty-folder-handle crash fixed earlier (REQ-598) stays impossible: the argument is required and no code path passes nothing.
- The held folder follows a renamed repository folder while `git -C <path>` follows the path. Nothing renames the folder today.
- Two comments (`exact_commit.go` and `git_transaction.go`) now say the literal commit ID "HEAD" is deliberate, because a non-empty `PrimaryCommit` blocks rollback of a commit that landed. Code unchanged.
- The nil-root note in `_dev/tests/audit-lockins.sh` no longer names the deleted code; its check is unchanged.

## 0.305.98 — Timeline Browser Probes No Longer Depend on the Live Queue's Dates (2026-10-10)

Two Timeline browser probes read the checkout's real queue but typed a fixed week, so a checkout with no REQ dated 2026-07-27 to 2026-08-02 failed the strict browser lane for no product reason. They now build their page from a fixed fixture, and the Previous and Next buttons are pressed in a probe for the first time.

- `TestBrowserBehaviorTimelineProseDescribesOnlyTheWindowOnScreen` and `TestBrowserBehaviorTimelineNowAndFitAllLandSomewhereReadable` use the existing range-end fixture tree, which gained two rows: a short completed REQ-164 and a long open REQ-0003.
- The Now / Fit all probe presses Previous then Next on the trailing 7 days. Both window endpoints must move exactly 7 days and return to the start instants, compared in epoch milliseconds, with the span unchanged and data still drawn.
- The forward-arrow refusal on the trailing 7 days is asserted outright instead of in a two-branch conditional.
- The other nine live-queue probes were read and left alone; none depends on dates.

## 0.305.97 — Qualify Says Whether the Implementation Summary Is Missing or Names No Files (2026-10-10)

Qualify now tells the two Implementation Summary problems apart. Before, one message, "Implementation Summary is missing or empty", covered both. A builder whose summary said "None, verification only" was told the section was missing and went looking for the wrong fix.

- `QUALIFY-SUMMARY-MISSING` evidence reads "Implementation Summary section not found" when the section is absent.
- It reads "Implementation Summary lists no backticked file paths" when the section exists but names no files.
- The finding code, severity and fixability are unchanged, and so is the parse-error message.
- Two tests in `corehelpers/checks_test.go` pin the two messages.

## 0.305.96 — Interview Cadence Reads AM and PM, So 5:00 PM Is Stored as 17:00 (2026-10-10)

Interview cadence now reads AM and PM in a clock answer, so "daily 5:00 PM" is stored as 17:00 and "weekly Friday 12:30 AM" as 00:30. Before, the AM/PM marker was ignored: the first was stored as 05:00 and the second as 12:30, so the standing slot was 12 hours off.

- `parseInterviewCadence` accepts an optional `am` or `pm` after the `H:MM` clock, in any case and with or without a space, and converts to 24-hour time: 12 AM is 00, 12 PM stays 12, other PM hours add 12.
- An AM/PM marker on an hour above 12, such as "13:00 PM", is refused. `interviewValidClock` is still the last check.
- "5pm" without a colon still gives no time.
- Four rows were added to `TestInterviewStandingSlotsParseOnlyRecurringTiming`.

## 0.305.95 — Archive Fetch Test Proves a Failed Fetch Never Creates a Target That Did Not Exist (2026-10-10)

A failed archive update must not publish a half-fetched file at a path that held nothing before. Only the case with an existing target had a test, so removing the private staging step would have broken the absent-target guarantee without any test noticing.

- `TestTotalFailurePreservesTheTargetAndLeavesNoScratch` is now a table with a `pre-existing target` row and an `absent target` row.
- The absent row seeds no file, forces the same failing fetch, and checks that the target path still does not exist and that no scratch file is left beside it.
- Test only. `archivefetch` production code is unchanged.

## 0.305.94 — Section Appends No Longer Duplicate a Heading in CRLF Files, After Trailing Spaces or Inside a Code Fence (2026-10-10)

Blocking a request, cancelling it and recovering an interrupted claim each add a line to a section such as `## Blocked`. The old line scanner compared whole lines, so a CRLF file, a heading with trailing spaces or an example heading inside a code fence ended with a second `## Blocked` heading or an entry written in the wrong place.

- `appendSectionEntry` now finds its section with `requestmodel.VisibleSections`, the reader that `markdownSectionBytes` already uses. An indented heading is not taken as the section.
- `sectionLineBounds` is deleted, which leaves `state_apply.go` 14 lines shorter.
- New `append_section_entry_test.go` pins the CRLF, trailing-space and fenced-heading cases.
- A CRLF file still receives the new entry with LF line endings. Matching the file's line ending was left out on purpose.

## 0.305.93 — Toolbox Release Check Reports Each Delivery Stage and Will Not Call Stale or Empty Content Ready (2026-10-10)

A file that exists, decodes and carries the right version can still give the consumer nothing: a hit-mask image can be fully transparent, and a served copy can be an older build than the source. An old "deployed and verified" note proves nothing today. The new `do-work-toolbox release-check <target> [--brief <path>]` traces the content to the consumer and says whether it is ready.

- New read-only toolbox action `release-check` and a short user guide beside it in the toolbox docs. It changes no project file, creates no REQ, and deploys, rolls back or repairs nothing.
- Traces intended source, generated package, serving environment and consumer-visible behavior, and tests what the consumer does with the content. File presence, a clean decode or a matching identifier alone is never consumer evidence.
- Reports implementation, integration, deployment and live acceptance separately, using core review's stage definitions by citation. Each stage is verified, failed, unassessed or not applicable, and every piece of evidence is labeled current run or historical. Historical evidence never verifies a stage.
- The verdict is not ready when any stage failed, ready only when live acceptance is verified in this run, and unknown otherwise, with the gaps and the operator steps they call for.
- Listed in the toolbox router, both help menus and the README.

## 0.305.92 — Toolbox Journey QA Checks Whole User Journeys and Names Product, Test or Unresolved Failures (2026-10-10)

Zoom alone, pan alone and reset alone can each pass their check while zoom, then pan, then reset leaves the panel offset. A broken test or an emulated phone could also be reported as a product bug or a device check. The new `do-work-toolbox journey-qa <target> [--brief <path>]` reproduces the reported sequence in a browser, tries the combined transitions around it, and gives each result one class.

- New read-only toolbox action `journey-qa` and a short user guide beside it in the toolbox docs. It changes no project source and creates no REQ.
- Runs the reported sequence first, then each named transition alone and in the combined orders the requirements or brief name. It waits on observable state, never a fixed delay, and keeps screenshots outside timed spans.
- Each result is passed, product defect, test defect or unresolved, with revision, environment (browser, viewport, physical device or emulation), steps, expected, actual and evidence paths. Emulation is labeled emulation. No browser tool or no device means unresolved, never passed.
- Ends with the smallest justified repair, the checks still left, and a capture line the user runs.
- Listed in the toolbox router, both help menus and the README.

## 0.305.91 — Toolbox Source Audit Checks Each Cited Source Against Its Claim (2026-10-09)

A link that loads is not proof that the page supports a claim: error pages served with success, redirects to a home page and index pages all pass a naive check. The new `do-work-toolbox source-audit <report-or-url-list>` reads each cited source and says, claim by claim, whether it supports what the report says.

- New read-only toolbox action `source-audit` and a short user guide beside it in the toolbox docs. It never edits the report and writes no file.
- Prints a claim table with one judgment per claim (supported, contradicted, insufficient, unavailable), then the evidence for every source: requested and final URL, every retrieval attempt, what the page is, the quoted passage, publication date and authority.
- Error pages (also when served with status 200) and unrelated redirects count as unavailable; index pages count as insufficient. A publication date the page does not state stays "unknown".
- Replacement candidates are checked the same way and listed in their own section; they never change an original judgment.
- Listed in the toolbox router, both help menus and the README.

## 0.305.90 — Review Names the Delivery Stages It Checked and Lists the Rest as Unassessed (2026-10-09)

A review's "Acceptance: Pass" from local runs could be read as proof that the served build works. A review now says which delivery stages it checked and lists the applicable stages it did not check as unassessed.

- `actions/review-work.md` Step 7 defines four delivery stages once: implementation, integration, deployment and live acceptance. Which ones apply is a judgment, and many REQs have no deployment stage.
- The Acceptance result scores only the stages the review exercised. Its one-line summary names them, in the report and on the persisted `**Acceptance:**` line.
- Step 8 gains a first category, "Unassessed delivery stages": every applicable stage the review did not exercise, by stage name, with the check that would cover it.
- `docs/review-work-guide.md` Phase 3 says the same in user words. The persisted Review block, the scores, the verdict mapping and follow-up routing are unchanged.

## 0.305.89 — The Commit Prefix Rule Covers Every Run Mode and the Hand-Back Merge (2026-10-10)

A code review of 0.305.88 found that the board now trusts the `[REQ-NNN]` prefix completely, while the rule reached builders only through the fan-out brief and no step named the merge commit's message. The rule now has one home that every run mode reads.

- `actions/fan-out-reference.md` → *Naming* states the rule for the builder's commits and the hand-back merge: `[REQ-NNN] merge builder branch <operative_name>`. Merge step 3 spells that message. The brief row points at it instead of carrying a copy.
- The 0.305.88 note that the rule was already in the brief was wrong: the rule is new since 0.305.88. The code comment and the board lesson say so now, and the lesson's line count is corrected to the 58 net lines the commit removed.
- No code behaviour changed.

## 0.305.88 — Board Activity Credits Commits by Prefix, Path and Owned Branch Tip Only (2026-10-10)

The board no longer walks a merge's second-parent range to credit builder commits that carried no `[REQ-NNN]` prefix. That code existed for a case the builder brief forbids, had already shipped one defect (the inner merge of main fixed in 0.305.80), and in the week before this release credited nothing: every builder commit behind a prefixed merge carried its own prefix.

- A commit counts for a REQ when it touches that REQ's file or run artifact, or when its subject carries the bracketed `[REQ-NNN]` token. An in-flight builder still shows through its owned branch tip, so a claimed card's last-activity line is unchanged.
- Removed from `queue-kanban`: the `%P` parent field of the windowed log, the in-memory ancestry walk, and the direct-match snapshot. `activity_correlation.go` drops from 357 to 299 lines and its tests from 429 to 337.
- `actions/fan-out-reference.md` states the commit subject rule the brief carries, and the board prime's trap line names the new credit rule.

## 0.305.87 — Fan-Out Orchestration Moves to Its Own Reference File and the Two Run Files Shrink (2026-10-09)

The two files that drive `do-work run` had grown with dense fan-out prose, and a consumer review called them hard to follow. The fan-out detail now lives in one companion file with no size limit, and the run files keep each rule in a sentence or two with a pointer to it.

- New `actions/fan-out-reference.md` holds worktree dispatch (isolation ladder, naming, the hand-back merge sequence, merge range, cleanup), fan-out and auto-wave, delegated integration and the run-directory table, landed hand-backs and dispatch timing, mid-run message routing, and the wave-end restatement sweep.
- `actions/work.md` drops from 13,864 to 12,706 words and `actions/work-reference.md` from 22,815 to 17,046 words.
- Every citation of the moved sections in the core, board, knowledge and toolbox packages now points at the new file. No rule's condition changed.

## 0.305.86 — The Disk-Space Check Measures the Repo Root Only (2026-10-09)

The board's `low-disk-space` check now takes one reading: the disk that holds the repo root. The problem that created the check was the repo itself growing to about 20 GB, and no problem ever came from a builder worktree on another disk, so the per-worktree, per-disk code is gone.

- `queue-kanban verify` measures one path, the repo root. The thresholds stay the same: a warning below 10 GiB free and critical below 3 GiB.
- Removed: the measurement of each `worktree-agent-*` worktree, the merging of readings by disk, and the "disk-space probe for worktrees" skip line.
- The finding's text and the Testing page's disk line are unchanged.

## 0.305.85 — Routine Operator Work Stays Out of the Queue; a Tracked Operator Setup Waits Behind Its Code and Clarify Completes It (2026-10-09)

Deploys and publishes you do yourself no longer become REQs that block, re-block, and end in abandon. A special operator setup you ask to track now waits behind its code, shows up when that code is done, and moves to Done when you say you did it.

- Capture writes no REQ for a routine operator act after the code ships (deploy, publish, approve, verify on live hosts are examples). It captures only the AI-buildable parts and names the operator step in its summary. A request that holds nothing else writes no UR and no REQ.
- A special operator configuration you ask to track is captured `blocked` with `depends_on` on the AI-buildable REQs from the same request. The board shows it under Pending → Waiting until they finish, then under Needs input · Blocked.
- `do-work clarify` adds "4. Done — I did it myself" to the blocked prompt. It records your words under `## Operator receipts` and marks the REQ `completed` with `completed_at`, so the board shows it under Done and `cleanup` archives it. It does not run `unblock`.
- A run that finds only a routine operator act left completes the REQ and names the step, instead of flipping it to `blocked`.

## 0.305.84 — Board Earmarked Badge Tooltip Names Needs Input · Blocked as the Home for Operator-Gated Work (2026-10-08)

Hovering a card's `assigned` badge on the board now says where work that waits on you belongs. In a consumer run, two REQs that needed the operator's input sat under Pending → Earmarked, and nothing on the board said they were in the wrong place.

- The badge tooltip ends with a new sentence: "A REQ waiting on the operator belongs under Needs input · Blocked (status: blocked), not here."
- Text only. Columns, grouping, card order, and the board data are unchanged.

## 0.305.83 — Clarify Says When a REQ It Releases Is Still Earmarked and Offers to Clear It (2026-10-08)

When you unblock a REQ in `do-work clarify` and it also carries `assigned_to`, clarify now tells you the default run will still skip it. Before, clarify said the REQ was back in the queue, and in a consumer run two released REQs sat under Pending → Earmarked while every default run passed them by without a word.

- Clarify Step 5.5 names the session the REQ is still earmarked for and asks one question: clear the earmark now by removing the field by hand, or keep it and run the REQ by name with `do-work run REQ-NNN`. It never clears the field without your answer.
- The clarify report lists every released REQ that stays earmarked, with its session name and the run-by-name command.
- The Earmarking section of the user guide says clarify flags this case.

## 0.305.82 — The Run Action and the assigned_to Schema Line Say Operator-Gated Work Is Blocked, Never Earmarked (2026-10-08)

A run orchestrator could park work on you with a session earmark, because the rule against it lived only in capture. In a consumer run, an orchestrator wrote `assigned_to: 'user-interactive'` on two REQs that needed production access, so the default run skipped them and the board showed them as Earmarked instead of waiting on you.

- The `assigned_to` schema line in `actions/work-reference.md` now says the field is for another session or checkout only. Work that waits on you as operator is `status: blocked` with `blocked_by` naming you.
- The Error Handling table in `actions/work.md` has a new row for an orchestrator that wants to park a queued REQ on the operator: flip it to blocked, and never write `assigned_to`.
- The missing-precondition row pointed at a heading that does not exist. Both rows now point at `actions/work-reference.md` → Failure Classification (Step 8), Environment row.

## 0.305.81 — Recovery No Longer Deletes an Indented User Heading That Shares a Generated Section's Name (2026-10-08)

This fixes data loss in `recover --take-over` that the 0.305.70 fix (REQ-635) left open. A user's sample heading indented by one to three spaces, such as a two-space `## Plan` under a bullet, was removed with the text under it as if it were a generated section.

- Recovery: a heading indented by one to three spaces still ends the section above it, but it is never removed. Generated sections always start at column 0.
- Timing: the writer no longer overwrites an indented `## Timing` sample. It appends the real `## Timing` section instead.
- `advance`: an indented heading no longer counts as lifecycle evidence, and it no longer makes the request fail as a duplicate section.
- Three new do-work CLI tests pin these cases. The recovery and Timing tests cover both `\n` and `\r\n` line endings.

## 0.305.80 — Board Activity No Longer Credits Main's Commits to a REQ Through a Merge of Main Inside Its Builder Branch (2026-10-08)

The board counts a builder's commits as REQ activity through the REQ's hand-back merge. When the builder had merged main into its branch before handing back, main's commits were also counted as that REQ's activity, which made the drawer's "Largest gap between events" too small and could move a claimed card's last-activity time.

- Board: only a merge matched directly by its `[REQ-NNN]` subject or a REQ file path expands its merge range. A merge that only got the REQ id from another merge's range, such as a builder's merge of main, no longer expands its own range.
- A new queue-kanban test nests a merge of main inside a matched hand-back merge and checks that main's commits carry no REQ id. No git command or log format changed.

## 0.305.79 — The Board Shows Earmarked REQs in Their Own Pending Group Instead of Ready (2026-10-08)

Ready on the board means the run takes that REQ next, but the run's default scan skips a REQ with `assigned_to` set, and the board still listed it under Ready and counted it as ready. Now a pending REQ that is earmarked for a session and waits on nothing shows under Pending → Earmarked, and every ready count agrees with what the run will do.

- Board: the Pending column has a third group, Earmarked, after Ready and Waiting. An earmarked REQ that still waits on a dependency stays under Waiting. The `assigned` badge text is unchanged, and its tooltip no longer says the board never acts on the field.
- `queue-kanban summary` adds an `earmarked` line, and `ready to work` no longer counts earmarked REQs. The `open-work` digest reads `pending N (N ready, N waiting, N earmarked)`.
- The board data payload carries a `pendingEarmarked` list beside `pendingReady` and `pendingWaiting`.
- `actions/work-reference.md` (`assigned_to:`), `docs/board-guide.md`, `actions/board.md`, `docs/work-guide.md`, and the board prime describe the new group. The field still drives no scheduling, filter, or sort on the board.

## 0.305.78 — Capture Tells a Session Earmark Apart From Work That Needs You at the Keyboard (2026-10-07)

Before this, "leave this one for me" and "I have to be at the keyboard for this one" both read as an earmark. Capture wrote `assigned_to`, and nothing in the pipeline released the REQ. Now capture writes `assigned_to` only when another session or checkout will take the work. When you have to be present yourself, it captures the REQ as blocked on you, so it shows under Needs input · Blocked and `do-work clarify` releases it.

- `actions/capture.md`: the Earmark assessment states the two cases. Operator-present work is captured `blocked`, with `blocked_by` naming the person in your words and `blocked_at`.
- `actions/capture.md`: the External-condition assessment now lists the earmark among the look-alikes that are not blocked. The list is keyed on that condition instead of a fixed count of three.
- `docs/work-guide.md`: the Earmarking paragraph opens with "leave this one for that session" and says the same split in one sentence.

## 0.305.77 — The Wave-End Check Now Knows Which REQs Were Set Aside (2026-10-07)

The wave-end restatement check from 0.305.76 runs in the review of a wave's last successful integration. Two cases still skipped it with no record. A delegated integrator could not tell a set-aside member from one still building, because a set-aside REQ keeps its claim in `do-work/working/`. And when a member was set aside after the wave's last review had already run, no review got the fact.

- The integrator brief, `REQ-NNN-integrate.md`, now also names every wave member the coordinator has set aside.
- `actions/work.md` Step 7 decides "last successful integration" from the archive plus the set-aside list the orchestrator holds. Under delegated integration, that is the list in the integrator brief.
- When a member is set aside after the wave's last review already ran, the check did not run for that wave. The orchestrator now names that gap under HANDLED in the run's Decision Brief. No review is re-run.
- The Decision Brief's HANDLED block now also lists run-level calls the orchestrator states itself, so this note is not dropped when no REQ recorded a decision.

## 0.305.76 — The Last Review in a Parallel Wave Now Checks What Earlier REQs Redefined (2026-10-07)

When several REQs are built at once, a git merge only catches edits to the same lines. It cannot see a later REQ that restates a rule an earlier REQ just changed the meaning of. Each REQ's review ran before the next one merged, so no review saw both. Now the review of the last REQ to integrate in a wave checks for this.

- Every review now records one `**Restatement sweep:**` line in its `## Review` block. It lists what that REQ's own change redefined, or says nothing was redefined.
- When a REQ is the last successful integration of its wave, the orchestrator tells its reviewer so and passes the earlier members' REQ ids. The review then also sweeps every element those members recorded on their lines, read from their archived REQ files.
- The orchestrator decides "last" from the archive and from the members it set aside, with the run manifest naming the wave's members. A set-aside member does not skip the check.
- An earlier review with no such line is named as unread for the sweep. Its changes are never re-derived from its diff.
- Findings route as before: report only unless impact-critical.
- The Folder Structure in `actions/work-reference.md` now says that finished REQs of a still-open user request sit flat in `archive/` until the request closes.
- The user guide says the last review in a wave also checks for these meaning collisions.

## 0.305.75 — Messages Sent During a Run Now Reach the Right REQ Without Stopping It (2026-10-07)

You can now keep talking to a running `do-work run`. Before this, a message sent during a run became an addendum REQ for the next run, and the builder working on that REQ never saw it. The new "Mid-Run Messages (any step)" rule in `actions/work.md` routes each message by what it changes, and the run never stops for it.

- A question about progress is answered from the REQ files, the run manifest and the hand-backs, not from memory of the conversation.
- A change to a REQ whose builder has not handed back yet is written into that REQ as one `## Addendum (mid-run)` section, in the user's own words. A later message for the same REQ adds an entry inside that section. Review now reads every `## Addendum` section as a requirement, so it judges the build against these words. Route C plan validation reads it too.
- Under delegated integration the coordinator keeps the words until its next writing gap and puts them in the integrator's brief. The integrator writes the section before the merge, so there is still only one writer in the project at a time.
- A change to work that already came back, to queued work, or a request for new work goes through capture as before.
- A note about what to show first goes into the run manifest, and the end-of-run Decision Brief reads it first and may reorder its sections by it.
- The user guide says you can keep talking while a run is in progress.

## 0.305.74 — Fan-Out Runs Can Hand Each REQ's Integration to One Agent at a Time (2026-10-07)

In `do-work run --fan-out`, the session that dispatches builders can now stay a coordinator. It hands each REQ's integration, from the hand-back merge through the release, to one agent at a time, so the user's conversation stays free during long integrations.

- A hand-back that has already landed is consumed, never built again. When the hand-back file named in the run manifest exists, Step 6 skips the builder and goes straight to the merge, whatever the manifest row's status says. This also covers a fresh session after a crash.
- The run manifest row now carries the builder's dispatch time, so a session that did not dispatch the builder can record its timing. The timing event is recorded only when the hand-back has just landed, because the recorder measures up to the current moment.
- The new "Delegated integration — the coordinator shape" paragraph in the work reference sets the rules. Integrators run one at a time in the same checkout. An integrator enters with `advance REQ-NNN` and never runs `recover`, run-with-recovery, `--assume-sole-authority` or `--take-over`. While it runs, the coordinator writes nothing in the project. The coordinator writes each integrator's brief, `REQ-NNN-integrate.md`, in the gap between integrators.
- An integrator stops after finalization and never runs the session checkpoint or the loop. The coordinator runs them after the last integrator returns.
- The time saved is still in the build phase only.

## 0.305.73 — Release Guard Reads the Module Declaration Once (2026-10-07)

Internal cleanup in the finalization release guard. Behaviour is unchanged.

- The shipped-change release guard now reads `suite/modules.tsv` once instead of twice. Before, it read the versioned module roots, then read all declared module sources again and merged the two lists, although the first list is only a filtered part of the second. Now it reads the declared sources once, treats the repository as a consumer project when no declared source has its own tracked `VERSION` (the same rule as before), and adds `suite` and `tools`. The list of shipped roots and the refusal message are the same for every input.

## 0.305.72 — Board Panel B Agrees With the Calibration Log at the 2h Gap Boundary (2026-10-07)

The Durations page's Panel B and the calibration log now make the same call on a REQ whose largest stamp gap is just over 2h, and the drawer row that shows the largest gap has a clearer name.

- Panel B now compares the largest gap between lifecycle stamps in whole minutes rounded down, the same way the calibration log records `max_stamp_gap_minutes`. Before, a 2h00m40s gap left a REQ out of the day medians while a re-fit reading the logged 120 kept it. A 2h01m gap is still excluded, and the rule itself is unchanged.
- The drawer row "Largest idle gap" is now "Largest gap between events". It measures only between recorded events, never the open stretch from the last event to now. We renamed the row instead of adding that open stretch, so the row means the same thing on claimed and done cards, and because the card's `last activity` line already shows the open stretch. The board guide, the calibration doc, and code comments use the new name.
- The Panel B code comment now says that a REQ with no phase stamps has one gap, its whole claim-to-completion span, so it is excluded when that span is over 2h even if the work was continuous.

## 0.305.71 — Board Activity Ignores Builder Branches With No Commits of Their Own (2026-10-07)

A claimed card's "last activity" no longer jumps to the moment a builder branch was created. A freshly cut `worktree-agent-REQ-NNN-*` branch points at the integration commit until the builder commits, and the board used to count that commit as the REQ's newest activity, which also split the card's real idle gap.

- A builder branch's tip counts as activity for its REQ only when the branch owns that commit, that is, when the tip is not reachable from the integration branch. A merged builder's commits still count through its merge.
- Each board response, and each static `generate`, now reads the worktree-agent worktrees and branches once. The VERIFY band and the activity line share that read, and it takes a fixed number of git commands however many builder branches exist, where it used to list both twice and run one more command per branch.
- The board guide's "last activity" row states the new rule.

## 0.305.70 — Recover Take-Over Keeps User Text Under an Indented Heading (2026-10-07)

Data-loss fix in `recover --take-over`: a request that showed an example `## Plan` heading indented by four spaces or a tab lost that example and the user text after it, because the section reader treated the indented line as a real heading and recovery deleted the "generated" section it seemed to start. The section reader now follows the CommonMark indent rule.

- A `## ` heading, and a code fence opener or closer, counts only after zero to three spaces. A tab in the indentation or a fourth space makes the line indented code, so recovery leaves it and the text below it alone, `advance` stops reporting a false duplicate section, and the Timing writer no longer overwrites an indented `## Timing` sample.
- A fence line whose info string holds `<!--` opens the fence and nothing else. Before, it also opened a comment that never closed, every later heading disappeared, and the Timing writer appended a second `## Timing` section.
- A `<!--` inside an inline code span on the same line is quoted text, not a comment. A request that quoted `<!--` in backticks used to hide all of its own later sections from `advance`.

## 0.305.69 — Commit Association Survives a REQ File It Cannot Parse (2026-10-06)

One archived request whose Implementation Summary bullet carried an odd number of backticks made `do-work commit` exit 2 with `PARSE-FAILED` at its association step, in every later commit, because archive records are immutable. One record's formatting no longer stops the commit.

- `protected-inventory associate` treats a request file whose Implementation Summary cannot be parsed as claiming no paths, keeps walking, and exits 0 with its owner rows unchanged. The skipped file is named by an `ASSOCIATION-SUMMARY-UNPARSED` warning, printed on stderr in text mode and carried as a finding in JSON.
- `PARSE-FAILED` is gone. The commit and inspect actions and the shell primitives guide say what a skipped record means instead of listing it as an exit-2 case.
- How a path may be written is unchanged: qualification and scope-drift still refuse an unmatched backtick in the request being finalized, where the author can fix it.

## 0.305.68 — Panel B and the Calibration Log Exclude by Largest Idle Gap (2026-10-05)

Panel B's day medians dropped every request whose claim-to-completion span passed four hours, as an assumed pause. A long run worked without a break was dropped too, while a short request that sat idle for hours was kept. The rule now looks at the largest gap between a request's lifecycle stamps.

- A request is excluded from the day medians when the largest gap between consecutive lifecycle stamps is over 2 hours (the whole span when it has no phase stamps). The verdict is `idle-gap`, and Panel B, the timeline forecast and the request-group summary say so. `reversed` keeps its meaning.
- `do-work/calibration-log.tsv` gains a `max_stamp_gap_minutes` column, so the next estimator re-fit can apply the same rule. The header decides the shape: a new log gets the six-column header, and an existing five-column log keeps writing five-column rows.
- `estimate-reference.md` → Calibration states the new rule, and the board reads it as its second reader.

## 0.305.67 — Board Cards Show Last Activity Instead of an Assumed-Pause Badge (2026-10-05)

Done cards on the board carried an `over 4h · assumed pause` badge whenever the claim-to-completion span passed four hours, even when the request was worked without a break. In-progress cards had no sign of a stalled request at all. The board now reads the evidence instead of guessing from one number.

- A claimed card shows `last activity`: the newest of the request's lifecycle stamps and the git commits linked to it, with a ticking stopwatch and the phase it fell in. A commit is linked when it touches the request's file or run artifacts, carries the `[REQ-NNN]` prefix, sits inside a merge of the request's builder branch, or is the tip of its live `worktree-agent-REQ-NNN-*` branch.
- The detail drawer of a claimed or recently finished request shows `Largest idle gap`, the longest stretch between two activity events and the phases on each side. It is an observation with no threshold.
- The assumed-pause badge is gone from done cards. Panel B's day-median exclusion is unchanged in this release.

## 0.305.66 — Recover's Takeover Message Says Where a Reset Claim Goes (2026-10-02)

Since 0.305.64, `recover` warns that `recover --take-over` resets a claimed request. The warning said the request goes back "as pending", but a request with an unanswered question goes back as `pending-answers`, and a blocked one stays `blocked`.

- The warning now says the takeover returns the request to the queue and strips its routing and orchestrator sections, without naming a single status. Nothing else changes.

## 0.305.65 — Board Intros Describe the Board by Its Page Switcher (2026-10-02)

The opening lines of the board guide and of the board tool's prime still described the board as a Kanban board plus a calendar and a testing track, three of its six pages.

- Both now describe it as a Kanban board plus the other pages in its page switcher, so they stay true when a page is added.

## 0.305.64 — Resuming a Handoff Keeps Its Claimed Requests (2026-10-02)

A session that resumed a handoff ran `recover`, followed the next step it suggested, `recover --take-over`, and lost its claimed requests: the takeover put each one back in the queue as pending and removed its written sections, even for work that was already merged. The suggested step is now safe.

- When `recover` finds a claimed request, its suggested next step is `advance REQ-NNN`, which changes nothing and names the request's next phase. The finding still says that `recover --take-over REQ-NNN` resets the claim, and that it is only for a claim no live session owns.
- A handoff now writes one `advance REQ-NNN` line per claimed request into its paste block and warns that a takeover resets a claim; the normal resume command never picks up claimed requests on its own.
- The work guide and the crash-recovery reference say the same.

## 0.305.63 — The Board Guide Covers Every Page, Its Links, and the Disk Line (2026-10-02)

The board guide still described the page switcher as three of its six pages, and never said that pages can be opened by link or that the Testing page shows free disk space. It now matches what shipped in 0.305.61 and 0.305.62.

- The guide names the switcher by what it covers: Board, Activity, Calendar, Timeline, Durations and Testing.
- A short passage lists each page and lens link (`#board`, `#board/by-ur`, `#board/urs-only`, `#activity`, `#calendar`, `#timeline`, `#durations`, `#testing`): clicking a page adds no Back steps, filters are not part of the link, and links work on a static snapshot opened from disk.
- The guide's Testing section and the board action's Testing step mention the free-disk-space line and its amber and red thresholds.

## 0.305.62 — The Testing Page Shows Free Disk Space (2026-10-02)

The low-disk-space check from 0.305.60 spoke up only below 10 GiB, so on a healthy machine the free space was shown nowhere. The Testing page now always shows it.

- One line in the Testing toolbar reads, for example, `disk: 61.3 GiB free of 177.5 GiB`, in the normal colour at 10 GiB or more, amber below 10 GiB and red below 3 GiB. A static snapshot adds "(at generation)", and a platform that cannot measure says "not measured".
- The figure comes from the same single measurement the VERIFY-band check already takes; the live board refreshes it on every load, and the warning findings themselves are unchanged.
- The board data carries the reading with the repo root shortened to `.`, so a shared snapshot still reveals no local paths.

## 0.305.61 — Every Board Page Has Its Own Link (2026-10-02)

The board has six pages and three Board lenses, but every link opened the Board page and the address bar never changed, so there was no way to point someone at the Timeline or the Testing page. Each page and lens now has its own address.

- Links such as `#timeline`, `#testing`, `#board/by-ur` and `#board/urs-only` open that page or lens directly, on the live board and on a static snapshot opened from disk. An unknown or empty fragment opens the Board page as before.
- Clicking a page or lens updates the address bar without adding history entries, so Back still leaves the board. Filters stay out of the link.
- The browser test harness now compares the probe page's address without its fragment, through one shared helper, so page clicks no longer break its page check.

## 0.305.60 — Low Disk Space Shows in the Board's VERIFY Band (2026-10-02)

A long fan-out run with browser QA can fill a disk in a few hours while nothing in the suite notices, and builders, gates and git then fail in confusing ways. The board now measures free space where the run operator already looks.

- `queue-kanban verify` gains a read-only `low-disk-space` probe: it measures the filesystem holding the repo root and each builder worktree, one finding per device, warning below 10 GiB free and critical below 3 GiB.
- The finding reaches the CLI report and the board's VERIFY band through the existing path, with the repo root reduced to `.` and a worktree named by its branch so static snapshots stay shareable.
- The probe never deletes anything, uses only the standard library (`syscall.Statfs` on unix, `GetDiskFreeSpaceExW` on Windows), and reports itself as skipped on platforms it cannot measure.
- The finalizer's release guard now counts every module declared in `suite/modules.tsv` as shipped, so a change to the board, knowledge or toolbox package alone is a release; only version ownership keeps the VERSION-carrying rule.

## 0.305.59 — Preserve Indented and Commented Section Boundaries (2026-09-24)

Timing replacement and claim recovery now preserve requirements under indented headings and headings containing inline HTML comments.

- Restore section boundaries without changing the original heading or body bytes.
- Cover both writers with regression tests for indentation, inline comments, and LF/CRLF line endings.

## 0.305.58 — Limit Collaborative Tone to Outgoing Drafts (2026-09-23)

Polite, collaborative wording now applies only to messages and stakeholder questions drafted for other people. Replies to the session user and all handoff documents retain their previous style.

- Allow optional alternative drafts with consistent facts and requested actions, without duplicating stakeholder records or question IDs.
- Preserve technical evidence, uncertainty, and warnings when wording outgoing requests; leave stored records and existing report bundles unchanged.

## 0.305.57 — Softer, Collaborative Follow-Up Questions (2026-09-23)

Follow-up questions now ask for the next step politely while preserving technical details, constraints, and consequences. Core, knowledge, and toolbox question guidance share the same tone and example.

## 0.305.56 — Respect Server Retry Delays for Authenticated Downloads (2026-09-16)

Authenticated downloads now honor Retry-After seconds and HTTP dates within the existing retry budget. Cancellation, attempt limits, credential scoping, and private atomic publication remain intact; an excessive delay stops retries instead of retrying early.

## 0.305.55 — Restore Frontmatter Accessor Compatibility (2026-09-16)

Frontmatter reads now use the shared document parser and schema normalization. Lists, quoting, comments, aliases, and case-sensitive values retain their established meaning; membership checks return empty stdout and the correct predicate exit status.

## 0.305.54 — Allow Straightforward Route A Work to Finish Without Lessons (2026-09-16)

Lifecycle advancement now honors the documented Route A exception for optional Lessons Learned. Orientation remains required, and Routes B and C still require lessons before finalization.

## 0.305.53 — Find Archive Collisions in Nested Directories (2026-09-16)

The archive-collision compatibility command now finds requests inside grouped archives. It preserves sorted paths and collision exit status, reports traversal failures, and does not follow directory symlinks.

## 0.305.52 — Preserve Markdown Examples During Recovery (2026-09-16)

Recovery and lifecycle advancement now distinguish visible sections from fenced examples and hidden comments. Shared byte-preserving section discovery also keeps unclosed examples intact and preserves the timing writer’s fence behavior.

## 0.305.51 — Keep GitHub Tokens on Trusted HTTPS Destinations (2026-09-15)

Downloads no longer send environment GitHub tokens to arbitrary URLs or upstream mirrors.

- Authenticate only exact trusted GitHub HTTPS endpoints and strip authorization on redirects outside that boundary.
- Use the shared Go downloader for authenticated atomic downloads, keeping tokens out of curl arguments and preserving token precedence and private publication.
- Cover localhost leaks, HTTPS mirrors, lookalike hosts, ports, redirects, and interrupted-target repair with regression tests.

## 0.305.50 — Default AGY to Latest Gemini Flash with Explicit Escalation (2026-09-15)

AGY now defaults to the latest available Gemini Flash at Low or Medium effort, with explicit model verification on launches and continuations. The guide adds High, Boost, focused subagents and Teamwork escalation, worker-routing boundaries, and checks for partial or denied headless work.

## 0.305.49 — Preserve Interview Exports and Correct Publication Handoffs (2026-09-15)

Interview exports retain approved entries and scalar source names, and derive scheduling and stakeholder guidance from the supplied data.

- Historical JSON preserves stale entries and empty arrays. Active scheduling, trust, and scan derivations exclude stale inputs as declared by the template.
- Stakeholder tones, avoidance windows, and recurring dependency slots now populate when the supplied entries qualify; missing or ambiguous window times are omitted.
- Architecture report commits check staged changes before creating report directories.
- Queue selection retains the work-action handoff without advertising an uninstalled Just recipe.
- The CLI prime and lesson index record the failure cases and regression coverage.

## 0.305.48 — Document Rollback Identity and Toolchain Lessons (2026-09-15)

The CLI prime and lesson records now capture the dirty-move recording order, directory-bound recursive deletion, and portable nested-root refusal tests from 0.305.47. The earlier lesson no longer assumes every Go version gives nested roots an unresolvable name.

## 0.305.47 — Restore Dirty Moves and Confine Recursive Rollback (2026-09-15)

Failed publication restores dirty source contents even when another writer replaces a created file. Recursive rollback stays bound to the directory it opened, preserving unrelated files behind a replacement symlink.

- Move recording captures destination ownership and source removal before revalidation can fail.
- Recursive removal enumerates and deletes through the same directory-bound root.
- The nested-root refusal test uses an actually unresolvable directory name, including on Go 1.26.1.

## 0.305.46 — Go 1.24 Floor and Prebuilt Binary Fallback (2026-09-14)

Hosts pinned to Go 1.24, and hosts with no usable Go at all, can now install, update and run the suite.

- The `do-work-cli` module floor drops from Go 1.25.0 to 1.24.0. The five `os.Root` methods that only exist in 1.25 (`Rename`, `Link`, `MkdirAll`, `ReadFile`, `RemoveAll`) are backported in `internal/rootedfs`; a parent directory swapped under a publish is now refused instead of followed, and the rest of the rooted guarantees are unchanged.
- When Go is missing or too old, `tools/do-work-cli.sh` fetches the prebuilt binary for the installed version from the GitHub release, verifies it against `SHA256SUMS`, caches it under `$XDG_CACHE_HOME/do-work-cli`, and runs it. `DO_WORK_CLI_RELEASE_BASE` points the fetch at a mirror; the `release-binaries` workflow publishes Linux and macOS binaries for amd64 and arm64 on every version bump.
- The launcher tolerates Go 1.24's first uncached `go tool -n`, which prints a temporary build path instead of the cached one.

## 0.305.45 — Functional Manifest Release Changes (2026-09-13)

Dependency and configuration edits in package manifests can now authorize a release. Version-only manifest edits remain excluded, including TOML tables with trailing comments.

## 0.305.44 — Actionable Committed-Risk Diagnostics (2026-09-13)

Failed post-commit verification now preserves actionable committed-risk diagnostics. Recovery retains the exact revert command while setting that request aside and continuing unrelated work.

## 0.305.43 — Exact Git Paths in Release Checks (2026-09-13)

Release checks now accept valid shipped changes when filenames contain Unicode, quotes, whitespace or line breaks. Git paths retain their exact bytes across ordinary, root and merge commits.

## 0.305.42 — Publication Ownership and Finalization Corrections (2026-09-13)

Rollback preserves foreign replacement files and staged entries, and valid finalization commits no longer fail because of Git diff formatting or literal filenames.

- Bind publication rollback to the file identity returned by exclusive creation and limit index cleanup to attempted transaction staging.
- Use consistent diff prefixes and literal paths when comparing prepared and committed changes.
- Remove retired checkpoint summaries before or after live claims while preserving claims, notes, and legacy layouts.

## 0.305.41 — Restore Strict Consumer Test Entry Points (2026-09-13)

Existing consumer gates can again select the strict JavaScript and browser wrapper tests. Each wrapper enables its probes in a separate process and rejects a run that executes none, including when Node or a browser is unavailable.

- Preserve ordinary test runs without automatically launching heavy probes.
- Cover both legacy entry points with subprocess execution and missing-runtime regressions.

## 0.305.40 — Checkpoint Summary Cleanup (2026-09-13)

Checkpoint refresh removes obsolete generated session summaries while preserving live claims, legacy recovery evidence, and authored notes.

## 0.305.39 — Commit Evidence and Publication Recovery (2026-09-13)

Finalization preserves failed commit evidence and checks committed content against the complete prepared change, including new files. Publication failures keep every intended destination visible to rollback while preserving foreign files.

- Preserve stale reservations when committed Git authority is unavailable, including unborn repositories.
- Require actual shipped changes for releases and show image-batch failure diagnostics without changing compatibility stdout.
- Keep portable atomic publication tests active on Windows while skipping Unix special-mode assertions.

## 0.305.38 — AGY Handoff and Completion Checks (2026-09-09)

AGY guidance now covers the handoff and verification failures observed during REQ-624.

- Bound the remaining assignment and check fresh progress before interrupting or resuming.
- Review command findings independently of AGY success, with linked execution and verification evidence.

## 0.305.37 — Shorter Workflow Instructions (2026-09-09)

Work and review instructions now point to existing procedure owners instead of repeating them.

- Consolidate duplicate merge, resume, review and scope guidance while retaining command contracts, decision points and recovery evidence.
- Preserve core routing and verify simple, complex and interrupted workflow paths.

## 0.305.36 — Verified Prose Reconciliation (2026-09-09)

Workflow instructions and board guidance now match their current behavior.

- Correct verified drift in cancellation, clarification, containment, board search and copy guidance, and process-ownership documentation.
- Remove stale counts and redundant claims while preserving runtime behavior and existing contracts.

## 0.305.35 — Bundled AGY Usage Prime (2026-09-07)

Agents can reference portable Antigravity CLI guidance directly from the installed toolbox.

- Ship the AGY usage prime with model selection, headless execution, background monitoring, continuation and Boost guidance.
- Link it from core and toolbox skill entrypoints, keeping project-specific pipeline details out of the shared reference.

## 0.305.34 — Restore Unmerged Badge and Prime Discovery Fixes (2026-09-07)

Long blocked conditions now fit their cards, and lesson capture finds relevant primes even when a request's prime list is empty or stale.

- Adapt the historical badge fix to the split board client, retaining full conditions in tooltips.
- Share prime discovery across work and standalone review while preserving deferred archival writes and lesson satellites.

## 0.305.33 — Compact Prime Routing and Recurring-Lesson Traps (2026-09-06)

Prime readers load less repeated detail while keeping access to the original guidance and incident history.

- Move oversized action, shell and CLI reference material into paired lesson satellites and refresh their routing-index estimates.
- Add missing Stakes, correct the updater’s equal-version outcome, and promote eight recurring lesson families into prime traps.

## 0.305.32 — Release Planning Ignores Unrelated Missing Manifests (2026-09-06)

A root-only release can now proceed when an independent component's tracked project manifest has an unstaged deletion.

- Require manifest reads only after establishing root, suite, or workspace ownership. Missing owned declarations still refuse release planning.
- Regression coverage checks unrelated Node, Rust, and Python manifest deletions, plus missing root and nested-workspace declarations.

## 0.305.31 — Finalization Refuses a Release Whose Implementation Ships Nothing (2026-09-06)

A release is a change to shipped files. Four entries below (0.305.17, 0.305.21, 0.305.22 and 0.305.23) bumped the version for changes under `_dev/tests` alone; the finalizer checked the release payload and never the implementation. Those four entries stand as history, and this entry closes the gap.

- `complete` with a release manifest now lists what the implementation changed (the supplied commit's first-parent diff, or the finalization commit's own paths) and refuses with `RELEASE-WITHOUT-SHIPPED-CHANGE` when nothing lies under a declared module root (`suite/modules.tsv`), `suite/` or `tools/` other than release metadata. A repository that declares no modules is a consumer project and is not guarded.
- Pinned by tests for a maintainer-only commit, metadata-only paths, a merge that brings in only maintainer files, primary-commit provenance, and a consumer repository.

## 0.305.30 — Atomic Download Repairs an Interrupted Target Again, and the Inventory Launcher Forwards Only What It Honors (2026-09-06)

An audit of the queue-drain releases 0.305.14 through 0.305.25 found two shipped defects and three stale sentences; this release fixes them directly.

- `atomic-download` (0.305.15) refused every existing regular file, which closed the installer's documented repair: `install.md` reads a zero-byte `SKILL.md` from an interrupted download as absent so a re-run can replace it, and this command is what that re-run calls. A non-empty regular file is still refused with its bytes intact; a zero-byte one is replaced. Dry-run and live agree, and the prescribed-shell cases now prove both, plus the failed-transfer case that a pre-seeded target had made vacuous.
- `atomic-download` read the byte count it reports from the target after the rename, so a failed stat there reported a published file as unpublished. The count is read from the private file before the rename; a transfer that leaves no private file publishes nothing and says so.
- `scripts/protected-inventory.sh` (0.305.14) crashed under macOS `/bin/bash` 3.2 with `set -u` whenever no global flag was given (an empty array is an unbound variable there); the guard landed in an untagged commit and ships with this entry. The launcher's `--format` sifting was dead code, since the hard-coded `--format text` always won; it is removed, the guide no longer claims it, and a missing `--repo-root` value now says so on stderr instead of exiting 2 silently. The prescribed-shell case gains the `--repo-root` from-outside-the-repository proof the original request named first.
- `docs/prescribed-shell-primitives.md` describes the zero-byte repair and the before-rename byte count. The REQ-603, REQ-604 and REQ-605 records carry strikethrough corrections for the claims this audit found false, and `lessons-do-work-cli.md` records the lesson.

## 0.305.29 — Keep Cached and Fresh Test Results Consistent (2026-09-06)

Fast-stage reuse now matches the Git configuration used by fresh tests, and forced runs revoke earlier passes before execution.

- Isolate global and system Git configuration for both evidence decisions and test execution.
- Revoke old evidence before forced runs and stop if revocation fails, so failures and interruptions cannot leave a stale pass reusable.
- Make finalization fixtures select their initial branch explicitly and cover the stale-result failures with regression checks.

## 0.305.28 — Correct Test Reuse and Integrity Checks; Remove Unused Paths (2026-09-06)

Covered ignored files now invalidate test reuse even when their directory names have Git pathspec meaning, and fixture-integrity self-tests retain their failures.

- Treat coverage roots as literal Git paths, with a regression for a colon-prefixed directory.
- Preserve integrity assertion failures while clearing only expected mutation-probe increments.
- Remove unreachable per-file ShellCheck code and unused finalization tracked-path caching and wrapper code while retaining batching and committed-image caching.

## 0.305.27 — Timeline Disclosure Geometry and Markdown Version Mirrors (2026-09-06)

Keep Timeline rows visible when findings disclosures change height, and prevent releases from leaving owned Markdown version mirrors stale.

- Measure the chart's current vertical offset and repaint on disclosure toggles, including nested findings.
- Recognize `version.md` in owned release roots during planning and recovery while keeping independent components excluded.
- Add browser coverage for disclosure expansion and collapse, plus release-planning and recovery regressions for root and workspace mirrors.

## 0.305.26 — Restore Single-Image Staging Claim to Adjacent to Target (2026-09-06)

Corrected the single-image generation command description in `skills/do-work-toolbox/actions/ai-report-reference.md` to reflect that `generateImage` stages its invocation-private file adjacent to the target output path (`filepath.Dir(outputPath)`), rather than in the system temporary directory.

## 0.305.25 — Batch Repeated Git Reads in Finalization and Request State (2026-09-06)

Profiled recovery and state planning to batch repeated Git reads and memoize historical commits during finalization discovery.

- Batched `existingUntrackedPaths` queries in `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` using a single `git --literal-pathspecs ls-files -z -- <paths...>` command, eliminating over 1,180 per-path subprocesses.
- Batched `existingDirtyTrackedPaths` queries in `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` using a single `git status --porcelain=v1 -z --untracked-files=no -- <paths...>` command, eliminating over 660 per-path subprocesses.
- Introduced `discoverySession` in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go` to memoize immutable HEAD file images and tracked release paths across discovery phases, keyed to the operation entry head commit to guarantee freshness across write operations.
- Reduced redundant `git show` subprocess calls from 645 to 274 (-57.5%) and overall Git subprocesses in `TestRecoverFinalization` from 2,950 to 2,446, reducing recovery wall time to 18.13s.
- Added unit tests verifying batched path classification, session memoization, negative lookups for absent files, and cache invalidation across commits.

## 0.305.24 — Reduce Fast-Stage Evidence Computation Cost (2026-09-06)

Profiled and simplified fast-stage evidence computation in `heavy-runtime-fingerprint.py` and `do-work-cli` without weakening invalidation.

- Added in-memory caching of resolved binary seals in `_dev/tests/heavy-runtime-fingerprint.py`, eliminating redundant disk reads and SHA-256 hashing of identical executables.
- Consolidated working tree enumeration in `fast_stage_evidence.go` into a single `git ls-files` subprocess with combined `--cached` and `--others` flags.
- Scoped ignored file queries to stage coverage directory roots using `fastStageCoverageRoots`, eliminating full-tree ignored-file traversals while strictly preserving `laneCoversPath` checks.
- Preallocated internal slices and maps for stage seals to avoid dynamic slice reallocations.
- Added comprehensive unit tests and end-to-end behavior probes verifying that ignored files under stage coverage force execution while ignored files outside coverage preserve reuse.

## 0.305.23 — Remove Redundant Go Test Discovery using Native -skip (2026-09-06)

Replaced pre-execution Go test discovery in `run-go-tests-with-budget.sh` with Go 1.20+ native `-skip`, eliminating subprocess startup while strictly preserving test selection and safety guards.

- Replaces `go test -list` and Python regex assembly with pure-bash `-skip "^($skip_pattern)"`, escaping regex metacharacters with zero child processes.
- Preserves exact 100% test selection equivalence across fast test suites (verified on `queue-kanban` 402 fast tests).
- Retains empty-selection refusal (`no fast Go tests remain after applying the heavy prefixes`) in the post-test results processor with zero discovery overhead.
- Added comprehensive behavior probes in `_dev/tests/run-go-tests-with-budget-behavior.sh` for heavy exclusion, empty-selection refusal, and metacharacter escaping.

## 0.305.22 — Batch Shell Audits while Preserving Diagnostics (2026-09-06)

Batched compatible ShellCheck invocations and Markdown pattern audits across the shell verification suite, eliminating repeated process startup while preserving fragment syntax isolation and exact line attribution.

- `_dev/tests/action-shell-blocks.sh` batches ShellCheck across 74 extracted Markdown fences and 33 shipped shell files, writing `.meta` companion files to map GCC-formatted diagnostics back to exact Markdown paths and line numbers, eliminating 106 ShellCheck Haskell process spawns (-33.5% wall time).
- `_dev/tests/prescribed-shell-canonicalization.sh` scans 165 Markdown files using multi-pattern `grep -F -f` passes, eliminating over 2,600 child grep process launches (-84.1% wall time).
- Verifies defect detection across fragment syntax errors, quiet-grep pipeline violations, ShellCheck warnings, and canonicalization guide restatements.

## 0.305.21 — Use Fast POSIX Checksums for Fixture Integrity Verification (2026-09-06)

Optimized shared fixture integrity checking in `_dev/tests/session-start-hook-behavior.sh` by replacing Perl-based `shasum` with native POSIX `cksum`.

- Eliminates 20 Perl interpreter startup invocations across scenario runs, cutting CPU usage by 11.5% (-0.13s).
- Adds explicit mutation probes in `_dev/tests/session-start-hook-behavior.sh` verifying that byte changes, added files, and deleted files fail closed while preserving expected `actions/version.md` rewrites.

## 0.305.20 — Copy Prepared Recovery States in Finalization Tests (2026-09-06)

Extended fixture reuse in `internal/finalization` tests to copy prepared semantic legacy and planned recovery baseline states, eliminating repetitive Git seed commits and repository construction.

- `internal/finalization/finalization_commands_test.go` defines thread-safe singletons and lazy initializers for semantic legacy and planned finalization template repositories, cleaning them up in `TestMain`.
- `internal/finalization/finalization_recovery_test.go` updates `seedSemanticLegacyTail` and `seedPlannedFinalization` to instantiate isolated copies via `os.CopyFS`, eliminating 69 Git subprocess executions and reducing cold wall time by 13.4% (-6.45s) and CPU by 14.0% (-5.38s).
- Adds `TestPreparedRecoveryTemplateIsolation` proving complete filesystem and Git history isolation across copies and underlying templates, with mutation tests confirming robust defect rejection.

## 0.305.19 — Run Inventory Data Matrix In-Process Without Subprocesses (2026-09-06)

Decoupled porcelain byte parsing from Git acquisition in `internal/corehelpers/inventory.go`, allowing synthetic inventory test matrices to run completely in-process without spawning Git and CLI subprocesses.

- `internal/corehelpers/inventory.go` extracts `parseInventoryBytes` to cleanly separate byte stream parsing from `gitOutput`.
- `internal/corehelpers/inventory_test.go` executes the 45-case porcelain status matrix and 10-case secret origin/ambiguity matrix in-process, eliminating 56 `do-work-cli` subprocess executions and reducing test wall time by 82.5% (-7.31s) and child CPU by 61.2% (-1.01s).
- Adds explicit contract tests for malformed short porcelain records, missing rename origins, record ordering, metadata exclusions, and cross-row secret promotion while retaining end-to-end launcher and real-Git coverage.

## 0.305.18 — Build Integration Test CLI Once per Test Binary in Suiteinstall (2026-09-06)

Integration tests in `suiteinstall` now compile the `do-work-cli` executable once per test binary using `sync.Once` and clean up the temporary directory in `TestMain`, eliminating redundant `go build` invocations across heavy signal handling tests.

- `internal/suiteinstall/suite_commands_test.go` builds the test CLI binary on demand in an isolated temporary directory via `sync.Once` and deletes it upon process completion in `TestMain`.
- Retains signal interruption, recovery, and post-verification exit status assertions while reducing wall time by ~1.15s and total CPU by ~1.00s.

## 0.305.17 — Establish Test Efficiency Baseline with Descendant CPU and Work Counts (2026-09-06)

Introduced opt-in test efficiency instrumentation and reproducible baseline measurement tooling to record process descendant CPU times, toolchain subprocess counts, and per-file Go test duration attribution across representative verification selections.

- `_dev/tests/test-duration-log.sh` provides opt-in measurement functions capturing child CPU via POSIX getrusage and toolchain subprocess executions via PATH shims.
- `_dev/tests/test-efficiency-baseline.sh` orchestrates multi-run benchmarking across inventory, finalization, session-start, shell-audit, and heavy CLI build cases, emitting a structured evidence table.
- `_dev/tests/test-efficiency-baseline-behavior.sh` verifies opt-in isolation, exit code preservation, and Go test event stream parsing.
- Repointed archived lesson satellite links in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, `_dev/primes/lessons-action-files.md`, and `_dev/primes/lessons-shell-commands.md`.

## 0.305.16 — List Merge Commit Paths with Diff-Tree -m in Finalization Range Check (2026-09-06)

`matchingHeadCommit` in the finalization subsystem now passes `-m` to `git diff-tree` when verifying candidate commits in the `PreparedHead..HEAD` range, preventing merge commits from emitting empty path listings and bypassing exactness path constraints.

- `internal/finalization/finalization_apply.go` invokes `git diff-tree` with `-m` so candidate merge commits enumerate paths modified across each parent against `EffectiveCommitPaths`.
- `internal/finalization/finalization_apply_test.go` verifies rejection of merge commits containing foreign paths and acceptance of clean merges.

## 0.305.15 — Unify Atomic-Download Occupancy and Handle Post-Publish Stat Error (2026-09-06)

The `atomic-download` core helper now enforces the same occupancy rule in live execution as it does during dry-run, refusing an existing regular file with exit 2 (`DOWNLOAD-TARGET-OCCUPIED`) rather than silently replacing it, and checks the error on post-rename `os.Stat` to prevent nil pointer panics under concurrent races.

- `internal/corehelpers/commands.go` checks destination occupancy before branching on dry-run, ensuring both dry-run and live runs refuse directories with exit 1 (`target is a directory`) and existing regular files with exit 2 (`target already exists`).
- `internal/corehelpers/commands.go` handles errors on post-rename stat, returning typed failure finding `DOWNLOAD-FAILED` instead of panicking on nil dereference.
- `prescribed-shell-primitives.md` documents the unified occupancy rule refusing existing destinations before fetching and the error-checked stat.

## 0.305.14 — Protected Inventory Launcher Passes Global Flags and Preserves Diagnostic Text (2026-09-06)

The `protected-inventory` compatibility launcher now forwards global flags (`--repo-root`, `--format`) ahead of the command token so it can run from any working directory, and the compatibility shim preserves diagnostic text and findings on failures instead of discarding them.

- `protected-inventory.sh` parses and forwards global options before the command verb, allowing `--repo-root` to be passed before or after the mode (`start` or `associate`).
- `internal/corehelpers/inventory.go` compatibility shim preserves prepared diagnostic text (`NO-DO-WORK-DIR`, `PARSE-FAILED`) and walk error findings on failure, ensuring exit 2 causes are visible.
- `commit.md` and `inspect.md` document that exit 2 with a finding or diagnostic text is an error to report rather than a skip condition, clarify exit 2 causes (such as non-git repository, status failure, or quarantine write failure), and note that `associate` exits 2 as not-started after `start --dry-run`.
- `commit.md` clarifies that re-running inventory uses `start` (which replaces quarantine rather than appending, whereas `associate` unions).
- `prescribed-shell-primitives.md` documents global flag forwarding and `--repo-root` support in the launcher.

## 0.305.13 — Correct Stale Mechanism and Script Claims Across Shipped Callers (2026-09-06)

Documentation and action files across toolbox, board, and core now accurately describe underlying Go command implementations, staging paths, error conditions, and conflict resolution semantics.

- `ai-report-reference.md` documents that single-image and batch image generation stage in the system temporary directory rather than adjacent to the target, and removes nonexistent retained script fallback references.
- `install.md` documents temporary skill downloads landing in `SKILL.md.download.<random>`, specifies that local Git ignores are managed inline following the canonical contract rather than calling an external helper, and removes nonexistent compatibility script references.
- `present-work.md` clarifies that portfolio summary publication reads the source once and writes both outputs from that buffer, and removes nonexistent compatibility script references.
- `board.md` clarifies that adding a local git exclude on non-git projects exits zero with a `GIT-EXCLUDE-NOT-A-REPOSITORY` warning finding.
- `prescribed-shell-primitives.md` accurately describes inventory conflict resolution: a parseable `completed_at` beats an unparseable or missing timestamp regardless of walk order, and ties fall back to `working/` before `archive/`.
- `architecture-report.md` removes nonexistent compatibility script references.
- `work-reference.md` clarifies that `run-timed-command` connects both child streams directly to the CLI's stderr handle.

## 0.305.12 — Rollback Decides the Handle Once and Closes Nil-Handle Panic (2026-09-06)

Transaction rollback now settles the rooted filesystem handle once upon entering `rollbackFailure`. If `os.OpenRoot` fails, the transaction immediately executes `rollbackWithoutRoot` to perform Git unstaging, tracked restoration from HEAD, and preimage restoration by pathname while safely recording unavailable root errors for rooted mutations. The missing guard in `quarantineAndRollbackPrivate` that caused a nil-pointer dereference panic when rolling back identity-recorded private untracked files is eliminated, and all eight downstream nil checks across rollback loops 1–3 were removed and pinned at zero.

- `rollbackFailure` cleanly partitions into `rollbackWithRoot` and `rollbackWithoutRoot`, ensuring that rooted operations only execute under a valid handle.
- All eight defensive nil-root checks in `git_transaction.go` have been removed, and `_dev/tests/audit-lockins.sh` Finding 3 now pins the count at zero.
- Added `TestRollbackWithoutRootHandleUnstagesRestoresFromHeadAndReportsTheRest`, providing the package's first unit test verifying rollback behavior when the root handle cannot be opened.

## 0.305.11 — The Rest of the Shell Guide Accurately Describes Shipped Primitives, and Inspect Associates Files (2026-09-06)

Sixteen stale claims across five sections of the prescribed shell primitives guide, plus the association prose in commit and inspect, now truthfully describe what the Go implementations and syscalls do. The two prescribed blocks in inspect that called the protected inventory wrapper with positional arguments now pass --quarantine-name, so inspect associates files with requests rather than failing with an unknown option error.

- inspect.md now passes `--quarantine-name do-work-inspect-secret-quarantine` to `protected-inventory.sh` rather than positional arguments, enabling the action to associate modified files with requests.
- Both `commit` and `inspect` now accurately document that the protected inventory wrapper takes no `--repo-root` argument, uses the current directory as the repository root, drops untracked hidden files under `do-work/` as metadata, and prints no placeholder rows for unassociated candidates.
- The prescribed shell guide's Verified Exact Publication section accurately distinguishes syscall semantics (`rename(2)` silently replacing a regular file while refusing a directory, `link(2)` refusing all existing targets) from shell `mv` and `ln` nesting.
- Lifecycle timing claims now truthfully state that elapsed seconds are derived by the command, that child processes inherit the CLI's stderr handle directly, and that redaction applies to the executable name rather than caller parameters.
- Commit file listing guidance clarifies quoting rules and the necessity of `--root` for the initial commit, and documents that `publish-portfolio-summary` and report image batch generation run through Go commands rather than non-existent retained shell scripts.

## 0.305.10 — Every Shipped Shell Block Is Now Checked for the Pipe Shape That Hides a Failed Command (2026-09-06)

0.305.5 removed `producer | grep -q PATTERN` from the repository's own scripts because, under the shell setting they all run with, the producer's death reads as the pattern's absence. One shipped block still carried it: the probe in the memory guidance that asks a local model server whether an embedding model is pulled. It could not misfire in practice, because that listing is far smaller than the size where the shape starts to fail, but it is the block agents copy, and copied guidance is where the shape spreads from.

- The probe now captures the listing first and searches the captured text. A missing or stopped server is the "no local model" answer the surrounding guidance already gives, and the block says so where the reader sees it.
- The maintainer check that already syntax-checks every shell block inside the shipped guidance (74 blocks across 32 files) now scans each one for the shape and fails at the block's own line in the Markdown file. Until now that guard read only shell scripts, so a block in guidance could ship carrying what a script could not.
- The scanner has one home, shared by both checks, so the two cannot drift apart. The check's own fixture still carries the nineteen forbidden spellings and seven safe ones, and a one-shape wiring test runs on every ordinary invocation, so removing the scan from the guidance check fails loudly rather than passing quietly.
- The maintainer's shell guide now describes the trap in the place an author reads before writing shell: the condition, why it is wrong in both directions, the measured window, the fix, and the reader shapes the guard cannot see.

## 0.305.9 — A Maintainer-Only Test No Longer Ships, and a Skewed Claim Keeps Its Progress Figures Ticking (2026-09-06)

Two fixes from an external review of the open pull request, applied directly.

- One test in the shipped `do-work-cli` module read this repository's own maintainer tree and skipped only when a directory six levels above the package was missing. In an installed copy that directory is `<project>/.claude/_dev/tests`; a project that happens to have it ran the test and failed on a manifest that never ships. The test now lives in the export-ignored file with the other maintainer-tree tests, so an installed module's `go test ./...` cannot meet it.
- On the board, a request claimed with a timestamp ahead of the viewer's clock is shown as clock skew rather than counted. Its user-request summary was never subscribed to the one-second refresh, so when the clock caught up the card's stopwatch moved while the header and drawer figures stayed on clock skew until something else redrew them. The summary now subscribes while a claim is skewed and recovers on the next tick.

## 0.305.8 — Archived Requests Stay Archived When the Project Sits Under a Directory Named working (2026-09-06)

The commit action asks which in-flight request owns each changed file. That answer came from the wrong place: the tool decided whether a request was in flight by looking for `/working/` anywhere in the request file's absolute path, so a project checked out beneath any directory called `working` made every archived request look active. Archived requests that had been cancelled or blocked could then claim files they never owned.

- In-flight-ness now comes from which directory is being walked, `do-work/working` or `do-work/archive`, and never from the path's spelling. The rule for an ordinary checkout is unchanged: a working request counts whatever its status says, an archived one only when it finished successfully.
- A request file stored under `do-work/archive/working/` was caught by the same mistake and is now treated as what it is, an archived request.
- A test builds its checkout under a `do-work/working/` directory, so any future fix that reads the path instead of the walked root fails it.
- When two requests claim one file, the later completion time wins; on an equal or missing time the request found first stands, working before archive. That order is now stated in the code where it is decided.

## 0.305.7 — One Redundant Rollback Check Removed, Eight Load-Bearing Ones Kept and Pinned (2026-09-06)

A maintenance audit counted nine places where the transaction rollback tests a filesystem handle for nil and asked for eight of them to go. Tracing every path that can reach them showed the opposite: eight are the only thing between a failed handle and a crash in the middle of restoring the tree.

- When the rollback cannot open its rooted handle it records that and keeps going, so a failed transaction still unstages its paths and still reports what it could not restore. That one missing handle then reaches eleven places, and each decides for itself what to do without it. Removing any one of seven of those checks turns a reported incomplete rollback into a crash mid-rollback.
- Exactly one check re-tested a handle every caller had already settled. That one is gone, and its precondition is stated where the callers can read it.
- A maintainer check pins the count at eight in both directions and counts the checks themselves, not any line that happens to mention them, so a deleted check cannot be paid for with a comment.
- Found on the way and not yet fixed: one place the rollback hands that possibly-missing handle onward with no check at all, so a transaction with a recorded private untracked target can crash during rollback when the handle cannot be opened. That is queued as its own fix with the package's first test for the no-handle path.
- This change was already present in 0.305.5 and 0.305.6, which were released on top of it while it was held for review; it changes no behaviour a user sees.

## 0.305.6 — The Manual Fallbacks in the Shell Guide Now Give the Tool's Answer (2026-09-06)

Two procedures in the shell guide tell you what to do by hand when the inventory tool will not run. Both gave different answers from the tool. That matters more than an ordinary documentation slip, because a person only reaches for them when the tool is already unavailable.

- The pattern list for secret-shaped filenames was narrower than the code's, so a by-hand inventory left `credential.json` unquarantined where the tool excludes it. A maintainer check now derives the expected patterns from the code itself and fails if the guide does not name every one — it catches a pattern added to the code, a pattern dropped from the guide, and the code's own function being renamed away.
- The by-hand classification said a renamed file's new path is always "modified". The code checks for deletion first, so a rename whose new path is then deleted is a deletion — and the guide told you to run a diff on a file that is no longer there.
- The by-hand association filtered out every in-flight request, which is the exact failure the paragraph above it exists to prevent. It also used a shell glob that skips the request files sitting directly in the archive directory, failed outright on a project that has never archived anything, and could name a different owner from the tool when two requests tie, because the file search returned a different order.
- The rule for resolving that tie said an archived request outranks an in-flight one. Nothing in the code compares those; the latest completion time wins, and on a tie the in-flight one is what stands.
- The excluded-file tag now has a reading rule of its own. An ordinary new file is marked excluded whenever a secret is present in the same inventory, and until now the closest rule told you to read it.
- Two descriptions of publication were also corrected: only one of the two commands verifies what it wrote, and the other reports a byte count without checking anything.

## 0.305.5 — Maintainer Checks Stop Reporting a Passed Check When Their Input Died (2026-09-06)

A shell check written as `producer | grep -q PATTERN` reports the producer's death as the pattern's absence. Under the shell setting these checks all run with, that makes the check report the wrong answer — and it is wrong in both directions, so a check written to fail when it finds something can quietly pass instead. It is invisible below roughly 36 KB of output from the producer and certain above about 200 KB.

- 129 such checks across 22 files are now 0. Ninety-nine were replaying text already captured; the other thirty ran a real command, and each of those now checks whether that command succeeded rather than trusting what it printed.
- **Two of the 129 were not waiting to break — they were broken.** A check that the old runtime is gone reported it gone whenever its file search failed for any reason, which is what happens when one directory in the tree cannot be read. Both now report the failure.
- The guard that forbids the shape moved out of the one probe file it lived in and now covers every shell file the repository tracks, running on an ordinary commit rather than only in the heavy tier. It costs a fifth of a second.
- The guard's own test carries nineteen ways of writing the forbidden shape and seven safe shapes it must leave alone, each named, so removing part of the guard reports which spelling it stopped catching rather than that a number moved. An earlier version of the guard could be walked past five different ways, including by a blank line.
- The guard's header states what it cannot see — a reader that is not `grep`, a pipeline assembled while the script runs, and three shapes it can flag by mistake, all of which fail loudly rather than passing quietly.

## 0.305.4 — Six Helper Names Defined Fifteen Times Now Have One Home Each (2026-09-06)

Six small helpers were copied across the tool's internal packages, and three of the copies disagreed with each other. That is how a version comparison ended up returning opposite answers in two places and a safety check ended up switched off without anyone noticing.

- One shared package now holds the four helpers more than one package needs. It imports nothing else inside the tool, so any package can use it and no copy has a reason to come back.
- The two copies of the version comparison returned **opposite** results for the same pair. One place asked "is the new version greater" and the other asked "is the old one older", and each had written its check to match its own copy. There is one comparison now, and it reports separately whether the version could be read at all, so nothing can mistake "not a version number" for "the same version".
- One copy was not a helper at all. It ran a path validator and threw the error away, returning nothing for the whole list whenever any single path was rejected — which quietly switched off the check that a finalization lists every file it plans to commit. That check is back on and has a test that fails if it is switched off again.
- Two path resolvers shared a name and disagreed about whether a missing file is an error. They keep their behaviour and now have two names, because the one that treats absence as an error uses that error as its existence check.
- A version string a project writes by hand — `1.09.0`, `1.0.` or `1.0.x` — is now refused with a clear message where the looser comparison used to guess at an order. Measured across 441 version pairs: 242 change, and every one of them changes to a refusal rather than to a different silent answer.
- A maintainer check pins the count of these definitions in both directions, so a seventh copy fails the build and so does losing one.

## 0.305.3 — The Shell Guide Says What Each Command Actually Does (2026-09-06)

The guide's table of shipped executable homes described work that moved into Go years ago, or credited a command with a step something else performs. All fourteen rows were checked against the code that implements them; three were wrong.

- `run-blocked-check` was described as selecting a GNU `timeout` binary and building a Bash process group. It does neither: there is no `timeout` lookup anywhere in the tool, and the process group comes from the Go runtime. Its entry now names what it owns — the probe's process-group timeout and kill escalation, first-hand launch and timeout evidence rather than facts guessed from an exit code, a bounded diagnostic identity, and the baseline comparison a focused test run needs.
- `install-memory-hooks` was credited with verification and rollback. Both are still steps a person follows in the memory actions; the command stops at a backup and a rename. Its entry now names the per-event gating and the settings merge that keeps your own keys in order.
- `record-timing-event` was credited with the folded per-request summary, which a different command produces — and the prose lower on the same page already said so, so the table had been contradicting its own document.
- Two descriptions of how a report's images are published were also wrong. Publication is not a single rename: the command claims the output directory outright, writes each finished image into it, and deletes the whole directory if any write fails, so a half-published directory never survives. And the staging directory is a temporary one, not a directory beside the output.
- A maintainer check now fails when an entry in that table credits a command with shell machinery, since every entry in it is a Go command. Its own comment states the case it cannot catch: an entry that claims another command's work reads exactly like a true one.

## 0.305.2 — The Shell Guide's Table Points at the Command, Not at Its Launchers (2026-09-06)

The "Shipped executable homes" table sent readers to nine shell scripts for mechanics that live in Go. Each of those scripts is a few lines that hand the work straight to a `do-work-cli` subcommand, so the table was routing people to the wrong file.

- All nine rows now name the `do-work-cli` subcommand that owns the mechanic. Each subcommand was read from its launcher's own `exec` line, not guessed from the file name.
- The sentence claiming that a six-line launcher orchestrates two other check scripts is gone. It was false twice over: that launcher hands everything to the Go command, and the two scripts it was said to drive are themselves launchers over the same command that nothing in the Go tree ever starts.
- The guide now explains the difference between the two, because it matters. The table says where a mechanic is owned; the launcher is what the guide's own instructions and the shipped actions invoke. They are not interchangeable — six launchers translate a legacy positional call into the flags the subcommand needs, and the protected-inventory launcher additionally selects the tag-and-path output that two actions parse one row per file from. Change the command's flags or its output and you have changed the launcher's contract.
- A maintainer check keeps both shapes from returning, and it asks what a row means rather than how it is spelled: it finds the table by its own header row, and it opens each script a row names to decide whether that script is a launcher. A row naming a file that does not exist fails, and a table with no rows fails. The first version of this check could be walked past seven different ways, including by the table's own formatting.

## 0.305.1 — The Fast Gate's Skip Decision Reads the Queue It Builds From (2026-09-06)

The stage-reuse seal added in 0.305.0 inherited a rule that ignored the whole `do-work/` tree. One of the two stages builds the Kanban board from that tree, so editing a request could leave the gate reporting a pass from a run that never saw the change.

- The board stage now declares `do-work` as an input it reads, and the tool stage declares the single archived file it reads there. Neither is assumed: the board's own prune rules and its file-mention list were walked to confirm nothing else is read.
- A separate exclusion list keeps four churn paths from invalidating a stage that never reads their bytes. The load-bearing one is the gate's own test-duration log: the stage appends to it while running, so a seal covering it could never match again and the stage would never be skipped.
- The two tests that pinned the old behaviour were rewritten rather than deleted, and each names the failure it now catches. The "queue changed" case became two — one proving the stage that reads the tree runs, one proving the stage that does not still skips — so the fix cannot become "make every change invalidate everything", which would have removed the saving entirely.
- After a review found the shipped input list itself was read by no test, restoring it to its pre-fix content now fails with three named messages, deleting either stage's rule fails with the message naming that stage, and broadening an exclusion until it swallows a real input fails too. All four of those used to pass silently.
- A typo in an exclusion's kind used to decode cleanly, match nothing, and turn skipping off for that stage forever. It is now rejected when the file is read.

## 0.305.0 — The Fast Gate Skips a Stage Whose Inputs Have Not Moved (2026-09-06)

Running the fast gate twice in a row used to re-run everything, even when nothing a stage reads had changed since the last green result. It now records what each stage read and skips a stage whose complete inputs are unchanged, printing one line per stage saying what it did and why.

- The seal is over the working tree, not over committed content. The fast gate exists to run on a tree with uncommitted work, so sealing commits would report a false pass the moment anything was uncommitted.
- Records are kept in their own key space, keyed by stage and by working-tree root, so two sibling worktrees cannot invalidate each other's evidence.
- Three commands expose the decision, the recording and the invalidation, and the gate wraps its two Go test stages in them. Anything the engine cannot determine forces the stage to run — an unreadable or missing decision never reads as a skip.
- Separately, the SessionStart hook probe stopped copying the tool's module once per scenario and now builds one shared tree. The cost was never the copying: each copy created a new absolute path, which the Go toolchain treats as a different build and re-links from scratch. Each scenario still keeps its own writable state, the banner input is now a required argument so forgetting it is an error rather than a silent pass, and a new check proves the shared tree is unchanged after every case.

## 0.304.7 — The Timeline Scrolls With the Board Instead of Inside Its Own Box (2026-09-06)

The Timeline's rows used to scroll inside a box about half the window tall, so the page had two scrollbars and the reader had to find the right one. The rows now scroll with the board, and the time axis stays pinned to the top edge the way the Activity view's column header does.

- The chart no longer has a height cap or its own scroll area. Keeping either would have left it a scroll container while measuring as though it were not.
- The time axis has a sticky rule of its own, painted on the base background, and carries the one-pixel separator the rows box used to own, so the line stays on screen instead of scrolling away with the content.
- The board's top padding now sits on whichever child the reader sees first, decided by that condition rather than by a list of the optional strips that can come before the view.
- Everything that reads or writes a scroll position moved into the board's coordinate space: the top-visible-row anchor and its restore, the virtualized visible range, scrolling a focused row into view, and jump-to-open-work. The two geometry numbers those need are measured once per render and refreshed beside the existing width cache, because the visible-row render is the scroll listener and extra layout reads would land on every frame of a drag.
- Only the scroll listener moved. Wheel zoom, drag-pan, pointer capture, keyboard, focus, hover and the width observer all stay on the chart.
- Entering the Timeline now resets the board's scroll position, which nothing did before.
- Two defects found by measuring rather than reasoning are fixed: removing the chart's focus ring handed the browser's own default ring the full-height box, caught by a screenshot; and clamping the board-relative scroll at zero made the anchor's write disagree with its read, so pressing a window chip while the board sat above the chart jumped it down by the whole offset.

## 0.304.6 — Three Lifecycle Behaviours Are Now Held By Tests That Name What They Catch (2026-09-06)

Three things the lifecycle gate does could be deleted from the code and every test would still pass. Each one now has a test that fails when it is deleted, and each test says in its own comment which deletion it catches.

- When a finding's suggested command belongs to a helper rather than to the current step, the gate rewrites it to point at the step you are actually on. That rewrite is now checked at both places it happens, by reading the rewritten command itself rather than a summary line beside it.
- Three negative controls prove the rewrite is selective rather than blanket: a neighbouring finding whose command must stay empty, a git command whose own wording must survive untouched, and one finding where one field is rewritten and the other deliberately is not.
- The guard that decides whether a focused test run counts as evidence is pinned by a nine-row table keyed on the facts the code actually reads — did it launch, did it time out, what was the baseline — rather than on the exit numbers that happen to produce those facts today. Four of the nine rows prove the guard still admits a valid run instead of refusing everything.
- An interrupted focused test is pinned by a case that signals the tool from inside the probe, paired with an ordinary failing run at the same exit status, so the only difference between them is whether the interruption was observed.
- No behaviour changed. Each of the three behaviours was temporarily broken to watch its new test fail, then restored and checked byte-for-byte.

## 0.304.5 — The Heavy Test Tier Stops Reporting a Failed Run as a Passed One (2026-09-06)

The heavy verification tier could tell you a lane passed when it had failed, and could tell you a run succeeded when it had verified nothing. Three separate routes to a false green are closed, each with a test that fails when the fix is taken back out.

- A lane that ran and exited with an error is now reported red, whatever it printed while running. It used to be enough for the lane to print a line starting with `SKIP:` — including a line printed by a test's own fixture — for the whole lane to be recorded as skipped, which reads as success. The lane's own announcement is kept and shown as extra evidence on the failure.
- A run that names no lane at all is refused instead of returning success. Before, a caller inside the tool that forgot to list lanes got a clean verdict for verifying nothing.
- A lane timeout of zero now means "use the default" rather than "expire immediately". The thirty-minute default only existed on the command-line path, so a caller inside the tool that left the field empty had its lanes killed mid-run — which then surfaced as a failing test that looked like bad luck.
- A test fixture's output can no longer reach the process running it. The check for that swaps the real output stream rather than the file descriptor, so it fails if the fix is reverted; the earlier evidence for the same fix could not tell the difference.
- The maintainer check that forbids a particular fragile shell pipeline was rewritten. The old pattern missed five ordinary ways of writing the same thing; the new one matches what makes the pipeline fragile instead of one spelling of it, and states in its own source the two shapes no source scan can catch.
- Two archive checks were reading a file listing while throwing away the error that said the archive could not be read. Both now check readability first, so a truncated archive fails instead of passing.

## 0.304.4 — The User Request Progress Figures Say When They Are Guessing (2026-09-06)

An independent review of 0.304.0 found the new per-user-request progress strip printing a confident number in two cases where it did not have one, and found the browser probe that was supposed to prove the layout measuring a page two of its three widths never had.

- A user request whose members have all run past their estimates now reads `~0 min (2 over estimate)` instead of a bare `~0 min`. On a real board this was 4 of the 5 user requests with a live claim, one of them 9.4 hours against a saved 20-minute estimate, and the reader could not tell "almost done" from "every member has blown its estimate".
- A claim timestamp the board rejects is now counted as unknown remaining time rather than as zero time spent. Before, the member was quietly charged its full estimate and the figure rendered with no qualifier, even though the same rejected stamp already showed a warning on the Active figure.
- The browser probe measures the real layout again. It reuses one page across three widths, and two things leaked between measurements: a detail drawer left open, which is a grid column rather than an overlay at these widths, and the probe's own result block, which lands in the same grid and can be a 32,000px-wide line. The group column measured 273 / 259 / 579 CSS px; it now measures 273 / 697 / 1209 again, and the probe fails if the measured box does not match the width its own case claims.
- Three claims that were written as if a test enforced them are now enforced by tests: the order of the two refresh passes inside a tick, and the absence of `try`/`catch` and of a completion timestamp read in the summary code path.
- A misspelled field name is corrected so a plain-text search finds every use of it.

## 0.304.3 — The Debug-Artifact Rule Is Stated Once, Where It Is Enforced (2026-09-06)

Three shipped action files repeated the same debug-artifact and P-A-U honesty rule seven times between them. The rule is enforced in code, so every prose copy was a restatement that could drift away from what actually runs.

- Seven mentions become two. `work.md`, `review-work.md` and `work-reference.md` now point at the finding codes `QUALIFY-DEBUG-ARTIFACT`, `QUALIFY-PAU-UNCHECKED` and `QUALIFY-UNIFY-DISARMED`, which is where the rule is decided.
- Two mentions are kept on purpose: `review-work.md`'s standalone-review hygiene bullet is a read the canonical `qualify` never makes, and the P-A-U template payload is byte-identical across four shipped files.
- The request claimed nine sites and the tree has seven. The commit its reproduction line names is not in this clone, so the captured failure could not be replayed and no lines were invented to reach nine. One anchor had moved eight lines earlier in the same run, so every edit was located by text rather than by line number.
- A maintainer lock-in pins the count of remaining mentions with a floor as well as a ceiling, so losing one of the two protected mentions is no longer silently green. It counts matches rather than lines — the earlier version failed on a pure reflow — reads its scanner's exit status without a pipeline, and reports path, line and matched text for each site.
- A companion assertion checks every `QUALIFY-*` code named in the action files against the code that defines it, so the enumeration goes stale loudly instead of quietly.

## 0.304.2 — The Commit and Inspect Actions Stop Repeating the Same Shell Rules (2026-09-06)

Two shipped actions carried the same block of file-inventory rules word for word, so a correction to one left the other behind. That block now lives once, in the prescribed-shell guide, and both actions point at it.

- The inventory tag legend, the secret-shaped matching sentence, the four file-reading bullets, the association semantics and both manual fallbacks are stated once in a new section of `prescribed-shell-primitives.md`. `commit.md` and `inspect.md` reference it instead of restating it.
- What each action *does* with an excluded row stays where it was — a writing action lets only the deletion proceed, a read-only one inspects the path and the deletion state. That is caller policy the guide's own charter excludes, so collapsing it would have been a behaviour change dressed as deduplication.
- The by-hand association fallback now names the two directories it tells you to glob, checked against the roots the code really walks, and the quarantine sentence names the `git rev-parse --git-path` call that produces the failure, confirmed by running both modes outside a repository.
- A maintainer lock-in now asserts each moved passage is absent from each action on its own, so a return to either file is caught by itself. It was proven in both directions: the legend pasted back into one action gives four failures naming that file, the whole pre-move file restored gives eight. The earlier line-count version could not see a one-sided return at all, and a single deleted line could push its similarity score past the ceiling — 660 fuzz runs now trip nothing.
- The lock-in reads its scanner's exit status instead of a piped total, so a scanner that cannot run fails instead of reading clean.

## 0.304.1 — The Archive Audit and Report Publishing Stop Launching Coreutils (2026-09-06)

Two places in the tool started a `find` or a `cp` process to do work it already does in Go. Both now do it directly, so they behave the same on a machine where those programs are missing, older, or a different implementation.

- The archive timestamp audit checks that it can read the archive with its own walk instead of launching `find`, and still stops with a clear message naming the path it could not read.
- Publishing an architecture report stages the draft in memory instead of launching `cp`; the published report carries the same bytes as before.
- Two maintainer test cases used to drive those failures by putting a fake program on the path, which stopped working the moment the code stopped launching one. Both now provoke the same failure inside the process, and each names the failure it expects, so neither can quietly pass on something else going wrong.

## 0.304.0 — User Request Groups Fold, and Report Their Own Progress (2026-09-06)

A user request with dozens of requests under it filled the board with cards and still told you nothing about how far along it was. Its groups now fold, and its header answers the question the card wall never did.

- Every **By UR** group header folds its own card grid, and starts open. More than one can be folded at a time, the control is a real button that announces whether it is open, and **Details** beside it still opens the drawer. The **URs only** reading is unchanged, including its collapsed default.
- The By UR header and the user request's drawer both show the same five figures for the whole request: how many requests it groups, active time already spent, an approximate remaining time, and the successful and resolved percentages with their counts. Both read the request's complete membership, so filters change which cards you see and never move the numbers.
- Active time ticks with the rest of the board while the page is open, so the header can never drift from the stopwatch on a claimed card below it.
- Missing evidence is stated, never counted as zero. A refused span, a member whose work ended with nothing measurable, an unfinished member nobody has estimated, and a claim stamped ahead of your clock each get their own qualifier, and a request with no members reads `unavailable` instead of dividing by zero.
- The drawer's grouped REQ id list starts open, is height-capped so it can no longer push `input.md` and the body out of the panel, and folds away entirely with one click.
- The board now reads each request's saved `estimate.p50_active_minutes` for the remaining-time figure, falling back to the Timeline's median only while the Timeline has enough history to call it confident. The Timeline's own forecasting is unchanged.

## 0.303.10 — The Top Bar's Controls Stay On Screen at Narrower Widths (2026-09-05)

Making the identity one unwrapping line (0.299.0) also gave it a minimum width, and on a window between roughly 760px and 1000px wide that pushed the filters and view buttons past the right edge. The page hides horizontal overflow, so there was no scrollbar to reach them — measured at 800px, the bar's contents wanted 905px and the last 105px were simply gone.

- The bar now stacks the identity above the controls below 1000px, where it used to stack only below 760px, so both halves stay reachable across that whole band.
- A project directory name longer than the line can carry truncates with an ellipsis instead of pushing the controls off-screen, and the controls take whatever width the identity does not want.
- Above 1000px the bar is the same single line 0.299.0 delivered; a browser probe measures both widths, so neither can be fixed at the other's expense.

## 0.303.9 — A Blocked Request No Longer Strands the Ones Behind It (2026-09-05)

The last two findings of the same review that produced 0.303.5. Both are cases where one item's problem was silently applied to everything after it.

- A frozen queue continuation used to stop at the first member it could not claim, so a request awaiting answers hid every sibling behind it — including one the just-claimed prerequisite had made ready. Because the continuation is re-emitted unchanged, replaying it stopped in the same place and claimed nothing. The pass now skips that member, leaves it in the queue, still reports why it was excluded, and carries on down the list.
- An ordinary `### ` sub-heading in a request body was read as an opening fence, which hid the request's own `## Timing` section from replacement: the fold left the stale summary and appended a second heading. Headings enclose nothing, so they no longer open one.
- Both lessons are recorded in `lessons-do-work-cli.md`.

## 0.303.8 — A Verify Finding Names Five Paths, Then Counts the Rest (2026-09-05)

One long list could take the board over. A builder worktree whose `do-work/` was untracked put roughly 700 paths into a single finding, and every surface that prints a finding printed all of them: the board's findings strip filled the page, the terminal report put them on one line, and the shareable snapshot carried the lot.

- Three `queue-kanban verify` findings now name five entries and then say how many they did not name — uncommitted queue state in a builder worktree, queue state committed on a builder branch, and the live members of an archived user request.
- A list of five entries or fewer reads exactly as before, so a finding about a single file is unchanged.

## 0.303.7 — The Verify Findings Strip Is One Line Until You Open It (2026-09-05)

This morning's rows (0.303.2) were still too tall: every remedy printed in full, all the time, inside a card. A remedy is what you read after deciding to act, so it now sits behind a click, and the strip is one line until you open it.

- Closed, the strip is a single line: a small warning mark, the counts, and every subject with a coloured dot for its weight (amber: read this, green: cleanup can fix, grey: a probe that never ran), with a Show button at the right.
- Open, each finding is one row: dot, subject, category in plain words, the detail clipped at the line's end, and a chevron that opens that finding's "What to do" under the row.
- The board remembers whether you left the strip open or closed.

