# Review: REQ-819 (defer-gate refuses a repair number held at any digit width, and the unused reservation snapshot goes)

**Approve.** Both parts work as the REQ asks, and no check order, finding code or exit code changed. Two Minor findings, both report only.
Route B | merge `8e69bc00` (range `d3d5892c..8e69bc00`) | reviewer: Claude, independent of the Codex builder

## What's built

- `defer-gate` create mode now calls the shared `heldRequestPaths` helper (`internal/publication/defer_gate.go:151`). A repair number held by any REQ filename id or frontmatter id, at any digit width, is refused as `DEFER-GATE-REPAIR-COLLISION`, and the refusal names every holding path, sorted.
- The discovery walk no longer builds or sorts the reservation projection. `ReservationFile`, `RepositorySnapshot.ReservationFiles`, `reservationNumberPattern` and `requestNumberFromReservationName` are gone from `internal/repositorymodel/repository_model.go`. The walk still enters `do-work/.req-reservations/`, so a REQ-named file in a nested folder there stays a stray path for `doctor`.

## Decisions / risks for you

None. One side effect is a gain: a repair number that matches the parent's own number at another width (parent `REQ-101`, repair `REQ-0101`) is now refused with the parent path. Before, the exact lookup let it through.

## Findings

**Minor:**

- F1 · `docs/product-requirements/core-cli.md:584` · The Proof line of the rule "Any spelling of a number blocks a new capture or repair" (line 583) does not name the new test `TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth`. The rule's clause "a number that an existing REQ file holds … is refused" covers the new repair, but its Proof line lists only capture tests for that clause. Failure scenario: someone audits rule-to-test coverage for the repair side and finds no named proof, even though the test exists. Fix: append `TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth` to that Proof line. — impact-negligible → report only
- F2 · `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go:220-232` (pre-existing in the REQ-814 helper, now also reached by `defer-gate`) · `heldRequestPaths` parses claimed ids with `publicationReservationNumber` (`reservations.go:34`, pattern `^REQ-([0-9]+)$`, case-sensitive). The repository's own collision evidence parses ids with `(?i)^REQ-0*([0-9]+)` (`repository_model.go:25`, used at `:262-267`). Failure scenario, verified with a scratch-copy probe test: `do-work/archive/REQ-009-lower.md` with frontmatter `id: req-0905`, then `defer-gate` create with repair `REQ-905` returns a nil refusal and plans the repair. After the write, the snapshot's collision evidence would see two files that claim `REQ-905`. Filename ids are safe because `FilenameID` is already normalized to `REQ-NNN`. Fix: parse claimed ids in `heldRequestPaths` with the same case-insensitive rule the snapshot uses (for example, export the repositorymodel number parser), which also covers `capture-files`. Only matters if a lowercase frontmatter id can exist. — impact-negligible → report only

No Important or Critical findings.

## Required checks

### 1. Entry-path sweep

Every path that mints or checks a REQ number, found with `git grep` for `heldRequestPaths`, `existingReservationMarkers(`, `canonicalReservationPath(`, `RequestsByID[`, `MutationCreate` and `next-req`:

| Entry path | Where | Result |
|---|---|---|
| `capture-files` | `BuildCapturePlan`, `capture_files.go:124-146` | Unchanged. Canonical marker path, then markers, then `heldRequestPaths`, then retired list. |
| `defer-gate` create mode | `defer_gate.go:147-176` | Fixed. `heldRequestPaths` at `:151`, then retired read error `:156`, retired list `:159`, markers `:162`, destination `:165`. Same order as before. |
| `defer-gate` fold mode | `matchingGateRepairs` `defer_gate.go:300`, fold branch `:102-146` | Unchanged. Fold mints no number: it requires the one matching repair to carry exactly `gate.RepairID` at exactly `repairPath` (`:106`). |
| `defer-gate` markers (both modes) | `existingReservationMarkers` call `defer_gate.go:95`, `reservations.go:46` | Unchanged. Still width-agnostic and reads markers through its own rooted reader. |
| Board `next-req` | `skills/do-work-board/tools/queue-kanban/allocate.go:46` | Not affected. It takes one past the highest number in any REQ file at any width, the retired list and markers, so it never issues a held lower number. Its own `requestNumberFromReservationName` (`allocate.go:220`) is a separate module, not a reader of the deleted snapshot symbols. |
| Other callers | `answer.go:928` `appendCreate`, `release.go:108`; `RequestsByID[` readers in `lifecycleadvance`, `requeststate`, `cleanup`, `dependencygraph`, `runstatus`, `repairvalidation` | None mint a REQ number. The `RequestsByID` readers look up existing REQs. |

(a) Pass. The new test holds a filename-and-frontmatter hold (`archive/REQ-005-x.md`), a frontmatter-only hold (`archive/REQ-006-frontmatter-hold.md` with `id: REQ-00005`) and a filename-only hold (`queue/REQ-000005-filename-hold.md` with `id: REQ-007`), asks for `REQ-0005`, and requires all three paths in order. The old exact lookup is a strict subset of the new check: any key equal to a valid `gate.RepairID` parses to the same number. Scratch probes confirmed an exact hold is still refused, and the parent-at-another-width case is refused. One gap: F2 (lowercase frontmatter id).

(b) Pass. Fold mode and the reservation, retired-list and destination checks are byte-for-byte unchanged. The only change inside create mode is line 151-152.

