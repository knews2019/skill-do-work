---
id: REQ-902
title: '[impact-negligible] Remove unused fields, checks and page code from the board'
status: completed-with-issues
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
depends_on: [REQ-894]
claimed_at: 2026-12-26T18:46:32Z
route: A
estimate:
  p50_active_minutes: 50
  confidence: medium
  calculated_at: 2026-12-26T18:46:34Z
  basis:
    - Route A
    - 24-file write set
    - 9 acceptance criteria
    - browser evidence
    - cross-route regression gates
dispatch_at: 2026-12-26T18:46:41Z
builder_handback_at: 2026-12-26T19:27:05Z
integration_at: 2026-12-26T19:28:10Z
review_at: 2026-12-26T19:35:24Z
remediation_at: 2026-12-26T19:35:24Z
re_review_at: 2026-12-26T19:41:15Z
commit: a4980351b5522e50d1ef8d220d98b2be0a759b08
heavy_verified_at: 2026-12-26T20:14:25Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T20:14:49Z
release_at: 2026-12-26T20:14:49Z
---
# Remove unused fields, checks and page code from the board
## What
An audit found 9 small leftovers of one kind: board. Cut each one as listed below.

## Why
Together about 564 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- Release checks that only work in the suite repo (`appendReleaseFindings`) (about 226 lines). Write the small check in `_dev/tests` first. Notes: `board-go-5`.
- Ticket fields declared twice (`generate.go`, `model.go`) (about 128 lines). First a test that lists the allowed output fields, so no private path gets out. Notes: `board-go-6`.
- 19 fields the page never reads, `buildDependencyGraph` (about 46 lines). Sum `len(DependsOn)` instead. Notes: `board-go-9`.
- Three checks that `doctor` does too (about 37 lines). `doctor` must report an empty status first. Notes: `board-go-10`.
- Helpers written twice in the page scripts (about 37 lines). Run both heavy lanes. Notes: `board-web-8`.
- Guards that serve only test stubs (about 30 lines). Keep the null checks for rows that are not drawn. Notes: `board-web-7`.
- Status colours written four times (about 29 lines). Unknown status stays last. Notes: `board-web-4`.
- Two functions and two style entries without a user (about 19 lines). Move the comment above `timelineTabbableRequestIndex`. Notes: `board-web-9`.
- A 50 ms timer that never stops (about 12 lines). Keep the `ResizeObserver`. Notes: `board-web-5`.

## Red-Green Proof
**RED prompt/case:** `git grep -n -e buildDependencyGraph -e appendReleaseFindings -- skills/do-work-board`

**Why RED now:** It finds both.

**GREEN when:** It finds neither. A new test compares the fields that the board writes with a fixed list, and both heavy lanes pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Do the new field-list test first, so no private path gets into the page.
- The restore of old files after a failed board export stays until the user decides about it.
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-894 (Remove the board copies of four CLI commands) first: the request asks for this order, because both change the same files.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T8, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T8, Board"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-902-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T8 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `_dev/primes/prime-kanban-board.md` (modified)
- `_dev/tests/contracts/probe-lanes.sh` (modified)
- `_dev/tests/release-version-contract.sh` (new)
- `docs/decisions/records/adr-018-regrain-session-ownership-to-claim-anywhere-one-releaser.md` (modified)
- `docs/product-requirements/kanban-board.md` (modified)
- `skills/do-work-board/tools/queue-kanban/board_live_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/disk_space_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/durations_browser_probe_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/generate.go` (modified)
- `skills/do-work-board/tools/queue-kanban/generate_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_a_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_b_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_c_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_d_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/main.go` (modified)
- `skills/do-work-board/tools/queue-kanban/main_test.go` (new)
- `skills/do-work-board/tools/queue-kanban/model.go` (modified)
- `skills/do-work-board/tools/queue-kanban/model_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/payload_fields_test.go` (new)
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modified)
- `skills/do-work-board/tools/queue-kanban/release.go` (deleted)
- `skills/do-work-board/tools/queue-kanban/release_test.go` (deleted)
- `skills/do-work-board/tools/queue-kanban/retired_readers_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/serve_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/timeline_browser_probe_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/timestamp_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/verify.go` (modified)
- `skills/do-work-board/tools/queue-kanban/verify_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-activity.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-cards.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-controls.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-core.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-durations.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-filters.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-timeline.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-user-request-summary.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board.css` (modified)
- `skills/do-work/actions/forensics.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/worktree-isolation-reference.md` (modified)
- `skills/do-work/docs/forensics-guide.md` (modified)
- `skills/do-work/docs/work-guide.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_scan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/doctor/doctor_scan_test.go` (modified)

**What was done:** All nine rows are cut, one commit each. The ticket fields that the board writes out are declared once, and a test lists every allowed field, so no private path can get out. The release check that only this repository needs is a small script in _dev/tests. An empty status, a duplicate id, a stray request file and an unknown status are now reported by doctor alone, and the board page still warns about them. Page helpers and status colours exist once, guards that only served test stubs are gone, and the Timeline no longer runs a 50 ms timer.

## Decisions

- D-01: The new release script checks only that the version equals the newest changelog entry. The reviewers suggested this, and `do-work-cli` already refuses a reused or lower version.
- D-02: The forensics section is now "Queue Invariants (board-owned)", and the CLI test that reads the heading follows.
  Value: the name says what the check does now. Risk: an outside note that quotes the old heading is stale.
