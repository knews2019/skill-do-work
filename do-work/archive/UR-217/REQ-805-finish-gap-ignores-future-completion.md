---
id: REQ-805
title: 'Addendum: board verify finish-gap line ignores a future-dated completion stamp'
status: completed
created_at: 2026-12-04T19:47:39Z
user_request: UR-217
addendum_to: REQ-796
domain: backend
prime_files: [_dev/primes/prime-kanban-board.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work-board/tools/queue-kanban/verify.go, skills/do-work-board/tools/queue-kanban/verify_test.go]
estimate:
  p50_active_minutes: 10
  confidence: high
  calculated_at: 2026-12-04T19:49:27Z
  basis:
    - Route A
    - 2-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-04T19:48:40Z
dispatch_at: 2026-12-04T19:48:51Z
route: A
required_lessons: [skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md#paired-predicate-drift]
builder_handback_at: 2026-12-04T20:11:04Z
integration_at: 2026-12-04T20:11:20Z
review_at: 2026-12-04T20:20:52Z
kb_status: pending
commit: 5908d8a08e412e94c547b367dc6c09487c34fb58
heavy_verified_at: 2026-12-04T20:20:53Z
heavy_verified_revision: 5908d8a08e412e94c547b367dc6c09487c34fb58
completed_at: 2026-12-04T20:21:04Z
release_at: 2026-12-04T20:21:04Z
---
# Addendum: Board Verify Finish-Gap Line Ignores a Future-Dated Completion Stamp
## What
The run-level `claims-without-recent-finish` line that REQ-796 (board verify warns when claims wait and nothing finishes) added can be hidden by one completion stamp dated in the future. Make the completion loop in `appendFinishGapFinding` skip a completion instant later than `skewHorizon`, the same guard the claim loop already uses, and add the T5 lock-in test.
## Prior Implementation
REQ-796 shipped in 0.335.28 (merge commit `166aaa2e4e9a6aae95998b2dae18447db2f2c62d`; archive `do-work/archive/UR-212/REQ-796-board-verify-warns-on-finish-gap.md`). It changed `skills/do-work-board/tools/queue-kanban/verify.go` (new `appendFinishGapFinding`, `finishGapThreshold = 2 * time.Hour` at `verify.go:87`, category `verifyCategoryClaimsWithoutRecentFinish` at `verify.go:39`, per-claim threshold raised to about 8 hours), `verify_test.go` (T1-T4), `generate_test.go`, and `skills/do-work/docs/status-guide.md`. The clock starts at the later of the oldest parseable `claimed_at` and the newest completed ticket in `board.Columns.RecentlyDone`; cancelled tickets do not reset it.
## Requirements
- **Fix (one condition)** in `skills/do-work-board/tools/queue-kanban/verify.go`, the completion loop of `appendFinishGapFinding` (`verify.go:857-861` at 0.335.33): skip a ticket whose `doneTicket.CompletionTime.After(skewHorizon)`. `skewHorizon := now.Add(futureTimestampSkewAllowance)` is already computed at `verify.go:847` and used by the claim loop at `verify.go:850`. Add no new constant.
- **Lock-in test T5** in `skills/do-work-board/tools/queue-kanban/verify_test.go`, beside T1-T4 (`verify_test.go:390-470`), using the existing `runFinishGapFixture`, `finishGapClaimFixture` and `finishGapResolvedFixture` helpers. Fixture, with now = 2026-12-04 13:50Z: one claim 6h old, one completion 3h ago, one completion stamped 4h in the future. Expect exactly one finding of category `claims-without-recent-finish` whose detail says `none finished for 3h0m`. Its comment names the failure it pins: a future-dated `completed_at` (local wall-clock time written with a Z suffix) hid the line.
- T1-T4 still pass unchanged.
## Why
`isWithinRecentWindow` (`model.go:1824-1829`) checks only the lower bound, so a future-dated completion enters `RecentlyDone` (its comment at `model.go:1822` says future instants are included on purpose, to tolerate clock skew). In the completion loop that instant becomes `clockStart`, the gap goes negative, and the line stays hidden until the stamp is more than 2 hours in the past. In a UTC+2 zone, the cause `futureStampCauseClause` names first (local wall-clock time written with a Z suffix) hides the line for an extra 2 hours, which equals its threshold. `verify` does not report the bad completion stamp itself; only the board's warning strip does (`detectFutureTimestampFields`, `model.go:1650`, called at `model.go:523`).
## Context
- **Claims re-checked at capture against main at 0.335.33** (`skills/do-work/actions/version.md:5`). Every citation in the source holds: `appendFinishGapFinding` at `verify.go:841`; the claim loop's skew guard at `verify.go:850`; the completion loop without it at `verify.go:857-861`, byte-identical to the source's snippet; `futureTimestampSkewAllowance = 2 * time.Minute` at `model.go:56`; `futureStampCauseClause` at `model.go:84`; `isWithinRecentWindow` lower bound only.
- **Reproduced at capture** in a scratch copy of the package (not in this checkout) with the T5 fixture: before the fix, `verify` printed `OK: no findings`; with the one-condition fix it printed `1 request claimed, none finished for 3h0m (threshold 2h0m) — reported, not judged stalled`, and T1-T4 still passed.
- **What `_dev/primes/prime-kanban-board.md` requires for this change:**
  - Versioning is folded into the skill: no separate tool changelog. The change is a normal patch release with a changelog entry and version bump per `_dev/primes/prime-releases.md` and the Changelog Entry Procedure (Step 9) in `skills/do-work/actions/work-reference.md`. REQ-796's 0.335.28 entry is in `skills/do-work/CHANGELOG.md:58` and the root `CHANGELOG.md`; follow the same mirrors.
  - Parser lock-step: this change touches no parsed field, status vocabulary, or Testing placeholder, so `model.go` and `testing.go` need no edit. The Go/JS skew pair (`futureTimestampSkewAllowance` mirrored by `futureInstantSkewAllowanceMs` in `web/board-core.js`) is reused, not changed, so the client needs no edit.
  - Build outputs: never commit the compiled `queue-kanban` binary (gitignored) or anything under `build/`.
  - Write surfaces: `verify` writes nothing; this change adds no write surface, so the three-surface count stays as it is.
- **Out of scope (one line, no REQ):** whether `verify` should also report a future completion stamp as its own finding; the board warning strip covers it today.
## Red-Green Proof
**RED prompt/case:** T5 above: now 13:50Z, one claim 6h old, one completion 3h ago, one completion stamped 4h in the future; run `go test ./...` in `skills/do-work-board/tools/queue-kanban`.
**Why RED now:** the future completion becomes `clockStart`, the gap is negative, and `verify` reports no finish-gap finding (reproduced at capture: `OK: no findings`).
**GREEN when:** T5 finds exactly one `claims-without-recent-finish` finding whose detail contains `none finished for 3h0m`, and T1-T4 still pass.
**Validation:** User confirmed (the source names the fixture and the expected detail).
## Capture Decisions
- Captured as an addendum to archived REQ-796 (`addendum_to: REQ-796`), because REQ-796 is completed and immutable.
- `effort-mechanical`: one condition in one function plus one test beside four existing ones, in two named files; reproduced at capture.
- `impact-user-visible`: the VERIFY panel line a user reads to judge run health stays hidden for hours.
- No `depends_on` and no `priority`. The source asks for this "after the current integrations" and not to interrupt REQ-802 (completed in 0.335.33) or REQ-804 (report gallery sample designs, claimed). REQ-804 writes only report-gallery files, so it is not a prerequisite, and an edge would block this REQ if REQ-804 failed. A newly queued REQ does not interrupt a claimed one, so the queue order already honors the request.
- `write_set` names the two files the source names; the release files come from the normal finalization step.
- The source's "Reply-to" line (send the released version back to the consumer thread) is kept in the UR summary for the coordinator; it is not a build step.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** One condition in the completion loop reusing `skewHorizon`, plus T5 beside T1-T4 (D-03, D-04). (from the builder hand-back)
- [x] **[APPLY]:** Exactly that, in the two `write_set` files. (from the builder hand-back)
- [x] **[UNIFY]:** `git diff --stat cc4b8f1c HEAD` shows only the two files; both reviewed; gofmt and go vet clean; no debug output. (from the builder hand-back)
*Source: see `do-work/user-requests/UR-217/input.md` (consumer-repo follow-up on REQ-796: a future-dated completion stamp hides the run-level line).*

## Decisions
The REQ has no open questions. The choices the capture left open are fixed here so the GREEN probe can name the exact test.

- **D-01 (DECIDE & STATE, triage)** — Route A: the REQ names both files, the one condition and the test fixture, and capture reproduced RED and GREEN in a scratch copy. No pre-flight (Route A records none). Value: no exploration for a located one-line fix. Risk: none; triage is advisory.
- **D-02 (DECIDE & STATE, lessons)** — `required_lessons` narrows the bare `lessons-do-kanban.md` match that capture dropped for budget to its matching family, `lessons-do-kanban.md#paired-predicate-drift`, and the dropped-for-budget section goes. The six family bullets were read. Their point for this REQ: two readers of one rule drift because each passes its own tests, so T5 drives the completion loop through the full `runVerifyProbes` board build with a future stamp, the input the two loops used to treat differently. Value: the lesson is read, not dropped. Risk: none.
- **D-03 (DECIDE & STATE, plan)** — The fix is one condition in the completion loop of `appendFinishGapFinding` (`skills/do-work-board/tools/queue-kanban/verify.go`): `isCompletedStatus(doneTicket.Status) && !doneTicket.CompletionTime.After(skewHorizon) && doneTicket.CompletionTime.After(clockStart)`, reusing `skewHorizon`. No new constant, no shared helper. The function's doc comment gains one clause saying a future-dated completion is skipped too, so the comment stays true. Value: smallest change; the claim and completion loops now apply one skew rule. Risk: none; a stamp more than 2 minutes ahead is already treated as skew by the board strip.
- **D-04 (DECIDE & STATE, plan)** — The lock-in test is `TestVerifyFinishGapIgnoresAFutureDatedCompletion` in `verify_test.go`, after T4, with REQ numbers 991 (claim, 6h old), 992 (completed 3h ago) and 993 (completed, stamped 4h ahead), now 2026-12-04 13:50Z. It asserts exactly one `claims-without-recent-finish` finding with the full detail `1 request claimed, none finished for 3h0m (threshold 2h0m) — reported, not judged stalled`, the same exact-equality style as T1. It does not assert the total finding count, so a later finding for the future stamp itself (out of scope) would not break it. Value: pins the hidden-line failure with the exact text. Risk: none.
- **D-05 (DECIDE & STATE, plan)** — Prime rules that apply: versioning is a normal skill patch release written by the integrator (no tool changelog); no parser, `model.go`, `testing.go` or `web/board-core.js` edit; the binary and `build/` stay uncommitted; no new write surface. The GREEN probe is `RUN/REQ-805-probe.sh`: it runs T1-T5 by name and asserts a PASS line for each.

<!-- D-XX counter: last used D-05. Next decision: D-06. -->

## Implementation Summary

**Files changed:**
- `skills/do-work-board/tools/queue-kanban/verify.go` (modified)
- `skills/do-work-board/tools/queue-kanban/verify_test.go` (modified)

**What was done:** The completion loop of `appendFinishGapFinding` now skips a completed ticket whose `CompletionTime` is after `skewHorizon`, the same horizon and comparison the claim loop uses, and the function's doc comment says so in one sentence. T5 `TestVerifyFinishGapIgnoresAFutureDatedCompletion` pins the exact detail `1 request claimed, none finished for 3h0m (threshold 2h0m) — reported, not judged stalled` with a completion stamped 4 hours ahead (from the builder hand-back).

## Discovered Tasks

(from the builder hand-back)
- None.

## Qualification

**Gate records:** `advance REQ-805 --diff-range ae7794f4..5908d8a0` recorded the `qualify` gate as satisfied (provenance `merged_range`) with no findings: no debug artifacts, no scope drift.

**Requirement trace against `git diff ae7794f4..5908d8a0` (2 files, 25+ / 2-):**
- Fix (one condition): `verify.go` completion loop is now `isCompletedStatus(doneTicket.Status) && !doneTicket.CompletionTime.After(skewHorizon) && doneTicket.CompletionTime.After(clockStart)`. It reuses `skewHorizon := now.Add(futureTimestampSkewAllowance)`, which the claim loop also uses with `.After(skewHorizon)`, so both loops skip exactly the same instants. No new constant. The doc comment gains one sentence that keeps it true (D-03).
- Lock-in test T5: `TestVerifyFinishGapIgnoresAFutureDatedCompletion` sits after T4, uses `runFinishGapFixture`, `finishGapClaimFixture` and `finishGapResolvedFixture`, with now 2026-12-04 13:50Z, a claim 6h old, a completion 3h ago and a completion 4h ahead. It expects exactly one `claims-without-recent-finish` finding with the full detail `1 request claimed, none finished for 3h0m (threshold 2h0m) — reported, not judged stalled` (D-04). Its comment names the failure it pins.
- T1-T4 unchanged: the diff adds lines only after T4 and touches no T1-T4 line.
- RED re-checked by the integrator: on an export of `18fb4725`, `go test -run TestVerifyFinishGap` fails T5 with `verify_test.go:485: got 0 finish-gap findings, want exactly 1` and `OK: no findings`, the stated reason.

**Scope:** Route A has no `## Scope`; the `write_set` names `verify.go` and `verify_test.go`, and the diff touches exactly those two files. No `model.go`, `testing.go`, `web/board-core.js`, binary or `build/` change (D-05).

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at merge `5908d8a0` (run in the run's detached checkout); the GREEN probe `do-work/runs/work-2026-12-04-180923/REQ-805-probe.sh` through `advance` (runs T1-T5 by name and requires a PASS line for each).
**Result:** ✓ Repository gate exit 0 (152 s, first run, load 4.3 at start); probe passed (5 tests); `green-gate` and `run-blocked-check` records satisfied.

**Red-green validation:** (integrator re-run on an export of RED `18fb4725`)
- `TestVerifyFinishGapIgnoresAFutureDatedCompletion` (`verify_test.go`): ✗ at RED (`verify_test.go:485: got 0 finish-gap findings, want exactly 1`, report `OK: no findings`) → ✓ at GREEN `f6ddeef7` and at the merge
- T1-T4 (`TestVerifyFinishGapReportsOnceWhenClaimsWaitAndNothingFinishes`, `TestVerifyFinishGapSilentWithoutClaims`, `TestVerifyFinishGapSilentForTheFirstClaimAfterAQuietNight`, `TestVerifyFinishGapAndClaimSilentOnAHealthyDay`): ✓ at RED and GREEN, unchanged

**New tests added:**
- `TestVerifyFinishGapIgnoresAFutureDatedCompletion` (T5)

**Existing tests updated (cross-REQ impact):** none.

**Heavy verification plan:**
- Range: `ae7794f4b50938593766e6e3968cceb99cfadf26..5908d8a08e412e94c547b367dc6c09487c34fb58`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — both paths matched subtree `skills/do-work-board/tools/queue-kanban`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — both paths matched subtree `skills/do-work-board/tools/queue-kanban`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — both paths matched subtree `skills`

*Verified by work action*

## Heavy Verification Plan

- Base: `ae7794f4b50938593766e6e3968cceb99cfadf26`
- Target: `5908d8a08e412e94c547b367dc6c09487c34fb58`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — both paths matched subtree `skills/do-work-board/tools/queue-kanban`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — both paths matched subtree `skills/do-work-board/tools/queue-kanban`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — both paths matched subtree `skills`

## Heavy Verification Result

- Target: `5908d8a08e412e94c547b367dc6c09487c34fb58`; execution revision `5908d8a08e412e94c547b367dc6c09487c34fb58` (run's detached checkout, `QUEUE_KANBAN_BROWSER` set)
- `queue-kanban-javascript`: executed, exit 0, 8 s
- `queue-kanban-browser`: executed, exit 0, 89 s (no skip)
- `staged-skills`: executed, exit 0, 37 s

## Timing

Observed 2026-12-04T19:48:51Z to 2026-12-04T20:20:52Z: 32m 01s total, 40m 43s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 29m 30s | 2 |
| verification-gate | 5m 14s | 2 |
| review | 4m 18s | 1 |
| planning | 1m 10s | 1 |
| handback-merge | 31s | 1 |

Slowest stage: builder-work / builder worktree build, 22m 14s, outcome success.
Slowest command: verification-gate / repository gate, 2m 53s, exit 0, .
