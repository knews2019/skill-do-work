# Review: REQ-806 (Live Board Cache Hit Rebuilds Time Fields)

**Pass (Approve with follow-ups)** — Core cache-hit rebuilds work without data races, but downstream verify and activity readers still receive the stale cached Recently done slice.
Route A | Merge commit `5bb26988` (`82a30b4f..5bb26988`) | UR-218 (board live cache and tester-name limit fixes)

## What's built

- On a live cache hit, `refreshBoardData` rebuilds `Columns.RecentlyDone`, `FutureTimestampFields`, and future-stamp `Warnings` against the same instant as `GeneratedAt`.
- `buildBoard` and the live cache hit now share two pure helpers in `model.go` (`recentlyDoneTickets` and `detectFutureTimestamps`) and append future-stamp warnings last.
- `docs/product-requirements/kanban-board.md` drops the Known gap line and `docs/product-requirements/areas.md` keeps `kanban-board` as `not covered` while REQ-807 (Testing API character limits) remains open.
- Gap remaining: `serveLiveBoardDataJs` still hands the unrefreshed `cachedBoard` to `attachVerifyFindingsAndRequestActivity`, leaving `RequestActivity` and one verify finding tied to the old `RecentlyDone` list.

## Findings

### F1 — Important (`impact-user-visible → report only`)
- **Location:** `skills/do-work-board/tools/queue-kanban/serve.go:174-177` (readers at `activity_correlation.go:276` and `verify.go:858`)
- **Evidence:** On a cache hit, `refreshBoardData` updates `refreshedBoardData.Columns.RecentlyDone` (`serve.go:381-382`) and leaves `liveServer.cachedBoard.Columns.RecentlyDone` unchanged. `serveLiveBoardDataJs` (`serve.go:174-177`) then passes `liveServer.currentBoard()` (`cachedBoard`) to `attachVerifyFindingsAndRequestActivity`. Inside that call, `attachRequestActivity` (`activity_correlation.go:276`) still reads `board.Columns.RecentlyDone`, so an archived REQ that aged out of the window still enters `trackedTickets`, widens `git log --since`, and keeps an entry in `liveBoardData.RequestActivity`. Likewise, `appendFinishGapFinding` (`verify.go:858`) still reads those expired completions and can shift `clockStart` on `claims-without-recent-finish`. A fresh full build at the same instant omits that REQ from both.
- **Suggested fix:** Pass a shallow copy of `currentBoard` with `Columns.RecentlyDone` set to `recentlyDoneTickets(currentBoard.AllRequests, responseInstant, liveServer.recentWindow)`. Returning the refreshed board view and `generatedAt` from `refreshBoardData` would also close the two-clock-read note in D-06.

### F2 — Minor (`impact-negligible → report only`)
- **Location:** `skills/do-work-board/tools/queue-kanban/serve.go:430`
- **Evidence:** `refreshFutureTimestampFlags` computes `boardData.Warnings[:len(boardData.Warnings)-cachedBoard.FutureTimestampWarningCount]` without a bounds check. On the production path, `cachedBoard` and `cachedBoardData` always come from the same `buildBoard` call, so the index stays in range. However, tests already construct `liveServer.cachedBoard` by hand (`serve_test.go:270-283`). A hand-built `Board` with `FutureTimestampWarningCount > len(boardData.Warnings)` or `< 0` will panic, and one with future warnings but `FutureTimestampWarningCount == 0` will duplicate them.
- **Suggested fix:** Clamp the slice end to `[0, len(boardData.Warnings)]` before slicing, or note the `buildBoard`-origin precondition on `refreshFutureTimestampFlags`.

### F3 — Minor (`impact-negligible → report only`)
- **Location:** `skills/do-work-board/tools/queue-kanban/serve_test.go:340-389`
- **Evidence:** `TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags` proves the main bug, but has two gaps. First, the fixture produces no non-future warnings, so a buggy `boardData.Warnings = futureWarnings` that deletes unrelated warnings would still pass. Second, line 377 checks `secondData.GeneratedAt != formatTimestamp(currentInstant)` with the message `(not the cache-hit path)`, yet a cache miss returns the exact same `GeneratedAt` and does not prove the cache was hit.
- **Suggested fix:** Add one non-future warning to the fixture (such as an invalid domain) and assert it survives the second response. Also assert `liveServer.currentBoard() == cachedBoardAfterFirst` to prove the cache-hit branch ran.

### F4 — Minor (`impact-negligible → report only`)
- **Location:** `skills/do-work-board/tools/queue-kanban/model.go:1650-1678`
- **Evidence:** `detectFutureTimestamps` and its comment (`model.go:1658-1676`) were inserted between `detectFutureTimestampFields`'s existing doc comment (`model.go:1650-1657`) and `func detectFutureTimestampFields` (`model.go:1678`). The older comment now sits attached to the wrong function, and `detectFutureTimestampFields` has no doc comment.
- **Suggested fix:** Move lines 1650-1657 down directly above `func detectFutureTimestampFields` at line 1678.

