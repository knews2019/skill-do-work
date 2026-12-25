# Upstream suggestion for `knews2019/skill-do-work` — remove features that no project uses, one ticket each

**How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
present in v0.359.0.

---

## Request

An audit read the whole installed suite and looked for each feature in 30 days of agent sessions, in the files of
all consumer projects on one computer, and in git history. The parts below were never used, are finished
experiments, or exist twice. Two reviewers tried to disprove every item, and items that did not hold are not listed.

Together they are about 15,100 lines, counted once and without the tests. The user of these projects has approved this list
as a request to the suite, **one ticket per item**, so that each can be refused or reverted alone.

| Code | Remove | Lines | Why |
| --- | --- | --- | --- |
| C1 | Interview tool | 3,277 | No project ever started an interview |
| C2 | Memory engine | 2,860 | The trial ended in August. No project has memory data |
| C3 | Old changelog entries in the package | 2,398 | 336 old entries. The update shows only the newest |
| C4 | Prompt library: 16 of 17 prompts, the `prompts` command, its index and guide | 2,242 | No session ran one in 30 days |
| C5 | Copied crew files | 2,060 | 24 copies in two packages, and 15 have drifted from the original |
| C6 | Board copies of CLI commands | 1,143 | Four commands exist in two programs |
| C7 | Long comments above the code | 615 | They retell old bugs. Keep the rule, drop the story |
| C8 | `present-work`, `present-video`, portfolio | 539 | Replaced by `ai-report` |

About 7,950 more lines are small items inside files, for example dead functions and repeated checklists. They are in
the suggestion "shrink many small leftovers" of the same date.

## What happened

Nothing broke. The cost is size: every project carries the files, every update changes them, and agents read the
menu rows and rules that lead to them.

## Where the parts live, and what depends on them

**C1, interview tool.** `skills/do-work-knowledge/actions/interview.md`, `interview-reference.md`,
`docs/interview-guide.md`, `interviews/`, the copies of `crew-members/interviewer.md`, and
`internal/knowledgecommands/interview*.go`. Also the registration lines in `knowledgecommands/commands.go` and
the interview recipes in `justfile.template`. If C2 is refused, move the small shared helpers first
(`publishTransactionFile`, `createTransactionDirectories`, `absentDirectories`, `pathInside`, `stringValue`).

**C2, memory engine.** `skills/do-work-knowledge/actions/memory.md`, `memory-reference.md`, `memory-value.md`,
`setup-memory.md`, `internal/knowledgecommands/memory_*.go`, `internal/hookcommands/memory_*.go`. The suite set
the date itself (`memory-value.md:13`): "The ADR-017 experiment window (~4 weeks of ledger data) is up and a
verdict is due." Close ADR-017 as not adopted. `bkb.md` writes the ledger and `dream.md` defaults to `./memory/`,
so both need an edit. Keep `internal/settingshooks`, because the installer uses it.

**C3, old changelog entries.** `skills/do-work/CHANGELOG.md`. Move everything after the newest 30 entries to
`docs/changelog/`, as was done five times before. The root copy must stay identical, because `release_mirrors.go`
checks it. Let the release command do the move when the file passes about 30 entries, or it grows back.

**C4, prompt library.** `skills/do-work-knowledge/prompts/`, `actions/prompts.md` and `docs/prompts-guide.md`. Keep
`architecture-decisions-log_create-or-expand.md` and route `adr` straight to it. The runner in `prompts.md` can also start a
project's own `prompts/` folder after asking. If that must stay, keep the runner and its index, and remove only the 16
prompts and the guide. Three of the 16 (`dark-code-kit_*`) are code-review prompts, and git history will be the only copy.

**C5, copied crew files.** `skills/do-work-toolbox/crew-members/` (18 files) and
`skills/do-work-knowledge/crew-members/` (6 files). Point the citations to `../../do-work/crew-members/`.
`ai-report.md`, `narrate` and others already do that. All four packages are always installed together, so the
target exists. Also three core crew files that no run loads: `approach-directives`, `caveman`, `interviewer`.

**C6, board copies.** `next-req`, `next-version`, `now` and `frontmatter` in
`skills/do-work-board/tools/queue-kanban/` (`allocate.go`, `release.go`, `frontmatter_cli.go`). Keep
`readRetiredRecords`, `readCurrentVersion`, `readChangelogEntries` and `compareSemanticVersions`: the board uses
them. Three suite tests call `next-req` on the board program and must call the CLI.

**C7, long comments.** Blocks of 12 lines or more in `queue-kanban/*.go` and `web/*.js`.

**C8, old presenting tools.** `skills/do-work-toolbox/actions/present-work.md`, `present-video.md`, both guides and
`internal/toolboxcommands/portfolio.go`. Move `repositoryPath` and `absoluteFromRoot` out first, because other
files use them. Keep `completed-work-presentation-reference.md`. `ai-report.md` links here three times.

## Proposed direction

- One ticket and one release per code, C3 and C4 first: they touch no program code.
- C1 and C2 share helper functions. Do them one after the other.
- In each ticket, also remove the router row, the help menu lines, the recipes and the guide.
- Say in the changelog entry what is gone and which version still has it.

## Acceptance check

- For each code, `grep -rn` for the removed command name in `skills/` finds only the changelog.
- `go build ./...` passes in both modules, and the suite's gate is green.
- Unchanged: `bkb`, `ai-report`, `narrate`, `capture`, `run`, `clarify`, `commit`, `cleanup` and the board views.

## Out of scope

- Features with some use or an open owner decision: the Testing page of the board, report feedback, the
  heavy-test planner, `dream`, `deep-explore`, `periodic-check`, `tutorial`, `slop-check`, the timing records and
  the long guides.
- The recovery guess, the open-questions bug, the shipped tests and the small leftovers. They are separate suggestions of
  the same date.