- D-03: 18 fields removed, not 19. `phaseBreakdown[].fieldName` is now read by the Triage view, so it stays.
- D-04: The parsing of `batch` and `related` went too, because only the payload used it. `CalendarEntry.TimeSource` and the projection `WindowSize` stay in the Go model, which still uses them.
- D-05: The Activity view uses the same window phrase as Recently done. With the 48 hour chip it now says "the last 48 hours", not "last 2 days".
  Value: one place writes the phrase. Risk: a visible wording change.
- D-06: `--shadow-card` stays. The audit called it unused, but the new views read it through `--view-shadow`.
- D-07: `queue-kanban verify` no longer reports duplicate ids, stray REQ files or unrecognized statuses. `do-work-cli doctor` reports them. The board page still warns about them.
  Value: one owner per check. Risk: somebody who used only `verify` as a gate now gets exit 0 for these three and must run `do-work forensics`.
- D-08: Without the 50 ms timer, a browser that has no `ResizeObserver` redraws the Timeline only when the window changes size, not when the detail drawer opens.
  Value: no timer that runs for the life of the tab. Risk: a very old browser can show a blank chart next to the drawer until the window is resized.
- D-09: `board-go-9` stayed after `board-go-6`, the order of the request.
- D-10: Files outside the request's list were changed where a cut made them wrong: `doctor` (required by the request), the forensics action and guide, two action references, the work guide, ADR-018 (a dated follow-up line), two primes and `_dev/tests`.

## Qualification

Passed. The typed check is satisfied. The old names are found nowhere in the board. The field list test came first and passed on the old code. The page data keeps its fields, 18 unread ones are gone, and one field that the Triage view reads by now stays. Both slow board lanes passed on the builder's branch. The Activity view now says "the last 48 hours" instead of "last 2 days", which is a small change of wording.

## Remediation

**Fix round 1:** all three findings are repaired.

- F1: `doctor` reports a status of only blanks like an empty one. The test failed before the repair.
- F2: warnings go into the page data without the path of the machine. The command line keeps the full paths. The path test has a second file with the same number now and failed before the repair.
- F3: the work guide, the forensics action and the product rule name the right command for each check. Two comments with an old count of categories are reworded.

**Merge:** `73f27dec4..a4980351b`, branch commits `47f2bdbfc`, `5ebf38f41`, `9fae1d604`.

**Checks by the builder:** `go vet` in both modules, the doctor tests, the board tests with JavaScript, `shipped-package-reference-contract.sh` and `audit-lockins.sh` passed. The coordinator read the whole diff.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `6d40e97ae`, which contains the last merge of this request: exit 0, 486 s. An earlier run on `8fdf301cf` stopped only on the time limit of two test files (43 s and 40 s of 30 s, busy machine).
- Focused: board tests with the Node lane (49.8 s) and the browser lane in Chrome (247 s), `go test ./internal/doctor/`, `release-version-contract.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `git grep -n -e buildDependencyGraph -e appendReleaseFindings -- skills/do-work-board`: ✗ found in three files → ✓ none.

**New tests added:** `payload_fields_test.go`, which lists every field that the page data may hold, and `TestScanRepositoryReportsAnAbsentOrEmptyStatus`.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Three blocking findings, all accepted after a check in the code.

- F1: a request whose status holds only blanks is parked by the board, but neither `doctor` nor `queue-kanban verify` reports it. The old board check did.
- F2: the warnings go into the page data with absolute paths, for example for two files with the same request number. The leak is older than this request, but the request asks that no private path gets into the page, and the new test did not see it.
- F3: the work guide still sends the user to `do-work verify` for two captures with the same number. The forensics action and one product rule still say that the board check covers release checks.

Not blocking:
- An undatable commit still appears as written in the reason for a completion anomaly. An existing test pins that.
- Two comments carry an old count of check categories. `TimeSource` in the calendar has no reader any more. Both went to the builder as optional.

All other requirements are met: release check, 18 unread fields, graph, shared helpers, test-only guards, status colours, dead functions, timer. The reviewer ran 88 JavaScript tests, the doctor tests and both builds.

### Fix check

Reviewer: gpt-6.3-astra (high). F1, F2 and F3 are repaired, each repeated with a fixture. One new blocking finding, which the coordinator confirmed in the code.

- **F4, left open, `impact-negligible`:** the repair of F2 sends every warning through the filter for absolute paths. That filter also takes a lone `/` for a path. The page now shows "Needs input <path outside this repository> Blocked" instead of "Needs input / Blocked" in the warning for a request with an unknown status. The command line shows the right text. Proposed repair, one line in `generate.go`: `remainingAbsolutePath` asks for at least one character after the slash, with a test that keeps `Needs input / Blocked`.

The rule of this run is one fix round per request, so REQ-902 closes as `completed-with-issues`.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `84d7fb3a7a760f74a1e939b34f131e62bee91c02`
- Target revision: `a4980351b5522e50d1ef8d220d98b2be0a759b08`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/check.py, do-work/.req-reservations/REQ-919
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/check.py, do-work/.req-reservations/REQ-919
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/check.py, do-work/.req-reservations/REQ-919
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/check.py, do-work/.req-reservations/REQ-919
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/check.py, do-work/.req-reservations/REQ-919
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/check.py, do-work/.req-reservations/REQ-919

## Heavy Verification Result

- **Target revision:** `a4980351b5522e50d1ef8d220d98b2be0a759b08`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:46:41Z to 2026-12-26T19:28:10Z: 41m 29s total, 1h 21m 53s attributed across 3 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1h 21m 52s | 2 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 41m 28s, outcome success.
