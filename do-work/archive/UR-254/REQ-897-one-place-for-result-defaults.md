---
id: REQ-897
title: '[impact-negligible] Fill empty result fields and next-command hints in one place'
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
claimed_at: 2026-12-26T19:40:12Z
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T19:40:32Z
  basis:
    - Route A
    - 30-file write set
    - 7 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T19:40:32Z
builder_handback_at: 2026-12-26T20:00:24Z
integration_at: 2026-12-26T20:00:25Z
review_at: 2026-12-26T20:07:20Z
remediation_at: 2026-12-26T20:07:20Z
re_review_at: 2026-12-26T20:12:33Z
commit: 835645ed48272ad8a44f1646a1a0be1a5c06558d
heavy_verified_at: 2026-12-26T20:59:04Z
heavy_verified_revision: eda52821bc394c0e1979649fecb869757d1cb60f
completed_at: 2026-12-26T20:59:36Z
release_at: 2026-12-26T20:59:36Z
---
# Fill empty result fields and next-command hints in one place
## What
An audit found 7 small leftovers of one kind: result format. Cut each one as listed below.

## Why
Together about 295 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- 57 copies of "if the list is nil, make it empty" in `NormalizeResult` (about 146 lines). One helper with `reflect`, called last. Add a test that no list prints as null. Notes: `cli-pipeline-7`.
- The remaining nil-list blocks of the result struct (about 59 lines). Keep printing `rollback` in every result. Notes: `cross-architecture-7`.
- `findingSpecificCommands`, a made-up next command per finding (about 63 lines). Keep the real hints at their call sites. Notes: `cli-publication-state-14`.
- `next_just_recipe`, the next command stored twice (about 15 lines). Keep the `just:` hint and change `core-cli.md:65,80,85` too. Notes: `cli-pipeline-8`.
- JSON copy of the `audit-metrics` tables (about 10 lines). Rewrite the renamed-file test to check the printed table. Notes: `cli-toolbox-rest-9`.
- Findings that name the command that just ran (knowledge) (about 1 line). Keep the fixability field. Notes: `cli-knowledge-6`.
- Usage errors that name a command with the same error (toolbox) (about 1 line). The branch `agent-failure-evals` is merged, so this can go ahead. Notes: `cli-toolbox-rest-10`.
- Keep the `just:` hint in the text output. People read it. Only the stored second copy goes: build the hint from the next command in the renderer, in one place.

## Red-Green Proof
**RED prompt/case:** `grep -c "== nil" skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go`

**Why RED now:** It counts one hand-written check per list.

**GREEN when:** One helper fills the empty lists. A new test walks a full result and finds no list that prints as null. The text output is otherwise the same.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The usage texts moved to one map in v0.360.0. The default next command in `toolboxFinding` is still there.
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
- **Finding:** T3, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T3, Result format"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-897-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T3 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `docs/product-requirements/core-cli.md` (modified)
- `skills/do-work-toolbox/actions/maintainability-audit.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_runtime.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_runtime_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/transaction_findings_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_init.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_init_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_scan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_scan_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/dream_scan_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_targets.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_targets_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/runstatus/run_status_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/audit_churn.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/audit_inventory.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/audit_metrics.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/audit_metrics_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/folder_structure.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/narrate.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_audio_publish.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_preview.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_index.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_narration.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_organize.go` (modified)

**What was done:** One function fills every empty list in a result. The next-step hint is built when the text is printed, invented next steps are gone, and the unused JSON copy of the audit tables is gone.

## Decisions

- **D-01:** Kept `selection_summary` in every JSON result alongside `rollback` instead of omitting it.
  - **Value:** Preserves the documented JSON contract in `docs/product-requirements/core-cli.md` and matches the coordinator's allowed-difference list without breaking callers that read `result.SelectionSummary` as a value struct.
  - **Risk:** Every non-`next` JSON response continues to carry the zero `selection_summary` object (fully reversible in a dedicated REQ if desired).
- **D-02:** Added an `AUDIT-METRICS-TEXT-ONLY` refusal (`OutcomeRefused`, exit 1) when `audit-metrics` is invoked with `--format json`.
  - **Value:** Prevents an agent passing `--format json` from receiving an empty `outcome: "success"` with zero measurements and mistaking it for an empty repository.
  - **Risk:** Any script invoking `audit-metrics --format json` now gets exit 1 with an actionable text-format message instead of silent empty success; reversible by removing the 6-line check in `handleAuditMetrics`.
- **D-03:** Kept `VerificationArgv` in `knowledgeFinding` while removing default `NextArgv`.
  - **Value:** Rerunning `bkb-lint-structure` / `bkb-status` / `dream-scan` is the real verification step after a manual repair, and it preserves exact absolute/parent-relative target paths on every finding.
  - **Risk:** Scan findings still carry `verification_argv`; reversible in `knowledgeFinding` if verification commands are later trimmed.
- **D-04:** Derived `just:` hints for `bkb-init` directly from `NextArgv` (`just bkb-init --kb <path>`) instead of special-casing positional translation.
  - **Value:** One uniform mapping rule in `resultmodel.JustRecipeForArgv` with POSIX single-quoting, and `bkb-init *args` in `justfile.template` forwards `--kb <path>` directly to `parseBKBOptions`.
  - **Risk:** Text output for `BKB-NOT-FOUND` and `BKB-INIT-EXISTS` now prints `just: just bkb-init --kb <path>` instead of `just: just bkb-init <path>`; both run identically through `just`.
