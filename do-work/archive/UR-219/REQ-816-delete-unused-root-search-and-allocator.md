---
id: REQ-816
title: '[impact-negligible] Delete the unused upward root search and core REQ allocator'
status: completed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go, skills/do-work/tools/do-work-cli/lessons-do-work-cli.md]
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-05T10:57:18Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-05T10:52:35Z
dispatch_at: 2026-12-05T10:52:54Z
builder_handback_at: 2026-12-05T12:48:34Z
integration_at: 2026-12-05T12:48:46Z
review_at: 2026-12-05T12:56:43Z
kb_status: pending
commit: 79ebd4c14b1cbe16513c9fbc69486f09c2547e5d
heavy_verified_at: 2026-12-05T12:57:58Z
heavy_verified_revision: 79ebd4c14b1cbe16513c9fbc69486f09c2547e5d
completed_at: 2026-12-05T12:58:04Z
release_at: 2026-12-05T12:58:04Z
---
# Delete the Unused Upward Root Search and Core REQ Allocator
## What
Two tested functions in `internal/repositorymodel/repository_model.go` have no production caller: `FindRepositoryRoot` (near lines 130-152, an upward search for the project root) and `ReserveNextRequestID` (near lines 425-472, a REQ number allocator). Delete both with their tests and any helper only they use.
## Requirements
- Confirm with `grep -rn` across `skills/` that nothing outside tests calls either function, then delete them, their tests, and helpers left unused (`go vet ./...` stays clean).
- Commands keep using `--repo-root` or the current folder as the root (rule `### The repository root is the given path or the current folder`), and `capture-files` stays the only core writer of reservation markers.
- Do not edit `CHANGELOG.md` history. If a current doc or lessons line describes either function as live, correct that line.
## Why
Code that looks like a feature but has no caller misleads readers and the baseline. The owner ruled on 2026-12-05 to delete both.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-mechanical`: a focused change in the named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Confirmed via `grep -rn` across `skills/` that nothing outside tests calls `FindRepositoryRoot` or `ReserveNextRequestID`. Delete both plus exclusive helpers (`beforeReservationMarkerCreate`, `reservationStore`, `openReservationStore`, `isCurrent`, `closeStore`) and unused imports (`math`, `atomicfile`) in `repository_model.go`, clean up tests in `repository_model_test.go` (retaining `DiscoverRepository` directory/symlink `retired.md` refusal in `TestDiscoverRepositoryRefusesUnreadableRetiredFile`), and update the two stale package-routing/direction lines in `lessons-do-work-cli.md` (D-03 to D-06).
- [x] **[APPLY]:** Commit `0c9b263e` deleted `FindRepositoryRoot`, `ReserveNextRequestID`, their exclusive helpers (`beforeReservationMarkerCreate`, `reservationStore`, `openReservationStore`, `isCurrent`, `closeStore`) and unused imports in `repository_model.go`, cleaned up tests in `repository_model_test.go` (preserving `DiscoverRepository` directory and relative-symlink `retired.md` refusal in `TestDiscoverRepositoryRefusesUnreadableRetiredFile`), and updated the two stale lines in `lessons-do-work-cli.md`. No changes outside `write_set`.
- [x] **[UNIFY]:** `git diff --stat`: 3 files (+8/-329). `gofmt -l`, `go build ./...`, `go vet ./...`, `go test -count=1 ./internal/repositorymodel/...` (17 tests, 0.285s), `go test -run '^$' ./...` (all packages compile), and `REQ-816-probe.sh` all passed; `grep -rn` across `skills/` finds only historical `CHANGELOG.md:315`; no debug artifacts. Verified `repository_model.go`, `repository_model_test.go`, and `lessons-do-work-cli.md`.
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Decisions
The REQ has no open questions. Choices left open at capture are fixed here so the build and the GREEN probe agree.

- **D-01 (DECIDE & STATE, triage)** — Route A: the REQ names both functions, their file and test file, and `tdd: false`. No pre-flight (Route A records none). Value: no exploration overhead for a located mechanical deletion. Risk: none; triage is advisory.
- **D-02 (DECIDE & STATE, lessons)** — The capture-time drop of `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` stands (10,000 tokens over the 2,000 budget; `slugged: partial` allows no targeted form), so `## Required Lessons — Dropped for Budget` stays as written and `required_lessons` stays omitted.
- **D-03 (DECIDE & STATE, plan)** — Delete `FindRepositoryRoot`, `ReserveNextRequestID`, `beforeReservationMarkerCreate`, `reservationStore`, `openReservationStore`, `isCurrent`, `closeStore`, and unused imports (`math`, `internal/atomicfile`) from `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go`, and update its package doc comment. Keep `ErrRepositoryNotFound` (used by `DiscoverRepository`), `ReservationFile` (used by `RepositorySnapshot.ReservationFiles`), and `retired_records.go` (`HighestRequestNumber`/`HighestUserRequestNumber` are covered by the shared `retired-grammar-fixture` parity test with `queue-kanban` and sit outside this REQ's write set).
- **D-04 (DECIDE & STATE, plan)** — In `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go`, remove the `FindRepositoryRoot` assertion from `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts`, delete the allocator-only tests (`TestReserveNextRequestIDIsCollisionFreeAcrossEvidenceAndRaces`, `TestReserveNextRequestIDSkipsRetiredIDs`, `TestReservationDirectorySymlinkIsRefused`, `TestReservationDirectorySwapCannotRedirectMarker`), and replace `TestReserveNextRequestIDRefusesUnreadableRetiredFile` with `TestDiscoverRepositoryRefusesUnreadableRetiredFile` (keeping only the `DiscoverRepository` directory and relative-symlink `retired.md` refusal checks so no-follow symlink coverage is preserved). Drop unused imports (`errors`, `math`, `sort`, `strconv`, `sync`).
- **D-05 (DECIDE & STATE, scope)** — Add `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` to `write_set` to correct its two live lines describing `internal/repositorymodel/` as owning REQ allocation (Package routing) and importing `atomicfile` (Package direction). `skills/do-work/CHANGELOG.md` history is untouched per REQ requirement. `docs/product-requirements/core-cli.md` has no Known gap line for REQ-816 (only the answered-question log stating "No rule names them"), and `docs/product-requirements/areas.md` is untouched.
- **D-06 (DECIDE & STATE, probe)** — The GREEN probe `do-work/runs/work-2026-12-05-103058/REQ-816-probe.sh` checks that neither `FindRepositoryRoot` nor `ReserveNextRequestID` appears under `skills/do-work/tools/do-work-cli/` and runs `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts` and `TestDiscoverRepositoryRefusesUnreadableRetiredFile` by name in `./internal/repositorymodel/`, asserting a `--- PASS:` line for each. At base the probe fails because both symbols exist and the renamed discovery test does not yet exist.

- **D-07 (DECIDE & STATE, integrator, lessons)** — No bullet goes to `lessons-do-work-cli.md`. The builder proposed none, and the review's only lesson-shaped finding (F1, a field left with no reader) is a general deletion habit, not a do-work-cli trap; it stays in this REQ's `## Lessons Learned`. F1 itself is report only because removing `ReservationFiles` changes the core-cli discovery rules, which this REQ did not name.

<!-- D-XX counter: last used D-07. Next decision: D-08. -->

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)

