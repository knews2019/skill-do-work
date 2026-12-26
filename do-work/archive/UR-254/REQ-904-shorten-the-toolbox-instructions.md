---
id: REQ-904
title: '[impact-rule-change] Shorten toolbox instructions that repeat themselves'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:31:45Z
route: A
estimate:
  p50_active_minutes: 40
  confidence: medium
  calculated_at: 2026-12-26T19:31:46Z
  basis:
    - Route A
    - 20-file write set
    - 9 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T19:31:46Z
builder_handback_at: 2026-12-26T19:46:14Z
integration_at: 2026-12-26T19:46:15Z
review_at: 2026-12-26T19:52:23Z
remediation_at: 2026-12-26T19:52:24Z
re_review_at: 2026-12-26T19:56:12Z
commit: ef62ff341cbac3b575bc4668cbe56f7a225ce644
heavy_verified_at: 2026-12-26T20:59:05Z
heavy_verified_revision: eda52821bc394c0e1979649fecb869757d1cb60f
completed_at: 2026-12-26T20:59:32Z
release_at: 2026-12-26T20:59:32Z
---
# Shorten toolbox instructions that repeat themselves
## What
An audit found 9 small leftovers of one kind: toolbox. Cut each one as listed below.

## Why
Together about 467 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- `inspect.md` and its guide (about 200 lines). Shorten in place. It must stay read-only, so do not fold it into `commit`. Notes: `cross-overlap-14`.
- Design rules copied into `ui-review.md` (about 100 lines). Load `ui-design.md`. Keep Step 2 item 4. Notes: `toolbox-actions-10`.
- Dry run and own commit in `architecture.go` (about 86 lines). Keep the exclusive folder claim. Notes: `cli-toolbox-rest-4`.
- Closing tables in six actions (about 68 lines). Move about 7 unique rows first. Notes: `toolbox-actions-9`.
- `ideation-adhd` in `install` (about 4 lines). Also in both help menus. Notes: `toolbox-actions-13`.
- Lab diary in `narration-voices.md` (about 3 lines). Keep three sentences on the choice. Notes: `toolbox-docs-10`.
- Image command text in `ai-report-reference.md` (about 3 lines). Keep the opt-in variable and its warning. Notes: `toolbox-actions-12`.
- Internal rules in `ai-report-guide.md` (about 2 lines). Keep the headings others link to. Notes: `toolbox-docs-8`.
- Unused field `unavailable` in `audit_churn.go` (about 1 line). Leave the copy detection as it is. Notes: `cli-toolbox-rest-8`.

## Red-Green Proof
**RED prompt/case:** `wc -l skills/do-work-toolbox/actions/inspect.md skills/do-work-toolbox/actions/ui-review.md`

**Why RED now:** It prints 424 and 306.

