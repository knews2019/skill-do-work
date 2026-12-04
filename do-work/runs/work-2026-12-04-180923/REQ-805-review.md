## Review: REQ-805

**Approve** — The one-condition fix matches the claim loop's skew guard, T5 proves RED-to-GREEN, and all checks pass with no findings.
Route A | `ae7794f4..5908d8a0` (RED `18fb4725`, GREEN `f6ddeef7`, merge `5908d8a0`)

### What's built
- `appendFinishGapFinding` in `skills/do-work-board/tools/queue-kanban/verify.go` now skips completed tickets whose `CompletionTime` is after `skewHorizon`.
- Lock-in test T5 (`TestVerifyFinishGapIgnoresAFutureDatedCompletion`) in `skills/do-work-board/tools/queue-kanban/verify_test.go` pins the 4-hour-future completion bug with exact detail equality.
- Nothing is missing for REQ-805 (finish-gap ignores future completion stamps, addendum to REQ-796).

### Decisions / risks for you
- None. Decisions D-01 through D-05 in REQ-805 (finish-gap ignores future completion stamps) and the builder hand-back match the diff.

### Named Checks

- **(a) Shared `skewHorizon` and comparison in both loops — PASS**
  - Evidence: `skills/do-work-board/tools/queue-kanban/verify.go:848,851,859`.
  - Line 848 computes `skewHorizon := now.Add(futureTimestampSkewAllowance)` once. The claim loop skips when `claimInstant.After(skewHorizon)` (line 851). The completion loop requires `!doneTicket.CompletionTime.After(skewHorizon)` (line 859). Both skip every instant strictly after `now + 2m` and accept every instant at or before `skewHorizon`.
- **(b) Completion within `futureTimestampSkewAllowance` (2 minutes) still counts — PASS**
  - Evidence: `skills/do-work-board/tools/queue-kanban/model.go:56` (`futureTimestampSkewAllowance = 2 * time.Minute`) and `skills/do-work-board/tools/queue-kanban/verify.go:848,859`.
  - When `CompletionTime <= now + 2m`, `!doneTicket.CompletionTime.After(skewHorizon)` is `true`, so the completion updates `clockStart` and resets the gap.
  - Verified in a scratch copy of `5908d8a0`: a completion at `+1m` and at exact `+2m` both produce 0 finish-gap findings, while `+2m1s` is skipped and produces the 3h0m finding.
- **(c) T5 fails at RED with `"got 0 finish-gap findings"` and checks exact detail `"none finished for 3h0m"` — PASS**
  - Evidence: `skills/do-work-board/tools/queue-kanban/verify_test.go:471-491`.
  - On a scratch export of RED `18fb4725`, `go test -count=1 -v -run TestVerifyFinishGap .` failed T5 at `verify_test.go:485` with `got 0 finish-gap findings, want exactly 1:` and `OK: no findings`.
  - On a scratch export of merged `5908d8a0`, T5 passed. Lines 487-490 assert full string equality against `"1 request claimed, none finished for 3h0m (threshold 2h0m) — reported, not judged stalled"`.
- **(d) T1-T4 finish-gap tests unchanged — PASS**
  - Evidence: `git diff ae7794f4..5908d8a0 -- skills/do-work-board/tools/queue-kanban/verify_test.go` has one hunk inserting 22 lines after line 469.
  - T1 (`verify_test.go:396-432`), T2 (`verify_test.go:435-443`), T3 (`verify_test.go:447-456`), and T4 (`verify_test.go:460-469`) have zero modified lines and all pass on `18fb4725` and `5908d8a0`.
- **(e) Other readers of `board.Columns.RecentlyDone` — PASS (no other reader needs this guard)**
  - `skills/do-work-board/tools/queue-kanban/model.go:1786-1800` (`bucketColumns`): populates and sorts `RecentlyDone` via `isWithinRecentWindow` (`model.go:1824-1829`). Keeping future completions visible here is intentional so cards do not vanish, while `detectFutureTimestampFields` (`model.go:1650`) flags them in the warning strip.
  - `skills/do-work-board/tools/queue-kanban/activity_correlation.go:276` (`attachRequestActivity`): passes `RecentlyDone` to `collectRequestActivity` (`activity_correlation.go:158`), which already caps `windowEnd` at `latestCredibleInstant := now.Add(futureTimestampSkewAllowance)` (`activity_correlation.go:169,210-218`). Its `since` loop (`activity_correlation.go:281-285`) only moves `since` earlier, so future stamps cannot shift it forward.
  - `skills/do-work-board/tools/queue-kanban/generate.go:788`: serializes IDs into JSON `columns.recentlyDone`. The client's `recentlyDoneIds` (`skills/do-work-board/tools/queue-kanban/web/board-cards.js:529-551`) keeps future-dated cards visible with their future-stamp badge and warning banner, with no finish-gap math.
  - `skills/do-work-board/tools/queue-kanban/main.go:132` (`writeBoardSummary`): prints `len(board.Columns.RecentlyDone)` next to `board.Warnings`. Count only, no elapsed-time math.

### Entry-Path Sweep

Every caller of `appendFinishGapFinding` (`skills/do-work-board/tools/queue-kanban/verify.go:842`) goes through `collectVerifyFindingsFromGitState` (`verify.go:201,213`). Three entry paths reach it:

