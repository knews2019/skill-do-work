---
id: REQ-895
title: '[impact-negligible] Shorten comments in the board code that retell old bugs'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:28:26Z
route: A
estimate:
  p50_active_minutes: 50
  confidence: medium
  calculated_at: 2026-12-26T19:28:27Z
  basis:
    - Route A
    - 40-file write set
    - 3 acceptance criteria
dispatch_at: 2026-12-26T19:28:27Z
builder_handback_at: 2026-12-26T19:47:50Z
integration_at: 2026-12-26T19:47:51Z
review_at: 2026-12-26T19:55:25Z
remediation_at: 2026-12-26T19:55:25Z
re_review_at: 2026-12-26T19:55:26Z
commit: 36566d6c3e189009a13e82f6c4d475456e482787
heavy_verified_at: 2026-12-26T20:59:03Z
heavy_verified_revision: eda52821bc394c0e1979649fecb869757d1cb60f
completed_at: 2026-12-26T20:59:27Z
release_at: 2026-12-26T20:59:27Z
---
# Shorten comments in the board code that retell old bugs
## What
The board code has more than 100 comment blocks of 8 lines or more. Many retell an old bug, an earlier version or a rejected idea. Keep the rule and the one trap, drop the story.

## Why
Comments are 29 percent of the Go files. The git log and the request records already hold the history.

## Detailed Requirements
- Read each block in `queue-kanban/*.go` and `web/*` and shorten it to what the code does now and the failure it prevents.
- **Do not use a fixed line limit.** Both reviewers found blocks with several rules that still bind, for example `classifyWorktreeLeftover` in `verify.go`, `buildCalendar` in `model.go`, and `board-timeline.js` 1973-2006. The notes list more.
- Do the same for the remarks about the old shell, Python and jq versions in the installer packages.
- Leave short "why" comments and the comments of regression tests alone.

## Red-Green Proof
**RED prompt/case:** The comment above `schemaFieldContract` in `model.go`

**Why RED now:** It says seven fields and stands above an unrelated group, while the table has 12 rows.

**GREEN when:** Only comment lines change: the code without comments is identical before and after, and the board tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Expect 400 to 700 lines together, not a target.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
The judgement per block is with the builder. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C7, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Long comments above the code | 615 | They retell old bugs. Keep the rule, drop the story"
- **Verdict:** Accept
- **Evidence:** The files are unchanged between v0.355.3 and v0.360.0.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-895-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C7 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*

## Implementation Summary