## Focused Review Checks

### 1. Entry-path sweep
- **`bucketColumns` (`model.go:1783`):** Called by `buildBoard` (`model.go:569`) and unit tests (`model_test.go:425`, `model_test.go:645`). The four status arms are disjoint, so delegating `Columns.RecentlyDone` to `recentlyDoneTickets` keeps the exact same membership and stable newest-first order.
- **`recentlyDoneTickets` (`model.go:1836`):** Called by `bucketColumns` (`model.go:1823`) and `refreshBoardData` (`serve.go:382`). Pure and read-only.
- **`detectFutureTimestamps` (`model.go:1662`) and `detectFutureTimestampFields` (`model.go:1678`):** Called by `buildBoard` (`model.go:586`), `refreshFutureTimestampFlags` (`serve.go:429`), and `activity_test.go:276`. Nothing in `buildBoard` between old line 523 and new line 586 reads `FutureTimestampFields` or `Warnings`.
- **`refreshBoardData` (`serve.go:347`) and `refreshFutureTimestampFlags` (`serve.go:428`):** Called by `serveLiveBoardDataJs` (`serve.go:149`), `refreshBoardMarkdownData` (`serve.go:414`), and tests (`serve_test.go:285`, `retired_readers_test.go:169`).
- **Readers of `Board.Warnings` and `FutureTimestampFields`:** `generate.go:776,890`, `main.go:140-142`, `open_work.go:80-81`, `verify.go:454`, and tests. None depends on future-stamp warnings appearing before other warnings.
- **Missed `Board.Columns.RecentlyDone` readers:** `activity_correlation.go:276` and `verify.go:858` both read `currentBoard.Columns.RecentlyDone` via `serveLiveBoardDataJs` (`serve.go:174-177`). Captured in **F1**.
- **`FutureTimestampWarningCount` slicing:** Safe on the production `refreshBoardData` path where `cachedBoard` and `cachedBoardData` are created together (`serve.go:390-404`). Fragile only for hand-built `Board` structs in tests (**F2**).

### 2. Data races and shared-state writes
- Clean. `refreshBoardData` holds `liveServer.cacheMu` across both cache-hit and cache-miss branches.
- On a cache hit, `refreshedBoardData` is a value copy of `*liveServer.cachedBoardData`, and `Columns` is a value struct, so assigning `refreshedBoardData.Columns.RecentlyDone` never writes to the cache.
- In `refreshFutureTimestampFlags`, `slices.Clip(keptWarnings)` caps capacity at `len(keptWarnings)`, so `append` allocates a new backing array whenever `futureWarnings` is non-empty and never overwrites `cachedBoardData.Warnings`.
- `boardData.Requests` is cloned via `maps.Clone` before the first changed entry is written, and `generatedRequest` is a struct value in the map, so neither the cached map nor any cached `FutureTimestampFields` slice is modified.
- `go test -count=1 -race -run 'TestServe|TestFutureTimestamp|TestBucketColumns|TestRequestActivity|TestVerifyFinishGap' .` passed in 2.1 s with zero race warnings.

### 3. Parity with a fresh full build
- `GeneratedAt`, `Timeline`, `Columns.RecentlyDone`, `Requests[id].FutureTimestampFields`, and `Warnings` match a fresh full build on wire JSON at the same instant.
- Note on Go-level slice equality: when the last future warning drops and no other warnings exist, `append(slices.Clip(keptWarnings), nil...)` yields a non-nil empty slice `[]string{}` instead of `nil`. Wire JSON omits both (`omitempty`), so the HTTP payload matches.
- `Calendar`, `Durations`, `Activity`, `PhaseBreakdown`, `Notes`, `TestingProfiles`, and `RepoFileMentions` take no wall clock.
- Missed time-dependent fields: `RequestActivity` and `VerifyFindings` (`claims-without-recent-finish`) still read stale `cachedBoard.Columns.RecentlyDone` (**F1**), and `serveLiveBoardDataJs` reads the clock twice per response (already recorded in D-06).

### 4. Anti-bloat count
- **0 unnecessary additions.** Every new item maps directly to REQ-806: `Board.FutureTimestampWarningCount` (1 field), `recentlyDoneTickets` and `detectFutureTimestamps` in `model.go` (2 pure shared helpers), `refreshFutureTimestampFlags` in `serve.go` (1 helper), and `TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags` in `serve_test.go` (1 lock-in test). No unrelated files, flags, or decorative tests were added.

