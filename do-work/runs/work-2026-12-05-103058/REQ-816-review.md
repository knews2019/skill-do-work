## Review: REQ-816

**Approve** — the deletion is clean and no live code, rule or prose still names the two functions.
Route A | `c2810966..79ebd4c1` (merge of builder tip `0c9b263e`) | quick scan

### What's built
- `FindRepositoryRoot`, `ReserveNextRequestID` and their five private helpers are gone from `internal/repositorymodel/repository_model.go`, with the four tests that pinned only the allocator.
- `DiscoverRepository` is unchanged. Its `retired.md` refusal stays pinned by the renamed `TestDiscoverRepositoryRefusesUnreadableRetiredFile`.
- Two lessons lines no longer claim REQ allocation or an `atomicfile` import.

### Decisions / risks for you
- None. Two small leftovers are below, both report only.

### Findings

**Important:**
- None.

**Minor:**
- F1 `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:116` (with `:79-80`, `:199-205`, `:323-325`) — `RepositorySnapshot.ReservationFiles` and the `ReservationFile` type lost their only production reader. At `c2810966` the one non-test reader was `ReserveNextRequestID` (`repository_model.go:442`). Now `DiscoverRepository` still collects and sorts the markers, but only `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts` reads them. D-03 keeps `ReservationFile` because `ReservationFiles` uses it, and that reason is circular. This is the same unused-feature shape the REQ was written to remove. Deleting it also touches the core-cli discovery rules at `docs/product-requirements/core-cli.md:107` and `:132`, so it is not a silent cleanup. `RetiredRecords.HighestRequestNumber` (`retired_records.go:198`) is now test-only too, but D-03's reason for keeping it holds: its expected value lives inside the shared `retired-grammar-fixture` block that the board module's test must match byte for byte. — impact-negligible → report only

**Nit:**
- F2 `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go:210` — the new `snapshot.IsRetiredID("REQ-050")` assertion can never fail once the assertion above it passes. `IsRetiredID` returns false whenever `RetiredReadError` is set (`retired_records.go:217`), and `TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable` already pins that. — impact-negligible → report only

### Checks asked for by name

- **(a) Callers:** none remain. `git grep` at `79ebd4c1` for all seven deleted names across `skills/`, `docs/`, `_dev/` and `suite/` finds only `CHANGELOG.md` history and `core-cli.md:811`. Other hits are run artifacts and this REQ's own records under `do-work/runs/`, `do-work/working/` and `do-work/user-requests/`. `reservationStore` in `skills/do-work-board/tools/queue-kanban/allocate.go:69-91` is a local variable in a separate module, not a caller.
- **(b) Deleted tests:** each one pinned allocator code, except for behaviour of `DiscoverRepository` that they touched in passing. Successful `retired.md` parsing into `snapshot.Retired` is still covered by downstream tests that discover a fixture with `retired.md`, for example `internal/nextselection/retired_selection_test.go`, `internal/doctor/retired_doctor_test.go` and `internal/cleanup/retire_test.go`. Directory and relative-symlink refusal stay in `TestDiscoverRepositoryRefusesUnreadableRetiredFile`. Six-digit marker names (`REQ-000009`) stay in `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts`. Filename-versus-frontmatter ids stay in `TestCollisionEvidenceIncludesFilenameAndFrontmatterClaims`. One gap: no remaining test checks that `DiscoverRepository` succeeds when `do-work/.req-reservations` is a symlink, which `TestReservationDirectorySymlinkIsRefused` checked as a side effect. The walk does not follow it (`repository_model.go:199` needs a two-part path), and no production code reads the result (F1). So the gap does not matter.
- **(c) Lessons lines:** accurate. No non-test `.go` file in `internal/repositorymodel/` (`area_map.go`, `repository_model.go`, `retired_records.go`) imports `atomicfile`. Its only module import is `requestmodel`. The package no longer reserves or writes any number. It still parses markers and computes `HighestRequestNumber` (see F1), but those reads do not count as allocation.
- **(d) Requirements docs:** `core-cli.md:811` still reads correctly as an answered question: both functions are deleted, and no rule names them (that line is the only hit in the file). `areas.md:10` reads `covered`. `core-cli.md` has no open Known gap line: the only matches are the definition at `:9` and the answered record at `:810`.
- **(e) Entry paths:** no behaviour changed. `DiscoverRepository` has 22 production callers (publication, corehelpers, cleanup, finalization, runstatus, hookcommands, lifecycleadvance, knowledgecommands, repairvalidation), and the diff changes no line in its body. `RepositorySnapshot.ReservationFiles` has no production reader left (F1). `ErrRepositoryNotFound` is only wrapped at `repository_model.go:134`, and no code matches it with `errors.Is`. `FindRepositoryRoot` had no caller, so the root rule at `core-cli.md:22-25` is unchanged.
- **(f) Anti-bloat:** no unrequested helpers, options or files. The diff only deletes code, rewrites the package doc comment and edits two lessons lines. The one addition is the F2 assertion.
- **(g) Restatement sweep:** this diff changes what `repositorymodel` owns (no allocation, no `atomicfile` import). Its restatements are `lessons-do-work-cli.md:199` and `:223` (fixed), `prime-do-work-cli.md` (no mention) and the `core-cli.md` discovery rules (still true). The inherited elements from REQ-810, REQ-812 and REQ-809 were swept, and all their restatements still agree. Details are on the `## Review` line below.

### Requirements Checklist
- [x] grep confirms no non-test caller; both functions, their tests and their unused helpers are deleted; `go vet` is clean — delivered
- [x] Commands keep `--repo-root` or the current folder as the root; `capture-files` stays the only core writer of reservation markers — delivered (no runtime file outside `repositorymodel` changed)
- [x] `CHANGELOG.md` is untouched; the live lessons lines are corrected — delivered

### Acceptance Testing
**Result: Pass** (local unit tests only)
- `go vet ./internal/repositorymodel/` is clean, and `go test -count=1 ./internal/repositorymodel/` passes at a working tree equal to `79ebd4c1` for the CLI module.
- I did not rerun the integrator's green gate (`maintainer-verify.sh`, `GATE-EXIT=0`) or the probe. Both are recorded in the REQ.

### Suggested Additional Testing
- None. This is a deletion, and the probe was red at the base and green at the merge.

### Scores (on the record — not the headline)

**Overall: 95%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All three delivered |
| Code Quality | 95% | Clean deletion; F1 leftover surface |
| Test Adequacy | 90% | Coverage kept; F2 redundant assertion |
| Scope | 100% | Exactly the three `write_set` paths |
| Risk | None | No production caller touched |
| Acceptance | Pass | Unit tests and vet run locally |

### Follow-ups created
None (2 findings report only)

## Review

**Overall: 95%** | 2026-12-05T12:55:45Z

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