**Files changed:**
- `skills/do-work-board/tools/queue-kanban/activity.go` (modified)
- `skills/do-work-board/tools/queue-kanban/activity_correlation.go` (modified)
- `skills/do-work-board/tools/queue-kanban/citations.go` (modified)
- `skills/do-work-board/tools/queue-kanban/disk_space_unix.go` (modified)
- `skills/do-work-board/tools/queue-kanban/durations.go` (modified)
- `skills/do-work-board/tools/queue-kanban/filementions.go` (modified)
- `skills/do-work-board/tools/queue-kanban/frontmatter.go` (modified)
- `skills/do-work-board/tools/queue-kanban/generate.go` (modified)
- `skills/do-work-board/tools/queue-kanban/main.go` (modified)
- `skills/do-work-board/tools/queue-kanban/model.go` (modified)
- `skills/do-work-board/tools/queue-kanban/open_work.go` (modified)
- `skills/do-work-board/tools/queue-kanban/openbrowser.go` (modified)
- `skills/do-work-board/tools/queue-kanban/render.go` (modified)
- `skills/do-work-board/tools/queue-kanban/request_commits.go` (modified)
- `skills/do-work-board/tools/queue-kanban/serve.go` (modified)
- `skills/do-work-board/tools/queue-kanban/testing.go` (modified)
- `skills/do-work-board/tools/queue-kanban/testing_api.go` (modified)
- `skills/do-work-board/tools/queue-kanban/timeline.go` (modified)
- `skills/do-work-board/tools/queue-kanban/verify.go` (modified)
- `skills/do-work-board/tools/queue-kanban/walk.go` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-activity.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-calendar.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-cards.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-clipboard.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-controls.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-core.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-detail.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-durations.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-filters.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-timeline.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-user-request-summary.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board.css` (modified)
- `skills/do-work-board/tools/queue-kanban/web/template.html` (modified)
- `skills/do-work/tools/do-work-cli/internal/archivefetch/archive_fetch.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/managedsection/managed_section.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/settingshooks/settings_hooks.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/install_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/update_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suitemanifest/suite_manifest.go` (modified)

**What was done:** The long comments in the board code and in the installer packages say the current rule and the mistake it prevents. Old bugs, measurements and earlier versions are gone from them. 39 files, 1,065 lines less, only comments changed. The comment of schemaFieldContract stands above its type. Two builders worked on it: Terra stopped early, Opus finished.

## Decisions

- D-01: The result is about 1065 lines fewer, more than the 400 to 700 the request expected. The request calls that number an expectation, not a target, and the take-over list was longer than the audit's.
  Value: the comments show the current rules at once.
  Risk: a reader may miss an old reason. It stays in the git history, and each file group can be reverted alone.
- D-02: Measured contrast numbers in `board.css` became the rule they prove (3:1 or 4.5:1 floor). Tests and git hold the numbers.
- D-03: REQ numbers left the shortened blocks. Comments below 8 lines that name a REQ were not in the list and stay.

## Qualification

Passed. The typed check is satisfied. The coordinator compared all 39 changed files with an own tool, not the one of the builder: Go files as tokens with `go/scanner`, and JavaScript, CSS and HTML with a small comment remover that knows strings, templates and regular expressions. Without comments, each file is identical before and after.

All listed blocks of 8 lines or more were read. 212 such blocks with 2,879 lines became 111 with 1,253. The request expected 400 to 700 lines in total and calls that no target; the result is 1,065. The blocks that the request names (`classifyWorktreeLeftover`, `buildCalendar` and the one in `board-timeline.js`) keep their rules. No test file changed.

## Remediation

**Fix round 1:** the comment above the forecast says again that it includes requests that are reserved for a person. Two comments that claimed too much about effort are corrected.

**Merge:** `3764540aa..36566d6c3`, branch commit `dc8aefc30`.

**Checks:** the coordinator made this repair of three comments and compared the files without their comments: no code changed. The board package vets clean.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `6d40e97ae`, which contains the last merge of this request: exit 0, 486 s. An earlier run on `8fdf301cf` stopped only on the time limit of two test files (43 s and 40 s of 30 s, busy machine).
- Focused: `go build`, `go vet` and the board tests with JavaScript, the tests of the five installer packages, `audit-lockins.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** the comment of `schemaFieldContract`: ✗ stood above an unrelated group → ✓ stands above its type. All 39 changed files, and the three of the repair, compared without comments, by the builder and by the coordinator with different tools: identical.

**New tests added:** none, only comments changed.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (medium). Verdict: request changes. One blocking finding, accepted.

- F1: the shortened comment above the forecast in `timeline.go` lost a rule. The forecast includes requests that are reserved for a person, although the work loop skips them. A developer could copy the filter of the work loop and make the forecast too short.

Not blocking, repaired in the same commit: two comments said that the board never groups by effort. The Timeline takes its medians per effort.

The reviewer ran the board tests with JavaScript and the real browser (172.9 s, green), `gofmt` and `go vet`.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `8a75f327294434d975f30c659b372d95ae030bd0`
- Target revision: `36566d6c3e189009a13e82f6c4d475456e482787`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: do-work/calibration-log.tsv, justfile

## Heavy Verification Result

- **Target revision:** `36566d6c3e189009a13e82f6c4d475456e482787`
- **Execution revision:** `eda52821bc394c0e1979649fecb869757d1cb60f`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 74 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 330 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 33 s, disposition `executed`.
- `updater` — exit 0, not skipped, 34 s, disposition `executed`.
- `installer` — exit 0, not skipped, 43 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.
