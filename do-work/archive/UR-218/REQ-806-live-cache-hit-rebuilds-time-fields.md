---
id: REQ-806
title: 'Live board cache hit rebuilds Recently done and future-stamp flags'
status: completed
created_at: 2026-12-04T23:20:42Z
user_request: UR-218
domain: backend
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-04T23:35:15Z
  basis:
    - Route A
    - 4-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-04T23:33:26Z
route: A
review_at: 2026-12-04T23:47:12Z
commit: 802743122205770bd58e4ba7b9e4cb7074957678
heavy_verified_at: 2026-12-04T23:53:51Z
heavy_verified_revision: 0072731631fcf7270f3b5119fad796f655d31262
completed_at: 2026-12-04T23:54:25Z
release_at: 2026-12-04T23:54:25Z
---
# Live Board Cache Hit Rebuilds Recently Done and Future-Stamp Flags
## What
When no `do-work/` file changed, the live board (`queue-kanban serve`) reuses its cached board and refreshes only the generation time and the Timeline. Make a cache hit also rebuild everything else that depends on the current time: Recently done membership and the future-stamp flags and warnings.
## Requirements
- On a cache hit in `serve.go` (the branch near `serve.go:364-379` at 0.335.37), recompute from the cached parsed tickets, with the same single fresh instant used for `GeneratedAt`: column bucketing (`bucketColumns(..., now, recentWindow)`, `model.go:1755`) so a REQ whose completion left the Recently done window leaves that column, and `detectFutureTimestampFields` (`model.go:523`) with its data warnings, so a stamp that is no longer in the future loses its flag.
- Every other payload field that depends on the current time is rebuilt from that same instant too. Parsing and Markdown rendering stay cached.
- A lock-in test: with a warm cache and no file change, advance the server clock past the Recently done window (and past a future stamp) and assert the next response moves the REQ out of Recently done and drops the future-stamp flag and warning.
- When this REQ completes, update the "Known gap" line of the rule `### Time-based fields are rebuilt on every response` in `docs/product-requirements/kanban-board.md`. If no known gap remains in that file, set the `kanban-board` row of `docs/product-requirements/areas.md` to `covered`.
## Why
The owner ruled on 2026-12-05 that the maintainer prime's rule is right: "a tree fingerprint invalidates parsed inputs, not wall-clock outputs" (`_dev/primes/prime-kanban-board.md`, now moved to the kanban-board requirements). Today a REQ can stay in Recently done for hours after its window ends, and a corrected clock can keep a stale `⚠ future stamp`, on the live board only. The static board rebuilds everything, so the two disagree.
## Red-Green Proof
**RED prompt/case:** In `serve_test.go`, build a live server over a fixture with one REQ completed 23h before the fake clock (window 24h) and one REQ with a `claimed_at` 10 minutes ahead. Request `/board-data.js`, then advance the fake clock by 2 hours without touching any file and request again.
**Why RED now:** the cache hit keeps the first build's columns and flags, so the completed REQ is still in Recently done and the future-stamp flag remains.
**GREEN when:** the second response has the completed REQ out of Recently done, the future-stamp flag and its warning gone, and the existing `TestServeMtimeCacheRefreshesTimelineAgainstCurrentTime` still passes.
**Validation:** Inferred during capture.
## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-kanban-board.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers live payload cache inputs and the `cache-fingerprint-inventory` family.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — cost 10,000 tokens (over budget; `slugged: partial`). Matching reason: its row covers queue-kanban model, UI and testing behaviour.

## Capture Decisions
- `effort-substantive`: bucketing mutates per-ticket placement fields and appends warnings, so re-running it on cached tickets needs a careful split between parse-time and time-derived state.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Pure helpers for the two clock-dependent derivations, shared by the full build and the cache hit (D-02, D-03); copy-on-write for the shared payload (D-04); handler-level lock-in test (D-05).
- [x] **[APPLY]:** Exactly that: model.go, serve.go, serve_test.go, plus the Known gap and area-map lines.
- [x] **[UNIFY]:** git diff --stat 82a30b4f 5bb26988 shows the five planned files; each reviewed; gofmt and go vet clean; full board package passes (83 s); serve tests pass under -race; no debug output.
*Source: see `do-work/user-requests/UR-218/input.md` (owner answer: the prime is right, fix the code).*

## Decisions
The REQ has no open questions. The choices the capture left open are fixed here.

