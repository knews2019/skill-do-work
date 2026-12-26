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
dispatch_at: 2026-12-26T19:22:14Z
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
