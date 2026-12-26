---
id: REQ-894
title: '[impact-negligible] Remove the board copies of four CLI commands'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T18:34:47Z
route: A
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-26T18:36:01Z
  basis:
    - Route A
    - 12-file write set
    - 5 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T18:36:58Z
builder_handback_at: 2026-12-26T18:42:52Z
integration_at: 2026-12-26T18:42:53Z
review_at: 2026-12-26T18:48:05Z
remediation_at: 2026-12-26T18:48:05Z
re_review_at: 2026-12-26T18:51:36Z
commit: 26c7514e8b6b7285a130836151eae69056e2f1f2
heavy_verified_at: 2026-12-26T19:52:50Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:38Z
release_at: 2026-12-26T19:53:38Z
---
# Remove the board copies of four CLI commands
## What
`next-req`, `next-version`, `now` and `frontmatter` exist in the board program and in the CLI. Remove the board copies.

## Why
No shipped action, recipe or project calls them. Two copies of the same rules can drift.

## Detailed Requirements
- Remove the four commands and their tests in `skills/do-work-board/tools/queue-kanban/` (`allocate.go`, `release.go`, `frontmatter_cli.go`, `main.go`).
- Keep `readRetiredRecords`, `readCurrentVersion`, `readChangelogEntries`, `compareSemanticVersions` and `request-commits`. Rewrite the two retired-id tests to check `readRetiredRecords` directly.
- Point the three suite tests that call `next-req` to the CLI: `capture_files_test.go`, `_dev/tests/archive-consumer-behavior.py` and the text check in `staged-skills-contract.sh`.
- Texts that name `queue-kanban now` name `do-work-cli now`.
- Remove or move the rules for these commands in `docs/product-requirements/kanban-board.md`, and fix the link to them in `core-cli.md`.

## Red-Green Proof
**RED prompt/case:** `queue-kanban next-req --help` and the three others

**Why RED now:** The board program accepts them.

**GREEN when:** The board program refuses all four as unknown commands. `git grep -n "queue-kanban next-req" -- skills _dev docs/product-requirements` finds nothing, and the board tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. A trial deletion built and the remaining release, version and changelog tests passed. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C6, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Board copies of CLI commands | 1,143 | Four commands exist in two programs"
- **Verdict:** Accept
- **Evidence:** v0.360.0: `allocate.go`, `release.go` and `frontmatter_cli.go` are unchanged in size.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-894-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C6 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*

## Implementation Summary

**Files changed:**
- `_dev/primes/prime-kanban-board.md` (modified)
- `_dev/tests/archive-consumer-behavior.py` (modified)
- `_dev/tests/archive-consumer-walkthrough.md` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `docs/product-requirements/kanban-board.md` (modified)
- `skills/do-work-board/tools/queue-kanban/allocate.go` (deleted)
- `skills/do-work-board/tools/queue-kanban/allocate_test.go` (deleted)
- `skills/do-work-board/tools/queue-kanban/atomic_write_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/frontmatter_cli.go` (deleted)
- `skills/do-work-board/tools/queue-kanban/frontmatter_cli_test.go` (deleted)
- `skills/do-work-board/tools/queue-kanban/main.go` (modified)
- `skills/do-work-board/tools/queue-kanban/model.go` (modified)
- `skills/do-work-board/tools/queue-kanban/model_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modified)
- `skills/do-work-board/tools/queue-kanban/release.go` (modified)
- `skills/do-work-board/tools/queue-kanban/release_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/retired_records.go` (modified)
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/timestamp.go` (deleted)
- `skills/do-work-board/tools/queue-kanban/timestamp_test.go` (modified)
- `skills/do-work/actions/capture.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/docs/prescribed-shell-primitives.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files_test.go` (modified)

**What was done:** Removed next-req, next-version, now and frontmatter from the board program with their helpers and tests. The number and link protections are now proven on the capture command that is really used, and the product rules, primes and texts name the remaining commands.

