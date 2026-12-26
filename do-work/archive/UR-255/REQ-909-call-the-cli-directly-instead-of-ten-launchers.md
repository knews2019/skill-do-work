---
id: REQ-909
title: 'Call `do-work-cli` directly instead of the last ten launchers'
status: completed
created_at: 2026-12-25T18:17:31Z
user_request: UR-255
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md, _dev/primes/prime-shell-commands.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
depends_on: [REQ-908]
claimed_at: 2026-12-26T20:04:30Z
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T20:04:31Z
  basis:
    - Route A
    - 30-file write set
    - 7 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T20:04:31Z
builder_handback_at: 2026-12-26T20:17:58Z
integration_at: 2026-12-26T20:18:36Z
review_at: 2026-12-26T20:41:35Z
commit: eda52821bc394c0e1979649fecb869757d1cb60f
heavy_verified_at: 2026-12-26T20:59:06Z
heavy_verified_revision: eda52821bc394c0e1979649fecb869757d1cb60f
completed_at: 2026-12-26T20:59:40Z
release_at: 2026-12-26T20:59:40Z
---
# Call `do-work-cli` directly instead of the last ten launchers
## What
Ten launchers are still named in action files. They only translate arguments for `do-work-cli`. Let the actions call the command directly, then delete the ten scripts and the hidden text mode.

## Why
Each launcher is a second way to say the same thing, and a hidden variable changes what two of them print.

## Detailed Requirements
- **First give `protected-inventory` and `qualify` a normal output option** that prints the rows `commit.md` and `inspect.md` read today. These rows keep secret files out of commits. The direct command prints other text without the hidden variable.
- Then change every caller, for example `commit.md`, `inspect.md`, `install.md`, `board.md`, `background-agents.md`, `work-reference.md`, `review-work.md`, `completed-work-presentation-reference.md`, `session-handoff.md`, `estimate-reference.md`, `verify-requests.md`, `capture.md` and the remedy text in the `verify.go` of the board.
- Rewrite `worktree-isolation-reference.md` to `qualify --request-path ... --diff-range <before>..<merge>`. No Go code reads `DO_WORK_DIFF_RANGE`, so a direct call with only that variable would check the wrong change without an error.
- Then delete the ten scripts, `DO_WORK_COMPATIBILITY_SHIM` and the paragraph that explains the difference between script and command.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `git grep -l DO_WORK_COMPATIBILITY_SHIM -- skills`

**Why RED now:** It lists launchers and Go files.

**GREEN when:** It lists nothing outside the changelog. A test with a file `.env` shows that `commit` still marks it as secret. A worktree run checks the merge range. `git grep` finds no text that names a deleted script.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- When one caller cannot change safely, keep its launcher and record why in `## Decisions`.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-908 (Remove the shell launchers that nobody starts and the `fetch-archive` command) first: the request asks for this order, because this one removes the rest of the same launchers and text mode.

