## Review: REQ-777

**Approve** — Both REQ allocators and the capture UR/REQ prose now read `do-work/archive/retired.md` using one strict line grammar, with one follow-up gap in `defer-gate`'s collision check and minor test/edge-case gaps left report-only.
Route B | `57c4ac71` (range `600059b9..57c4ac71`)

### What's built
- REQ-777 (id allocators never reuse a retired REQ or UR id, from UR-202 section C3, retiring old finished requests behind a baseline) adds twin parsers (`ParseRetiredRecords` in the CLI module and `parseRetiredRecords` in the board module) locked to one byte-identical fixture block.
- Both `ReserveNextRequestID` and `nextRequestNumber` include the highest retired REQ number before reserving, change nothing when `retired.md` is absent, refuse before creating markers when `retired.md` is unreadable, and return an exhaustion error at `math.MaxInt`.
- `skills/do-work/actions/capture.md:78` names `do-work/archive/retired.md` for both REQ and UR sequences, and `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md:10` lists the new source.

### Decisions / risks for you
- **D-10 (`math.MaxInt` exhaustion):** Sound. Both loops stop before signed integer wraparound, including on a collision at `math.MaxInt`.
- **D-11 (unlistable `do-work/` or `do-work/archive/` sets `RetiredReadError`):** Narrowed to three exact paths (`do-work`, `do-work/archive`, `do-work/archive/retired.md`), so unrelated walk errors do not block allocation. However, it misses a symlinked or non-directory `do-work/archive`, replaces the directory-level warning text for non-allocator callers, and has no unit test (see M1, M2).
- **`capture-files` does not check `archive/` or `retired.md`:** `BuildCapturePlan` (`skills/do-work/tools/do-work-cli/internal/publication/capture_files.go`) never runs `DiscoverRepository` and validates only `.req-reservations/` and destination paths. That pre-existing boundary means capture relies on the agent following `capture.md:78`; `defer_gate.go` already runs `DiscoverRepository` and does have a real collision-guard gap (see I1).

### Findings

