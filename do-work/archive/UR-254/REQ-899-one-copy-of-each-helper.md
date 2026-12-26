---
id: REQ-899
title: '[impact-negligible] Keep one copy of each small helper in the CLI'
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
claimed_at: 2026-12-26T20:04:29Z
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T20:04:30Z
  basis:
    - Route A
    - 30-file write set
    - 7 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T20:04:30Z
builder_handback_at: 2026-12-26T20:45:35Z
integration_at: 2026-12-26T20:45:35Z
review_at: 2026-12-26T20:54:26Z
remediation_at: 2026-12-26T20:54:26Z
re_review_at: 2026-12-26T20:58:10Z
commit: 98fbbb831a384e85f45370a00a7add268b691cd8
heavy_verified_at: 2026-12-26T21:09:51Z
heavy_verified_revision: 4407d15a0b1986cc833a97aa9e6241fda915de80
completed_at: 2026-12-26T21:10:12Z
release_at: 2026-12-26T21:10:12Z
---
# Keep one copy of each small helper in the CLI
## What
An audit found 7 small leftovers of one kind: helpers written more than once. Cut each one as listed below.

## Why
Together about 311 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- Six small helpers with a second version (about 75 lines). Keep the stricter parent-folder version, and test Windows line ends. Notes: `cli-publication-state-10`.
- Option parsing by hand in eight handlers (about 70 lines). Refuse empty values, with a test for an empty `--diff-range`. Notes: `cli-publication-state-12`.
- The same in four gate functions (about 49 lines). Use the parser of `suiteinstall`. Notes: `cli-pipeline-10`.
- Several versions of "write a file whole" (about 46 lines). Leave `publishCandidate` as it is. Notes: `cli-transactions-install-7`.
- Safe publish, twice in `mutation.go` (about 35 lines). Run the whole package once. Notes: `cli-toolbox-rest-5`.
- Three id parsers, two snapshots, one call repeated 8 times (about 30 lines). Do not loosen what `retire` accepts. Notes: `cli-finalize-cleanup-7`.
- Report path rules in three files (about 6 lines). Keep the extra conditions of each caller. Notes: `cli-toolbox-reports-9`.

## Red-Green Proof
**RED prompt/case:** Two copies of the same helper, for example the safe publish in `mutation.go`

**Why RED now:** A fix must be made in each copy, and some copies already give different results.

**GREEN when:** Each helper has one definition, found by `git grep "^func <name>"`, and the tests of all calling packages pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The blocked-check runner in `blocked_probe_unix.go` is left out on purpose. Its separate version is a written decision, and v0.360.0 has just repaired it.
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
- **Finding:** T5, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T5, Helpers written more than once"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-899-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T5 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/atomicfile/atomic_file.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/atomicfile/atomic_file_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_deliverables.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_identity.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/record_id_test.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/request_writers.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_journal.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req499_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/finalization_gate.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/managedsection/managed_section.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/answer.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files_example.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/release.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requestmodel/visible_sections.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/append_section_entry_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_types_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/schemanormalization/schema_normalization_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/command_options.go` (new)
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/command_options_test.go` (new)
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/missing_directories.go` (new)
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/outside_text.go` (new)
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/install_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/mutation.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_audio_publish.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_generate.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image_process_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_index.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion.go` (modified)

**What was done:** The small helpers that existed several times in the command-line program now exist once: writing a file whole, publishing a report file, reading record numbers, reading command options, quoting outside text, listing missing folders and checking a commit hash. State commands now refuse a do-work subfolder that is a link.

## Decisions

- **D-01** An option given twice is now refused in the core helper commands, `replace-section` and `validate-manifest`. Before, the last value won. `install-suite` and `update-suite` keep the last value.
  - Value: a mistyped command stops instead of using one of two values.
  - Risk: a private script that repeats an option now gets a usage error. No recipe, script or guide in this repository does that.
- **D-02** State commands such as `claim` and `cancel` refuse a linked or non-folder parent with the existing code `TARGET-INSPECTION-FAILED`.
  - Value: a request can no longer be moved out of the repository through a link.
  - Risk: a project that links `do-work/archive` elsewhere gets a refusal. Before, the rollback failed there.
- **D-03** The two functions that add text to a section stay separate, because their blank lines differ and must stay. They share only the search, `requestmodel.FindSection`.
- **D-04** `ValidateOutsideText` also existed twice, word for word, beside the quoting helper. I merged it in the same row.
- **D-05** The usage texts are now the same everywhere: `unknown option X`, `X requires a value`, `X may be supplied only once`. No test compared the old texts.
- **D-06** The error text for a finalization target that is not a file is now `target is not a regular file` in both places.
- **D-07** A refused plan without a release no longer removes a payload folder that an older crash left behind. That folder is only removed by a plan that makes one.
- **D-08** No product rule changed: no cut removes something the rules promise.

