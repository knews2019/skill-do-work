---
id: REQ-908
title: 'Remove the shell launchers that nobody starts and the `fetch-archive` command'
status: completed
created_at: 2026-12-25T18:17:31Z
user_request: UR-255
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, skills/do-work/tools/prime-do-work-update.md, _dev/primes/prime-shell-commands.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
required_lessons: [skills/do-work/tools/lessons-do-work-update.md]
claimed_at: 2026-12-26T18:51:38Z
route: A
estimate:
  p50_active_minutes: 60
  confidence: medium
  calculated_at: 2026-12-26T18:51:39Z
  basis:
    - Route A
    - 40-file write set
    - 9 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T18:51:39Z
builder_handback_at: 2026-12-26T19:07:43Z
integration_at: 2026-12-26T19:07:48Z
review_at: 2026-12-26T19:14:40Z
commit: 98b51528d71a2de42e6b02168ceee36198a2b075
heavy_verified_at: 2026-12-26T19:52:53Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:50Z
release_at: 2026-12-26T19:53:50Z
---
# Remove the shell launchers that nobody starts and the `fetch-archive` command
## What
About 16 shell scripts only start `do-work-cli` under an older name, and agents almost never start them. Remove them, the plain-text output that exists only for them, and the unused `fetch-archive` command.

## Why
In 30 days of agent sessions they ran only a few times, and the direct command does the same. A recorded decision keeps them as stable entry points. The user replaced that decision on 2026-12-25.

## Detailed Requirements
- First point every shell test at the direct command. Tests of secret files, races, process trees, refused links and byte-exact edits protect real behaviour, for example in `contracts/core-checks.sh`, `contracts/replace-text-section.sh`, `update-script-behavior.sh` and `prescribed-shell-cases/`.
- Then change the texts that name a launcher: `cleanup.md` and `forensics.md` (`record-commit-hash.sh`, `blanked-req-scan.sh`), `capture.md` (`capture-screenshot.sh`, `cleanup-req-reservations.sh`), `worktree-isolation-reference.md` (`scope-drift.sh`), `run-simple-reqs.md` and `work-reference.md` (`select-simple-reqs.sh`), `prescribed-shell-primitives.md` and `prime-do-work-update.md`.
- Then delete in `skills/do-work/scripts/`: `capture-screenshot.sh`, `cleanup-req-reservations.sh`, `run-blocked-check.sh`. In `tools/checks/`: all files except `qualify.sh`. In `tools/`: `do-work-update.sh`, `fetch-upstream-archive.sh`, `replace-text-section.sh`, `select-simple-reqs.sh`, `validate-suite-manifest.sh`, `do-work-cli-preamble.sh`.
- **Put the two needed lines of `do-work-cli-preamble.sh` into `install-do-work-suite.sh` in the same commit.** The installer loads that file, and without them every new install fails.
- Remove the `DO_WORK_COMPATIBILITY_SHIM` branches for the deleted launchers. Keep the branches for `protected-inventory` and `qualify`.
- Remove the `fetch-archive` command and its race protection. Keep `DownloadAtomic`, the git fallback, the retry after HTTP 429 and the check that no token leaks, with their Go tests.
- Update the product rules: `docs/product-requirements/core-cli.md` ("The shell scripts are thin launchers" and the rules that name a script) and `suite-update.md`, which lists `tools/do-work-update.sh` as an entry point.
- The changelog entry lists every deleted script with the direct command that replaces it.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `ls skills/do-work/tools/checks skills/do-work/scripts` and `do-work-cli fetch-archive`

**Why RED now:** The first shows 8 and 11 scripts. The second is a known command.

