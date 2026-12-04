---
id: REQ-805
title: 'Addendum: board verify finish-gap line ignores a future-dated completion stamp'
status: claimed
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
claimed_at: 2026-12-04T19:48:40Z
dispatch_at: 2026-12-04T19:48:51Z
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
## Required Lessons — Dropped for Budget
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — cost 10,000 tokens (bare only: `slugged: partial`); matches "Changing queue-kanban model, parser, UI …"; relevant family `paired-predicate-drift` (the claim loop and the completion loop are two readers of one skew rule, and only one carried the guard).
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-217/input.md` (consumer-repo follow-up on REQ-796: a future-dated completion stamp hides the run-level line).*
