# REQ-816 hand-back (delete the unused upward root search and core REQ allocator)

Route A (D-01). No pre-flight recorded: Route A records none. Branch `worktree-agent-REQ-816-delete-unused-root-search-and-allocator`, tip `0c9b263e`, base `b126b7c8`.

## Commits
- `0c9b263e` [REQ-816] Delete unused FindRepositoryRoot and ReserveNextRequestID (`tdd: false`, no RED commit)

## Files
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (modified): deleted `FindRepositoryRoot`, `ReserveNextRequestID`, `beforeReservationMarkerCreate`, `reservationStore`, `openReservationStore`, `isCurrent`, `closeStore`, and unused imports (`math`, `internal/atomicfile`); updated the package doc comment so it no longer claims request reservation allocation. Kept `ErrRepositoryNotFound` (used by `DiscoverRepository`) and `ReservationFile` (used by `RepositorySnapshot.ReservationFiles`).
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go` (modified): removed the `FindRepositoryRoot` assertion from `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts`; deleted `TestReserveNextRequestIDIsCollisionFreeAcrossEvidenceAndRaces`, `TestReserveNextRequestIDSkipsRetiredIDs`, `TestReservationDirectorySymlinkIsRefused`, and `TestReservationDirectorySwapCannotRedirectMarker`; replaced `TestReserveNextRequestIDRefusesUnreadableRetiredFile` with `TestDiscoverRepositoryRefusesUnreadableRetiredFile` (retaining only the `DiscoverRepository` directory and relative-symlink `retired.md` refusal checks); dropped unused imports (`errors`, `math`, `sort`, `strconv`, `sync`).
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified): removed `, and REQ allocation` from the `internal/repositorymodel/` Package routing bullet (line 196) and `and atomicfile` from the `repositorymodel` Package direction sentence (line 220).
- No change to `skills/do-work/CHANGELOG.md` (history preserved per REQ), `internal/repositorymodel/retired_records.go` / `retired_records_test.go` (shared parity fixture with `queue-kanban`, outside write set), `docs/product-requirements/core-cli.md` (no Known gap line for REQ-816; only the historical answered-questions entry saying "No rule names them"), or `docs/product-requirements/areas.md`.

## Scope changes
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` joined `write_set` at plan time (D-05) because REQ-816's third requirement asks to correct any live doc or lessons line that describes either function as live.
- `docs/product-requirements/core-cli.md` was NOT edited because it has no Known gap line for REQ-816 (line 816 is the answered-question record). `docs/product-requirements/areas.md` is untouched.

## Red-green evidence
- `tdd: false`: no RED commit.
- GREEN probe `do-work/runs/work-2026-12-05-103058/REQ-816-probe.sh`:
  - At base `b126b7c8`: failed as expected (`deleted symbol still present:` listing `FindRepositoryRoot` and `ReserveNextRequestID` in `repository_model.go` and `repository_model_test.go`).
  - At `0c9b263e`: passed (`REQ-816 probe: deleted symbols absent and 2 tests passed`).

## Verification
- `grep -rn -E 'FindRepositoryRoot|ReserveNextRequestID' skills/` in the worktree: only `skills/do-work/CHANGELOG.md:315` (historical entry, untouched per REQ).
- `gofmt -l internal/repositorymodel`: empty.
- `go build ./...` (from `skills/do-work/tools/do-work-cli`): exit 0.
- `go vet ./...`: exit 0, clean.
- `go test -count=1 -v ./internal/repositorymodel/...`: all 17 tests PASS (0.285 s).
- `go test -run '^$' ./...`: every package in `do-work-cli` compiles its tests cleanly.
- `bash do-work/runs/work-2026-12-05-103058/REQ-816-probe.sh` in the worktree: `REQ-816 probe: deleted symbols absent and 2 tests passed`.
- `bash _dev/tests/quiet-grep-pipeline-audit.sh`: passed (191 tracked shell files); the untracked probe was checked by hand (uses here-strings `grep -q ... <<<"$output"`, no `| grep -q`, no process substitution).
- Repository gate (`_dev/tests/maintainer-verify.sh`) not run (the integrator runs it).
- Prime rules for the Kanban board: none applied, no board file changed.

## P-A-U
- `[PLAN]`, `[APPLY]`, `[UNIFY]` checked in `do-work/working/REQ-816-delete-unused-root-search-and-allocator.md`.

## Decisions
- D-01 Route A, no pre-flight.
- D-02 Capture-time drop of `lessons-do-work-cli.md` stands (10,000 tokens > 2,000 budget, `slugged: partial`).
- D-03 Deleted `FindRepositoryRoot`, `ReserveNextRequestID`, `beforeReservationMarkerCreate`, `reservationStore`, `openReservationStore`, `isCurrent`, `closeStore`, and imports `math` and `atomicfile`; kept `ErrRepositoryNotFound`, `ReservationFile`, and `retired_records.go`.
- D-04 Cleaned up tests in `repository_model_test.go`, replacing `TestReserveNextRequestIDRefusesUnreadableRetiredFile` with `TestDiscoverRepositoryRefusesUnreadableRetiredFile` so `DiscoverRepository`'s directory and relative-symlink `retired.md` refusal stays covered.
- D-05 Added `lessons-do-work-cli.md` to `write_set` to fix lines 196 and 220; left `CHANGELOG.md`, `core-cli.md` (no Known gap line for REQ-816), and `areas.md` untouched.
- D-06 GREEN probe checks absence of both deleted symbols under `skills/do-work/tools/do-work-cli/` and asserts PASS lines for `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts` and `TestDiscoverRepositoryRefusesUnreadableRetiredFile`.
Full text in `do-work/working/REQ-816-delete-unused-root-search-and-allocator.md` (`## Decisions`).

## Discovered Tasks
- None.

## Integration seams
- Write set (`internal/repositorymodel/repository_model.go`, `internal/repositorymodel/repository_model_test.go`, `lessons-do-work-cli.md`) does not overlap with REQ-814 (`internal/publication`), REQ-815 (`internal/corehelpers`), or REQ-817 (`internal/cleanup`), nor with REQ-809..813 (none edited `lessons-do-work-cli.md` lines 196/220; if any integrator adds a lesson bullet earlier in `lessons-do-work-cli.md`, the two hunks are in the bottom `## Package routing` / `## Package direction` sections and merge cleanly).
- `docs/product-requirements/core-cli.md` is untouched by REQ-816, so no conflict there.

## Proposed CHANGELOG entry
**Remove Unused Upward Root Search and Core REQ Allocator**: deleted the uncalled `FindRepositoryRoot` and `ReserveNextRequestID` helpers (and their private reservation-store code) from `do-work-cli`'s `internal/repositorymodel` package. What changes for an installed copy: no user-facing CLI behavior changes; commands continue to use `--repo-root` or the current folder, and `capture-files` / `defer-gate` remain the only core reservation-marker writers.

## Proposed lesson
- none