### 5. RED-to-GREEN proof (`8b5d6c7d` vs `7b6a844f`)
- Verified from commit history. Commit `8b5d6c7d` adds only `TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags` before the fix.
- Against pre-fix `serve.go`, the first request warms the cache with `REQ-0003` in `RecentlyDone` (23h old in a 24h window) and `REQ-0004` flagged future-dated (`+10m`). Two hours later with no file edit, the second request hits the cache, updates `GeneratedAt` and `Timeline`, and keeps the stale `Columns.RecentlyDone`, `Requests["REQ-0004"].FutureTimestampFields`, and future-stamp warning. All three `t.Errorf` checks fail on `8b5d6c7d` and pass on `7b6a844f`.

## Requirements Checklist

- [x] Cache hit rebuilds `Columns.RecentlyDone` with the same instant as `GeneratedAt` — delivered (`serve.go:381-382`).
- [x] Cache hit rebuilds `FutureTimestampFields` and future-stamp `Warnings` with that instant — delivered (`serve.go:383,428-447`).
- [ ] Every other time-dependent payload field is rebuilt from that instant — partially delivered (`RequestActivity` and `claims-without-recent-finish` still read stale `cachedBoard.Columns.RecentlyDone`; **F1**).
- [x] Parsing and Markdown rendering stay cached — delivered.
- [x] Lock-in test advances the server clock past both boundaries without touching files — delivered (`serve_test.go:340-389`).
- [x] `kanban-board.md` Known gap removed and `areas.md` kept `not covered` while REQ-807 stays open — delivered.

## Acceptance Testing

**Result: Partial** — Implementation and Integration stages checked via focused Go tests with `-race`; core cache-hit fields pass, while `RequestActivity` and finish-gap verification still read stale `cachedBoard.Columns.RecentlyDone` (F1).
- Ran `go test -count=1 -race -run 'TestServe|TestFutureTimestamp|TestBucketColumns|TestRequestActivity|TestVerifyFinishGap' .` in `skills/do-work-board/tools/queue-kanban` — exit 0 (`ok`, 2.095s).

## Suggested Additional Testing

- **Live acceptance (unassessed):** Run `queue-kanban serve` on a tree with a recently completed REQ carrying `claimed_at` and `completed_at`, let the window pass (or test with a small window), reload `/board-data.js`, and confirm both `columns.recentlyDone` and `requestActivity` drop the aged-out REQ once F1 is fixed.
- **Edge case:** Add a test asserting non-future warnings remain intact when future-stamp warnings appear and disappear across multiple cache hits (F3).

## Scores (on the record)

**Overall: 80%** (average 89.5% → 90%, minus 10 points for `Acceptance: Partial`)

| Dimension | Score | Notes |
| --- | --- | --- |
| Requirements | 85% | Core ask delivered; `RequestActivity` and finish-gap probe still read stale `cachedBoard.Columns.RecentlyDone` (F1) |
| Code Quality | 88% | Clean pure helpers and race-free copy-on-write; F1, F2, and misplaced doc comment F4 |
| Test Adequacy | 85% | Real RED→GREEN handler test; misses non-future warning retention, cache-hit pointer check, and `RequestActivity` parity (F3) |
| Scope | 100% | Zero bloat, five planned files, D-01..D-06 recorded |
| Risk | Low | No races or shared writes; bounded drift after `recentWindow` elapses on an unchanged tree |
| Acceptance | Partial | Implementation and Integration checked; core fields pass, F1 leaves two downstream `RecentlyDone` readers stale |

## Review

**Overall: 80%** | 2026-12-04T23:43:58Z

| Dimension | Score |
|-----------|-------|
| Requirements | 85% |
| Code Quality | 88% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Partial |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1 (`serve.go:174-177`, `activity_correlation.go:276`, `verify.go:858`): `serveLiveBoardDataJs` passes the stale `cachedBoard` to `attachVerifyFindingsAndRequestActivity`, so `RequestActivity` and `appendFinishGapFinding` still read the pre-refresh `Columns.RecentlyDone` on a cache hit — impact-user-visible → report only

**Minor findings:**
- F2 (`serve.go:430`): `refreshFutureTimestampFlags` slices `boardData.Warnings` by `cachedBoard.FutureTimestampWarningCount` without a bounds guard for hand-built test `Board` values — impact-negligible → report only
- F3 (`serve_test.go:340-389`): `TestServeCacheHitRebuildsRecentlyDoneAndFutureStampFlags` includes no non-future warning to prove warning retention and checks `GeneratedAt` instead of cached-board identity to prove a cache hit — impact-negligible → report only
- F4 (`model.go:1650-1678`): `detectFutureTimestamps` was inserted between `detectFutureTimestampFields`'s doc comment and its signature — impact-negligible → report only

**Acceptance:** Partial — Implementation and Integration verified via `go test -race`; core cache-hit fields rebuild cleanly, but `RequestActivity` and `claims-without-recent-finish` still read stale `cachedBoard.Columns.RecentlyDone` (F1).
**Restatement sweep:** redefined `docs/product-requirements/kanban-board.md` Known gap on live-cache time rebuilds (no stale copies found outside `areas.md`, which was updated).
**Suggested testing:** 2 items
**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*