**Important:**
- **I1** [`skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go:147-149`](skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go:147-149) — `BuildDeferGatePlan` already loads `RepositorySnapshot` (line 79) and blocks reusing claimed REQ ids via `snapshot.RequestsByID[gate.RepairID]`, but it ignores `snapshot.RetiredReadError` and `snapshot.Retired`. **Failure scenario:** After REQ-776 (retire command) removes `REQ-050` into `retired.md`, a gate-deferral caller proposing `repair_id: "REQ-050"` passes both `RequestsByID` and `.req-reservations/` and creates a duplicate `REQ-050`. **Suggested fix:** In create mode, refuse with `DEFER-GATE-INSPECTION-FAILED` when `snapshot.RetiredReadError != ""` and with `DEFER-GATE-REPAIR-COLLISION` when `snapshot.Retired.HasRequest(repairNumber)` is true, plus a unit test in `defer_gate_test.go`. (Out of REQ-777's declared `write_set`, so not counted as scope drift.) — `impact-rule-change` → report only

**Minor:**
- **M1** [`skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:183-209`](skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:183-209) — CLI `DiscoverRepository` checks `retired.md` only inside `filepath.WalkDir`, which does not follow symlinks and returns `entryError == nil` with `IsDir() == false` when `do-work/archive` is a symlink or a regular file; D-11 also replaces the directory warning `"cannot inspect %s: %v"` with `"cannot inspect retired records %s: %v"`. **Failure scenario:** When `do-work/archive` is a symlink to a folder containing `retired.md` (with `REQ-050`), `DiscoverRepository` records no error and `ReserveNextRequestID` allocates `REQ-001` while `queue-kanban`'s `readRetiredRecords` (`allocate.go:115`) either reads it (in-repo symlink) or refuses (out-of-repo symlink / regular file). Also, an unreadable `do-work/` blames `archive/retired.md` in warnings for non-allocator callers (`doctor`, `next`, `cleanup`). **Suggested fix:** Inspect `archive` and `archive/retired.md` through `discoveryRoot.Lstat` (refusing symlinked/non-dir `archive`), and keep the original `"cannot inspect %s: %v"` warning alongside setting `RetiredReadError`. — `impact-rule-change` → report only
- **M2** [`skills/do-work-board/tools/queue-kanban/allocate_test.go:157-170`](skills/do-work-board/tools/queue-kanban/allocate_test.go:157-170), [`skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go:273-293`](skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go:273-293) — Both refusal tests make `retired.md` a directory only; neither tests a symlinked `retired.md`, and CLI has no unit test for D-11 (unlistable `do-work/` or `do-work/archive/`). **Failure scenario:** Changing `root.Lstat` to `root.Stat` in `allocate.go:115` would follow a symlinked `retired.md` in violation of D-05 and `capture.md:78`, yet `TestNextRequestNumberRefusesUnreadableRetiredFile` would still pass because `Stat` on a directory also fails `IsRegular()`. **Suggested fix:** Add a symlink subtest (`os.Symlink` to a regular file) to both refusal tests and add a CLI unit test for D-11. — `impact-rule-change` → report only
- **M3** [`skills/do-work/actions/work-reference.md:352`](skills/do-work/actions/work-reference.md:352) — Per-REQ restatement check: `"Scan the same request and .req-reservations/ evidence as capture, propose read-only max+1"` restates capture's allocation sources without naming `do-work/archive/retired.md`. **Failure scenario:** An agent authoring a `defer-gate` manifest follows the explicit list on line 352 without reopening `capture.md:78` and proposes a retired REQ id. **Suggested fix:** Add `do-work/archive/retired.md` to that phrase or cite `actions/capture.md`'s scan rule without restating a partial source list. — `impact-user-visible` → report only
- **M4** [`skills/do-work/actions/capture.md:78`](skills/do-work/actions/capture.md:78) — Line 78 names `` `REQ-N` record lines `` and `` `UR-N` record lines `` without showing the column-0 `- ` prefix from D-01. **Failure scenario:** Because no Go tool allocates UR ids yet, a capture agent reading or grepping `retired.md` by hand can count a prose mention (like `REQ-999` inside a retired title or `## What` sentence) as a record line. **Suggested fix:** Spell them as `` `- REQ-N` record lines (starting at column 0) `` and `` `- UR-N` record lines ``. — `impact-user-visible` → report only

**Nit:**
- **N1** [`skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go:94-99`](skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go:94-99), [`skills/do-work-board/tools/queue-kanban/retired_records_test.go:94-99`](skills/do-work-board/tools/queue-kanban/retired_records_test.go:94-99) — The `tabs and code fences` subtest sits outside `// retired-grammar-fixture:begin`..`:end`, so the probe's byte-for-byte check does not lock tab or fence cases across modules. **Failure scenario:** One module's tab/fence test can be edited without failing the shared-fixture diff. **Suggested fix:** Move the fence and tab-delimited lines into `retiredGrammarFixtureLines` inside the marked block. — `impact-negligible` → report only

### Focused Checks (1–7)
1. **Grammar & fixture:** Both parsers (`retired_records.go` in CLI and board) compile `^- (REQ|UR)-([0-9]+)(?:[ \t]|$)`, split on `\n` (`strings.SplitSeq`, valid on Go 1.24 and 1.26), strip trailing `\r`, parse with `strconv.Atoi` (skipping overflow), and ignore code fences — matching D-01 exactly. `diff -u` confirms the marked blocks between `// retired-grammar-fixture:begin` and `:end` are byte-identical and cover padding (`REQ-050`/`REQ-7`, `UR-020`/`UR-5`), bad tokens (`REQ-12abc`, `UR-77x`, `-REQ-904`, `* REQ-901`, `- see REQ-902`), overflow (`REQ-99999999999999999999999`), lowercase (`req-903`), and nested bullets (`  - REQ-900`). Tabs and fences are tested in an unmarked subtest (N1).
2. **Both allocators & missed paths:** Both `ReserveNextRequestID` and `nextRequestNumber` include `HighestRequestNumber()` before reservation, leave absent-file behavior unchanged, and refuse unreadable `retired.md` before creating `.req-reservations/` or any marker. Checked `internal/publication/capture_files.go` (no allocator, does not call `DiscoverRepository` or check `archive/`), `internal/corehelpers/reservations.go` (marker cleanup only, not an allocator), and `internal/publication/defer_gate.go` (calls `DiscoverRepository` and enforces REQ non-reuse via `RequestsByID`, missing `Retired`/`RetiredReadError` — flagged as I1). No Go UR allocator exists; all other UR/REQ creation prose delegates to `capture.md` except `work-reference.md:352` (M3).
3. **D-10 and D-11:** D-10 is sound in both allocators. D-11 does not refuse for unrelated walk errors (exact match on `doWorkRoot`, `archive`, and `archive/retired.md` only), but misses symlinked/non-directory `do-work/archive` and overwrites the directory-level warning message (M1).
4. **`capture.md:78` prose:** Correct for REQ, UR, absent-file skip, symlink-refusing regular-file read, and separate start-at-1 sequences. Clear, active voice, and readable per `communication-style.md` (13–28 words per sentence). Only gap is omitting the column-0 `- ` cue for hand-scanned record lines (M4).
5. **Tests & RED-before-GREEN:** All 6 top-level tests match D-07 and pin real failures with 0 decorative tests. Commit `0e198abd` added only the 4 test files before GREEN commit `48845ad2`; at `0e198abd`, CLI and board grammar tests failed to compile on missing symbols, and `allocate_test.go` failed behaviorally against the pre-change `allocate.go` (`11` instead of `51`, no refusal on directory `retired.md`). Refusal tests omit the symlink case and D-11 (M2).
6. **Anti-bloat count:**
   - Undeclared files: **0** (all 10 match Scope + D-08).
   - Undeclared CLI flags/options/subcommands: **0**.
   - Undeclared helpers/constants: **1 helper** (`readRetiredRecords` in `allocate.go:106`, needed for D-05's contained regular-file read) + **1 private constant** (`retiredRecordsRelativePath` in `repository_model.go:25`). All 6 methods/functions on `RetiredRecords`/`retiredRecords` were explicitly named in D-03/D-04.
   - Decorative tests: **0** (extra subtests `empty`, `tabs and code fences`, and `number space exhausted` each pin a real D-01/D-10 rule).
7. **Shipped-text cross-package comment:** Clean — does not break the shipped-package reference rule. `../../../do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` in `skills/do-work-board/tools/queue-kanban/retired_records.go:18` resolves in both source (`skills/...`) and installed (`.claude/skills/...`) topologies per `suite/modules.tsv`, the target is not `export-ignore` (`git check-attr export-ignore` returned `unspecified`), `_dev/tests/shipped-package-reference-contract.sh` passed, and existing board Go files (`frontmatter.go:113`, `request_commits.go:15`) use the same `../../../do-work/...` form.

### Requirements Checklist
- [x] Define `retired.md` line grammar and shared parser contract (D-01..D-04) — delivered (`retired_records.go` in both modules + byte-identical fixture block)
- [x] `ReserveNextRequestID` reads highest REQ number in `retired.md` — delivered (`repository_model.go:425-429`)
- [x] Board's `nextRequestNumber` reads highest REQ number in `retired.md` — delivered (`allocate.go:56-60`)
- [x] UR id rule reads highest UR number in `retired.md` wherever UR ids are allocated or proposed — delivered (`capture.md:78` + `HighestUserRequestNumber()`; minor prose cues noted in M3/M4)
- [x] Update allocation prose in `skills/do-work/actions/capture.md` (line 78) and `prime-do-kanban.md` (line 10) — delivered
- [x] Absent `retired.md` changes nothing; unreadable `retired.md` refuses before marker creation — delivered (symlinked `archive/` edge case noted in M1)

### Acceptance Testing
**Result: Pass** — Exercised Implementation and Integration stages locally.
- `bash do-work/runs/work-2026-12-03-222020/REQ-777-probe.sh`: PASS (`REQ-777 probe PASS (3 CLI tests, 3 board tests, fixture blocks identical)`).
- `cd skills/do-work/tools/do-work-cli && go test -count=1 -v ./internal/repositorymodel/`: PASS (18 tests).
- `cd skills/do-work-board/tools/queue-kanban && go test -count=1 -v -run 'Retired|NextRequestNumber' .`: PASS (15 tests).
- `bash _dev/tests/shipped-package-reference-contract.sh`: PASS.
- End-to-end `go run . next-req --repo-root <tmp>` across 5 temp fixtures: retired `REQ-050` + live `REQ-010` → printed `51` and created `REQ-051`; absent `retired.md` → printed `11` and created `REQ-011`; out-of-repo symlink `retired.md`, in-repo symlink `retired.md`, and `chmod 0000 do-work/archive` → all exited 1 naming `retired.md` and left no `.req-reservations/`.

### Suggested Additional Testing
- **Unassessed delivery stages:** Deployment and Live acceptance are unassessed (no installed consumer copy or REQ-776-generated `retired.md` exists yet; re-verify once REQ-776 ships and the suite installs into a consumer repo).
- **Edge cases worth exploring:** Symlinked `do-work/archive/retired.md` in unit tests for both modules, symlinked `do-work/archive` in CLI `DiscoverRepository`, and `defer-gate` collision refusal against a retired REQ id.

### Scores (on the record — not the headline)

**Overall: 92%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 95% | All 6 REQ criteria delivered; minor capture cue (M4) and `defer-gate` snapshot collision gap (I1) |
| Code Quality | 88% | Clean stdlib Go and solid D-10 guard; CLI symlinked `archive/` and warning-text gaps (M1) |
| Test Adequacy | 85% | True RED→GREEN, focused tests, 0 decorative; missing symlink and D-11 unit tests (M2) |
| Scope | 100% | Exact 10 declared files, minimal helper surface, D-10/D-11 documented in hand-back |
| Risk | Low | `retire` writer (REQ-776) not yet shipped; `defer_gate.go` gap documented |
| Acceptance | Pass | Implementation and Integration verified via probe, Go unit suites, contract check, and live `next-req` runs |

### Follow-ups created
None (6 findings report only)

---

## Review

**Overall: 92%** | 2026-12-03T23:16:44Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 88% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- I1 `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go:147-149`: `BuildDeferGatePlan` checks `snapshot.RequestsByID` for REQ-id reuse but ignores `snapshot.Retired` and `snapshot.RetiredReadError` — `impact-rule-change` → report only

**Minor findings:**
- M1 `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:183-209`: CLI `DiscoverRepository` skips symlinked/non-dir `do-work/archive` without error and replaces the directory-level inspection warning with a `retired.md` warning — `impact-rule-change` → report only
- M2 `skills/do-work-board/tools/queue-kanban/allocate_test.go:157-170`, `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go:273-293`: refusal tests cover only a directory `retired.md` (no symlink case, and no CLI unit test for D-11) — `impact-rule-change` → report only
- M3 `skills/do-work/actions/work-reference.md:352`: stale restatement of capture's allocation sources omits `do-work/archive/retired.md` — `impact-user-visible` → report only
- M4 `skills/do-work/actions/capture.md:78`: omits the column-0 `- ` prefix cue for hand-scanned `REQ-N`/`UR-N` record lines in `retired.md` — `impact-user-visible` → report only

**Nit findings (zero score weight):**
- N1 `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go:94-99`, `skills/do-work-board/tools/queue-kanban/retired_records_test.go:94-99`: `tabs and code fences` subtest sits outside `// retired-grammar-fixture:begin`..`:end` — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and Integration verified (probe, 18 CLI tests, 15 board tests, shipped-package contract, and 5 live `next-req` runs).
**Restatement sweep:** redefined REQ and UR ID allocation sources (include `do-work/archive/retired.md`, refuse unreadable) and `do-work/archive/retired.md` record-line grammar
**Suggested testing:** 2 items
**Follow-ups created:** None (6 findings report only)

*Reviewed by review-work action*
