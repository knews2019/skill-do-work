---
id: REQ-900
title: '[impact-negligible] Check the suite manifest by comparing its four rows'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, skills/do-work/tools/prime-do-work-update.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
required_lessons: [skills/do-work/tools/lessons-do-work-update.md]
claimed_at: 2026-12-26T18:39:51Z
route: A
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-26T18:39:52Z
  basis:
    - Route A
    - 5-file write set
    - 3 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T18:39:52Z
builder_handback_at: 2026-12-26T18:46:28Z
integration_at: 2026-12-26T18:46:29Z
review_at: 2026-12-26T18:48:36Z
commit: 02f4ab32bbd7400a5b682c19f0cc10794e5f6f18
heavy_verified_at: 2026-12-26T19:52:51Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:42Z
release_at: 2026-12-26T19:53:42Z
---
# Check the suite manifest by comparing its four rows
## What
The suite manifest has exactly one legal content, but 13 separate checks read it. Compare its rows with the four known ones instead.

## Why
About 59 lines without tests, partly estimated. Each release that touches the manifest must satisfy 13 messages for a file that never changes in any other way.

## Detailed Requirements
- 13-check parser for a manifest with one legal content (about 59 lines). Do not depend on the row order. Notes: `cli-transactions-install-10`.

## Red-Green Proof
**RED prompt/case:** `TestMalformedSuitesAreRejectedWithTheirCurrentDiagnostic`

**Why RED now:** It pins 13 separate messages for a file that has one legal content.

**GREEN when:** A manifest with a missing, extra or changed row is still refused, and a manifest with the same rows in another order is accepted.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Keep `validateModuleTree`. An installed older version reads the manifest of a newer archive.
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
- **Finding:** T6, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T6, Installer"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-900-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T6 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `_dev/tests/suite-manifest-contract.sh` (modified)
- `_dev/tests/update-script-behavior.sh` (modified)
- `docs/product-requirements/suite-update.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/suitemanifest/suite_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suitemanifest/suite_manifest_test.go` (modified)

**What was done:** The suite manifest check now compares each row with the four allowed rows, in any order, instead of 13 separate checks. A missing, extra, repeated or changed row is still refused before any file is written.

## Decisions

- **D-01:** Kept the exact header diagnostic (`manifest header must be exactly: source<TAB>destination`) and empty-file diagnostic (`suite/modules.tsv is empty`) while replacing the per-row parser messages with `line %d is not a required suite module row: %q` and `line %d duplicates module %s`. This preserves existing header assertions in `internal/suiteinstall/suite_commands_test.go` and `_dev/tests/update-script-behavior.sh` without extra churn.
- **D-02:** Renamed `TestMalformedSuitesAreRejectedWithTheirCurrentDiagnostic` to `TestMalformedSuitesAreRejected` and updated its reference in `docs/product-requirements/suite-update.md` so the test name no longer claims to pin the removed shell-ported diagnostics.

## Qualification

Passed. The typed check is satisfied. One Go file and its test changed, plus the two shell tests and the product rule that quote its messages. `validateModuleTree` is unchanged, and the message for a wrong header is the same as before.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `go test -p 2 ./internal/suitemanifest ./internal/suiteinstall`, `suite-manifest-contract.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** the 13 malformed lists in `TestMalformedSuitesAreRejected` were refused before and after. Only the wording of six messages changed.

**New tests added:** none. The existing table keeps every refusal.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

NOT BLOCKING: the four rows repeat source and destination in key and value of the map. Both the old and the new version refuse a valid archive that is named by a relative path on this machine, so that is older than this change.
All requirements met. The reviewer ran the old and the new program on 24 row orders and nine broken manifests: every order passes, and no input that was refused before is accepted now. RISK: Low. ACCEPTANCE: Pass.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `9a1921b56ababd91fd642486609f22aadeb0362b`
- Target revision: `02f4ab32bbd7400a5b682c19f0cc10794e5f6f18`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 2 changed paths, first: _dev/tests/suite-manifest-contract.sh matched subtree _dev/tests
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 2 changed paths, first: _dev/tests/suite-manifest-contract.sh matched subtree _dev/tests
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 4 changed paths, first: _dev/tests/suite-manifest-contract.sh matched subtree _dev/tests
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 4 changed paths, first: _dev/tests/suite-manifest-contract.sh matched subtree _dev/tests
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 4 changed paths, first: _dev/tests/suite-manifest-contract.sh matched subtree _dev/tests
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 4 changed paths, first: _dev/tests/suite-manifest-contract.sh matched subtree _dev/tests

## Heavy Verification Result

- **Target revision:** `02f4ab32bbd7400a5b682c19f0cc10794e5f6f18`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:39:52Z to 2026-12-26T18:46:30Z: 6m 38s total, 6m 38s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 6m 36s | 1 |
| handback-merge | 2s | 1 |

Slowest stage: builder-work / builder worktree build, 6m 36s, outcome success.
