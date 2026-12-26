# Builder brief for REQ-896

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-896-remove-dead-options-and-code-from-the-cli`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-896-handback.md`
- Subject prefix of every commit: `[REQ-896] `
- Extra crew files to read: `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-896-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
Your base already has REQ-886, REQ-888, REQ-894, REQ-898, REQ-900, REQ-905, REQ-907 and REQ-908 merged, so parts of `internal/finalization`, `internal/publication`, `internal/cleanup` and `internal/suiteinstall` look different from the notes. A row that one of them has already done gets one line in the hand-back.
Do each row in its own commit, so one row can be reverted alone. A row that needs more than its text says is left out and recorded in `## Decisions`.
Before you delete a function, `git grep` its name in both Go modules, in `skills/`, `_dev/` and the `justfile` template, also as text in a string.
The recipe `do-work-complete`: after the change, follow the recipe and its guide yourself in a scratch repository and check that the commit hash ends up in the record.
The row about `_dev/gate-runs`: the coordinator runs the heavy lane afterwards. Do not run it.
REQ-901 (knowledge base setup) runs at the same time and changes `internal/knowledgecommands`. Stay out of that package.
Checks at the end: `go vet ./...` and `go build ./...` in both modules, the tests of each touched package, `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`. End every background command with `< /dev/null`, or a test that reads the terminal gets paused for ever.

---

# The request (copy of the working file)

---
id: REQ-896
title: '[impact-negligible] Remove options and code that nothing uses from the CLI'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:22:05Z
route: A
estimate:
  p50_active_minutes: 50
  confidence: medium
  calculated_at: 2026-12-26T19:22:14Z
  basis:
    - Route A
    - 30-file write set
    - 9 acceptance criteria
    - cross-route regression gates
---
# Remove options and code that nothing uses from the CLI
## What
An audit found 8 small leftovers of one kind: unused options and dead code in the CLI. Cut each one as listed below.

## Why
Together about 711 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- `capture-screenshot` and `archive-collision` commands (`corehelpers/publication.go`, `handleArchiveCollision`) (about 239 lines). Keep the status value `blocked-archive-collision`. Notes: `cli-publication-state-2`.
- Release guard that compares `package.json`, `Cargo.toml` and `pyproject.toml` versions (`finalization_release_guard.go`) (about 180 lines). Keep `currentImage` and `headReleaseImage`. Notes: `cli-finalize-cleanup-4`.
- `complete --commit` making a second commit (`applyCommitMetadata`, `RecordCommitHashOnly`) (about 87 lines). Point the `do-work-complete` recipe and guide to `record-commit-hash`. Notes: `cli-publication-state-11`.
- 24 record fields no program code reads, `preferredScalar`, `DependencySatisfied` (about 70 lines). Keep the `fieldContracts` entries. Notes: `cli-publication-state-13`.
- Three dead functions, own slice helpers, three copies of one path helper (about 68 lines). Keep the nil and empty check of `pathForSelection`. Notes: `cli-pipeline-9`.
- Temporary copy of the board template (`extractManagedSection`) (about 36 lines). The template must stay exactly one marked section. Notes: `cli-transactions-install-12`.
- Option that is set and never read, `archiveIsReadable` (about 30 lines). Two tests then use `archiveStreamReadable`. Notes: `cli-transactions-install-13`.
- Gate exception for `_dev/gate-runs` commits (about 1 line). Run the heavy lane once afterwards. Notes: `cli-pipeline-11`.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `git grep -n -e applyCommitMetadata -e handleArchiveCollision -e preferredScalar -e extractManagedSection -- "skills/**/*.go"`

**Why RED now:** It finds all four.

**GREEN when:** It finds none, `go build ./...` passes, and the remaining tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T1, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T1, Unused options and dead code in the CLI"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-896-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T1 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