1. **CLI `queue-kanban verify` (also `do-work-board verify` and `do-work forensics` Check 14):** `main.go:82` -> `runVerifyCommand` (`main.go:357,363`) -> `runVerifyProbes` (`verify.go:169,180`) -> `collectVerifyFindings` (`verify.go:194-195`) -> `collectVerifyFindingsFromGitState` -> `appendFinishGapFinding`. This is the path T5 exercises. Checked and passing.
2. **Static board VERIFY panel (`queue-kanban generate`):** `main.go:74` -> `runGenerateCommand` -> `generateStaticSite` (`generate.go:492`) -> `generateStaticSiteWithPublisher` (`generate.go:498,512`) -> `attachVerifyFindingsAndRequestActivity` (`generate.go:688-690`) -> `collectVerifyFindingsFromGitState` -> `appendFinishGapFinding` -> `attachVerifyReport` (`generate.go:697`). `verifyCategoryClaimsWithoutRecentFinish` is not in `boardRenderedVerifyCategories` (`generate.go:678-683`), so it reaches `boardData.verifyFindings` and renders verbatim in `renderVerifyFindingsStrip` (`web/board-cards.js:681-724`). Checked and clean.
3. **Live board VERIFY panel (`queue-kanban serve`):** `main.go:76` -> `runServeCommand` -> `serveLiveBoardDataJs` (`serve.go:172-175`) -> `attachVerifyFindingsAndRequestActivity(&liveBoardData, currentBoard, responseInstant, ...)` -> `collectVerifyFindingsFromGitState` -> `appendFinishGapFinding` -> `attachVerifyReport` -> `renderVerifyFindingsStrip`. Runs outside the mtime cache on every `/board-data.js` request using fresh `responseInstant`, so future completions are skipped immediately and stop being skipped once real time catches up to the stamp. Checked and clean.

### Anti-Bloat Count

- Unrequested helpers: 0
- Unrequested options or constants: 0
- Unrequested files: 0 (diff touches only `verify.go` and `verify_test.go`)
- Decorative tests: 0 (only T5, required by REQ-805)

### Restatement Sweep (Last Integration of UR-217)

Ran `git grep -n -i "finish-gap\|none finished" skills/` plus a broader sweep for `claims-without-recent-finish`, `newest completed`, `oldest claim`, and `clock starts` across `skills/`.

- `skills/do-work-board/tools/queue-kanban/verify.go:834-841`: doc comment on `appendFinishGapFinding` was updated by this diff to state that future-dated completions are skipped too. Accurate.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md:13`: mentions `claims-without-recent-finish` when nothing completes for 2 hours, without stating clock-start rules. Accurate.
- `skills/do-work/CHANGELOG.md:71`: historical `0.335.28` release note for REQ-796 (board verify warns on finish gap) describes the behavior shipped in `0.335.28`. Historical changelog entries are immutable records of past releases, not current-behavior docs, so no edit is needed. The upcoming patch release entry for REQ-805 will document the new guard.
- `skills/do-work/docs/status-guide.md`, `skills/do-work-board/actions/board.md`, and `skills/do-work/actions/forensics.md`: none of them restates how the finish-gap clock picks its start.
- Result: **0 stale shipped restatements found.**

### Findings

**Critical:**
- None

**Important:**
- None

**Noncritical (Minor / Nit):**
- None

### Requirements Checklist

- [x] Completion loop in `appendFinishGapFinding` (`verify.go:859`) skips `doneTicket.CompletionTime.After(skewHorizon)` using existing `skewHorizon` — delivered
- [x] No new constant added — delivered
- [x] T5 `TestVerifyFinishGapIgnoresAFutureDatedCompletion` in `verify_test.go:475-491` uses existing helpers, exact fixture, exact detail equality, and failure-pinning comment — delivered
- [x] T1-T4 unchanged and passing — delivered
- [x] No `model.go`, `testing.go`, `web/board-core.js`, binary, or `build/` edits — delivered

### Acceptance Testing

**Result: Pass** (Implementation and Integration stages exercised locally on scratch exports; Deployment and Live acceptance unassessed.)
- RED export (`18fb4725`): `go test -count=1 -v -run TestVerifyFinishGap .` failed T5 with `verify_test.go:485: got 0 finish-gap findings, want exactly 1` and `OK: no findings`; T1-T4 passed.
- Merged export (`5908d8a0`): `go test -count=1 -v -run TestVerifyFinishGap .` passed all 5 tests; `go vet ./...` passed; `go test -count=1 -run 'TestVerify|TestGenerate.*Verify|TestServe.*Verify' .` passed (`ok 9.504s`).
- Scratch boundary check on `5908d8a0`: `+1m` and `+2m` completions suppress finish-gap; `+2m1s` completion is skipped and fires `none finished for 3h0m`.

### Suggested Additional Testing

- **Deployment and Live acceptance: unassessed.** After the patch release ships, install the new version in the consumer repository and run `queue-kanban verify` against a tree containing a future-dated `completed_at` stamp (and check the board's VERIFY panel) to confirm the line appears as expected.

### Scores (on the record — not the headline)

**Overall: 100%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | Fix, T5, and T1-T4 invariance all delivered verbatim |
| Code Quality | 100% | Minimal, clear, comment updated, `go vet` clean |
| Test Adequacy | 100% | Real RED-to-GREEN through `runVerifyProbes`, exact detail check |
| Scope | 100% | Exact 2-file `write_set`, zero bloat, D-01..D-05 recorded |
| Risk | None | Read-only predicate tightening on existing `skewHorizon` |
| Acceptance | Pass | Implementation and Integration verified on scratch exports |

### Follow-ups created
- None (0 findings report only)

---

## Review

**Overall: 100%** | 2026-12-04T20:19:33Z
**Verdict:** Approve

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** None
**Acceptance:** Pass — Implementation and Integration verified on scratch exports of RED `18fb4725` and merged `5908d8a0` (Deployment and Live acceptance unassessed).
**Restatement sweep:** redefined finish-gap completion-clock start rule (future completions skipped); no stale shipped prose found.
**Suggested testing:** 1 item
**Follow-ups created:** None (0 findings report only)

*Reviewed by review-work action*