## Discovered Tasks

- `optionValue` in `toolboxcommands/commands.go` still accepts an empty value in the form `--out ""`, but refuses `--out=`. impact-negligible → report only
- `doctor`, `cleanup`, `run-status`, `heavyverification` and `publication` still parse their options by hand. impact-negligible → report only
- The disk of this Mac became full during the run and the Mac restarted at about 22:38. After the restart 34 GB were free. I deleted only my own test files. impact-negligible → report only
- `lifecycletiming` still has its own loop that `requestmodel.FindSection` could replace. impact-negligible → report only

## Qualification

Passed. The typed check is satisfied. Its warnings about new files are wrong here: Go files of one package need no reference by name.

Each helper that the request names has one definition. Where two copies gave different results, the builder first wrote a test against the old code. Code without tests is 419 lines shorter.

Two behaviours changed on purpose:

- State commands such as `claim` and `cancel` refuse a linked folder inside `do-work` before they write. Before, `cancel` stopped halfway with `GIT-ROLLBACK-INCOMPLETE`. The coordinator compared the old and the new program in a project whose whole `do-work` folder is a link: both refuse it in the same way, so nobody loses a working setup.
- Most converted commands refuse an option that is given twice. `install-suite` and `update-suite` still take the last value, because the `just` recipe needs that.

The coordinator joined the branch with REQ-897, REQ-909 and REQ-920 in three files and kept the new option `--output-rows` in the shared parser. After the join `go vet` for the whole module and the tests of `corehelpers`, `sharedprimitives` and `resultmodel` passed.

## Remediation

Fix round 1 (claude-opus-5-6, high), merged as `98fbbb831`.

- F1: a command that took the last value of a repeated option before does so again, and a repeated flag is allowed. The four gate functions still refuse a repeated option, as before. One new test calls 14 commands with repeated options. It passes on the old code too.
- The fence around quoted text is found in one pass. 16,384 backticks need 0.19 MB instead of 142 MB.

An empty option value stays refused in every converted command, because the request asks for that. The coordinator read the whole change. No recipe, hook or guide passes an empty value.

## Testing

**Tests run:**
- `bash _dev/tests/maintainer-verify.sh` on `4407d15a0`, which holds this change: exit 0, 1165 command-line tests, 320 s
- Focused: `go build` and `go vet` in both modules, `go test -p 2` for the 16 changed packages and the 11 packages that call them, again for `corehelpers`, `sharedprimitives` and `resultmodel` after the join with `main`; `audit-lockins.sh`, `shipped-package-reference-contract.sh` (exit 0)
- `contract-regressions.sh` stopped twice only on the time limit of single files while the computer was busy. The repository gate above holds the green run.

**Result:** ✓ All passing

**Red-green validation:** `TestLinkedParentFolderIsRefusedBeforeAnyWrite`: ✗ `GIT-ROLLBACK-INCOMPLETE` on the old code → ✓ `TARGET-INSPECTION-FAILED` before any write.

**New tests added:** `TestLinkedParentFolderIsRefusedBeforeAnyWrite`, `TestUpdateTakesTheLastSkillRootAndRefusesAnEmptyOne`, `TestQualifyRefusesAnEmptyDiffRange`, `TestRetireIDsStayStrictAndSortByNumber`, a test that calls 14 commands with repeated options and also passes on the old code, and exact-byte tests for the quoted text with Windows line ends.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (high). Verdict: request changes. One blocking finding, accepted.

- F1: the shared option parser refuses an option that is given twice, also in about twelve commands that took the last value before, for example `show-commit-diff` and `validate-manifest`. The request does not ask for that, and the exit codes had to stay.

Not blocking, given to the builder: the code fence around quoted text grows one character at a time, so 16,384 backticks in a text need 142 MB.

Everything else is met. The reviewer ran the tests of all 16 changed packages and compared the old and the new program: file modes, the payload of an unfinished journal, publishing over an existing file, changes at the same time, linked folders and the strict numbers of `retire`.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `c3187d80942a62ada24023e79f2a116a8125a377`
- Target revision: `98fbbb831a384e85f45370a00a7add268b691cd8`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: _dev/experiments/REQ-921/compare_backends.py, _dev/experiments/REQ-921/speech-text.txt

## Heavy Verification Result

- **Target revision:** `98fbbb831a384e85f45370a00a7add268b691cd8`
- **Execution revision:** `4407d15a0b1986cc833a97aa9e6241fda915de80`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 76 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 291 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 41 s, disposition `executed`.
- `updater` — exit 0, not skipped, 52 s, disposition `executed`.
- `installer` — exit 0, not skipped, 55 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T20:04:30Z to 2026-12-26T20:45:38Z: 41m 08s total, 41m 08s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 41m 05s | 1 |
| handback-merge | 3s | 1 |

Slowest stage: builder-work / builder worktree build, 41m 05s, outcome success.
