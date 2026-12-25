# Upstream suggestion for `knews2019/skill-do-work` — shrink many small leftovers, one ticket per group

**How to use this file:** paste everything below the horizontal rule into a Claude Code session opened in a
clone of `knews2019/skill-do-work`. It is written to be actionable cold, with no reference back to the
consumer repo it was authored in. Observed against **v0.355.3**; all line numbers are from that tag. Still
present in v0.359.0, checked by name for the main parts.

---

## Request

An audit read the whole installed suite. Beside the large unused features (a separate suggestion of the same date)
it found 81 small leftovers: options nobody runs, helpers written twice, and rules told again in another file. Two
reviewers tried to disprove each one, and their corrections are in the last column.

Together they are about 7,950 lines without tests, counted once and partly estimated. Please make **one ticket per group
T1 to T11**, or smaller ones, so that each can be refused or reverted alone.

**10 rows say "Yes needed"** (1,583 lines). They drop a command, a Go version or a promise in `docs/product-requirements/`.
Ask the owner about these before a ticket is made. The other rows change no promise, or name the text to update.

## What happened

Nothing broke so far. The folder move in T11 is a risk: it can mix two request records with the same number.
The cost of the rest is size: every project carries the lines, agents read the longer texts,
and each double helper must be fixed twice.

## Where the parts live

CLI files are under `skills/do-work/tools/do-work-cli/internal/`, board files under
`skills/do-work-board/tools/queue-kanban/`, texts under `skills/<package>/`. A line count of 1 to 6 means that most of the
item is already counted in another row.

