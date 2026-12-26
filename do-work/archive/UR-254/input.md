---
id: UR-254
title: 'Slop audit of 2026-12-25: two bug fixes and the cleanup of the suite'
created_at: 2026-12-25T18:13:17Z
requests: [REQ-886, REQ-887, REQ-888, REQ-889, REQ-890, REQ-891, REQ-892, REQ-893, REQ-894, REQ-895, REQ-896, REQ-897, REQ-898, REQ-899, REQ-900, REQ-901, REQ-902, REQ-903, REQ-904, REQ-905]
word_count: 5458
---
## Summary
The user asked to turn five upstream suggestions from a code audit into requests. Each finding was checked again on v0.360.0 at commit `6e3c5c62b`. The source of every finding is its file in `do-work/inbox/`.

| Finding | Verdict | Where it went |
| --- | --- | --- |
| R1 | Accept | REQ-886 (`recover` stops committing edits that it only guesses about) |
| R2 | Accept | REQ-887 (One answer no longer releases a request that still has open questions) |
| R3 | Accept | REQ-888 (The suite stops installing its own test files into every project) |
| C3 | Accept | REQ-889 (The installed changelog keeps only the newest 30 entries) |
| C4 | Accept | REQ-890 (Remove the prompt library and keep only the decision-log prompt) |
| C1 | Accept | REQ-891 (Remove the interview tool) |
| C2 | Accept | REQ-892 (Remove the memory engine and close its trial) |
| C5 | Accept | REQ-893 (Keep one copy of each crew rule file) |
| C6 | Accept | REQ-894 (Remove the board copies of four CLI commands) |
| C7 | Accept | REQ-895 (Shorten comments in the board code that retell old bugs) |
| T1 | Accept | REQ-896 (Remove options and code that nothing uses from the CLI) |
| T3 | Accept | REQ-897 (Fill empty result fields and next-command hints in one place) |
| T4 | Accept | REQ-898 (Make the code that writes request records smaller) |
| T5 | Accept | REQ-899 (Keep one copy of each small helper in the CLI) |
| T6 | Accept | REQ-900 (Check the suite manifest by comparing its four rows) |
| T7 | Accept | REQ-901 (Make the setup of a knowledge base simpler) |
| T8 | Accept | REQ-902 (Remove unused fields, checks and page code from the board) |
| T9 | Accept | REQ-903 (Shorten core instructions that repeat themselves) |
| T10 | Accept | REQ-904 (Shorten toolbox instructions that repeat themselves) |
| T11 | Accept | REQ-905 (`cleanup` reports a foreign `do-work` folder instead of moving it) |
| C8 | Discuss | Held for the user. It is not a duplicate of `ai-report`: it writes a portfolio of all finished work, and it makes videos |
| T2 | Discuss | Held for the user, together with the `fetch-archive` command. Both are recorded as stable entry points |
| T1, `cli-transactions-install-8` | Discuss | Held for the user: Removal code for the old `pipeline-guard` hook |
| T3, `own-misc-4` | Discuss | Held for the user: 34 of 43 recipes in `justfile.template`, replaced by one `do-work-run *args` |
| T6, `cli-transactions-install-1` | Discuss | Held for the user: `rootedfs`, a copy of Go 1.25 functions |
| T6, `cli-transactions-install-9` | Discuss | Held for the user: Checks after the byte comparison |
| T7, `knowledge-package-9` | Discuss | Held for the user: The bkb crew of eight personas |
| T8, `board-go-8` | Discuss | Held for the user: Rollback for three output files (`restoreStaticSiteTargets`) |
| T10, `toolbox-actions-7` | Discuss | Held for the user: `stray-check.md`, moved into `tidy-repo` |
| T10, `cross-overlap-15` | Discuss | Held for the user: One command for `folder-structure`, `tidy-repo` and `stray-check` |
| T11, `cli-finalize-cleanup-3` | Discuss | Held for the user: `cleanup --metadata-repairs` |
| T5, `cli-pipeline-12` | Push back | Not worth it: the separate version is a written decision and was repaired in v0.360.0 |
| T10, `toolbox-docs-7` | Push back | Not worth it: new pictures add more to the git history than they save |

## Batch Constraints
- One release per REQ, so each cut can be refused or reverted alone.
- Two bug fixes come first, then the package contents, then the cuts. Number order is the wanted order.
- Held findings are not part of any REQ here.
- Changing the two consumer projects that run the installed tests is a step for the user.