## Builder Guidance
Firm on the order. The danger is a silent change, not an error message. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.
- `_dev/primes/lessons-shell-commands.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T2, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "Ten launchers still in use that only translate arguments | 59 | Last. Give `protected-inventory` a normal output option first"
- **Verdict:** Accept
- **Evidence:** v0.360.0: `git grep` finds each of the ten names in at least one action file.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** No other queued request removes launchers.

## Assets
- `do-work/user-requests/UR-255/assets/REQ-909-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-255/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the answers of the user on 2026-12-25 to the findings that UR-254 held back, finding T2 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `_dev/tests/audit-lockins.sh` (modified)
- `_dev/tests/contracts/core-checks.sh` (modified)
- `_dev/tests/fixture-repo.sh` (modified)
- `_dev/tests/p50-estimator-determinism.sh` (modified)
- `_dev/tests/prescribed-shell-canonicalization.sh` (modified)
- `_dev/tests/prescribed-shell-case-count.sh` (modified)
- `_dev/tests/prescribed-shell-cases/add-local-git-exclude.sh` (modified)
- `_dev/tests/prescribed-shell-cases/architecture-report-preflight.sh` (modified)
- `_dev/tests/prescribed-shell-cases/atomic-download.sh` (modified)
- `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` (modified)
- `_dev/tests/prescribed-shell-cases/protected-inventory.sh` (modified)
- `_dev/tests/prescribed-shell-cases/qualify.sh` (modified)
- `_dev/tests/prescribed-shell-cases/repair-req-timestamps.sh` (modified)
- `_dev/tests/prescribed-shell-cases/show-commit-diff.sh` (modified)
- `_dev/tests/prescribed-shell-cases/stage-exact-deletion.sh` (modified)
- `_dev/tests/prescribed-shell-harness.sh` (modified)
- `_dev/tests/session-start-hook-behavior.sh` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `skills/do-work-board/actions/board.md` (modified)
- `skills/do-work-board/tools/queue-kanban/verify.go` (modified)
- `skills/do-work-board/tools/queue-kanban/verify_test.go` (modified)
- `skills/do-work-toolbox/actions/completed-work-presentation-reference.md` (modified)
- `skills/do-work-toolbox/actions/inspect.md` (modified)
- `skills/do-work-toolbox/actions/install.md` (modified)
- `skills/do-work/actions/capture.md` (modified)
- `skills/do-work/actions/commit.md` (modified)
- `skills/do-work/actions/estimate-reference.md` (modified)
- `skills/do-work/actions/review-work.md` (modified)
- `skills/do-work/actions/session-handoff.md` (modified)
- `skills/do-work/actions/verify-requests.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/worktree-isolation-reference.md` (modified)
- `skills/do-work/crew-members/background-agents.md` (modified)
- `skills/do-work/docs/prescribed-shell-primitives.md` (modified)
- `skills/do-work/scripts/add-local-git-exclude.sh` (deleted)
- `skills/do-work/scripts/atomic-download.sh` (deleted)
- `skills/do-work/scripts/audit-archive-timestamps.sh` (deleted)
- `skills/do-work/scripts/handoff-state-survey.sh` (deleted)
- `skills/do-work/scripts/protected-inventory.sh` (deleted)
- `skills/do-work/scripts/repair-req-timestamps.sh` (deleted)
- `skills/do-work/scripts/show-commit-diff.sh` (deleted)
- `skills/do-work/scripts/stage-exact-deletion.sh` (deleted)
- `skills/do-work/tools/checks/qualify.sh` (deleted)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/architecture.go` (modified)
- `skills/do-work/tools/estimate-p50.sh` (deleted)

**What was done:** Removed the last ten launcher scripts. Every action, document and test now calls the command-line program directly. The row output that two launchers chose through a hidden environment variable is now the public option --output-rows.

## Decisions

D-01. Use the same `--output-rows` flag on both subcommands. The CLI already defaults to text, so callers can omit `--format text`. A global `--repo-root` must precede the subcommand.
Value: Commit and inspect keep their row format and existing direct calls keep their default output.
Risk: Personal scripts need to move to the named command options.

D-02. Leave historical material intact. The board test in `citations_test.go` explicitly freezes the complete records for REQ-042 and REQ-085. Neither executes a launcher.

D-03. Keep the existing install boundary. The installed updater replaces each managed directory and checks it against the archive. The suite-update requirements promise that behavior after confirmation. A change to ownership or backup policy would require a separate installer change and could not protect an update run by an older installed binary.
Value: The reviewed upstream tree is exactly what gets installed.
Risk: A custom file inside a managed module is discarded on confirmation. Keep personal files outside those four folders before updating.

D-04. The checkout reports 0.374.0, while the shared brief named 0.365.0. The draft uses the last release that still has the launchers on this branch. The coordinator should adjust the draft if another release lands first.

## Discovered Tasks

- impact-user-visible Confirmed suite updates discard a personal file placed beside managed scripts, including when a whole scripts folder disappears. Decide separately whether to support personal files inside managed modules. → report only

## Qualification

Passed. The typed check is satisfied. The ten launchers and the hidden environment variable are gone, and no live file names them. Old reports, decision records and the knowledge base still do, as history.

The two launchers with their own row output, `protected-inventory.sh` and `qualify.sh`, are replaced by the public option `--output-rows` on the same two commands. The builder compared the output, the error output and the exit status before and after, byte by byte.

The rules about protected files stay as they were: `commit` and `inspect` keep separate lists of protected paths, and a protected path never leaves its list during a run.

The coordinator read the whole change. It joined without a conflict with the repairs of REQ-897 and REQ-920.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `eda52821b`, which contains the last merge of this request: exit 0, 345 s.
- Focused: `go build` and `go vet` in both modules, `go test -p 2` for `corehelpers`, `commandruntime`, `doctor`, `toolboxcommands`, `cmd/do-work-cli` and the board, `prescribed-shell-canonicalization.sh`, `action-shell-blocks.sh`, `p50-estimator-determinism.sh`, `session-start-hook-behavior.sh`, `contracts/core-checks.sh`, `audit-lockins.sh`, `shipped-package-reference-contract.sh`, `staged-skills-contract.sh` with 101 shell cases (exit 0)
- All ten new calls run in projects with the skills under `skills/`, `.claude/skills/` and `.agents/skills/`
- Output, error output and exit status of the two row commands compared before and after: equal bytes

**Result:** ✓ All passing

**Red-green validation:** `git grep -l DO_WORK_COMPATIBILITY_SHIM -- skills`: ✗ 6 files → ✓ none.

**New tests added:** none. `TestProtectedInventoryRowsPreserveErrors` and the shell cases now test the program directly.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: claude-opus-5-6 (high). Verdict: approve. No blocking finding.

The reviewer ran the old launchers and the new calls side by side in a project with the skills under `.claude/skills/`. For the inventory of protected files the rows, the exit status, the error output and both lists of protected files were identical. This covered `.env`, names with a space, a quote or a line break, deleted secrets, a clean tree and a subfolder. An agent that forgets `--output-rows` still sees the protected files by name.

The update from the previous version removes all ten files, and no `justfile`, settings file or hook template ever called one of them.

Not blocking:

- `README.md` and one test comment still named the old launchers. The coordinator corrected both.
- The old launcher accepted `--repo-root` after the mode. The new call refuses that with exit 2, and both actions say to put it first.
- A remedy text of the board shows the placeholder `<skill-root>`.
- A file name with a line break is still split over two rows, as before.

In the reviewer's own run one unrelated part of `staged-skills-contract.sh` failed while the disk was full, and passed alone afterwards. The slow tests of the coordinator must show it green.

Risk: low.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `cba1d9464189e5bdb18920297991cb493f53c93f`
- Target revision: `eda52821bc394c0e1979649fecb869757d1cb60f`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml

## Heavy Verification Result

- **Target revision:** `eda52821bc394c0e1979649fecb869757d1cb60f`
- **Execution revision:** `eda52821bc394c0e1979649fecb869757d1cb60f`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 74 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 330 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 33 s, disposition `executed`.
- `updater` — exit 0, not skipped, 34 s, disposition `executed`.
- `installer` — exit 0, not skipped, 43 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T20:04:31Z to 2026-12-26T20:18:42Z: 14m 11s total, 14m 11s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 14m 04s | 1 |
| handback-merge | 7s | 1 |

Slowest stage: builder-work / builder worktree build, 14m 04s, outcome success.
