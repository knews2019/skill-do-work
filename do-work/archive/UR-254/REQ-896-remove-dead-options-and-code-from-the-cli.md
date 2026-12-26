---
id: REQ-896
title: '[impact-negligible] Remove options and code that nothing uses from the CLI'
status: completed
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
builder_handback_at: 2026-12-26T19:39:49Z
integration_at: 2026-12-26T19:39:49Z
review_at: 2026-12-26T19:47:18Z
remediation_at: 2026-12-26T19:47:18Z
re_review_at: 2026-12-26T19:50:37Z
commit: 42f7f6d07795ccb78b9ec8119458f523d3c243d0
heavy_verified_at: 2026-12-26T20:59:04Z
heavy_verified_revision: eda52821bc394c0e1979649fecb869757d1cb60f
completed_at: 2026-12-26T20:59:29Z
release_at: 2026-12-26T20:59:29Z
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
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T1 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `_dev/lessons/background-worker-self-bounds.md` (modified)
- `_dev/tests/prescribed-shell-cases/capture-screenshot.sh` (deleted)
- `docs/product-requirements/core-cli.md` (modified)
- `docs/product-requirements/suite-releases.md` (modified)
- `justfile` (modified)
- `skills/do-work-board/justfile.template` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/docs/command-line-guide.md` (modified)
- `skills/do-work/docs/prescribed-shell-primitives.md` (modified)
- `skills/do-work/tools/do-work-cli/cmd/do-work-cli/gate_evidence_integration_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/archivefetch/archive_fetch.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/archivefetch/archive_fetch_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/archive_collision_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/publication.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/publication_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_scan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/recovery_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/blocked_probe.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/blocked_probe_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_targets.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/schemanormalization/schema_normalization.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/schemanormalization/schema_normalization_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/install_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/update_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/update_transaction_test.go` (modified)
- `skills/do-work/tools/prime-do-work-update.md` (modified)

**What was done:** All eight rows are cut, one commit each: two commands without a caller, the comparison of three manifest types in the release guard, the second commit of complete --commit, 24 record fields that nothing reads, three dead functions, own copies of standard helpers, a needless copy of the board template, and the exception for gate log commits. About 670 lines without tests are gone. The coordinator joined the branch with main in the record model, where REQ-893 had removed a field.

## Decisions

- D-01: Removed `PreferredField` too. The row's audit note lists it with the other two, and only tests used it.
- D-02: Left the audit's "small bits" (`_ = gitDirectory`, the nil error of `sectionLines`), the singular `finalization` result field, the `discoverRepository` variables and `fallbackDash`. The row text does not name them.
- D-03: Kept the `complete` command and did not make `--commit` refuse without a hash. The recipe comment and the guide point to `record-commit-hash`.
  Value: no behavior change beyond what the REQ asks.
  Risk: `complete --commit` without `--implementation-hash` now archives a request with no `commit:` line until someone runs `record-commit-hash`.
- D-04: A dependency-only edit in a shipped `package.json`, `Cargo.toml` or `pyproject.toml` now counts as release metadata.
  Value: 88 fewer lines that no repository could reach.
  Risk: if a suite module ever ships such a file, a dependency change is refused as "not a release". It is a visible refusal, not a wrong release.
- D-05: After a green gate, any later commit now invalidates the record when no implementation hash is given, also an empty one. I kept the state name `invalidated_by_non_gate_log_commit`, so consumers of the value see no rename, although "non gate log" no longer says much.
- D-06: Reworded the alias rule in `core-cli.md`. The program no longer resolves `batch_name`, `spec_hint` or `suggested-spec` into the typed record. Nothing read those two fields; the actions still read the old names from the file.
- D-07: The screenshot race and link-refusal tests went with the command. There is no direct command to move them to: `capture-files` publishes screenshots and has its own tests.
- D-08: Also updated the repository `justfile`, so it matches the template.

## Discovered Tasks

- `internal/requeststate` still has its own `requestPathFor`, a fourth copy of the record path. `RequestFile.RepositoryPath` could replace it. impact-negligible → report only
- `sectionLines` in `internal/corehelpers/checks.go` always returns a nil error that three callers check. impact-negligible → report only
- A successful `complete` still prints `next: do-work-cli complete REQ-NNN`, which would be refused if run again. impact-negligible → report only

## Qualification

Passed. The typed check is satisfied. All eight rows are cut and the names in the RED case are gone from the Go code. `blocked-archive-collision` stays, `advance` sets that hold itself. The requirement texts, the command guide and the recipe changed together with the code.

The builder recorded two changes that a user could meet: `complete --commit` without a hash writes no `commit:` line (the recipe and the guide point to `record-commit-hash`), and a saved green gate is no longer valid after a later commit when no implementation hash is given. Both follow from the rows as written.

The coordinator read the text changes and the changes in the gate evidence, state and release guard code, and joined the branch with `main`. After the join, both modules vet clean, and the tests of all touched CLI packages, `audit-lockins.sh` and `shipped-package-reference-contract.sh` passed.

## Remediation

**Fix round 1:** both blocking findings of the review are repaired, and the comment that was not blocking too.

- F1: the product rule now says that the record normalizes the fields a program reads. Every other field is there as raw evidence. The test has a matching name and also proves the raw part.
- F2: the capture race test gives every one of the eight captures its own screenshot. It proves that the published file holds exactly the bytes of the winner and that no source file changed.
- The comment at the `do-work-complete` recipe now points to the command line guide.

**Merge:** `de5fa7a55..42f7f6d07`, branch commit `d28451ebd`.

**Checks:** the builder broke the asset bytes on purpose and the race test failed. The coordinator read the whole diff and compared the new rule with the code: `heavy_verified_revision` is not in the record any more, `assigned_to` and `commit` are trimmed. The change touches texts and tests only, so the coordinator did the fix check.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `6d40e97ae`, which contains the last merge of this request: exit 0, 486 s. An earlier run on `8fdf301cf` stopped only on the time limit of two test files (43 s and 40 s of 30 s, busy machine).
- Focused: `go build` and `go vet` in both modules, `go test -p 2` for all touched CLI packages, again after the join with `main`; `audit-lockins.sh`, `shipped-package-reference-contract.sh`, `prescribed-shell-canonicalization.sh` (exit 0)
- Update rehearsal by the builder in a scratch project: 0.365.0 installed, updated to this branch, `just do-work-cleanup` ran

**Result:** ✓ All passing

**Red-green validation:** `git grep -n -e applyCommitMetadata -e handleArchiveCollision -e preferredScalar -e extractManagedSection -- "skills/**/*.go"`: ✗ all four found → ✓ none.

**New tests added:** none. `TestConcurrentCapturesOfOneNumberPublishExactlyOne` now also proves that the published screenshot holds exactly the bytes of the winner; the builder broke the bytes on purpose and it failed. Tests of removed code went away with it, and the test for an old request with a retired field stays.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Two blocking findings, both accepted.

- F1: a product rule still promises a normalized value and evidence for every field of a request. The typed record holds only the fields that a program reads now. The test that the rule names no longer compares with the full list.
- F2: the deleted screenshot test proved that after a race the file holds exactly the bytes of the winner. No test proves that for `capture-files`, although the request asks to move such a proof.

Not blocking, given to the builder with the repair: the comment at the recipe names a command that does not exist in a normal shell.

All eight cuts are right. The reviewer ran the tests of all 17 touched packages with the heavy part, completed a request in a scratch project, followed the guide to add a commit hash, and updated a scratch project from 0.365.0.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `07a7ddff4490356e8c9aa107e9e9bfb6b0d9e431`
- Target revision: `42f7f6d07795ccb78b9ec8119458f523d3c243d0`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921, justfile
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921, justfile
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921, justfile
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921, justfile
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921, justfile
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-920, do-work/.req-reservations/REQ-921, justfile

## Heavy Verification Result

- **Target revision:** `42f7f6d07795ccb78b9ec8119458f523d3c243d0`
- **Execution revision:** `eda52821bc394c0e1979649fecb869757d1cb60f`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 74 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 330 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 33 s, disposition `executed`.
- `updater` — exit 0, not skipped, 34 s, disposition `executed`.
- `installer` — exit 0, not skipped, 43 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:22:14Z to 2026-12-26T19:39:52Z: 17m 38s total, 17m 38s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 17m 35s | 1 |
| handback-merge | 3s | 1 |

Slowest stage: builder-work / builder worktree build, 17m 35s, outcome success.