## Full Verbatim Input
> ````
> turn the five suite requests into tickets
> 
> ===== do-work/inbox/2026-12-25_do-work-upstream-suggestion-recover-stops-guessing.md =====
> 
> # Upstream suggestion for `knews2019/skill-do-work` — recover must stop committing edits it only guesses about
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
> present in v0.359.0.
> 
> ---
> 
> ## Request
> 
> `recover` finishes a finalization that stopped halfway. When a journal exists it knows exactly what to commit,
> and that works. When no journal exists it guesses: it looks for a finished request without a commit hash, takes
> changed files which that request names, and commits them under it. In the git history of all consumer repos on
> one computer the guess fired five times and was wrong all five times. It committed someone's fresh edit under a
> request that had been finished one to seven months earlier.
> 
> Please delete the guess and keep the journal:
> 
> 1. **C1, discovery** (`tools/do-work-cli/internal/finalization/finalization_discovery.go`): delete
>    `discoverFinalizationJournals` (line 87) and everything only it uses, about 1,700 lines.
> 2. **C2, options** (`tools/do-work-cli/internal/finalization/finalization_commands.go:192-216`): remove
>    `--discover` and `--assume-sole-releaser`, and stop passing them in
>    `tools/do-work-cli/internal/lifecycleadvance/recovery_commands.go:42-44`.
> 3. **C3, printed commands**: `doctor`, `advance` and the finalizer print `recover-finalization --discover` as
>    the next command. Print it without the option (places below).
> 4. **C4, doctor** (`tools/do-work-cli/internal/doctor/doctor_scan.go:110-113`): report an archived finished
>    request that has no `commit:` key at all, not only one with an empty key. A person then decides.
> 
> Nothing here changes the journal format, `finalize`, claim recovery or `--assume-sole-authority`.
> 
> ## What happened, in three consumer repos (timeline)
> 
> Each row is one commit with the subject `[<request>] finalize recovered legacy tail`. None contains work of the
> request it names.
> 
> | When (UTC) | Repo | What was committed under an old finished request |
> | --- | --- | --- |
> | Sep 13, 13:01 | A | Four new lines in the notes for browser tests |
> | Oct 6, 12:57 | B | Eight new lines in a documentation file |
> | Nov 12, 21:56 | B | The user's two-line edit of `CLAUDE.md`. Reverted 32 seconds later |
> | Nov 23, 18:26 | C | Eleven new lines in a web component |
> | Nov 25, 17:55 | C | Four new lines in a knowledge-base inbox list |
> 
> The guess also stops work it cannot attribute. In 30 days of session logs, 61 of 195 recovery runs were refused
> with a `FINALIZATION-DISCOVERY-*` code. Most of the blocked paths were files of the suite itself.
> 
> Reproduced with v0.359.0 in an empty repo. It holds one archived request with `status: completed`, no `commit:`
> key, and an Implementation Summary that names `README.md`. Then one private line was added to `README.md`:
> 
> ```
> $ do-work-cli recover
> finding FINALIZATION-COMPLETE [info]: resumable finalization reached verified cleanup-complete state
>   discovered: true
>   commit paths: README.md
> $ git log --format=%s -2
> [<request>] record commit hash 87a2a190d0003be5689d6a5552ae5e7b630d9a58
> [<request>] finalize recovered legacy tail
> ```
> 
> The private line is now in the history, under a request that finished months before.
> 
> ## Where the behaviour lives today
> 
> - `tools/do-work-cli/internal/finalization/finalization_discovery.go:1530`: builds the message
>   "finalize recovered legacy tail" for a journal that never existed.
> - `tools/do-work-cli/internal/lifecycleadvance/recovery_commands.go:42`: `finalizationArguments := []string{"--discover"}`.
>   Every `recover` guesses. There is no way to ask for journals only.
> - Printed as the next command: `internal/doctor/doctor_scan.go:253`,
>   `internal/lifecycleadvance/advance_commands.go:286` and `:292`, `finalization_commands.go:121`,
>   `finalization_apply.go:735`, `finalization_discovery.go:1689`. These are strings, so the compiler does not find
>   them. In a trial build that removed only the option, the command that `advance` printed failed with
>   `unknown recover-finalization option "--discover"`.
> - Prose that explains the refusals: `next-steps.md:41` and `actions/commit.md:51`.
> 
> ## Proposed direction
> 
> Delete the guess, and keep these parts of the same file, because `finalization_apply.go` and
> `finalization_release_guard.go` use them: `headReleaseImage`, `preparedCommitIdentity`, `gitLines`,
> `enumerateTrackedReleasePaths`, `sharedFinalizationPath` and the small reader of files at HEAD.
> 
> Keep the refusal of foreign staged files (lines 94-121). It is not a guess. `actions/commit.md` runs `git add`
> and then a commit without paths, so files staged by another session would travel along.
> 
> A trial deletion took the file from 1,696 lines to about 165. The rest of the package built and its remaining
> tests passed. Around 40 tests exist only for the guess and go with it.
> 
> **`actions/commit.md:51`, replace the example:**
> 
> > When `recover` refuses, read the finding and judge the paths it names. `recover` only finishes a finalization
> > that has a journal. It never decides by itself which request an uncommitted file belongs to.
> 
> ## Acceptance check
> 
> - In the empty repo above, `do-work-cli recover` makes no commit and `git status --short` still shows ` M README.md`.
> - `do-work-cli doctor` names the archived request that has no commit hash, with a manual next step.
> - `grep -rn -e '--discover' -e 'legacy tail' skills/` finds nothing outside the changelog.
> - Unchanged: a `finalize` that is killed after it wrote its journal is still completed by the next `recover`.
> 
> ## Out of scope
> 
> - The journal itself and its phases.
> - Repairing the five old commits. That is for each consumer.
> 
> ===== do-work/inbox/2026-12-25_do-work-upstream-suggestion-open-questions-by-section.md =====
> 
> # Upstream suggestion for `knews2019/skill-do-work` — one answer must not release a request that still has open questions
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
> present in v0.359.0.
> 
> ---
> 
> ## Request
> 
> `answer` in `clarify` mode sets a request to `pending` when no open question is left, and keeps it at
> `pending-answers` otherwise. It looks for the section with a plain text search for `## Open Questions`. When a
> sentence earlier in the request mentions that heading, the search stops there, finds no open question and
> releases the request. An agent can then build it without the user's other answers.
> 
> Please read the section with the parser the suite already has:
> 
> 1. **`questionSectionBytes`** (`tools/do-work-cli/internal/publication/answer.go:856`): use
>    `requestmodel.VisibleSections` instead of `bytes.Index`.
> 
> Nothing here changes the manifest, the answer format or the rules for the resulting status.
> 
> ## What happened (reproducible)
> 
> Found by reading the code during an audit. No case in real use is known. Reproduced with v0.355.3 and v0.359.0
> in an empty repo that holds one request file, do-work/queue/REQ-NNN-colour.md, with an id in place of NNN:
> 
> ```markdown
> ---
> id: REQ-NNN
> title: Pick the colour
> status: pending-answers
> ---
> ## What
> 
> The user still has to decide, see ## Open Questions.
> 
> ## Requirements
> 
> - Use the chosen colour.
> 
> ## Open Questions
> 
> - [ ] Which colour?
> - [ ] Which size?
> ```
> 
> The manifest answers only the first question:
> 
> ```json
> {"operation":"answer","answer":{"request_path":"do-work/queue/REQ-NNN-colour.md",
>  "expected_status":"pending-answers","mode":"clarify",
>  "answers":[{"expected_line":"- [ ] Which colour?","outcome":"answered","summary":"blue"}]}}
> ```
> 
> | Probe | Result |
> | --- | --- |
> | Request as above | Exit 0, `status: pending`, `- [ ] Which size?` is still open |
> | Same request without the words "see ## Open Questions" | Exit 0, `status: pending-answers` (correct) |
> 
> ## Where the behaviour lives today
> 
> - `tools/do-work-cli/internal/publication/answer.go:856` (`questionSectionBytes`):
>   `start := bytes.Index(body, heading)`. The first mention wins, also inside a sentence, a code fence or a quote.
> - `tools/do-work-cli/internal/publication/answer.go:247`: `questionsAfterEdits := questionSectionBytes(document.BodyBytes())`.
>   The new status depends only on this text.
> - `actions/clarify.md` states the rule that breaks: "**Any remaining `- [ ]` wins.** If even one question is
>   still open, the REQ stays `pending-answers`".
> - `tools/do-work-cli/internal/requestmodel/visible_sections.go:47` (`VisibleSections`): already finds real
>   headings, and skips fences, comments and indented headings.
> 
> ## Proposed direction
> 
> Use the patch below. It also needs one test row in
> `TestBuildAnswerPlanDerivesClarifyDispositionFromWholeRecord` (`answer_test.go:222`): two open questions, one
> answered, in a body whose first section contains the sentence "Still to decide, see ## Open Questions." The
> expected status is `pending-answers`. The row fails on the old code.
> 
> ## Acceptance check
> 
> - The request above keeps `status: pending-answers` after the first answer, and gets `pending` after the second.
> - The new test row passes, and fails when the patch is removed.
> - Unchanged: a request without an Open Questions section behaves as before, because the function still returns the
>   whole body then.
> 
> ## Out of scope
> 
> - Other text searches in the package.
> 
> ## Patch (tested locally)
> 
> Paths are relative to the package root. Apply from the repo root with `git apply --directory=skills/do-work`.
> Tested on a clone of v0.359.0 together with the new test row: `go test ./internal/publication/
> ./internal/requestmodel/` passes. The full gate was not run.
> 
> ```diff
> diff --git a/tools/do-work-cli/internal/publication/answer.go b/tools/do-work-cli/internal/publication/answer.go
> index 5761a2f..7ee447c 100644
> --- a/tools/do-work-cli/internal/publication/answer.go
> +++ b/tools/do-work-cli/internal/publication/answer.go
> @@ -854,16 +854,12 @@ func nonTerminalDispositionEvidence(status string, questionSection []byte) strin
>  }
>  
>  func questionSectionBytes(body []byte) []byte {
> -	heading := []byte("## Open Questions")
> -	start := bytes.Index(body, heading)
> -	if start < 0 {
> -		return body
> -	}
> -	section := body[start+len(heading):]
> -	if next := bytes.Index(section, []byte("\n## ")); next >= 0 {
> -		section = section[:next]
> +	for _, section := range requestmodel.VisibleSections(body) {
> +		if section.Name == "Open Questions" && section.HeadingIndent == 0 {
> +			return body[section.Start:section.End]
> +		}
>  	}
> -	return section
> +	return body
>  }
>  
>  func appendAnswerNotes(document *requestmodel.RequestDocument, notes []byte, lineEnding string) error {
> ```
> 
> ===== do-work/inbox/2026-12-25_do-work-upstream-suggestion-keep-tests-out-of-installs.md =====
> 
> # Upstream suggestion for `knews2019/skill-do-work` — test files must not be installed into every project
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
> present in v0.359.0.
> 
> ---
> 
> ## Request
> 
> Every install copies the suite's own Go tests into the project: 222 test files and 6 test data files, 95,366 of
> 221,136 lines. They test the suite, not the project, and an installed copy must not be edited. They also change
> with almost every update. In one consumer repo they were 97,022 changed lines in four months, about 43 percent
> of all lines the updates touched. v0.359.0 ships 95,872 such lines.
> 
> Please keep them in the suite repo and out of the package:
> 
> 1. **C1, prepare the consumers that run them.** Do this first. Two consumers call the tests in their installed
>    copy (see below). Name them in the changelog entry, or give them one release of notice.
> 2. **C2, package** (`.gitattributes:76`): add two lines and remove the single-file rule they replace.
> 3. **C3, references**: change the text that sends a reader of an installed copy to a test file
>    (`actions/work-reference.md:96` and the places below).
> 
> Nothing here changes a test, the suite's own gate or the programs.
> 
> ## What happened, in several consumer repos
> 
> - Consumer A has a gate that runs `go vet` and `go test` in both installed modules. It selects two board tests by
>   name, `TestMaintainerStrictJavaScriptBehaviorLane` and `TestMaintainerStrictBrowserBehaviorLane`. An earlier
>   suite update dropped those two. **94 tests stopped running while the gate still printed ALL GREEN**, because
>   `go test -run` with no match exits 0. The suite brought them back in 0.305.41.
> - Consumer B has a recipe that runs `go test ./...` in the installed board.
> - In 30 days of session logs, agents ran `go test` inside an installed copy 12 times, in three projects. No
>   installed action asks for it.
> 
> So the tests are rarely useful there, but removing them without notice repeats the silent failure of consumer A.
> 
> ## Where the behaviour lives today
> 
> - `.gitattributes:76` excludes one file:
>   `/skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go export-ignore`.
>   Its comment says why: "In an installed copy ... every one of them fails". The rule was needed because the other
>   tests are shipped.
> - `actions/work-reference.md:96`: "Pinned by `../../do-work-board/tools/queue-kanban/frontmatter_test.go`". The
>   link has no target once the tests stay out.
> - `tools/do-work-cli/lessons-do-work-cli.md` (the lesson on shipped tests that must be self-contained) and
>   `tools/do-work-cli/prime-do-work-cli.md`: they explain a rule that is no longer needed.
> - `TestConsumerCheckoutRunsCitationFenceAndShippedPayloadInvariants`
>   (`skills/do-work-board/tools/queue-kanban/citations_test.go`): it checks that a consumer checkout can run the
>   tests.
> 
> ## Proposed direction
> 
> **`.gitattributes`, replace line 76 and its comment:**
> 
> > `# Tests stay in this repository. An installed copy must not be edited, so nothing there can fix a red test.`
> > `/skills/**/*_test.go export-ignore`
> > `/skills/**/testdata/** export-ignore`
> 
> Tried on a clone of v0.359.0: the package goes from 730 files to 502. Only tests and test data are gone, and both
> programs still build. No program reads a test file or a testdata folder. One empty folder entry
> (`internal/repositorymodel/testdata/`) stays in the archive.
> 
> **Changelog entry, add:**
> 
> > If a gate or recipe in your project runs `go test` inside `.claude/skills/`, remove that step. Without test files
> > `go test` prints "no test files" and exits 0, so the step would stay green and check nothing.
> 
> ## Acceptance check
> 
> - `git archive HEAD skills | tar -t | grep -v '/$' | grep -c -e '_test.go$' -e '/testdata/'` prints 0.
> - `go build ./...` passes in both modules of an extracted package.
> - `do-work update` in a consumer removes the test files that an older version installed.
> - Unchanged: the suite's own gate runs every test it runs today.
> 
> ## Out of scope
> 
> - Which tests the suite needs. The consumers' gates are theirs to change.
> 
> ===== do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md =====
> 
> # Upstream suggestion for `knews2019/skill-do-work` — remove features that no project uses, one ticket each
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
> present in v0.359.0.
> 
> ---
> 
> ## Request
> 
> An audit read the whole installed suite and looked for each feature in 30 days of agent sessions, in the files of
> all consumer projects on one computer, and in git history. The parts below were never used, are finished
> experiments, or exist twice. Two reviewers tried to disprove every item, and items that did not hold are not listed.
> 
> Together they are about 15,100 lines, counted once and without the tests. The user of these projects has approved this list
> as a request to the suite, **one ticket per item**, so that each can be refused or reverted alone.
> 
> | Code | Remove | Lines | Why |
> | --- | --- | --- | --- |
> | C1 | Interview tool | 3,277 | No project ever started an interview |
> | C2 | Memory engine | 2,860 | The trial ended in August. No project has memory data |
> | C3 | Old changelog entries in the package | 2,398 | 336 old entries. The update shows only the newest |
> | C4 | Prompt library: 16 of 17 prompts, the `prompts` command, its index and guide | 2,242 | No session ran one in 30 days |
> | C5 | Copied crew files | 2,060 | 24 copies in two packages, and 15 have drifted from the original |
> | C6 | Board copies of CLI commands | 1,143 | Four commands exist in two programs |
> | C7 | Long comments above the code | 615 | They retell old bugs. Keep the rule, drop the story |
> | C8 | `present-work`, `present-video`, portfolio | 539 | Replaced by `ai-report` |
> 
> About 7,950 more lines are small items inside files, for example dead functions and repeated checklists. They are in
> the suggestion "shrink many small leftovers" of the same date.
> 
> ## What happened
> 
> Nothing broke. The cost is size: every project carries the files, every update changes them, and agents read the
> menu rows and rules that lead to them.
> 
> ## Where the parts live, and what depends on them
> 
> **C1, interview tool.** `skills/do-work-knowledge/actions/interview.md`, `interview-reference.md`,
> `docs/interview-guide.md`, `interviews/`, the copies of `crew-members/interviewer.md`, and
> `internal/knowledgecommands/interview*.go`. Also the registration lines in `knowledgecommands/commands.go` and
> the interview recipes in `justfile.template`. If C2 is refused, move the small shared helpers first
> (`publishTransactionFile`, `createTransactionDirectories`, `absentDirectories`, `pathInside`, `stringValue`).
> 
> **C2, memory engine.** `skills/do-work-knowledge/actions/memory.md`, `memory-reference.md`, `memory-value.md`,
> `setup-memory.md`, `internal/knowledgecommands/memory_*.go`, `internal/hookcommands/memory_*.go`. The suite set
> the date itself (`memory-value.md:13`): "The ADR-017 experiment window (~4 weeks of ledger data) is up and a
> verdict is due." Close ADR-017 as not adopted. `bkb.md` writes the ledger and `dream.md` defaults to `./memory/`,
> so both need an edit. Keep `internal/settingshooks`, because the installer uses it.
> 
> **C3, old changelog entries.** `skills/do-work/CHANGELOG.md`. Move everything after the newest 30 entries to
> `docs/changelog/`, as was done five times before. The root copy must stay identical, because `release_mirrors.go`
> checks it. Let the release command do the move when the file passes about 30 entries, or it grows back.
> 
> **C4, prompt library.** `skills/do-work-knowledge/prompts/`, `actions/prompts.md` and `docs/prompts-guide.md`. Keep
> `architecture-decisions-log_create-or-expand.md` and route `adr` straight to it. The runner in `prompts.md` can also start a
> project's own `prompts/` folder after asking. If that must stay, keep the runner and its index, and remove only the 16
> prompts and the guide. Three of the 16 (`dark-code-kit_*`) are code-review prompts, and git history will be the only copy.
> 
> **C5, copied crew files.** `skills/do-work-toolbox/crew-members/` (18 files) and
> `skills/do-work-knowledge/crew-members/` (6 files). Point the citations to `../../do-work/crew-members/`.
> `ai-report.md`, `narrate` and others already do that. All four packages are always installed together, so the
> target exists. Also three core crew files that no run loads: `approach-directives`, `caveman`, `interviewer`.
> 
> **C6, board copies.** `next-req`, `next-version`, `now` and `frontmatter` in
> `skills/do-work-board/tools/queue-kanban/` (`allocate.go`, `release.go`, `frontmatter_cli.go`). Keep
> `readRetiredRecords`, `readCurrentVersion`, `readChangelogEntries` and `compareSemanticVersions`: the board uses
> them. Three suite tests call `next-req` on the board program and must call the CLI.
> 
> **C7, long comments.** Blocks of 12 lines or more in `queue-kanban/*.go` and `web/*.js`.
> 
> **C8, old presenting tools.** `skills/do-work-toolbox/actions/present-work.md`, `present-video.md`, both guides and
> `internal/toolboxcommands/portfolio.go`. Move `repositoryPath` and `absoluteFromRoot` out first, because other
> files use them. Keep `completed-work-presentation-reference.md`. `ai-report.md` links here three times.
> 
> ## Proposed direction
> 
> - One ticket and one release per code, C3 and C4 first: they touch no program code.
> - C1 and C2 share helper functions. Do them one after the other.
> - In each ticket, also remove the router row, the help menu lines, the recipes and the guide.
> - Say in the changelog entry what is gone and which version still has it.
> 
> ## Acceptance check
> 
> - For each code, `grep -rn` for the removed command name in `skills/` finds only the changelog.
> - `go build ./...` passes in both modules, and the suite's gate is green.
> - Unchanged: `bkb`, `ai-report`, `narrate`, `capture`, `run`, `clarify`, `commit`, `cleanup` and the board views.
> 
> ## Out of scope
> 
> - Features with some use or an open owner decision: the Testing page of the board, report feedback, the
>   heavy-test planner, `dream`, `deep-explore`, `periodic-check`, `tutorial`, `slop-check`, the timing records and
>   the long guides.
> - The recovery guess, the open-questions bug, the shipped tests and the small leftovers. They are separate suggestions of
>   the same date.
> 
> ===== do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md =====
> 
> # Upstream suggestion for `knews2019/skill-do-work` — shrink many small leftovers, one ticket per group
> 
> **How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
> clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
> consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
> present in v0.359.0, checked by name for the main parts.
> 
> ---
> 
> ## Request
> 
> An audit read the whole installed suite. Beside the large unused features (a separate suggestion of the same date)
> it found 81 small leftovers: options nobody runs, helpers written twice, and rules told again in another file. Two
> reviewers tried to disprove each one, and their corrections are in the last column.
> 
> Together they are about 7,950 lines without tests, counted once and partly estimated. Please make **one ticket per group
> T1 to T11**, or smaller ones, so that each can be refused or reverted alone.
> 
> **10 rows say "Yes needed"** (1,583 lines). They drop a command, a Go version or a promise in `docs/product-requirements/`.
> Ask the owner about these before a ticket is made. The other rows change no promise, or name the text to update.
> 
> ## What happened
> 
> Nothing broke so far. The folder move in T11 is a risk: it can mix two request records with the same number.
> The cost of the rest is size: every project carries the lines, agents read the longer texts,
> and each double helper must be fixed twice.
> 
> ## Where the parts live
> 
> CLI files are under `skills/do-work/tools/do-work-cli/internal/`, board files under
> `skills/do-work-board/tools/queue-kanban/`, texts under `skills/<package>/`. A line count of 1 to 6 means that most of the
> item is already counted in another row.
> 
> **T1, Unused options and dead code in the CLI** (793 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | `capture-screenshot` and `archive-collision` commands (`corehelpers/publication.go`, `handleArchiveCollision`) | 239 | Keep the status value `blocked-archive-collision` |
> | Release guard that compares `package.json`, `Cargo.toml` and `pyproject.toml` versions (`finalization_release_guard.go`) | 180 | Keep `currentImage` and `headReleaseImage` |
> | `complete --commit` making a second commit (`applyCommitMetadata`, `RecordCommitHashOnly`) | 87 | Point the `do-work-complete` recipe and guide to `record-commit-hash` |
> | 24 record fields no program code reads, `preferredScalar`, `DependencySatisfied` | 70 | Keep the `fieldContracts` entries |
> | Three dead functions, own slice helpers, three copies of one path helper | 68 | Keep the nil and empty check of `pathForSelection` |
> | Temporary copy of the board template (`extractManagedSection`) | 36 | The template must stay exactly one marked section |
> | Option that is set and never read, `archiveIsReadable` | 30 | Two tests then use `archiveStreamReadable` |
> | Gate exception for `_dev/gate-runs` commits | 1 | Run the heavy lane once afterwards |
> | Removal code for the old `pipeline-guard` hook | 82 | **Yes needed:** `suite-update.md` promises this removal |
> 
> **T2, Shell launchers and the hidden text mode** (597 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | 16 launchers that no action starts (`tools/checks/*.sh`, `scripts/`, `tools/`) | 305 | Move the preamble lines into `install-do-work-suite.sh`, or every new install fails. Move the shell tests to the direct command. **Yes needed:** `suite-update.md` lists `do-work-update.sh` as an entry point |
> | Go code behind those launchers, and `qualify.sh` | 203 | First change `worktree-isolation-reference.md:79,87,91` to `qualify --diff-range`, and `cleanup.md:166,260,287` |
> | `*CompatibilityText` functions | 30 | Keep them for `protected-inventory` and `cleanup-req-reservations` |
> | Ten launchers still in use that only translate arguments | 59 | Last. Give `protected-inventory` a normal output option first |
> 
> **T3, Result format** (321 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | 57 copies of "if the list is nil, make it empty" in `NormalizeResult` | 146 | One helper with `reflect`, called last. Add a test that no list prints as null |
> | The remaining nil-list blocks of the result struct | 59 | Keep printing `rollback` in every result |
> | `findingSpecificCommands`, a made-up next command per finding | 63 | Keep the real hints at their call sites |
> | `next_just_recipe`, the next command stored twice | 15 | Change `core-cli.md:65,80,85` too |
> | 34 of 43 recipes in `justfile.template`, replaced by one `do-work-run *args` | 26 | **Yes needed:** ask which recipes the owner types by hand |
> | JSON copy of the `audit-metrics` tables | 10 | Rewrite the renamed-file test to check the printed table |
> | Findings that name the command that just ran (knowledge) | 1 | Keep the fixability field |
> | Usage errors that name a command with the same error (toolbox) | 1 | After the usage texts of the branch `agent-failure-evals` |
> 
> **T4, Writing and publishing records** (942 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | Parser that checks two sentences the agent had to copy (`answer.go`) | 367 | The command writes the sentences itself, with an optional note. Keep the stakeholder mode and the text `No changes needed` |
> | File-swap defence for Markdown files (`publication_commands.go`, `reservations.go`) | 230 | Use `rootedfs.ReadFile`. Remove the new copy when the source cannot be removed |
> | Copied branches per kind of target (`git_transaction.go`) | 170 | Three tests first: private targets, untracked targets, missing file |
> | Manifest fields the command computes itself | 146 | Accept and ignore the old fields for one release |
> | Checker that compares `calibration-log.tsv` with the request files (`state_apply.go`) | 29 | Only the checker. Ending the log itself is an owner decision |
> 
> **T5, Helpers written more than once** (332 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | Six small helpers with a second version | 75 | Keep the stricter parent-folder version, and test Windows line ends |
> | Option parsing by hand in eight handlers | 70 | Refuse empty values, with a test for an empty `--diff-range` |
> | The same in four gate functions | 49 | Use the parser of `suiteinstall` |
> | Several versions of "write a file whole" | 46 | Leave `publishCandidate` as it is |
> | Safe publish, twice in `mutation.go` | 35 | Run the whole package once |
> | Three id parsers, two snapshots, one call repeated 8 times | 30 | Do not loosen what `retire` accepts |
> | Own process-group stop in `blocked_probe_unix.go` | 21 | Keep `cleanupReapedProcessGroup` |
> | Report path rules in three files | 6 | Keep the extra conditions of each caller |
> 
> **T6, Installer** (512 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | 13-check parser for a manifest with one legal content | 59 | Do not depend on the row order |
> | `rootedfs`, a copy of Go 1.25 functions | 243 | **Yes needed:** drops Go 1.24. Check first that the release binaries are published |
> | `fetch-archive` command and its race protection | 150 | **Yes needed:** drops a documented entry point. Keep the git fallback and the token check |
> | Checks after the byte comparison | 60 | **Yes needed:** `suite-update.md` says "Every installed byte is checked" |
> 
> **T7, Knowledge package** (1,081 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | Rollback engine behind `bkb-init` | 479 | Embed the 15 templates. Never overwrite a file, refuse links. A template named `CLAUDE.md` needs another file name |
> | `bkb-reference.md`, a copy of those templates | 404 | Reword `bkb.md:77` |
> | The bkb crew of eight personas | 98 | Move the Reviewer and Editor checks into the lint step. Leave existing `agents/` folders alone |
> | Checklists in the decision-log prompt | 64 | Look in `do-work/archive` first |
> | Lint rules told again in `bkb.md` | 36 | State one cluster limit |
> 
> **T8, Board** (674 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | Release checks that only work in the suite repo (`appendReleaseFindings`) | 226 | Write the small check in `_dev/tests` first |
> | Ticket fields declared twice (`generate.go`, `model.go`) | 128 | First a test that lists the allowed output fields, so no private path gets out |
> | 19 fields the page never reads, `buildDependencyGraph` | 46 | Sum `len(DependsOn)` instead |
> | Three checks that `doctor` does too | 37 | `doctor` must report an empty status first |
> | Helpers written twice in the page scripts | 37 | Run both heavy lanes |
> | Guards that serve only test stubs | 30 | Keep the null checks for rows that are not drawn |
> | Status colours written four times | 29 | Unknown status stays last |
> | Two functions and two style entries without a user | 19 | Move the comment above `timelineTabbableRequestIndex` |
> | A 50 ms timer that never stops | 12 | Keep the `ResizeObserver` |
> | Rollback for three output files (`restoreStaticSiteTargets`) | 110 | **Yes needed:** `kanban-board.md` promises "Replacing a snapshot is safe" |
> 
> **T9, Core action texts** (1,137 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | `roadmap.md`, `forensics.md` and their guides | 300 | Shorten in place, keep both commands and the notes block |
> | Closing tables in 13 action files | 229 | Move rows that stand nowhere else first. Change the rule that asks for these tables |
> | Passes of `cleanup.md` told by hand | 140 | Keep the headings and the three consent rules |
> | `sample-archived-req.md` | 115 | Keep "Timestamps tell the story" in `work.md` |
> | `kb-lessons-handoff.md` | 100 | Load it only when lessons are added |
> | Inner workings in two command guides | 70 | Keep the secret-pattern list and the three warnings |
> | Comments in the request field list | 50 | Keep the time and quoting rules |
> | Crew files that say when they are loaded | 41 | Move the condition to the loader table first |
> | `docs/standing-preferences.md` | 41 | Drop the README link |
> | Review percentages | 30 | Keep Risk, Acceptance and the blocking findings |
> | Check for `approach-directives` | 10 | Together with that crew file |
> | Manual steps in the worktree reference | 9 | Keep the headings and "never --force" |
> | Pointers to steps that are gone | 2 | Refer to headings by name |
> 
> **T10, Toolbox** (717 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | `inspect.md` and its guide | 200 | Shorten in place. It must stay read-only, so do not fold it into `commit` |
> | Design rules copied into `ui-review.md` | 100 | Load `ui-design.md`. Keep Step 2 item 4 |
> | Dry run and own commit in `architecture.go` | 86 | Keep the exclusive folder claim |
> | Closing tables in six actions | 68 | Move about 7 unique rows first |
> | `stray-check.md`, moved into `tidy-repo` | 135 | **Yes needed:** one command goes. Keep the table and every deletion rule |
> | One command for `folder-structure`, `tidy-repo` and `stray-check` | 77 | **Yes needed:** same decision as the row above |
> | Four old SVG previews and oversized pictures | 38 | Accept WebP one release earlier |
> | `ideation-adhd` in `install` | 4 | Also in both help menus |
> | Lab diary in `narration-voices.md` | 3 | Keep three sentences on the choice |
> | Image command text in `ai-report-reference.md` | 3 | Keep the opt-in variable and its warning |
> | Internal rules in `ai-report-guide.md` | 2 | Keep the headings others link to |
> | Unused field `unavailable` in `audit_churn.go` | 1 | Leave the copy detection as it is |
> 
> **T11, Package and cleanup** (846 lines)
> 
> | Cut | Lines | Keep, or do first |
> | --- | --- | --- |
> | Four maintainer notes (`prime-` and `lessons-` files under `skills/do-work/tools/`) | 415 | Keep them in the repo, add `export-ignore` lines |
> | `cleanup` moves any folder named `do-work` into the queue (`planLegacyContexts`) | 36 | Report the folder, never move it |
> | `cleanup --metadata-repairs` | 395 | **Yes needed:** the owner asked for repairs on 2026-12-07, and nobody has run it. A hand edit with the evidence in the commit does the same |
> 
> ## Proposed direction
> 
> - T1 and T3 first: they touch few texts. In T2, change the texts that name a launcher before the launcher goes.
> - Do the large removals of the other suggestion first where they meet: the interview tool and the memory engine for T7,
>   the board copies of CLI commands for T8.
> - When a shell test proves a race, a link refusal or a byte-exact update, point it at the direct command. Do not drop it.
> - A row that turns out to need more than its last column says is a refusal, not a bigger ticket.
> 
> ## Acceptance check
> 
> - `go build ./...` passes in both modules, and the suite's gate is green after each ticket.
> - `_dev/tests/shipped-package-reference-contract.sh` finds no dead link.
> - An update from the previous release works in a scratch project, and `just do-work-cleanup` still runs there.
> - Unchanged: what `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb` and the board views do for the user.
> 
> ## Out of scope
> 
> - The large unused features, the shipped tests, the recovery guess and the open-questions bug. They are separate
>   suggestions of the same date.
> - Features with an open owner decision: the Testing page, report feedback, the heavy-test planner, `dream`,
>   `deep-explore`, `periodic-check`, `tutorial`, `slop-check` and the timing records.
> ````