**GREEN when:** Both are clearly shorter. `inspect` still changes nothing, `ui-review` still loads the design rules, and `_dev/tests/shipped-package-reference-contract.sh` finds no dead link.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The audit of 2026-08-11 marked many closing rows as KEEP because of a real incident. Move such a row into the step that it protects.
- The oversized gallery pictures are left out on purpose: new pictures would add more to the git history than they save.
- `stray-check` stays until the user decides about it.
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
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T10, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T10, Toolbox"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-904-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T10 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `docs/decisions/audits/2026-08-11-defensive-surface.md` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `skills/do-work-toolbox/SKILL.md` (modified)
- `skills/do-work-toolbox/actions/ai-report-reference.md` (modified)
- `skills/do-work-toolbox/actions/ai-report.md` (modified)
- `skills/do-work-toolbox/actions/architecture-report.md` (modified)
- `skills/do-work-toolbox/actions/completed-work-presentation-reference.md` (modified)
- `skills/do-work-toolbox/actions/help.md` (modified)
- `skills/do-work-toolbox/actions/inspect.md` (modified)
- `skills/do-work-toolbox/actions/install.md` (modified)
- `skills/do-work-toolbox/actions/maintainability-audit.md` (modified)
- `skills/do-work-toolbox/actions/prime.md` (modified)
- `skills/do-work-toolbox/actions/tidy-repo.md` (modified)
- `skills/do-work-toolbox/actions/ui-review.md` (modified)
- `skills/do-work-toolbox/actions/validate-feedback.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)
- `skills/do-work-toolbox/docs/inspect-guide.md` (modified)
- `skills/do-work-toolbox/docs/narration-voices.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/architecture.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/architecture_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/audit_churn.go` (modified)

**What was done:** All nine cuts are done, about 740 lines are gone. The report template and the closing lists of inspect, the design rules copied into ui-review, the closing tables of six actions, the install target for the ideation skill, and the notes about old voice tests. Rules that stood only in a closing table moved into the step they protect. publish-architecture-report has no dry run and no own commit any more. The coordinator joined the branch with main in the toolbox router.

## Decisions

- D-01: Keep the unique AI-look, redundant ARIA and CSS criteria in `ui-review.md`; the brief reserves core crew files for another builder. Value: preserves checks. Risk: a few extra lines remain until a coordinated move.
- D-02: Keep the compatibility-shim staging path and its existing shell fixture. It was not part of this request's dry-run and commit cut.
- D-03: Keep copy-aware churn, as the audit establishes that deleting it would undercount the suite's history.
- D-04: The maintainer gate and scratch upgrade remain unverified here; coordinator owns merged-tree validation. No release files were changed.

## Qualification

Passed. The typed check is satisfied. All nine rows of the request are cut, one commit each. `inspect` is still read-only: the rules for secret files (X is never read, XD only as a deletion) stay in the steps and in Rules. `ui-review` loads the core design rules and keeps Step 2 item 4. The exclusive claim of the report folder and its race test stay in `architecture.go`.

The builder lists four rules that moved into steps, and one group of design checks that stays in `ui-review.md`, because the core file belonged to REQ-903. The product requirement and the usage text changed together with the code.

The coordinator read the changes in the action texts and joined the branch with `main` in the toolbox router, where REQ-890 had changed the neighbouring line. After the join, `audit-lockins.sh`, `shipped-package-reference-contract.sh`, `defensive-surface-audit.sh`, `prescribed-shell-canonicalization.sh`, `go vet` and the architecture and audit tests passed.

## Remediation

**Fix round 1:** both blocking findings are repaired, and the small text findings too.

- F1: a published architecture report is in the JSON result again as a created file. The test checks the path after a name collision. It failed before the repair.
- F2: `audit_churn.go` is formatted.
- Texts: the image command defines its style, the pointers to removed headings are gone, the steps of `ui-review.md` run from 1 to 6, and the findings table has numbers.

**Merge:** `72a98444c..ef62ff341`, branch commit `2c7273ae0`.

**Checks:** builder: `go vet`, the `toolboxcommands` tests, `gofmt`, reference contract, audit lock-ins. The coordinator read the whole diff and had one wrongly changed sentence restored.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `6d40e97ae`, which contains the last merge of this request: exit 0, 486 s. An earlier run on `8fdf301cf` stopped only on the time limit of two test files (43 s and 40 s of 30 s, busy machine).
- Focused: `go vet ./...`, `go test -p 2 ./internal/toolboxcommands/ ./cmd/do-work-cli/`, `audit-lockins.sh`, `shipped-package-reference-contract.sh`, `defensive-surface-audit.sh`, `prescribed-shell-canonicalization.sh` (exit 0, the shell checks again after the join with `main`)

**Result:** ✓ All passing

**Red-green validation:** `wc -l inspect.md ui-review.md`: ✗ 424 and 306 → ✓ 262 and 210.

**New tests added:** none. `TestArchitecturePublishUsesFirstFreeNumericBundle` now also checks that the result names the published file; it failed before the repair. The test for two reports that claim the same folder stays.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: claude-opus-5-6 (high). Verdict: request changes. Two blocking findings, both accepted.

- F1: `architecture-report-preflight --publish` with JSON output does not name the published file any more. `architecture-report.md` calls it that way and tells the agent to use the path everywhere afterwards. After a name collision the agent would commit the older report.
- F2: `audit_churn.go` is not formatted by `gofmt`. The full gate checks that, so it would be red.

Not blocking, given to the builder with the repair: pointers to texts that are gone (`ai-report-reference.md`, `ai-report.md`, `ui-review.md`, `ui-review-guide.md`), an image command with an undefined variable, finding numbers without a number column, and "our listening test" for a result that a speech recognition model gave.

The reviewer found no safety rule without a home, ran the focused tests and the contract tests, compared the old and the new program, and checked that a race still leaves the folder occupied.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `4aa2d679f7d5922b7fffc6fef06380789a0b5cff`
- Target revision: `ef62ff341cbac3b575bc4668cbe56f7a225ce644`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile

## Heavy Verification Result

- **Target revision:** `ef62ff341cbac3b575bc4668cbe56f7a225ce644`
- **Execution revision:** `eda52821bc394c0e1979649fecb869757d1cb60f`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 74 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 330 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 33 s, disposition `executed`.
- `updater` — exit 0, not skipped, 34 s, disposition `executed`.
- `installer` — exit 0, not skipped, 43 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:31:46Z to 2026-12-26T19:46:18Z: 14m 32s total, 14m 32s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 14m 28s | 1 |
| handback-merge | 4s | 1 |

Slowest stage: builder-work / builder worktree build, 14m 28s, outcome success.