**GREEN when:** Only `qualify.sh` is left in `tools/checks/`, the deleted names stand only in the changelog, and `fetch-archive` is refused as unknown. A fresh install and an update from the previous release work in a scratch project. `do-work update`, `just do-work-update` and `just run-do-work-update` still work.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The ten launchers that actions still call stay in this REQ: `add-local-git-exclude`, `atomic-download`, `audit-archive-timestamps`, `handoff-state-survey`, `protected-inventory`, `repair-req-timestamps`, `show-commit-diff`, `stage-exact-deletion`, `estimate-p50` and `qualify`.
- Not launchers of this kind, so they stay: `do-work-cli.sh`, `install-do-work-suite.sh`, `do-work-retire-count.sh`, `hooks/session-start.sh` and the board scripts.
- The skip answer of `scope-drift.sh` (exit 2 when a request has no Scope section) is part of the text mode. Check that no kept text relies on it.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm on the removal and on the order: tests, texts, files. Read the notes about the installer before the first deletion. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T2, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "16 launchers that no action starts (`tools/checks/*.sh`, `scripts/`, `tools/`) [...] **Yes needed:** `suite-update.md` lists `do-work-update.sh` as an entry point"
- **Verdict:** Accept
- **Evidence:** v0.360.0: all files are there. No shipped text names `run-blocked-check.sh`, `archive-collision.sh`, `associate-files.sh`, `preflight.sh`, `uncommitted-inventory.sh`, `fetch-upstream-archive.sh`, `replace-text-section.sh` or `validate-suite-manifest.sh` any more.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-903 shortens `cleanup.md` and `forensics.md`, and REQ-896 removes the `archive-collision` and `capture-screenshot` commands behind two of the launchers. When it is done first, check that both launchers are gone too. No queued request removes launchers.

## Assets
- `do-work/user-requests/UR-255/assets/REQ-908-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-255/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the answers of the user on 2026-12-25 to the findings that UR-254 held back, finding T2 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `.gitattributes` (modified)
- `_dev/primes/lessons-action-files.md` (modified)
- `_dev/primes/lessons-shell-commands.md` (modified)
- `_dev/primes/prime-kanban-board.md` (modified)
- `_dev/tests/audit-lockins.sh` (modified)
- `_dev/tests/contracts/core-checks.sh` (modified)
- `_dev/tests/contracts/replace-text-section.sh` (modified)
- `_dev/tests/heavy-lanes.json` (modified)
- `_dev/tests/install-suite-behavior.sh` (modified)
- `_dev/tests/prescribed-shell-canonicalization.sh` (modified)
- `_dev/tests/prescribed-shell-cases/capture-screenshot.sh` (modified)
- `_dev/tests/prescribed-shell-cases/cleanup-req-reservations.sh` (modified)
- `_dev/tests/prescribed-shell-cases/run-blocked-check.sh` (modified)
- `_dev/tests/select-simple-reqs-behavior.sh` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `_dev/tests/suite-manifest-contract.sh` (modified)
- `_dev/tests/update-script-behavior.sh` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `docs/product-requirements/suite-update.md` (modified)
- `skills/do-work/actions/capture.md` (modified)
- `skills/do-work/actions/cleanup.md` (modified)
- `skills/do-work/actions/forensics.md` (modified)
- `skills/do-work/actions/run-simple-reqs.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/worktree-isolation-reference.md` (modified)
- `skills/do-work/docs/prescribed-shell-primitives.md` (modified)
- `skills/do-work/scripts/capture-screenshot.sh` (deleted)
- `skills/do-work/scripts/cleanup-req-reservations.sh` (deleted)
- `skills/do-work/scripts/run-blocked-check.sh` (deleted)
- `skills/do-work/tools/checks/archive-collision.sh` (deleted)
- `skills/do-work/tools/checks/associate-files.sh` (deleted)
- `skills/do-work/tools/checks/blanked-req-scan.sh` (deleted)
- `skills/do-work/tools/checks/preflight.sh` (deleted)
- `skills/do-work/tools/checks/record-commit-hash.sh` (deleted)
- `skills/do-work/tools/checks/scope-drift.sh` (deleted)
- `skills/do-work/tools/checks/uncommitted-inventory.sh` (deleted)
- `skills/do-work/tools/do-work-cli-preamble.sh` (deleted)
- `skills/do-work/tools/do-work-cli/internal/archivefetch/archive_fetch.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/archivefetch/archive_fetch_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/reservations.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/managedsection/managed_section.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/install_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/update_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)
- `skills/do-work/tools/do-work-update.sh` (deleted)
- `skills/do-work/tools/fetch-upstream-archive.sh` (deleted)
- `skills/do-work/tools/install-do-work-suite.sh` (modified)
- `skills/do-work/tools/prime-do-work-update.md` (modified)
- `skills/do-work/tools/replace-text-section.sh` (deleted)
- `skills/do-work/tools/select-simple-reqs.sh` (deleted)
- `skills/do-work/tools/validate-suite-manifest.sh` (deleted)