## Decisions

- D-01: The CLI cannot print or reserve a number. The archive test now proves the same rule another way: `capture-files --dry-run` refuses the retired number 990 and accepts 991.
- D-02: Moved proofs.
  - Number race: `TestConcurrentCapturesOfOneNumberPublishExactlyOne`
  - Linked marker folder: `TestCaptureRefusesSymlinkedReservationDirectory`
  - `do-work/` linked outside the project: the existing `TestBuildCapturePlanRefusesUnsafeBootstrapTopology` already covers it
  - Atomic replace and symlink refusal: two new tests in `atomic_write_test.go`, because the Testing view still uses that writer
- D-03: Removed the `caveman`, `maintenance`, `tdd` and `kb_status` rows and `hasSchemaFieldContract` from `model.go`. Only `frontmatter get --normalize` reached them. The audit notes name them too.
- D-04: The rule "writes project files in exactly three places" is now "Only the Testing view writes project files". Its heading link changed, and both primes point to the new one.
- D-05: Dated lessons, decision records and the knowledge base still name the old commands. I left them as history.
- D-06: `next-version` has no one-to-one CLI command. The CLI `release` command writes versions from a manifest.
  - Value: one owner for version writes.
  - Risk: a person who typed `next-version` by hand must now edit the version line or use `release`. A revert of this commit brings it back.

## Qualification

Passed. The typed check is satisfied on `f49b5ba72..a06200b18`. The four commands, their helpers and their tests are gone. The tests for the number race, the refused link and the atomic write moved to the code that stays. The rest of the board code did not change.

## Remediation

Round 1, one blocking finding, repaired.

- F1: the proofs that a version file is replaced as a whole and that a linked file is refused had stayed with the board. `do-work-cli release` now has both: `TestReleaseReplacesVersionFileWhole` and `TestReleaseRefusesSymlinkedVersionFile` in `internal/publication/release_test.go`. The command already behaved correctly, so no program code changed.
- The builder broke the behaviour in a private copy, and each test failed there.
- Also removed: an old lesson that told the core to pass `--version-file` to the deleted board command.
- Merged as `26c7514e8`. The coordinator read the change against the finding and ran both tests on `main`. No second reviewer, because only tests were added.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `go test ./...` in the board module, `internal/publication` and `internal/finalization` in the CLI (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `queue-kanban next-req --help`, `next-version`, `now` and `frontmatter`: ✗ each answered → ✓ each ends with 2 and the list of the commands that are left. The two moved release tests fail when the file is written in place or the check for links is switched off.

**New tests added:** `TestReleaseReplacesVersionFileWhole` and `TestReleaseRefusesSymlinkedVersionFile`, which keep what the deleted board tests proved.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

BLOCKING:
- F1 (impact-rule-change) `queue-kanban/atomic_write_test.go:52,78`: the proofs that a version file is swapped in whole and that a linked file is refused stayed with the board writer. The command that stays, `do-work-cli release`, has no such test. The request says to move these proofs to the direct command. Coordinator: checked and accepted. `release_test.go` stops at the plan, and no test in the package covers a linked target of a replace.
NOT BLOCKING: `lessons-do-kanban.md:64` still tells the core to pass `--version-file` to the removed board command.
Everything else met: the four commands answer "unknown subcommand" with exit 2, both modules build, the board package and `internal/publication` pass, and the installed-project archive test passes. RISK: Medium. ACCEPTANCE: Fail, because of F1.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `f49b5ba72cdb5da201e6a3347a14eba9276526e4`
- Target revision: `26c7514e8b6b7285a130836151eae69056e2f1f2`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: .gitattributes
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: .gitattributes

## Heavy Verification Result

- **Target revision:** `26c7514e8b6b7285a130836151eae69056e2f1f2`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:36:58Z to 2026-12-26T18:42:54Z: 5m 56s total, 5m 56s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 5m 55s | 1 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 5m 55s, outcome success.