- **D-01 (DECIDE & STATE, triage)** — Route A: the REQ names the cache-hit branch, both functions and the test fixture. No pre-flight (Route A records none). Value: no exploration for a located change. Risk: none; triage is advisory.
- **D-02 (DECIDE & STATE, plan)** — The cache hit does not re-run `bucketColumns` on the cached tickets. `bucketColumns` writes `PlacementReason` and `StatusUnrecognized` into each ticket, and the cached tickets are also read outside the cache lock by the verify probes (`currentBoard`). Instead, the Recently done selection moves into a new pure function `recentlyDoneTickets`, which `bucketColumns` now calls, and the cache hit calls the same function. Only Recently done depends on the clock, so the other columns stay cached. Value: one rule for both paths and no write to shared tickets. Risk: none; the order is unchanged (ticket order, then newest completion first).
- **D-03 (DECIDE & STATE, plan)** — The future-stamp check moves into a new pure function `detectFutureTimestamps` that returns the flags by request id and the warnings, and `buildBoard` now runs it last. Its warnings are therefore the trailing block of `Warnings`, and the new `Board.FutureTimestampWarningCount` says how long that block is, so a cache hit replaces exactly that block. Side effect: on every board, the future-stamp warnings now come after the other warnings and in sorted ticket order, not discovery order. Value: a cache hit and a full build give the same warnings in the same order. Risk: low; banner order is cosmetic and no test or rule depends on it.
- **D-04 (DECIDE & STATE, plan)** — The cached `Requests` map and `Warnings` slice are shared with the cache, so `refreshFutureTimestampFlags` (`serve.go`) copies the map only when a flag changed (`maps.Clone`) and clips the kept warnings before appending. Value: the cached payload is never written from a request handler. Risk: none.
- **D-05 (DECIDE & STATE, plan)** — The lock-in test is `TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags` in `serve_test.go`. It drives the real handler (`/board-data.js`) over a temporary tree with a fake clock: REQ-0003 completed 23 hours before the first instant (window 24 hours) and REQ-0004 claimed 10 minutes ahead. The second request, 2 hours later with no file change, must drop both. Value: it tests the entry path the board uses. Risk: none.
- **D-06 (DECIDE & STATE, scope)** — The handler still reads the clock twice: once for the cached payload and once for the verify findings and request activity. The rule says one fresh instant, and the two reads are microseconds apart. Out of scope here; recorded as a discovered task. Value: the change stays inside the REQ. Risk: none visible to a reader.

<!-- D-XX counter: last used D-06. Next decision: D-07. -->

## Implementation Summary

**Files changed:**
- `skills/do-work-board/tools/queue-kanban/model.go` (modified)
- `skills/do-work-board/tools/queue-kanban/serve.go` (modified)
- `skills/do-work-board/tools/queue-kanban/serve_test.go` (modified)
- `docs/product-requirements/kanban-board.md` (modified)
- `docs/product-requirements/areas.md` (modified)

**What was done:** A live cache hit now rebuilds Recently done membership and the future-stamp flags and warnings from the cached tickets, with the same instant as `GeneratedAt`. `recentlyDoneTickets` and `detectFutureTimestamps` are new pure functions in `model.go` that the full build and the cache hit share (D-02, D-03). `refreshFutureTimestampFlags` in `serve.go` copies the shared map and slice before it changes them (D-04). The Known gap line of the rule "Time-based fields are rebuilt on every response" is gone and its Proof line names the new test. The area map now names only REQ-807 as the last open gap, so `kanban-board` stays `not covered`.

## Discovered Tasks

- The live handler reads the clock twice per response: `refreshBoardData` for the payload and `serveLiveBoardDataJs` for verify findings and request activity (`serve.go`). The rule asks for one instant. → report only (impact-negligible: the two reads are microseconds apart).

## Qualification

**Gate records:** `advance REQ-806 --diff-range 82a30b4f..5bb26988` recorded the `qualify` gate as satisfied with no findings: no debug artifacts, no scope drift.

**Requirement trace against `git diff 82a30b4f..5bb26988`:**
- Recently done on a cache hit: `refreshBoardData` sets `Columns.RecentlyDone` from `recentlyDoneTickets(cachedBoard.AllRequests, generatedAt, recentWindow)`, the same function `bucketColumns` now calls, with the `GeneratedAt` instant (D-02).
- Future-stamp flags and warnings on a cache hit: `refreshFutureTimestampFlags` runs `detectFutureTimestamps` against the same instant, replaces the trailing `FutureTimestampWarningCount` warnings, and copies `Requests` only when a flag changed (D-03, D-04).
- Every other clock-dependent field: `GeneratedAt` and the Timeline were already rebuilt; Calendar, Durations, Activity and the phase breakdown take no clock. Parsing and Markdown rendering stay cached.
- Lock-in test: `TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags` (D-05); `TestServeMtimeCacheRefreshesTimelineAgainstCurrentTime` still passes.
- Requirements doc: the Known gap line is removed and the Proof line names the new test; the area map names REQ-807 as the last gap, so the row stays `not covered`.

