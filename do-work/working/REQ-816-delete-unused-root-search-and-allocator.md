---
id: REQ-816
title: '[impact-negligible] Delete the unused upward root search and core REQ allocator'
status: claimed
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

<!-- D-XX counter: last used D-06. Next decision: D-07. -->