**What was done:** Deleted the uncalled `FindRepositoryRoot` and `ReserveNextRequestID` with their private helpers (`beforeReservationMarkerCreate`, `reservationStore`, `openReservationStore`, `isCurrent`, `closeStore`), their allocator-only tests and the now-unused imports, and replaced the allocator's retired-file refusal test with `TestDiscoverRepositoryRefusesUnreadableRetiredFile` so the `DiscoverRepository` refusal stays pinned. Two lessons lines that described the package as owning REQ allocation and importing `atomicfile` were corrected. Merged at `79ebd4c1` from builder branch tip `0c9b263e` (one commit, `tdd: false`).

## Discovered Tasks

- none (from the builder hand-back)
- (from the review, F1) `RepositorySnapshot.ReservationFiles` and the `ReservationFile` type (`skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:116`, filled at `:201`, sorted at `:323`) lost their only production reader, the deleted `ReserveNextRequestID`; only `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts` reads them now. Removing them also changes the core-cli discovery rules (`docs/product-requirements/core-cli.md:107`, `:132`). → report only

## Qualification

**Gate records:** `advance --diff-range c2810966..79ebd4c1` reports phase `qualify` with the `qualify` gate record `satisfied` (provenance `merged_range`, no findings): P-A-U boxes ticked, no debug artifacts flagged. Route A, so no declared Scope to compare; the diff touches exactly the three `write_set` paths (`git diff c2810966..79ebd4c1 --stat`: 3 files, +8/-329).