(c) Pass. `git grep` for `ReservationFiles`, `ReservationFile\b`, `reservationNumberPattern` and `requestNumberFromReservationName` over `skills`, `_dev`, `docs`, `suite`, `*.sh` and `*.go` (excluding `do-work/`, `ai-reports/` and changelogs) finds only the board's own `requestNumberFromReservationName` and an unrelated local variable `reservationFile` in `allocate.go`. `doctor` still reports a nested stray: a scratch repository with `do-work/.req-reservations/nested/REQ-005-stray.md` and a direct marker `REQ-006` gave exactly one `STRAY-REQUEST` naming the nested path, built from the merge tree. The direct marker was not reported.

(d) Pass. Line 107 now says the walk ignores direct files in `do-work/.req-reservations/` and reports REQ-named files in visible subfolders as stray paths. The code matches: direct files return at `repository_model.go:191`, nested hidden folders are skipped at `:185`, nested REQ-named files go to `StrayRequestPaths` at `:230`. Its Proof test `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts` (`repository_model_test.go:27`) asserts the exact stray list (nested path plus `user-requests/REQ-006-stray.md`, so the direct `REQ-005-direct.md` is excluded) and no collision entries. Line 132 drops reservation order. Its Proof tests `TestDiscoverRepositoryRetainsRootRunManifestEvidence` (`:260`) and `TestCollisionEvidenceNormalizesNumericFrontmatterIdentity` (`:154`) exist. See F1 for the Proof line at 584.

(e) Pass. The finding code `DEFER-GATE-REPAIR-COLLISION` and its reason text are unchanged. Exit codes come from the generic refusal mapping, which this diff does not touch. Only the path list grew from the first match to all matches, as the REQ asks.

### 2. Anti-bloat count

Zero. No new helper, option, file or flag. The fix reuses `heldRequestPaths`. The test file change adds one focused test and swaps five deleted-parser fixtures for two lines that pin the walk behavior the deletion had to keep. The one added code comment (`repository_model.go:184`) states why the hidden-folder exception remains.

### 3. Builder's proposed lesson

"Before removing a snapshot projection, trace the traversal it enabled. The reservation markers had no reader, but the same directory walk still exposed nested stray REQ files to doctor."

**Confirm, low priority.** It is true: the hidden-folder exception at `repository_model.go:185` exists so the walk could read markers, and it is also what lets nested REQ files under `.req-reservations/` reach `doctor`. Deleting the exception with the projection would have silently dropped those `STRAY-REQUEST` findings, and no test pinned that before this REQ. It is a near miss, not a shipped defect, and the new test assertion plus the code comment now guard it. Record it as one compact line only if the lessons satellite (`lessons-do-work-cli.md`, about 127 KB) has room; skipping it loses little.

## Requirements Checklist

- [x] Creating a repair refuses any number held by a REQ filename or frontmatter id at any width — delivered (F2 notes the lowercase-frontmatter edge)
- [x] Existing collision code and exit behavior, with every holding path — delivered
- [x] Snapshot omits reservation markers while discovery keeps nested stray-path evidence — delivered
- [x] CLI builds and both packages pass — delivered
- [x] Fix shares the existing helper, no second matcher — delivered
- [x] `core-cli.md` lines 107 and 132 and their Proof lines updated — delivered

## Acceptance Testing

**Result: Pass**

- `go build ./...`, `go vet` on `publication`, `repositorymodel`, `doctor`: clean. `gofmt -l` on both packages: empty.
- `go test -count=1 ./internal/repositorymodel/ ./internal/doctor/`: ok. `go test -count=1 -run 'DeferGate|Capture' ./internal/publication/`: ok.
- Scratch probes in a copy of the merge tree (scratchpad only): exact hold refused, parent-at-other-width refused, lowercase frontmatter hold not refused (F2), `doctor` reports the nested stray and not the direct marker.
- Not redone: repository gate at `8e69bc00` and RED failure at `c22e415c` (integrator's evidence, consistent with the code read).

## Suggested Additional Testing

- Add a case-insensitive frontmatter hold to the held-number tests if F2 is fixed.

## Scores (on the record, not the headline)

**Overall: 95%**

| Dimension | Score | Notes |
|---|---|---|
| Requirements | 96% | All criteria met; F2 edge is pre-existing |
| Code Quality | 98% | One-line reuse of the shared helper; clean deletion |
| Test Adequacy | 90% | Strong RED test and walk pin; F1 Proof line gap |
| Scope | 100% | Five declared files, five touched |
| Risk | Low | Behavior is a strict superset of the old check |
| Acceptance | Pass | Build, vet, tests and probes pass |

## Follow-ups created

None (2 findings report only).

---

## Review

**Overall: 95%** | 2026-12-05T17:46:19Z

| Dimension | Score |
|-----------|-------|
| Requirements | 96% |
| Code Quality | 98% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** F1 `docs/product-requirements/core-cli.md:584` Proof line of "Any spelling of a number blocks a new capture or repair" omits `TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth` — impact-negligible → report only; F2 (pre-existing, REQ-814 helper) `internal/publication/capture_files.go:220` `heldRequestPaths` matches frontmatter ids case-sensitively while the snapshot's collision evidence is case-insensitive, so `id: req-0905` does not block repair `REQ-905` (scratch probe) — impact-negligible → report only
**Acceptance:** Pass — build, vet, repositorymodel/doctor/publication tests, gofmt and scratch probes pass at `8e69bc00`
**Restatement sweep:** redefined `DEFER-GATE-REPAIR-COLLISION` held-number condition (exact id → any width, all paths) and the discovery walk's `.req-reservations` handling; restatements checked in `core-cli.md` (107, 132, 583-584), `work-reference.md:354`, `work-exploration-reference.md:47`, board `allocate.go`; only F1 stale
**Suggested testing:** 1 item
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