- **D-05:** Used `--dry-run` in `ai-report-organize`'s explicit `VerificationArgv` (`do-work-cli --format json ai-report-organize --dry-run`).
  - **Value:** Prevents a verification replay from mutating report folders unexpectedly while still verifying that dirty/failure blockers are cleared.
  - **Risk:** Negligible; `--dry-run` is a supported flag of `ai-report-organize`.

## Qualification

Passed. The typed check is satisfied. All seven rows are done. `grep -c "== nil"` on `result_model.go` went from 73 to 0.

The builder compared the text and JSON output of 11 commands before and after. Only the differences that the request names are left, plus one choice of the builder: `audit-metrics --format json` is refused with a message instead of giving an empty success.

The coordinator read the code changes and checked that each of the 22 recipe names in the text output exists in the board's `justfile` template and forwards its arguments. After the merge `go vet` and the tests of `resultmodel`, `nextselection` and `commandruntime` passed, and all Go files are formatted.

## Remediation

Fix round 1 (gemini-4-neon, high), merged as `835645ed4`. All three findings of the review are repaired:

- F1: an error in a global option prints no `just:` line any more, because the suggested command does not hold the user's own arguments. Pinned by `TestGlobalOptionFailurePrintsNoJustHintWhenCommandArgsWereDropped`.
- F2: the three `qualify` findings about a path show `git diff --name-status` and `git status --short` for that path again. Pinned by `TestQualifyPathMismatchFindingsCarryGitInspectionHints`.
- F3: the product rule, the prime and the lesson name the exception: `audit-metrics` prints text only.

New test `TestManagedJustRecipesMatchShippedTemplate` compares the 22 recipe names with the shipped template. The coordinator read the whole change and checked it.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `eda52821b`, which contains the last merge of this request: exit 0, 345 s.
- Focused: `go build` and `go vet` in both modules, `go test -p 2` for 13 CLI packages, `audit-lockins.sh`, `shipped-package-reference-contract.sh`, `contract-regressions.sh` (exit 0)
- Text and JSON of 11 commands compared before and after: only the differences that the request names, and the refusal of `audit-metrics --format json`

**Result:** ✓ All passing

**Red-green validation:** `grep -c "== nil" result_model.go`: ✗ 73 → ✓ 0.

**New tests added:** `TestNormalizeResultEncodesNoNilSliceAsNull`, which walks the full result and also covers a list that is added later, `TestJustRecipeForArgvAndTextRendering`, `TestToolboxUsageErrorDoesNotSuggestBrokenBareCommand`, and from the repair `TestGlobalOptionFailurePrintsNoJustHintWhenCommandArgsWereDropped`, `TestQualifyPathMismatchFindingsCarryGitInspectionHints` and `TestManagedJustRecipesMatchShippedTemplate`.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Three blocking findings, all accepted.

- F1: a wrong global option (`do-work-cli --bad bkb-init --kb kb2 --dry-run`) now suggests the bare recipe `just bkb-init`. The target and `--dry-run` are lost, so a person who pastes it could change something.
- F2: `QUALIFY-CLAIMED-PATH-MISSING` has no next step any more. The two old commands (`git diff --name-status` and `git status --short` for the path) showed the deleted file.
- F3: the product rule still promises the same result in text and JSON for every command, but `audit-metrics` refuses JSON now. Two maintainer texts still describe its typed data.

Not blocking: no test compares the 22 recipe names with the template; the reflection helper changes nested lists of the caller, which hurts nobody today; normalizing 25,000 findings takes 3.5 ms instead of 1.7 ms.

The reviewer compared 33 cases in text and JSON between the old and the new program. Every result keeps `rollback`, no list is null, and the audit tables are byte-identical. The refusal of JSON for `audit-metrics` is right, because nothing reads it.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `97b2439bab4ef9fbf422a6d9ff96f5800f2ff788`
- Target revision: `835645ed48272ad8a44f1646a1a0be1a5c06558d`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 5 changed paths, first: _dev/tests/contracts/probe-lanes.sh matched subtree _dev/tests
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 5 changed paths, first: _dev/tests/contracts/probe-lanes.sh matched subtree _dev/tests
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 69 changed paths, first: _dev/tests/contracts/probe-lanes.sh matched subtree _dev/tests
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 88 changed paths, first: _dev/tests/contracts/probe-lanes.sh matched subtree _dev/tests
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 72 changed paths, first: _dev/tests/contracts/probe-lanes.sh matched subtree _dev/tests
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 71 changed paths, first: README.md matched exact path README.md

## Heavy Verification Result

- **Target revision:** `835645ed48272ad8a44f1646a1a0be1a5c06558d`
- **Execution revision:** `eda52821bc394c0e1979649fecb869757d1cb60f`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 74 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 330 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 33 s, disposition `executed`.
- `updater` — exit 0, not skipped, 34 s, disposition `executed`.
- `installer` — exit 0, not skipped, 43 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:40:32Z to 2026-12-26T20:00:28Z: 19m 56s total, 19m 56s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 19m 53s | 1 |
| handback-merge | 3s | 1 |

Slowest stage: builder-work / builder worktree build, 19m 53s, outcome success.