**T1, Unused options and dead code in the CLI** (793 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| `capture-screenshot` and `archive-collision` commands (`corehelpers/publication.go`, `handleArchiveCollision`) | 239 | Keep the status value `blocked-archive-collision` |
| Release guard that compares `package.json`, `Cargo.toml` and `pyproject.toml` versions (`finalization_release_guard.go`) | 180 | Keep `currentImage` and `headReleaseImage` |
| `complete --commit` making a second commit (`applyCommitMetadata`, `RecordCommitHashOnly`) | 87 | Point the `do-work-complete` recipe and guide to `record-commit-hash` |
| 24 record fields no program code reads, `preferredScalar`, `DependencySatisfied` | 70 | Keep the `fieldContracts` entries |
| Three dead functions, own slice helpers, three copies of one path helper | 68 | Keep the nil and empty check of `pathForSelection` |
| Temporary copy of the board template (`extractManagedSection`) | 36 | The template must stay exactly one marked section |
| Option that is set and never read, `archiveIsReadable` | 30 | Two tests then use `archiveStreamReadable` |
| Gate exception for `_dev/gate-runs` commits | 1 | Run the heavy lane once afterwards |
| Removal code for the old `pipeline-guard` hook | 82 | **Yes needed:** `suite-update.md` promises this removal |

**T2, Shell launchers and the hidden text mode** (597 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| 16 launchers that no action starts (`tools/checks/*.sh`, `scripts/`, `tools/`) | 305 | Move the preamble lines into `install-do-work-suite.sh`, or every new install fails. Move the shell tests to the direct command. **Yes needed:** `suite-update.md` lists `do-work-update.sh` as an entry point |
| Go code behind those launchers, and `qualify.sh` | 203 | First change `worktree-isolation-reference.md:79,87,91` to `qualify --diff-range`, and `cleanup.md:166,260,287` |
| `*CompatibilityText` functions | 30 | Keep them for `protected-inventory` and `cleanup-req-reservations` |
| Ten launchers still in use that only translate arguments | 59 | Last. Give `protected-inventory` a normal output option first |

**T3, Result format** (321 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| 57 copies of "if the list is nil, make it empty" in `NormalizeResult` | 146 | One helper with `reflect`, called last. Add a test that no list prints as null |
| The remaining nil-list blocks of the result struct | 59 | Keep printing `rollback` in every result |
| `findingSpecificCommands`, a made-up next command per finding | 63 | Keep the real hints at their call sites |
| `next_just_recipe`, the next command stored twice | 15 | Change `core-cli.md:65,80,85` too |
| 34 of 43 recipes in `justfile.template`, replaced by one `do-work-run *args` | 26 | **Yes needed:** ask which recipes the owner types by hand |
| JSON copy of the `audit-metrics` tables | 10 | Rewrite the renamed-file test to check the printed table |
| Findings that name the command that just ran (knowledge) | 1 | Keep the fixability field |
| Usage errors that name a command with the same error (toolbox) | 1 | After the usage texts of the branch `agent-failure-evals` |

**T4, Writing and publishing records** (942 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| Parser that checks two sentences the agent had to copy (`answer.go`) | 367 | The command writes the sentences itself, with an optional note. Keep the stakeholder mode and the text `No changes needed` |
| File-swap defence for Markdown files (`publication_commands.go`, `reservations.go`) | 230 | Use `rootedfs.ReadFile`. Remove the new copy when the source cannot be removed |
| Copied branches per kind of target (`git_transaction.go`) | 170 | Three tests first: private targets, untracked targets, missing file |
| Manifest fields the command computes itself | 146 | Accept and ignore the old fields for one release |
| Checker that compares `calibration-log.tsv` with the request files (`state_apply.go`) | 29 | Only the checker. Ending the log itself is an owner decision |

**T5, Helpers written more than once** (332 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| Six small helpers with a second version | 75 | Keep the stricter parent-folder version, and test Windows line ends |
| Option parsing by hand in eight handlers | 70 | Refuse empty values, with a test for an empty `--diff-range` |
| The same in four gate functions | 49 | Use the parser of `suiteinstall` |
| Several versions of "write a file whole" | 46 | Leave `publishCandidate` as it is |
| Safe publish, twice in `mutation.go` | 35 | Run the whole package once |
| Three id parsers, two snapshots, one call repeated 8 times | 30 | Do not loosen what `retire` accepts |
| Own process-group stop in `blocked_probe_unix.go` | 21 | Keep `cleanupReapedProcessGroup` |
| Report path rules in three files | 6 | Keep the extra conditions of each caller |

**T6, Installer** (512 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| 13-check parser for a manifest with one legal content | 59 | Do not depend on the row order |
| `rootedfs`, a copy of Go 1.25 functions | 243 | **Yes needed:** drops Go 1.24. Check first that the release binaries are published |
| `fetch-archive` command and its race protection | 150 | **Yes needed:** drops a documented entry point. Keep the git fallback and the token check |
| Checks after the byte comparison | 60 | **Yes needed:** `suite-update.md` says "Every installed byte is checked" |

**T7, Knowledge package** (1,081 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| Rollback engine behind `bkb-init` | 479 | Embed the 15 templates. Never overwrite a file, refuse links. A template named `CLAUDE.md` needs another file name |
| `bkb-reference.md`, a copy of those templates | 404 | Reword `bkb.md:77` |
| The bkb crew of eight personas | 98 | Move the Reviewer and Editor checks into the lint step. Leave existing `agents/` folders alone |
| Checklists in the decision-log prompt | 64 | Look in `do-work/archive` first |
| Lint rules told again in `bkb.md` | 36 | State one cluster limit |

**T8, Board** (674 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| Release checks that only work in the suite repo (`appendReleaseFindings`) | 226 | Write the small check in `_dev/tests` first |
| Ticket fields declared twice (`generate.go`, `model.go`) | 128 | First a test that lists the allowed output fields, so no private path gets out |
| 19 fields the page never reads, `buildDependencyGraph` | 46 | Sum `len(DependsOn)` instead |
| Three checks that `doctor` does too | 37 | `doctor` must report an empty status first |
| Helpers written twice in the page scripts | 37 | Run both heavy lanes |
| Guards that serve only test stubs | 30 | Keep the null checks for rows that are not drawn |
| Status colours written four times | 29 | Unknown status stays last |
| Two functions and two style entries without a user | 19 | Move the comment above `timelineTabbableRequestIndex` |
| A 50 ms timer that never stops | 12 | Keep the `ResizeObserver` |
| Rollback for three output files (`restoreStaticSiteTargets`) | 110 | **Yes needed:** `kanban-board.md` promises "Replacing a snapshot is safe" |

**T9, Core action texts** (1,137 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| `roadmap.md`, `forensics.md` and their guides | 300 | Shorten in place, keep both commands and the notes block |
| Closing tables in 13 action files | 229 | Move rows that stand nowhere else first. Change the rule that asks for these tables |
| Passes of `cleanup.md` told by hand | 140 | Keep the headings and the three consent rules |
| `sample-archived-req.md` | 115 | Keep "Timestamps tell the story" in `work.md` |
| `kb-lessons-handoff.md` | 100 | Load it only when lessons are added |
| Inner workings in two command guides | 70 | Keep the secret-pattern list and the three warnings |
| Comments in the request field list | 50 | Keep the time and quoting rules |
| Crew files that say when they are loaded | 41 | Move the condition to the loader table first |
| `docs/standing-preferences.md` | 41 | Drop the README link |
| Review percentages | 30 | Keep Risk, Acceptance and the blocking findings |
| Check for `approach-directives` | 10 | Together with that crew file |
| Manual steps in the worktree reference | 9 | Keep the headings and "never --force" |
| Pointers to steps that are gone | 2 | Refer to headings by name |

**T10, Toolbox** (717 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| `inspect.md` and its guide | 200 | Shorten in place. It must stay read-only, so do not fold it into `commit` |
| Design rules copied into `ui-review.md` | 100 | Load `ui-design.md`. Keep Step 2 item 4 |
| Dry run and own commit in `architecture.go` | 86 | Keep the exclusive folder claim |
| Closing tables in six actions | 68 | Move about 7 unique rows first |
| `stray-check.md`, moved into `tidy-repo` | 135 | **Yes needed:** one command goes. Keep the table and every deletion rule |
| One command for `folder-structure`, `tidy-repo` and `stray-check` | 77 | **Yes needed:** same decision as the row above |
| Four old SVG previews and oversized pictures | 38 | Accept WebP one release earlier |
| `ideation-adhd` in `install` | 4 | Also in both help menus |
| Lab diary in `narration-voices.md` | 3 | Keep three sentences on the choice |
| Image command text in `ai-report-reference.md` | 3 | Keep the opt-in variable and its warning |
| Internal rules in `ai-report-guide.md` | 2 | Keep the headings others link to |
| Unused field `unavailable` in `audit_churn.go` | 1 | Leave the copy detection as it is |

**T11, Package and cleanup** (846 lines)

| Cut | Lines | Keep, or do first |
| --- | --- | --- |
| Four maintainer notes (`prime-` and `lessons-` files under `skills/do-work/tools/`) | 415 | Keep them in the repo, add `export-ignore` lines |
| `cleanup` moves any folder named `do-work` into the queue (`planLegacyContexts`) | 36 | Report the folder, never move it |
| `cleanup --metadata-repairs` | 395 | **Yes needed:** the owner asked for repairs on 2026-12-07, and nobody has run it. A hand edit with the evidence in the commit does the same |

## Proposed direction

- T1 and T3 first: they touch few texts. In T2, change the texts that name a launcher before the launcher goes.
- Do the large removals of the other suggestion first where they meet: the interview tool and the memory engine for T7,
  the board copies of CLI commands for T8.
- When a shell test proves a race, a link refusal or a byte-exact update, point it at the direct command. Do not drop it.
- A row that turns out to need more than its last column says is a refusal, not a bigger ticket.

## Acceptance check

- `go build ./...` passes in both modules, and the suite's gate is green after each ticket.
- `_dev/tests/shipped-package-reference-contract.sh` finds no dead link.
- An update from the previous release works in a scratch project, and `just do-work-cleanup` still runs there.
- Unchanged: what `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb` and the board views do for the user.

## Out of scope

- The large unused features, the shipped tests, the recovery guess and the open-questions bug. They are separate
  suggestions of the same date.
- Features with an open owner decision: the Testing page, report feedback, the heavy-test planner, `dream`,
  `deep-explore`, `periodic-check`, `tutorial`, `slop-check` and the timing records.
