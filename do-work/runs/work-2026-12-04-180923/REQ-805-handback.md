# REQ-805 hand-back (board verify finish-gap line ignores a future-dated completion stamp)

Route A. Branch `worktree-agent-REQ-805-finish-gap-ignores-future-completion`, tip `f6ddeef73b5d13d5c0c9660742f0c3da46e2c5ea`, base main `cc4b8f1c`. No pre-flight (Route A).

## Commits
- `18fb4725` [REQ-805] RED: T5 pins a future-dated completion hiding the finish-gap line
- `f6ddeef7` [REQ-805] GREEN: board verify finish-gap line skips a future-dated completion

## Files
- `skills/do-work-board/tools/queue-kanban/verify_test.go` — added `TestVerifyFinishGapIgnoresAFutureDatedCompletion` (T5) after T4, using `runFinishGapFixture`, `finishGapClaimFixture`, `finishGapResolvedFixture`.
- `skills/do-work-board/tools/queue-kanban/verify.go` — `appendFinishGapFinding`: the completion loop condition gains `!doneTicket.CompletionTime.After(skewHorizon)`; the doc comment gains one sentence saying a future-dated completion is skipped too.

`git diff --stat cc4b8f1c HEAD`: verify.go 3+/2-, verify_test.go 23+.

## Scope changes
None. The two files the REQ's `write_set` names. The doc-comment sentence keeps the function comment true (D-03). `git grep` found no other copy of the clock rule under `skills/` (status-guide.md does not restate it).

## Red-green evidence
- RED (`18fb4725`): `go test -count=1 -run TestVerifyFinishGap -v .` → T1-T4 PASS; `verify_test.go:485: got 0 finish-gap findings, want exactly 1` → `--- FAIL: TestVerifyFinishGapIgnoresAFutureDatedCompletion`. The stated reason: the future completion became the clock start and the line stayed hidden.
- GREEN probe at main `cc4b8f1c`: `bash do-work/runs/work-2026-12-04-180923/REQ-805-probe.sh` → `FAIL: no PASS line for TestVerifyFinishGapIgnoresAFutureDatedCompletion`.
- GREEN probe at `f6ddeef7` (worktree): `PASS: REQ-805 finish-gap T1-T5`, exit 0.

## Verification
- `gofmt -l` clean; `go vet ./...` clean (queue-kanban).
- `go test -count=1 ./...` in `skills/do-work-board/tools/queue-kanban`, final run at `f6ddeef7`: `ok ... 99.221s`, exit 0 (load average 25).
- Two earlier full runs (load 5-7, one before and one after the GREEN edit was in the tree) each failed only `TestLegacyStrictEntryPointsRejectZeroProbes/browser`: its child process `TestMaintainerStrictBrowserBehaviorLane` has a `-test.timeout=30s` budget and timed out at 29 s, with every browser probe skipping (no browser). Rerun alone: `ok ... 30.329s`. Not related to `verify.go`; the third full run passed.
- No contract scripts named by the REQ. Repository gate not run (integrator's job).

## Decisions
D-01 to D-05 are in the REQ file `## Decisions`. The integrator should know:
- D-02: `required_lessons` now names `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md#paired-predicate-drift`, and the capture's "Required Lessons — Dropped for Budget" section was removed (narrowed instead of dropped).
- D-04: T5 checks the full detail string with exact equality and does not check the total finding count, so a later finding for the future stamp itself (out of scope) would not break it.
- D-05 prime rules applied: normal skill patch release by the integrator (no tool changelog); no `model.go`, `testing.go` or `web/board-core.js` edit (no parsed field, and the Go/JS skew pair is reused, not changed); no binary or `build/` output committed; no new write surface.

## P-A-U
- PLAN: one condition in the completion loop reusing `skewHorizon`, plus T5 beside T1-T4 (D-03, D-04).
- APPLY: exactly that, in the two `write_set` files.
- UNIFY: `git diff --stat cc4b8f1c HEAD` shows only the two files; both reviewed; gofmt and go vet clean; no debug output.

## Discovered Tasks
None.

## Proposed CHANGELOG entry
**Board verify no longer hides the "claimed, none finished" line behind a completion stamp dated in the future.** For an installed copy: `queue-kanban verify` (the board's VERIFY panel) now ignores a `completed_at` more than 2 minutes ahead of the clock when it decides how long claims have waited without a finish, the same way it already ignores a future `claimed_at`. Before, one such stamp (for example local time written with a `Z` suffix) hid the `claims-without-recent-finish` line for hours.

## Proposed lesson
- [family: paired-predicate-drift] When a function reads two kinds of stamps against one clock, every loop applies the same skew guard: REQ-796's claim loop skipped a future `claimed_at`, its completion loop did not, and a future `completed_at` hid the line. Pin the second loop with a fixture whose stamp the first loop already rejects.