**Scope:** Route A has no `## Scope`. The diff touches the three board files and the two requirements docs; no `testing.go`, `web/`, binary or `build/` change.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at merge `5bb26988` (run in the run's detached checkout); the GREEN probe `do-work/runs/work-2026-12-05-003500/REQ-806-probe.sh` through `advance` (runs the two named tests and requires a PASS line for each).
**Result:** ✓ Repository gate exit 0 (190 s, first run, load about 3); probe passed (2 tests); `green-gate` and `run-blocked-check` records satisfied. Builder runs in the worktree: the whole board package passed (83 s) and the serve tests passed under `-race`.

**Red-green validation:**
- `TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags` (`serve_test.go`): ✗ at RED `8b5d6c7d` (`REQ-0003 still in Recently done 25h after completion`, `REQ-0004 still flagged future-dated: [claimed_at 2026-08-29T10:10:00Z]`, future-stamp warning still present) → ✓ at GREEN `7b6a844f` and at the merge
- `TestServeMtimeCacheRefreshesTimelineAgainstCurrentTime`: ✓ at RED and GREEN, unchanged

**New tests added:**
- `TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags`

**Existing tests updated (cross-REQ impact):** none.

**Heavy verification plan:**
- Range: `82a30b4f3ceb1c7550109da4c84d5f5224eb319b..5bb269889eca8548bbf3c1f9582298aa71eccd04`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — the three board files matched subtree `skills/do-work-board/tools/queue-kanban`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — the three board files matched subtree `skills/do-work-board/tools/queue-kanban`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the three board files matched subtree `skills`

**Repository gate after the review fix:** merge `80274312` (cumulative range `82a30b4f..80274312`), run with the heavy lanes in one background job; result recorded in `## Heavy Verification Result`.

*Verified by work action*

## Review

**Overall: 80%** | 2026-12-04T23:47:12Z (first review result recorded by the work action; reviewer: Gemini 4 Neon through T3 delegate, report `do-work/runs/work-2026-12-05-003500/REQ-806-review.md`)

| Dimension | Score |
|-----------|-------|
| Requirements | 85% |
| Code Quality | 88% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Partial at review, then fixed |

**Important findings:**
- F1 (`serve.go` handler, `activity_correlation.go:276`, `verify.go:858`): verify findings and request activity read `currentBoard()`, whose Recently done list a cache hit left stale. Confirmed in the code — impact-user-visible → fixed in `9f247918`: the cache hit swaps in a shallow board copy with the fresh list, under the lock. The test now checks the served board, and that check fails with the `serve.go` part reverted.

**Minor findings:**
- F2 (`refreshFutureTimestampFlags`): slicing `Warnings` by `FutureTimestampWarningCount` has no bounds guard — impact-negligible → report only. Rejected as a defect: the count and the warnings always come from the same `buildBoard` call, and a hand-built `Board` has count 0, which never slices out of range.
- F3 (the new test): no clock-independent warning in the fixture — impact-negligible → fixed in `9f247918` (REQ-0005 with an unrecognized status; its warning must survive the cache hit).
- F4 (`model.go`): the new helper split `detectFutureTimestampFields` from its doc comment — impact-negligible → fixed in `9f247918`.

**Acceptance:** Pass after the fix: every requirement is met at merge `80274312`, including the board behind the verify probes.
**Follow-ups created:** None.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `82a30b4f3ceb1c7550109da4c84d5f5224eb319b`
- Target: `802743122205770bd58e4ba7b9e4cb7074957678`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — the three board files matched subtree `skills/do-work-board/tools/queue-kanban`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — the three board files matched subtree `skills/do-work-board/tools/queue-kanban`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the three board files matched subtree `skills`

## Heavy Verification Result

- Target: `802743122205770bd58e4ba7b9e4cb7074957678`; repository gate at the target exit 0 (170 s), run in the run's detached checkout with `QUEUE_KANBAN_BROWSER` set.
- `queue-kanban-javascript`: executed at the target, exit 0, 8 s
- `queue-kanban-browser`: executed at the target, exit 0, 80 s (no skip)
- `staged-skills`: red at the target (exit 1, 33 s) on a cause outside this REQ: `legacy root runtime must be retired at modular cutover: docs (docs/product-requirements/kanban-board.md)`. The baseline commits had added `docs/product-requirements/` without an export-ignore line. Fixed by the standalone commit `00727316` (`.gitattributes` and `_dev/tests/staged-skills-contract.sh` only, no shipped file); rerun at execution revision `0072731631fcf7270f3b5119fad796f655d31262`: executed, exit 0, 30 s.