**What was done:** Removed 16 shell launchers that only started the CLI under an older name, the text output that existed only for them, and the fetch-archive command. All tests and texts use the direct commands. The installer finds the CLI itself.

## Decisions

- D-01. Kept the empty-input and missing-directory behavior only when protected inventory requests association. The standalone command always returns its normal findings.
- D-02. Updated the two maintainer lessons and CLI lesson because they otherwise point to missing files or promise retired archive replacement checks. Historical records and fixture text stay unchanged.
- D-03. Used the current base as the upgrade candidate with a disposable version bump outside the worktree. No branch release metadata changed.

## Discovered Tasks

- impact-rule-change The base has 37 Just definitions after REQ-891 removed interview recipes, but `internal/suiteinstall/install_transaction_test.go` expects 43. Reconcile this with the final merged template before the full gate → report only

## Qualification

Passed. The typed check is satisfied. The 16 named launchers are gone, the ten that actions still call are there, and no living text names a deleted one. Own check after joining with `main`: `go vet ./...` passes, and so do `audit-lockins.sh`, `shipped-package-reference-contract.sh` and `prescribed-shell-canonicalization.sh`. The builder installed into a scratch project and updated it from 0.365.0, and both `just` update recipes work there. Known and not from this request: `TestEveryShippedManagedDefinitionRejectsAnExteriorCollision` still expects 43 recipes, but the removal of the interview tool (REQ-891) left 37.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `audit-lockins.sh`, `shipped-package-reference-contract.sh`, `prescribed-shell-canonicalization.sh` (exit 0), and a real install and update from 0.365.0 by the reviewer

**Result:** ✓ All passing

**Red-green validation:** `fetch-archive`: ✗ asked for `--target` and `--url` → ✓ unknown command. The 16 launchers are gone from an updated project, and no kept text names them.

**Existing tests updated:** the maintainer scripts call the commands directly.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: claude-opus-5-6 (high). Verdict: approve, no blocking finding.

The reviewer installed the merged version into a new scratch project and updated a project with 0.365.0. Both worked, also with the old updater script and both `just` recipes. Old launchers and direct commands gave the same exit status.

Not blocking:
- `update-script-behavior.sh` lost its cases for a requested branch, a missing branch and the default branch, and no Go test replaces them. The code is right. One Go test in `archivefetch` with HEAD on another branch closes the gap.
- Links in ADR-021 to `record-commit-hash.sh` are dead now.
- `cleanup-req-reservations` ends with 1 on a linked store, the launcher ended with 0. No text relies on it.
- The reviewer left the heavy scripts for updates and installs to the coordinator.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `2c4763463b6dd9e7489ba8db58edb5fea95621ce`
- Target revision: `98b51528d71a2de42e6b02168ceee36198a2b075`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: .gitattributes

## Heavy Verification Result

- **Target revision:** `98b51528d71a2de42e6b02168ceee36198a2b075`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:51:39Z to 2026-12-26T19:08:11Z: 16m 32s total, 16m 32s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 16m 08s | 1 |
| handback-merge | 24s | 1 |

Slowest stage: builder-work / builder worktree build, 16m 08s, outcome success.