**Requirement trace:**
- *Confirm no caller outside tests, delete both, their tests and unused helpers, `go vet` clean.* At the merge, `grep -rn -E 'FindRepositoryRoot|ReserveNextRequestID'` over `skills/`, `docs/`, `_dev/` and `suite/` finds only `CHANGELOG.md:368` (history) and the answered-question line `docs/product-requirements/core-cli.md:811`. Both names counted 4 and 12 hits at `c2810966` in `repository_model.go` and its test and 0 at `79ebd4c1`. The private helpers (`beforeReservationMarkerCreate`, `reservationStore`, `openReservationStore`, `isCurrent`, `closeStore`) are gone. `RetiredReadError` stays: `DiscoverRepository` sets it, and `defer-gate` and `IsRetiredID` still read it.
- *Commands keep `--repo-root` or the current folder; `capture-files` stays the only core writer of reservation markers.* No runtime file changed outside `repositorymodel`. The rule `### The repository root is the given path or the current folder` already says the program never searches upward. The only `.req-reservations` writers left are in `internal/publication/` (capture-files, and defer-gate's repair reservation, which was already there and is outside this REQ), plus the `cleanup-req-reservations` remover.
- *Do not edit CHANGELOG history; correct live doc or lessons lines.* No CHANGELOG changed. `lessons-do-work-cli.md` lines 199 and 223 no longer claim REQ allocation or an `atomicfile` import (D-05).

**Probe at the base:** the GREEN probe's symbol check fails at `c2810966` (both names present) and `TestDiscoverRepositoryRefusesUnreadableRetiredFile` did not exist there, so the probe is red at the base and green at the merge.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at `79ebd4c1` in the run's detached checkout (via `_dev/coordinated-runs/helpers/gate.sh`, 188 s, 1-minute load about 7-8), then `advance --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-05-103058/REQ-816-probe.sh`.
**Result:** ✓ Gate passed (`GATE-EXIT=0`). The probe passed at the merge (`advance` reports `BLOCKED-PROBE-SUCCEEDED`, raw status 0): both deleted names are absent under `skills/do-work/tools/do-work-cli/`, and `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts` and `TestDiscoverRepositoryRefusesUnreadableRetiredFile` print `--- PASS`.

**Red-green validation:** `tdd: false` (a deletion), so no RED commit. The probe is red at the base `c2810966` (both names present: 4 hits in `repository_model.go`, 12 in its test; the renamed test does not exist) and green at `79ebd4c1`.

**New tests added:**
- `TestDiscoverRepositoryRefusesUnreadableRetiredFile` (`internal/repositorymodel/repository_model_test.go`): replaces `TestReserveNextRequestIDRefusesUnreadableRetiredFile`, keeping only its `DiscoverRepository` checks (a `retired.md` directory and a relative symlink both set `RetiredReadError` and one warning).

**Existing tests updated (cross-REQ impact):**
- `repository_model_test.go` (from REQ-408 and REQ-777): the `FindRepositoryRoot` assertion left `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts`; the four allocator-only tests were deleted with the code they pinned.

**Heavy verification plan:**
- Range: `c2810966f2932d8d99db712cfee1dcb007a8214a..79ebd4c14b1cbe16513c9fbc69486f09c2547e5d`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — all three changed paths match subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: same argv with `--heavy-lane staged-skills` — the same three paths match subtree `skills`
- `updater`: same argv with `--heavy-lane updater` — same three paths
- `installer`: same argv with `--heavy-lane installer` — same three paths

*Verified by work action*

## Review

**Overall: 95%** | 2026-12-05T12:56:43Z

**Reviewer:** one Claude reviewer through the native Agent tool (general-purpose, foreground, no model override), because the builder was Gemini 4 Neon. Full report: `do-work/runs/work-2026-12-05-103058/REQ-816-review.md`. Route A quick scan.

**Integrator verification of findings:** F1 confirmed: `grep -rn ReservationFiles --include=*.go` outside tests shows only the field, its append at `repository_model.go:201` and its sort at `:323`; no reader. Deleting the field would also change the core-cli discovery rules, so it stays outside this REQ (report only). F2 confirmed: `IsRetiredID` returns false whenever `RetiredReadError` is set (`retired_records.go:217`), so the assertion is redundant but harmless (report only). Hand-back claims checked: the probe passes at `79ebd4c1`, the renamed test exists and passes, and no RED commit was claimed (`tdd: false`).

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 `repository_model.go:116`: `RepositorySnapshot.ReservationFiles` and `ReservationFile` lost their only production reader (the deleted allocator). D-03's reason for keeping `ReservationFile` is circular. — impact-negligible → report only
- F2 (nit) `repository_model_test.go:210`: the `IsRetiredID("REQ-050")` assertion is implied by the `RetiredReadError` assertion above it (`retired_records.go:217`). — impact-negligible → report only

**Acceptance:** Pass — `go vet` and `go test` for `internal/repositorymodel` pass locally. The integrator's gate and probe are taken from the REQ record.
**Restatement sweep:** redefined the scope of `repositorymodel` (it no longer allocates REQ numbers or imports `atomicfile`). Restatements checked: `lessons-do-work-cli.md:199,223` (fixed), `prime-do-work-cli.md` (none), and `core-cli.md:107,132,811` (still true). Inherited elements swept at `79ebd4c1`, all still agreeing: REQ-810's `now` JSON `utc_instant` (`core-cli.md:186`, `commands_test.go:46`, `result_model.go:792`), REQ-812's `not_git_repository` with no `<git-repository>` placeholder (no hit outside `CHANGELOG.md`), and REQ-809's folded-block refusal (`core-cli.md:217`, `request_model.go:195-198`). `unread for the sweep: REQ-808, REQ-811, REQ-813, REQ-814, REQ-815`
**Suggested testing:** 0 items
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `c2810966f2932d8d99db712cfee1dcb007a8214a`
- Target: `79ebd4c14b1cbe16513c9fbc69486f09c2547e5d`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the three changed paths match subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the three changed paths match subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the three changed paths match subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the three changed paths match subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `79ebd4c14b1cbe16513c9fbc69486f09c2547e5d`
- Execution revision: `79ebd4c14b1cbe16513c9fbc69486f09c2547e5d` (run checkout `.git/work-run-work-2026-12-05-103058/drain-head`, `QUEUE_KANBAN_BROWSER` set)
- `do-work-cli-integrations`: executed, exit 0, 102 s
- `staged-skills`: executed, exit 0, 39 s
- `updater`: executed, exit 0, 75 s
- `installer`: executed, exit 0, 36 s

## Lessons Learned

- **What worked:** a probe that checks the deleted names are absent and runs the kept discovery tests by name was red at the base and green at the merge with no RED commit.
- **What didn't:** nothing went wrong. The review found that deleting the allocator left `RepositorySnapshot.ReservationFiles` with no production reader (report only).
- **Worth knowing:** before deleting a function, list what only it reads, not only what only it calls; a field it alone consumed becomes dead data that the compiler does not flag.

## Orientation

`internal/repositorymodel/` now only discovers do-work records (paths, collisions, retired ids) and never reserves or writes a REQ number; the core reservation-marker writers live in `internal/publication/` (see `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`).

## Timing

Observed 2026-12-05T10:53:30Z to 2026-12-05T12:57:59Z: 2h 04m 29s total, 2h 12m 36s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1h 57m 29s | 2 |
| verification-gate | 8m 16s | 2 |
| planning | 3m 17s | 1 |
| review | 3m 13s | 1 |
| handback-merge | 21s | 1 |

Slowest stage: builder-work / builder worktree build, 1h 55m 05s, outcome success.
Slowest command: verification-gate / heavy drain, 4m 35s, exit 0, .
